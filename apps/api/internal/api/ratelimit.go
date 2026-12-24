package api

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// rateLimitWindow 限流窗口：Redis INCR 后对首次计数设置 EXPIRE 60s。
const rateLimitWindow = time.Minute

// rateCounter 限流计数所需的最小能力，便于单测替换为内存实现。
type rateCounter interface {
	Incr(ctx context.Context, key string) (int64, error)
	Expire(ctx context.Context, key string, ttl time.Duration) error
}

// redisRateCounter 把 *redis.Client 适配成 rateCounter。
type redisRateCounter struct {
	client *redis.Client
}

func (r redisRateCounter) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

func (r redisRateCounter) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return r.client.Expire(ctx, key, ttl).Err()
}

// RateLimiter 固定窗口限流器：IP 与设备各一份计数，任一超限即拒绝。
// counter 为 nil（Redis 不可用）时全部放行，与“Redis 故障不阻塞业务”的既有口径一致。
type RateLimiter struct {
	counter rateCounter
	limit   int
	window  time.Duration
}

// NewRateLimiter 构造限流器；client 为 nil 或 limit <= 0 时返回只放行的限流器。
func NewRateLimiter(client *redis.Client, limit int) *RateLimiter {
	limiter := &RateLimiter{limit: limit, window: rateLimitWindow}
	if client != nil && limit > 0 {
		limiter.counter = redisRateCounter{client: client}
	}
	return limiter
}

// allow 对单个 key 计数并判断是否放行；计数失败按放行处理，由调用方记录日志。
func (l *RateLimiter) allow(ctx context.Context, key string) (bool, error) {
	count, err := l.counter.Incr(ctx, key)
	if err != nil {
		return true, err
	}
	// 窗口从第一次计数开始计时，避免每个请求都把窗口往后推。
	if count == 1 {
		if err := l.counter.Expire(ctx, key, l.window); err != nil {
			return true, err
		}
	}
	return count <= int64(l.limit), nil
}

// RateLimitMiddleware 按 IP 与设备双维度限流，任一维度超阈值返回 429 RATE_LIMITED。
func RateLimitMiddleware(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil || limiter.counter == nil {
			c.Next()
			return
		}

		keys := []string{"ratelimit:ip:" + c.ClientIP()}
		if deviceKey := strings.TrimSpace(c.GetHeader(deviceIDHeader)); deviceKey != "" {
			keys = append(keys, "ratelimit:device:"+deviceKey)
		}

		for _, key := range keys {
			allowed, err := limiter.allow(c.Request.Context(), key)
			if err != nil {
				// 限流是保护能力而非业务能力，Redis 异常时放行并留下告警。
				slog.Warn("限流计数失败，本次放行", "error", err)
				continue
			}
			if !allowed {
				c.Header("Retry-After", strconv.Itoa(int(limiter.window.Seconds())))
				respondError(c, http.StatusTooManyRequests, CodeRateLimited, MessageRateLimited)
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
