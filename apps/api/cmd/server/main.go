// 就离谱（jiulipu）后端服务入口。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/api"
	"github.com/Rejjie/jiulipu/apps/api/internal/config"
	"github.com/Rejjie/jiulipu/apps/api/internal/service"
	"github.com/Rejjie/jiulipu/apps/api/internal/services"
	"github.com/Rejjie/jiulipu/apps/api/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// 未显式指定 GIN_MODE 时默认 release，避免输出 debug 路由表；本地调试可 export GIN_MODE=debug。
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("加载配置失败", "error", err)
		os.Exit(1)
	}

	db, err := store.OpenMySQL(cfg.MySQLDSN)
	if err != nil {
		logger.Error("初始化 MySQL 失败", "error", err)
		os.Exit(1)
	}

	if cfg.AutoMigrate {
		if err := store.ApplySchema(db); err != nil {
			logger.Error("执行建表脚本失败", "error", err)
			os.Exit(1)
		}
		logger.Info("建表脚本已执行", "migration", "000001_init.up.sql")
	}

	redisClient, err := store.OpenRedis(cfg.RedisURL)
	if err != nil {
		// Redis 只做预占、限流、生成锁与短缓存，不可用时仅降级观测能力，不阻塞启动。
		logger.Warn("Redis 不可用，本次启动跳过 Redis 能力", "error", err)
	}

	// 缺 DEEPSEEK_API_KEY 时走 mock，密钥只在内存中传递，不落日志。
	var generator services.StoryGenerator
	if cfg.HasDeepSeekKey {
		generator = services.NewDeepSeekGenerator(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.DeepSeekModel)
	} else {
		generator = services.NewMockGenerator(cfg.MockDropDigits)
	}

	quotaService := service.NewQuotaService(db, redisClient, cfg.DailyLimit)
	storyService := service.NewStoryService(db, redisClient, generator, cfg.DailyLimit)
	historyService := service.NewHistoryService(db)
	archiveService := service.NewArchiveService(db)

	router := api.NewRouter(api.Deps{
		Config:  cfg,
		Quota:   quotaService,
		Story:   storyService,
		History: historyService,
		Archive: archiveService,
		Health: api.HealthProbe{
			DB:             db,
			Redis:          redisClient,
			HasDeepSeekKey: cfg.HasDeepSeekKey,
		},
		RateLimit: api.NewRateLimiter(redisClient, cfg.RateLimitPerMinute),
	})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("服务已启动",
			"addr", server.Addr,
			"dailyLimit", cfg.DailyLimit,
			"autoMigrate", cfg.AutoMigrate,
			"corsOrigins", cfg.CORSOrigins,
			"redis", redisClient != nil,
			"provider", generator.Model(),
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP 服务异常退出", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("收到退出信号，开始关闭服务")
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("关闭 HTTP 服务失败", "error", err)
	}
}
