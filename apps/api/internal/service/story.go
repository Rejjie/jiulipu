package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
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
	CodeUpstreamError        = "UPSTREAM_ERROR"
	CodeStreamAborted        = "STREAM_ABORTED"
	CodeContentInvalid       = "CONTENT_INVALID"
	CodeInternalError        = "INTERNAL_ERROR"
)

// 面向用户的中文提示，禁止技术黑话。
const (
	MessageGenerationInProgress = "上一个故事还在生成，稍等一下"
	MessageUpstreamError        = "生成服务暂时不可用，请重试"
	MessageStreamAborted        = "连接中断了，请重试"
	MessageContentInvalid       = "这次没写好，请再试一次"
	MessageInternalError        = "服务开小差了，请稍后重试"
)

const (
	generationStatusSuccess = "success"
	generationStatusFailed  = "failed"
	// maxGenerateRetries 正文校验失败后，同一请求内最多再向上游要几次。
	maxGenerateRetries = 2
	promptVersion      = "v5"
	publicIDLength     = 22
	base62Alphabet     = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// generationLockTTL 生成锁 TTL，必须大于最大生成时长，进程崩溃后自动释放。
	generationLockTTL = 60 * time.Second
)

func generationLockKey(deviceKey string) string {
	return "story:lock:" + deviceKey
}

// StoryError 带错误码与 HTTP 状态的业务错误。
// 流建立前的错误由 handler 转成 JSON 包装体，流建立后转成 event: error。
type StoryError struct {
	Code    string
	Message string
	Status  int
	cause   error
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
		Code:    code,
		Message: message,
		Status:  status,
		cause:   cause,
	}
}

// StreamRequest 一次流式生成的业务输入，字段已在 handler 完成契约校验。
type StreamRequest struct {
	DeviceKey  string
	Numbers    []int
	ShakeCount int
	Format     string
}

// StoryMeta meta 事件载荷，字段见 docs/API_CONTRACT.md 第 3 节。
type StoryMeta struct {
	StoryID    string `json:"storyId"`
	DigitCount int    `json:"digitCount"`
}

// StoryResult done 事件载荷，在契约字段基础上追加 story 与 segments。
type StoryResult struct {
	StoryID   string
	Coverage  float64
	Chars     int
	CreatedAt time.Time
	Story     string
	Segments  []services.Segment
}

// StoryService 编排生成锁、调用上游、校验与落库。
type StoryService struct {
	db        *gorm.DB
	redis     *redis.Client
	generator services.StoryGenerator
	now       func() time.Time
	locks     *keyedMutex
}

// NewStoryService 构造故事生成服务；redisClient 为 nil 时使用进程内降级路径。
func NewStoryService(db *gorm.DB, redisClient *redis.Client, generator services.StoryGenerator) *StoryService {
	return &StoryService{
		db:        db,
		redis:     redisClient,
		generator: generator,
		now:       time.Now,
		locks:     newKeyedMutex(),
	}
}

// StorySession 一次生成的上下文，负责在结束时释放生成锁。
type StorySession struct {
	svc              *StoryService
	req              StreamRequest
	publicID         string
	meta             StoryMeta
	generatorRequest services.StoryRequest
	storyParams      services.StoryParams
	totalShakes      int
	totalGenerations int
	releaseLock      func()

	closeOnce sync.Once
}

