package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
	"github.com/Rejjie/jiulipu/apps/api/internal/services"
)

// 故事流接口错误码，与 docs/API_CONTRACT.md 第 7 节一致。
const (
	CodeGenerationInProgress = "GENERATION_IN_PROGRESS"
	CodeQuotaExceeded        = "QUOTA_EXCEEDED"
	CodeUpstreamError        = "UPSTREAM_ERROR"
	CodeStreamAborted        = "STREAM_ABORTED"
	CodeContentInvalid       = "CONTENT_INVALID"
	CodeInternalError        = "INTERNAL_ERROR"
)

// 面向用户的中文提示，禁止技术黑话。
const (
	MessageGenerationInProgress = "上一个故事还在生成，稍等一下"
	MessageQuotaExceeded        = "今日免费次数已用完，明天再来"
	MessageUpstreamError        = "生成服务暂时不可用，请重试"
	MessageStreamAborted        = "连接中断了，请重试"
	MessageContentInvalid       = "这次没写好，请再试一次"
	MessageInternalError        = "服务开小差了，请稍后重试"
)

const (
	generationStatusSuccess = "success"
	generationStatusFailed  = "failed"
	promptVersion           = "v3"
	publicIDLength          = 22
	base62Alphabet          = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

// StoryError 带错误码与 HTTP 状态的业务错误。
// 流建立前的错误由 handler 转成 JSON 包装体，流建立后转成 event: error。
type StoryError struct {
	Code          string
	Message       string
	Status        int
	QuotaRefunded bool
	cause         error
}

func (e *StoryError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.cause)
	}
	return e.Code
}

// Unwrap 暴露底层错误，便于日志与 errors.Is 判断。
func (e *StoryError) Unwrap() error { return e.cause }

func newStoryError(code, message string, status int, cause error) *StoryError {
	return &StoryError{
		Code:          code,
		Message:       message,
		Status:        status,
		QuotaRefunded: status >= 500 || status == 499,
		cause:         cause,
	}
}

// StreamRequest 一次流式生成的业务输入，字段已在 handler 完成契约校验。
type StreamRequest struct {
	DeviceKey  string
	Numbers    []int
	Tier       int
	ShakeCount int
	Format     string
}

// StoryMeta meta 事件载荷，字段见 docs/API_CONTRACT.md 第 3 节。
type StoryMeta struct {
	StoryID     string `json:"storyId"`
	Level       int    `json:"level"`
	LevelName   string `json:"levelName"`
	AbsurdValue int    `json:"absurdValue"`
	Tier        int    `json:"tier"`
	DigitCount  int    `json:"digitCount"`
	Remaining   int    `json:"remaining"`
}

// StoryResult done 事件载荷，在契约字段基础上追加 story 与 segments。
type StoryResult struct {
	StoryID     string
	Level       int
	LevelName   string
	AbsurdValue int
	Coverage    float64
	Chars       int
	Remaining   int
	CreatedAt   time.Time
	Story       string
	Segments    []services.Segment
}

// StoryService 编排生成锁、配额预占、调用上游、校验与落库。
type StoryService struct {
	db        *gorm.DB
	redis     *redis.Client
	generator services.StoryGenerator
	limit     int
	now       func() time.Time
	locks     *keyedMutex
}

// NewStoryService 构造故事生成服务；redisClient 为 nil 时使用进程内降级路径。
func NewStoryService(db *gorm.DB, redisClient *redis.Client, generator services.StoryGenerator, dailyLimit int) *StoryService {
	return &StoryService{
		db:        db,
		redis:     redisClient,
		generator: generator,
		limit:     dailyLimit,
		now:       time.Now,
		locks:     newKeyedMutex(),
	}
}

// StorySession 一次生成的上下文，负责在结束时释放生成锁与配额预占。
type StorySession struct {
	svc              *StoryService
	req              StreamRequest
	date             string
	publicID         string
	meta             StoryMeta
	generatorRequest services.StoryRequest
	level            int
	absurdValue      int
	totalShakes      int
	totalGenerations int
	used             int
	reserved         int
	releaseLock      func()

	closeOnce sync.Once
}

