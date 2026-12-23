package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/Rejjie/jiulipu/apps/api/internal/service"
)

// Version 服务版本号，/health 上报。
const Version = "0.1.0"

const (
	statusOK       = "ok"
	statusDown     = "down"
	statusDegraded = "degraded"
)

// HealthProbe 存活探针依赖，nil 视为不可用。
type HealthProbe struct {
	DB             *gorm.DB
	Redis          *redis.Client
	HasDeepSeekKey bool
}

// HealthData /health 返回的业务字段，与 docs/API_CONTRACT.md 第 1 节一致。
type HealthData struct {
	Status   string `json:"status"`
	MySQL    string `json:"mysql"`
	Redis    string `json:"redis"`
	Provider string `json:"provider"`
	Version  string `json:"version"`
	Time     string `json:"time"`
}

// HealthHandler 存活探针。依赖不可用时仍返回 200，只把状态标为 degraded，不做业务降级。
func HealthHandler(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		mysqlStatus := probeMySQL(c.Request.Context(), deps.Health.DB)
		redisStatus := probeRedis(c.Request.Context(), deps.Health.Redis)

		status := statusOK
		if mysqlStatus != statusOK || redisStatus != statusOK {
			status = statusDegraded
		}

		provider := "mock"
		if deps.Health.HasDeepSeekKey {
			provider = "deepseek"
		}

		c.JSON(http.StatusOK, gin.H{
			"ok":      status == statusOK,
			"code":    CodeOK,
			"message": MessageOK,
			"data": HealthData{
				Status:   status,
				MySQL:    mysqlStatus,
				Redis:    redisStatus,
				Provider: provider,
				Version:  Version,
				Time:     time.Now().In(service.UsageLocation).Format(time.RFC3339),
			},
		})
	}
}

func probeMySQL(ctx context.Context, db *gorm.DB) string {
	if db == nil {
		return statusDown
	}
	sqlDB, err := db.DB()
	if err != nil {
		return statusDown
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		return statusDown
	}
	return statusOK
}

func probeRedis(ctx context.Context, client *redis.Client) string {
	if client == nil {
		return statusDown
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		return statusDown
	}
	return statusOK
}