// Prepare 完成生成锁、设备快照与提示词拼装。
// 返回的错误均发生在流建立前，调用方应直接回 JSON。
func (s *StoryService) Prepare(ctx context.Context, req StreamRequest) (*StorySession, error) {
	releaseLock, err := s.acquireLock(ctx, req.DeviceKey)
	if err != nil {
		return nil, err
	}
	session := &StorySession{svc: s, req: req, releaseLock: releaseLock}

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

	params := services.PickRandomStoryParams()
	systemPrompt := services.BuildSystemPrompt()
	userPrompt, err := services.BuildUserMessage(req.Numbers, params)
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
	session.totalShakes = totalShakes
	session.totalGenerations = totalGenerations
	session.storyParams = params
	session.meta = StoryMeta{
		StoryID:    publicID,
		DigitCount: len(req.Numbers),
	}
	session.generatorRequest = services.StoryRequest{
		Numbers:      req.Numbers,
		EndingType:   params.Ending,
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

// Close 幂等释放生成锁；成功与失败路径都必须调用。
func (sess *StorySession) Close() {
	sess.closeOnce.Do(func() {
		if sess.releaseLock != nil {
			sess.releaseLock()
		}
	})
}

// Run 流式生成并在结束后完成校验、重试与落库。
func (sess *StorySession) Run(ctx context.Context, onDelta func(string) error) (result StoryResult, err error) {
	defer sess.Close()
	startedAt := sess.svc.now()
	var coverage float64
	defer func() {
		sess.logGeneration(coverage, err, startedAt)
	}()

	// 模型输出 JSON，前端只看到从 story 字段增量提取出的正文。
	extractor := services.NewStoryDeltaExtractor()
	emit := func(chunk string) error {
		if text := extractor.Feed(chunk); text != "" {
			return onDelta(text)
		}
		return nil
	}

	raw, streamErr := sess.svc.generator.Stream(ctx, sess.generatorRequest, emit)
	if streamErr != nil {
		return StoryResult{}, sess.streamFailure(ctx, streamErr, 0, startedAt)
	}

	payload, check := parseAndCheck(raw, sess.req.Numbers, sess.storyParams.Ending)
	coverage = check.Coverage
	sess.logCheckIssues(check, 0)
	// 不合格时在同一请求内向上游非流式重试，最多 maxGenerateRetries 次。
	// 重试时把具体缺陷回灌进 user 提示词，让模型针对性改写，而不是盲重试。
	for attempt := 1; attempt <= maxGenerateRetries && !check.Valid(); attempt++ {
		retryRequest := sess.generatorRequest
		retryRequest.UserPrompt = correctiveUserPrompt(sess.generatorRequest.UserPrompt, check)
		retried, retryErr := sess.svc.generator.Generate(ctx, retryRequest)
		if retryErr != nil {
			return StoryResult{}, sess.streamFailure(ctx, retryErr, check.Coverage, startedAt)
		}
		payload, check = parseAndCheck(retried, sess.req.Numbers, sess.storyParams.Ending)
		coverage = check.Coverage
		sess.logCheckIssues(check, attempt)
	}
	if !check.Valid() {
		sess.recordFailure(ctx, CodeContentInvalid, check.Coverage, startedAt)
		return StoryResult{}, newStoryError(CodeContentInvalid, MessageContentInvalid, 502, nil)
	}

	story := strings.TrimSpace(services.StripDigitMarkers(payload.Story))
	chars := services.RuneLen(story)
	createdAt, err := sess.commit(ctx, story, chars, check.Coverage, startedAt)
	if err != nil {
		sess.recordFailure(ctx, CodeInternalError, check.Coverage, startedAt)
		return StoryResult{}, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}

	return StoryResult{
		StoryID:   sess.publicID,
		Coverage:  check.Coverage,
		Chars:     chars,
		CreatedAt: createdAt,
		Story:     story,
		Segments:  services.BuildSegments(story, sess.req.Numbers),
	}, nil
}

// parseAndCheck 解析 JSON 信封并做正文校验；解析失败时把错误作为唯一校验问题。
func parseAndCheck(raw string, numbers []int, ending string) (services.StoryPayload, services.StoryCheck) {
	payload, err := services.ParseStoryPayload(raw)
	if err != nil {
		return payload, services.StoryCheck{Issues: []string{err.Error()}}
	}
	return payload, services.CheckStory(payload, numbers, ending)
}

// logCheckIssues 记录未通过的校验缺陷，便于按提示词变量回溯内容质量问题。
func (sess *StorySession) logCheckIssues(check services.StoryCheck, attempt int) {
	if check.Valid() {
		return
	}
	slog.Warn("正文未通过校验",
		"generationId", sess.publicID,
		"attempt", attempt,
		"coverage", check.Coverage,
		"issues", check.Issues,
	)
}

// correctiveUserPrompt 把上一版的具体缺陷回灌给模型，要求整篇重写，且输出必须仍是合法 JSON。
// 长度缺陷单独换算成“增删几句”，因为模型对字数的估算极不稳定。
func correctiveUserPrompt(base string, check services.StoryCheck) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\n【必须修正】上一版没有通过校验：")
	if len(check.Missing) > 0 {
		fmt.Fprintf(&b, "缺少数字 %s；", joinInts(check.Missing))
	}
	for _, issue := range check.Issues {
		// 字数与句数单独换算成可执行指令，避免模型把“区间”当参考值。
		if strings.HasPrefix(issue, "正文 ") && strings.Contains(issue, " 字，要求") {
			continue
		}
		b.WriteString(issue)
		b.WriteString("；")
	}
	if len(check.Extra) > 0 {
		fmt.Fprintf(&b, "出现了输入串之外的数字 %s；", joinInts(check.Extra))
	}
	switch {
	case check.Chars < services.StoryMinRunes:
		fmt.Fprintf(&b, "正文只有 %d 字，太短：补到 200 字左右，给升级段加一到两个荒诞动作，不要加形容词；", check.Chars)
	case check.Chars > services.StoryMaxRunes:
		fmt.Fprintf(&b, "正文 %d 字，超了：压到 200 字以内，只留 5-6 句、每句 35 字内，删掉修饰和过场，10 个数字一个都不能少；", check.Chars)
	}
	if check.Sentences > services.StoryMaxSentences {
		fmt.Fprintf(&b, "上一版 %d 句太碎：合并成 5-6 句长句，用逗号串联；", check.Sentences)
	}
	if check.Sentences < services.StoryMinSentences {
		fmt.Fprintf(&b, "上一版只有 %d 句，被写成了一个超长句：拆成 5-6 句，句子之间用句号断开；", check.Sentences)
	}
	b.WriteString("请整篇重写，保持合法 JSON，10 个数字必须按输入顺序用【】包裹且各一次。")
	return b.String()
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, "、")
}

