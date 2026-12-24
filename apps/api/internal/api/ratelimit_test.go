package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// fakeRateCounter 进程内计数，替代 Redis INCR/EXPIRE 便于单测。
type fakeRateCounter struct {
	mu     sync.Mutex
	counts map[string]int64
	err    error
}

func (f *fakeRateCounter) Incr(_ context.Context, key string) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[key]++
	return f.counts[key], nil
}

func (f *fakeRateCounter) Expire(_ context.Context, _ string, _ time.Duration) error {
	return nil
}

func newRateLimitRouter(limiter *RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RateLimitMiddleware(limiter))
	router.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	return router
}

func TestRateLimitMiddlewareBlocksOverLimit(t *testing.T) {
	limiter := &RateLimiter{counter: &fakeRateCounter{counts: map[string]int64{}}, limit: 2, window: time.Minute}
	router := newRateLimitRouter(limiter)

	for attempt := 1; attempt <= 3; attempt++ {
		request := httptest.NewRequest(http.MethodGet, "/ping", nil)
		request.RemoteAddr = "203.0.113.7:1234"
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		if attempt <= 2 {
			if recorder.Code != http.StatusOK {
				t.Fatalf("第 %d 次请求状态 = %d，期望 200", attempt, recorder.Code)
			}
			continue
		}

		if recorder.Code != http.StatusTooManyRequests {
			t.Fatalf("超限请求状态 = %d，期望 429", recorder.Code)
		}
		var envelope Envelope
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("解析响应体失败: %v", err)
		}
		if envelope.Code != CodeRateLimited {
			t.Fatalf("错误码 = %q，期望 %q", envelope.Code, CodeRateLimited)
		}
		if got := recorder.Header().Get("Retry-After"); got != "60" {
			t.Fatalf("Retry-After = %q，期望 60", got)
		}
	}
}

func TestRateLimitMiddlewareAllowsWhenRedisFails(t *testing.T) {
	limiter := &RateLimiter{
		counter: &fakeRateCounter{counts: map[string]int64{}, err: errors.New("redis down")},
		limit:   1,
		window:  time.Minute,
	}
	router := newRateLimitRouter(limiter)

	for attempt := 1; attempt <= 3; attempt++ {
		request := httptest.NewRequest(http.MethodGet, "/ping", nil)
		request.RemoteAddr = "203.0.113.8:1234"
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("Redis 异常时应放行，第 %d 次状态 = %d", attempt, recorder.Code)
		}
	}
}

func TestRateLimitMiddlewareWithoutRedisAllows(t *testing.T) {
	router := newRateLimitRouter(NewRateLimiter(nil, 1))
	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("未启用 Redis 时应放行，实际状态 = %d", recorder.Code)
	}
}

func TestRateLimiterCountsDeviceKey(t *testing.T) {
	limiter := &RateLimiter{counter: &fakeRateCounter{counts: map[string]int64{}}, limit: 1, window: time.Minute}
	ctx := context.Background()

	if allowed, err := limiter.allow(ctx, "ratelimit:device:d1"); !allowed || err != nil {
		t.Fatalf("首次设备计数应放行，allowed=%v err=%v", allowed, err)
	}
	allowed, err := limiter.allow(ctx, "ratelimit:device:d1")
	if err != nil {
		t.Fatalf("第二次设备计数返回错误: %v", err)
	}
	if allowed {
		t.Fatal("设备维度超过阈值应拒绝")
	}
}
