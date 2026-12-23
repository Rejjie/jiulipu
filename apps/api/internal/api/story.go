package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/service"
	"github.com/Rejjie/jiulipu/apps/api/internal/services"
)

// sseHeartbeatInterval 流式心跳间隔，仅发送 SSE 注释行，不新增事件名。
const sseHeartbeatInterval = 15 * time.Second

// storyStreamBody 请求体。契约字段优先，任务卡字段作为兼容别名。
type storyStreamBody struct {
	DeviceKey   *string `json:"deviceKey"`
	Tier        *int    `json:"tier"`
	Numbers     []int   `json:"numbers"`
	Digits      []int   `json:"digits"`
	ShakeCount  *int    `json:"shakeCount"`
	TotalShakes *int    `json:"totalShakes"`
	Format      string  `json:"format"`
}

type requestError struct {
	status  int
	code    string
	message string
}

// StoryStreamHandler POST /api/story/stream：SSE 流式生成故事。
func StoryStreamHandler(story *service.StoryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, badRequest := bindStoryStreamRequest(c)
		if badRequest != nil {
			respondError(c, badRequest.status, badRequest.code, badRequest.message)
			return
		}

		// 锁、配额与快照都在建流前完成，失败时仍可返回普通 JSON 状态码。
		session, err := story.Prepare(c.Request.Context(), req)
		if err != nil {
			respondStoryError(c, err)
			return
		}
		defer session.Close()

		writer := startSSE(c)
		defer writer.stopHeartbeat()

		if err := writer.event("meta", session.Meta()); err != nil {
			return
		}

		result, err := session.Run(c.Request.Context(), func(text string) error {
			return writer.event("delta", gin.H{"text": text})
		})
		writer.stopHeartbeat()
		if err != nil {
			if c.Request.Context().Err() != nil {
				return
			}
			var storyErr *service.StoryError
			if errors.As(err, &storyErr) {
				_ = writer.event("error", gin.H{
					"code":          storyErr.Code,
					"message":       storyErr.Message,
					"quotaRefunded": storyErr.QuotaRefunded,
				})
				return
			}
			_ = writer.event("error", gin.H{
				"code":          CodeInternalError,
				"message":       MessageInternalError,
				"quotaRefunded": true,
			})
			return
		}

		_ = writer.event("done", storyDonePayload{
			StoryID:     result.StoryID,
			Level:       result.Level,
			LevelName:   result.LevelName,
			AbsurdValue: result.AbsurdValue,
			Coverage:    result.Coverage,
			Chars:       result.Chars,
			Remaining:   result.Remaining,
			CreatedAt:   result.CreatedAt.In(service.UsageLocation).Format(time.RFC3339),
			Story:       result.Story,
			Segments:    result.Segments,
		})
	}
}

// storyDonePayload done 事件载荷：契约字段 + story/segments，前端以本事件覆盖已渲染的增量。
type storyDonePayload struct {
	StoryID     string             `json:"storyId"`
	Level       int                `json:"level"`
	LevelName   string             `json:"levelName"`
	AbsurdValue int                `json:"absurdValue"`
	Coverage    float64            `json:"coverage"`
	Chars       int                `json:"chars"`
	Remaining   int                `json:"remaining"`
	CreatedAt   string             `json:"createdAt"`
	Story       string             `json:"story"`
	Segments    []services.Segment `json:"segments"`
}

func bindStoryStreamRequest(c *gin.Context) (service.StreamRequest, *requestError) {
	var body storyStreamBody
	if err := c.ShouldBindJSON(&body); err != nil {
		return service.StreamRequest{}, &requestError{
			status:  http.StatusBadRequest,
			code:    CodeDigitsInvalid,
			message: MessageDigitsInvalid,
		}
	}

	deviceKey := strings.TrimSpace(c.GetHeader(deviceIDHeader))
	if deviceKey == "" && body.DeviceKey != nil {
		deviceKey = strings.TrimSpace(*body.DeviceKey)
	}
	if deviceKey == "" || utf8.RuneCountInString(deviceKey) > maxDeviceKeyLength {
		return service.StreamRequest{}, &requestError{
			status:  http.StatusBadRequest,
			code:    CodeInvalidDeviceID,
			message: MessageInvalidDeviceID,
		}
	}

	if body.Tier == nil {
		return service.StreamRequest{}, &requestError{
			status:  http.StatusBadRequest,
			code:    CodeInvalidTier,
			message: MessageInvalidTier,
		}
	}
	tier := *body.Tier

	numbers := body.Digits
	if len(body.Numbers) > 0 {
		numbers = body.Numbers
	}
	if err := services.ValidateNumbers(numbers, tier); err != nil {
		code := CodeDigitsInvalid
		message := MessageDigitsInvalid
		if errors.Is(err, services.ErrInvalidTier) {
			code = CodeInvalidTier
			message = MessageInvalidTier
		}
		return service.StreamRequest{}, &requestError{status: http.StatusBadRequest, code: code, message: message}
	}

	shakeCount := 1
	if body.ShakeCount != nil {
		shakeCount = *body.ShakeCount
	} else if body.TotalShakes != nil {
		shakeCount = *body.TotalShakes
	}
	if shakeCount < 1 {
		shakeCount = 1
	}

	return service.StreamRequest{
		DeviceKey:  deviceKey,
		Numbers:    numbers,
		Tier:       tier,
		ShakeCount: shakeCount,
		Format:     body.Format,
	}, nil
}

func respondStoryError(c *gin.Context, err error) {
	var storyErr *service.StoryError
	if errors.As(err, &storyErr) {
		respondError(c, storyErr.Status, storyErr.Code, storyErr.Message)
		return
	}
	respondError(c, http.StatusInternalServerError, CodeInternalError, MessageInternalError)
}

// startSSE 写入 SSE 响应头并返回带心跳的写入器。
func startSSE(c *gin.Context) *sseWriter {
	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream; charset=utf-8")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	writer := &sseWriter{writer: c.Writer, lastWrite: time.Now()}
	writer.startHeartbeat(c.Request.Context(), sseHeartbeatInterval)
	return writer
}

// sseWriter 串行化事件、心跳与关闭，避免并发写 ResponseWriter。
type sseWriter struct {
	writer    gin.ResponseWriter
	mu        sync.Mutex
	lastWrite time.Time
	closed    bool
	done      chan struct{}
	stopOnce  sync.Once
}

func (s *sseWriter) event(name string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化 SSE 事件失败: %w", err)
	}
	return s.write(fmt.Sprintf("event: %s\ndata: %s\n\n", name, data))
}

func (s *sseWriter) write(text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("SSE 流已关闭")
	}
	if _, err := io.WriteString(s.writer, text); err != nil {
		s.closed = true
		return err
	}
	s.writer.Flush()
	s.lastWrite = time.Now()
	return nil
}

func (s *sseWriter) startHeartbeat(ctx context.Context, interval time.Duration) {
	s.done = make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.pingIfIdle(interval)
			}
		}
	}()
}

func (s *sseWriter) pingIfIdle(interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || time.Since(s.lastWrite) < interval {
		return
	}
	if _, err := io.WriteString(s.writer, ": ping\n\n"); err != nil {
		s.closed = true
		return
	}
	s.writer.Flush()
	s.lastWrite = time.Now()
}

func (s *sseWriter) stopHeartbeat() {
	if s.done == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.done)
	})
}