// logGeneration 输出生成结果的结构化日志：只含 generationId/耗时/coverage/status，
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
		"digitCount", len(sess.req.Numbers),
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

// recordFailure 尽力记录失败流水：只写 generations(status=failed)。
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
		DigitCount:       uint16(len(sess.req.Numbers)),
		Digits:           sess.req.Numbers,
		TotalShakes:      uint32(sess.totalShakes),
		TotalGenerations: uint32(sess.totalGenerations),
		Chars:            0,
		Coverage:         coverage,
		Status:           generationStatusFailed,
		ErrorCode:        &errorCode,
		PromptVersion:    promptVersion,
		Model:            sess.svc.generator.Model(),
		Seed:             sess.storyParams.Seed,
		Twist:            sess.storyParams.Twist,
		EndingType:       sess.storyParams.Ending,
		MemeDensity:      sess.storyParams.MemeDensity,
		LatencyMs:        uint32(time.Since(startedAt).Milliseconds()),
		CreatedAt:        sess.svc.now(),
	}
	if err := sess.svc.db.WithContext(writeCtx).Create(&generation).Error; err != nil {
		slog.Warn("写入失败生成记录失败", "generationId", sess.publicID, "error", err)
	}
}

// commit 在单事务内写 generations 并累加 devices.total_shakes。
func (sess *StorySession) commit(ctx context.Context, story string, chars int, coverage float64, startedAt time.Time) (time.Time, error) {
	now := sess.svc.now()
	generation := models.Generation{
		PublicID:         sess.publicID,
		DeviceID:         sess.req.DeviceKey,
		DigitCount:       uint16(len(sess.req.Numbers)),
		Digits:           sess.req.Numbers,
		TotalShakes:      uint32(sess.totalShakes),
		TotalGenerations: uint32(sess.totalGenerations),
		Story:            &story,
		Chars:            uint16(chars),
		Coverage:         coverage,
		Status:           generationStatusSuccess,
		PromptVersion:    promptVersion,
		Model:            sess.svc.generator.Model(),
		Seed:             sess.storyParams.Seed,
		Twist:            sess.storyParams.Twist,
		EndingType:       sess.storyParams.Ending,
		MemeDensity:      sess.storyParams.MemeDensity,
		LatencyMs:        uint32(time.Since(startedAt).Milliseconds()),
		CreatedAt:        now,
	}

	tx := sess.svc.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return time.Time{}, tx.Error
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback().Error
		}
	}()

	if err := tx.Create(&generation).Error; err != nil {
		return time.Time{}, fmt.Errorf("写入生成记录失败: %w", err)
	}
	const shakesUpdate = "UPDATE devices SET total_shakes = total_shakes + ?, last_seen_at = CURRENT_TIMESTAMP(3) " +
		"WHERE device_id = ?"
	if err := tx.Exec(shakesUpdate, sess.req.ShakeCount, sess.req.DeviceKey).Error; err != nil {
		return time.Time{}, fmt.Errorf("累加摇号次数失败: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return time.Time{}, fmt.Errorf("提交生成事务失败: %w", err)
	}
	committed = true

	return now, nil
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