// Prepare 完成档位/数字之外的流程前置：生成锁、配额预占、设备快照、等级计算与提示词拼装。
// 返回的错误均发生在流建立前，调用方应直接回 JSON。
func (s *StoryService) Prepare(ctx context.Context, req StreamRequest) (*StorySession, error) {
	date := TodayString(s.now(), UsageLocation)

	releaseLock, err := s.acquireLock(ctx, req.DeviceKey)
	if err != nil {
		return nil, err
	}
	session := &StorySession{svc: s, req: req, date: date, releaseLock: releaseLock}

	reserved, used, err := s.reserveQuota(ctx, req.DeviceKey, date)
	if err != nil {
		session.Close()
		return nil, err
	}
	session.reserved = reserved
	session.used = used

	device, err := s.loadDevice(ctx, req.DeviceKey)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	totalGenerations, err := s.successCount(ctx, req.DeviceKey)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}

	totalShakes := int(device.TotalShakes) + req.ShakeCount
	level := services.ComputeLevel(totalShakes, totalGenerations)
	absurdValue := services.AbsurdValue(totalShakes, totalGenerations)

	systemPrompt, err := services.BuildSystemPrompt(req.Tier)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	userPrompt, err := services.BuildUserMessage(req.Numbers, req.Tier)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	publicID, err := newPublicID()
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}

	session.publicID = publicID
	session.level = level
	session.absurdValue = absurdValue
	session.totalShakes = totalShakes
	session.totalGenerations = totalGenerations
	session.meta = StoryMeta{
		StoryID:     publicID,
		Level:       level,
		LevelName:   services.LevelName(level),
		AbsurdValue: absurdValue,
		Tier:        req.Tier,
		DigitCount:  len(req.Numbers),
		Remaining:   Remaining(s.limit, used, reserved),
	}
	session.generatorRequest = services.StoryRequest{
		Numbers:      req.Numbers,
		Tier:         req.Tier,
		Level:        level,
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		Temperature:  services.StoryTemperature,
	}
	return session, nil
}

// Meta 返回 meta 事件载荷。
func (sess *StorySession) Meta() StoryMeta {
	return sess.meta
}

// Close 幂等释放生成锁与配额预占；成功与失败路径都必须调用。
func (sess *StorySession) Close() {
	sess.closeOnce.Do(func() {
		if sess.reserved > 0 && sess.svc.redis != nil {
			sess.releaseReservation()
		}
		if sess.releaseLock != nil {
			sess.releaseLock()
		}
	})
}

// Run 流式生成并在结束后完成校验、重试、落库与结算。
func (sess *StorySession) Run(ctx context.Context, onDelta func(string) error) (result StoryResult, err error) {
	defer sess.Close()
	startedAt := sess.svc.now()
	var coverage float64
	defer func() {
		sess.logGeneration(coverage, err, startedAt)
	}()

	story, streamErr := sess.svc.generator.Stream(ctx, sess.generatorRequest, onDelta)
	if streamErr != nil {
		return StoryResult{}, sess.streamFailure(ctx, streamErr, 0, startedAt)
	}

	check := services.CheckStory(story, sess.req.Numbers, sess.req.Tier)
	coverage = check.Coverage
	if !check.Valid() {
		// 同一预占内向上游非流式重试一次，不额外占用配额。
		retried, retryErr := sess.svc.generator.Generate(ctx, sess.generatorRequest)
		if retryErr != nil {
			return StoryResult{}, sess.streamFailure(ctx, retryErr, check.Coverage, startedAt)
		}
		check = services.CheckStory(retried, sess.req.Numbers, sess.req.Tier)
		coverage = check.Coverage
		if !check.Valid() {
			sess.recordFailure(ctx, CodeContentInvalid, check.Coverage, startedAt)
			return StoryResult{}, newStoryError(CodeContentInvalid, MessageContentInvalid, 502, nil)
		}
		story = retried
	}

	story = strings.TrimSpace(story)
	chars := services.RuneLen(story)
	remaining, createdAt, err := sess.commit(ctx, story, chars, check.Coverage, startedAt)
	if err != nil {
		sess.recordFailure(ctx, CodeInternalError, check.Coverage, startedAt)
		return StoryResult{}, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}

	return StoryResult{
		StoryID:     sess.publicID,
		Level:       sess.level,
		LevelName:   services.LevelName(sess.level),
		AbsurdValue: sess.absurdValue,
		Coverage:    check.Coverage,
		Chars:       chars,
		Remaining:   remaining,
		CreatedAt:   createdAt,
		Story:       story,
		Segments:    services.BuildSegments(story, sess.req.Numbers),
	}, nil
}

// logGeneration 输出生成结果的结构化日志：只含 generationId/level/tier/耗时/coverage/status，
// 失败额外带 errorCode；不记录故事正文、提示词与密钥。
func (sess *StorySession) logGeneration(coverage float64, err error, startedAt time.Time) {
	event := "generate_success"
	status := generationStatusSuccess
	if err != nil {
		event = "generate_failed"
		status = generationStatusFailed
	}
	attrs := []any{
		"event", event,
		"generationId", sess.publicID,
		"level", sess.level,
		"tier", sess.req.Tier,
		"latencyMs", time.Since(startedAt).Milliseconds(),
		"coverage", coverage,
		"status", status,
	}
	if err != nil {
		attrs = append(attrs, "errorCode", storyErrorCode(err))
	}
	slog.Info("生成结束", attrs...)
}

