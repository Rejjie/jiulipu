package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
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
	Quota     *service.QuotaService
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
	apiGroup.GET("/quota", QuotaHandler(deps.Quota))
	apiGroup.POST("/story/stream", StoryStreamHandler(deps.Story))
	apiGroup.GET("/history", HistoryHandler(deps.History))
	apiGroup.GET("/story/:id", StoryDetailHandler(deps.Archive))
	apiGroup.POST("/share", CreateShareHandler(deps.Archive))
	apiGroup.GET("/share/:shareId", ShareHandler(deps.Archive))
	apiGroup.POST("/events", EventsHandler())

	return router
}

// corsMiddleware 只放行 CORS_ORIGIN 白名单，不支持通配 *。
func corsMiddleware(origins []string) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "X-Device-Id"},
		ExposeHeaders:    []string{RequestIDHeader},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	})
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
