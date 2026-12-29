package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/config"
	"github.com/Rejjie/jiulipu/apps/api/internal/service"
)

// RequestIDHeader 请求串联头，仅用于日志，不做请求去重。
const RequestIDHeader = "X-Request-Id"

// Deps 路由依赖集合。
type Deps struct {
	Config    config.Config
	Story     *service.StoryService
	History   *service.HistoryService
	Archive   *service.ArchiveService
	Health    HealthProbe
	RateLimit *RateLimiter
}

// NewRouter 注册路由与中间件。
func NewRouter(deps Deps) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), requestIDMiddleware(), corsMiddleware(deps.Config.CORSOrigins))

	router.GET("/health", HealthHandler(deps))

	apiGroup := router.Group("/api")
	// 限流只覆盖业务接口，/health 作为探针必须永远可达。
	apiGroup.Use(RateLimitMiddleware(deps.RateLimit))
	apiGroup.POST("/story/stream", StoryStreamHandler(deps.Story))
	apiGroup.GET("/history", HistoryHandler(deps.History))
	apiGroup.GET("/history/trend", TrendHandler(deps.History))
	apiGroup.GET("/story/:id", StoryDetailHandler(deps.Archive))
	apiGroup.POST("/share", CreateShareHandler(deps.Archive))
	apiGroup.GET("/share/:shareId", ShareHandler(deps.Archive))
	apiGroup.POST("/events", EventsHandler())

	return router
}

// corsMiddleware 放行两类来源：
//  1. CORS_ORIGIN 里显式配置的来源（线上域名等）；
//  2. 任意回环地址（localhost / 127.0.0.1 / [::1]，端口不限）。
//
// 前端经容器内 nginx 用 /api 相对路径请求，逻辑上是同源，但浏览器 POST 一定带 Origin 头，
// gin 的 CORS 中间件仍会校验一次。把回环地址整体放行，换端口就不用再改白名单。
func corsMiddleware(origins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if _, ok := allowed[origin]; ok {
				return true
			}
			return isLoopbackOrigin(origin)
		},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "X-Device-Id"},
		ExposeHeaders:    []string{RequestIDHeader},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	})
}

// isLoopbackOrigin 判断来源是否为本机回环地址，端口不限；非 http/https 一律不放行。
func isLoopbackOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	host := parsed.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// requestIDMiddleware 透传或生成 X-Request-Id。
func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(RequestIDHeader))
		if requestID == "" {
			requestID = newRequestID()
		}
		c.Set("requestId", requestID)
		c.Header(RequestIDHeader, requestID)
		c.Next()
	}
}

func newRequestID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