// storyErrorCode 提取业务错误码，非业务错误统一记为 INTERNAL_ERROR。
func storyErrorCode(err error) string {
	var storyErr *StoryError
	if errors.As(err, &storyErr) {
		return storyErr.Code
	}
	return CodeInternalError
}

func (sess *StorySession) streamFailure(ctx context.Context, err error, coverage float64, startedAt time.Time) error {
	if errors.Is(err, services.ErrDeltaWrite) || ctx.Err() != nil {
		return newStoryError(CodeStreamAborted, MessageStreamAborted, 499, err)
	}
	sess.recordFailure(ctx, CodeUpstreamError, coverage, startedAt)
	return newStoryError(CodeUpstreamError, MessageUpstreamError, 502, err)
}

// recordFailure 尽力记录失败流水：只写 generations(status=failed)，不增加 daily_usage。
func (sess *StorySession) recordFailure(ctx context.Context, code string, coverage float64, startedAt time.Time) {
	if ctx.Err() != nil {
		return
	}
	writeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	errorCode := code
	generation := models.Generation{
		PublicID:         sess.publicID,
		DeviceID:         sess.req.DeviceKey,
		Tier:             uint8(sess.req.Tier),
		DigitCount:       uint16(len(sess.req.Numbers)),
		Digits:           sess.req.Numbers,
		Level:            uint8(sess.level),
		AbsurdValue:      uint32(sess.absurdValue),
		TotalShakes:      uint32(sess.totalShakes),
		TotalGenerations: uint32(sess.totalGenerations),
		Chars:            0,
		Coverage:         coverage,
		Status:           generationStatusFailed,
		ErrorCode:        &errorCode,
		PromptVersion:    promptVersion,
		Model:            sess.svc.generator.Model(),
		LatencyMs:        uint32(time.Since(startedAt).Milliseconds()),
		CreatedAt:        sess.svc.now(),
	}
	if err := sess.svc.db.WithContext(writeCtx).Create(&generation).Error; err != nil {
		slog.Warn("写入失败生成记录失败", "generationId", sess.publicID, "error", err)
	}
}

// commit 在单事务内写 generations、累加 daily_usage 与 devices.total_shakes。
func (sess *StorySession) commit(ctx context.Context, story string, chars int, coverage float64, startedAt time.Time) (int, time.Time, error) {
	now := sess.svc.now()
	generation := models.Generation{
		PublicID:         sess.publicID,
		DeviceID:         sess.req.DeviceKey,
		Tier:             uint8(sess.req.Tier),
		DigitCount:       uint16(len(sess.req.Numbers)),
		Digits:           sess.req.Numbers,
		Level:            uint8(sess.level),
		AbsurdValue:      uint32(sess.absurdValue),
		TotalShakes:      uint32(sess.totalShakes),
		TotalGenerations: uint32(sess.totalGenerations),
		Story:            &story,
		Chars:            uint16(chars),
		Coverage:         coverage,
		Status:           generationStatusSuccess,
		PromptVersion:    promptVersion,
		Model:            sess.svc.generator.Model(),
		LatencyMs:        uint32(time.Since(startedAt).Milliseconds()),
		CreatedAt:        now,
	}

	tx := sess.svc.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return 0, time.Time{}, tx.Error
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback().Error
		}
	}()

	if err := tx.Create(&generation).Error; err != nil {
		return 0, time.Time{}, fmt.Errorf("写入生成记录失败: %w", err)
	}
	const usageUpsert = "INSERT INTO daily_usage (device_id, usage_date, used_count, created_at, updated_at) " +
		"VALUES (?, ?, 1, CURRENT_TIMESTAMP(3), CURRENT_TIMESTAMP(3)) " +
		"ON DUPLICATE KEY UPDATE used_count = used_count + 1, updated_at = CURRENT_TIMESTAMP(3)"
	if err := tx.Exec(usageUpsert, sess.req.DeviceKey, sess.date).Error; err != nil {
		return 0, time.Time{}, fmt.Errorf("累加每日用量失败: %w", err)
	}
	const shakesUpdate = "UPDATE devices SET total_shakes = total_shakes + ?, last_seen_at = CURRENT_TIMESTAMP(3) " +
		"WHERE device_id = ?"
	if err := tx.Exec(shakesUpdate, sess.req.ShakeCount, sess.req.DeviceKey).Error; err != nil {
		return 0, time.Time{}, fmt.Errorf("累加摇号次数失败: %w", err)
	}

	var used int
	if err := tx.Raw("SELECT used_count FROM daily_usage WHERE device_id = ? AND usage_date = ?",
		sess.req.DeviceKey, sess.date).Scan(&used).Error; err != nil {
		return 0, time.Time{}, fmt.Errorf("读取结算后用量失败: %w", err)
	}
	if err := tx.Commit().Error; err != nil {
		return 0, time.Time{}, fmt.Errorf("提交生成事务失败: %w", err)
	}
	committed = true

	sess.syncUsedCache(used)
	return Remaining(sess.svc.limit, used, 0), now, nil
}

// syncUsedCache 把 MySQL 的最新 used_count 写回 Redis 短缓存。
func (sess *StorySession) syncUsedCache(used int) {
	if sess.svc.redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := sess.svc.redis.Set(ctx, usedCacheKey(sess.req.DeviceKey, sess.date), used, usedCacheTTL).Err(); err != nil {
		slog.Warn("刷新 quota 缓存失败", "generationId", sess.publicID, "error", err)
	}
}

func (sess *StorySession) releaseReservation() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := releaseReservationScript.Run(ctx, sess.svc.redis, []string{reservationKey(sess.req.DeviceKey, sess.date)}).Err(); err != nil {
		slog.Warn("释放配额预占失败", "generationId", sess.publicID, "error", err)
	}
}

// acquireLock 优先用 Redis SETNX（跨实例），Redis 不可用时降级为进程内设备锁。
func (s *StoryService) acquireLock(ctx context.Context, deviceKey string) (func(), error) {
	if s.redis != nil {
		acquired, err := s.redis.SetNX(ctx, generationLockKey(deviceKey), "1", generationLockTTL).Result()
		if err == nil {
			if !acquired {
				return nil, newStoryError(CodeGenerationInProgress, MessageGenerationInProgress, 409, nil)
			}
			return func() {
				releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				if delErr := s.redis.Del(releaseCtx, generationLockKey(deviceKey)).Err(); delErr != nil {
					slog.Warn("释放生成锁失败", "error", delErr)
				}
			}, nil
		}
		slog.Warn("Redis 生成锁不可用，降级为进程内锁", "error", err)
	}
	return s.locks.Lock(deviceKey), nil
}

// reserveQuota 先按 MySQL 真相源判断，再用 Redis Lua 原子预占；Redis 出错时降级为仅 MySQL 计数。
func (s *StoryService) reserveQuota(ctx context.Context, deviceKey, date string) (int, int, error) {
	used, err := usedCountFromDB(ctx, s.db, deviceKey, date)
	if err != nil {
		return 0, 0, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	if used >= s.limit {
		return 0, used, newStoryError(CodeQuotaExceeded, MessageQuotaExceeded, 429, nil)
	}
	if s.redis == nil {
		return 0, used, nil
	}

	ttl := reservationExpiry(s.now())
	reserved, err := reserveQuotaScript.Run(ctx, s.redis, []string{reservationKey(deviceKey, date)},
		used, s.limit, ttl.Milliseconds()).Int()
	if err != nil {
		slog.Warn("配额预占失败，降级为 MySQL 计数", "error", err)
		return 0, used, nil
	}
	if reserved < 0 {
		return 0, used, newStoryError(CodeQuotaExceeded, MessageQuotaExceeded, 429, nil)
	}
	return reserved, used, nil
}

func (s *StoryService) loadDevice(ctx context.Context, deviceKey string) (models.Device, error) {
	if err := touchDeviceRow(ctx, s.db, deviceKey); err != nil {
		return models.Device{}, err
	}
	var device models.Device
	if err := s.db.WithContext(ctx).Where("device_id = ?", deviceKey).Take(&device).Error; err != nil {
		return models.Device{}, fmt.Errorf("读取设备失败: %w", err)
	}
	return device, nil
}

func (s *StoryService) successCount(ctx context.Context, deviceKey string) (int, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&models.Generation{}).
		Where("device_id = ? AND status = ?", deviceKey, generationStatusSuccess).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("统计成功生成次数失败: %w", err)
	}
	return int(count), nil
}

func newPublicID() (string, error) {
	buf := make([]byte, publicIDLength)
	max := big.NewInt(int64(len(base62Alphabet)))
	for i := range buf {
		value, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("生成故事 ID 失败: %w", err)
		}
		buf[i] = base62Alphabet[value.Int64()]
	}
	return string(buf), nil
}
