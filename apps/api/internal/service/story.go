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
	maxGenerateRetries = 0
	promptVersion      = "v26"
	publicIDLength     = 22
	base62Alphabet     = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// generationLockTTL 生成锁 TTL，必须大于最大生成时长，进程崩溃后自动释放。
	generationLockTTL = 60 * time.Second
	// recentStoryLimit 查重时读最近多少篇正文：全量看，不按设备分。
	recentStoryLimit = 200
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
	// props 本篇句表指纹，落库后就是下次查重要避开的依据。
	props string
	// lineCount 下发的句表行数，校验时一条 beat 必须对一行。
	lineCount int
	// recent 最近正文的查重资料：句表查过一遍，成品出来再查一遍。
	recent           *services.Recent
	totalShakes      int
	totalGenerations int
	releaseLock      func()

	closeOnce sync.Once
}

// Prepare 完成生成锁、设备快照、查重与提示词拼装。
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
	recentRecords, err := s.recentRecords(ctx)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	recent := services.NewRecent(recentRecords)

	totalShakes := int(device.TotalShakes) + req.ShakeCount

	params := services.PickRandomStoryParams()
	plan, relaxed, err := recent.Plan(req.Numbers)
	if err != nil {
		session.Close()
		return nil, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	if relaxed {
		slog.Info("句表查重放宽", "digitCount", len(req.Numbers))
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
	session.props = plan.Code
	session.lineCount = len(plan.Lines)
	session.recent = recent
	session.meta = StoryMeta{
		StoryID:    publicID,
		DigitCount: len(req.Numbers),
	}
	session.generatorRequest = services.StoryRequest{
		Numbers:      req.Numbers,
		EndingType:   params.Ending,
		SystemPrompt: plan.System,
		UserPrompt:   plan.User,
		Temperature:  services.StoryTemperature,
	}
	return session, nil
}

// recentRecords 读最近的成功正文与句表指纹，按时间倒序：查重是全量的，不按设备分。
func (s *StoryService) recentRecords(ctx context.Context) ([]services.Record, error) {
	var rows []models.Generation
	err := s.db.WithContext(ctx).Select("story", "props").
		Where("status = ? AND story IS NOT NULL", generationStatusSuccess).
		Order("id DESC").
		Limit(recentStoryLimit).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("读取最近正文失败: %w", err)
	}
	records := make([]services.Record, 0, len(rows))
	for _, row := range rows {
		if row.Story == nil {
			continue
		}
		records = append(records, services.Record{Story: *row.Story, Code: row.Props})
	}
	return records, nil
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

// Run 流式生成并在结束后做一次校验，合格才落库；不合格直接报错，不做任何兜底。
func (sess *StorySession) Run(ctx context.Context, onDelta func(string) error) (result StoryResult, err error) {
	defer sess.Close()
	startedAt := sess.svc.now()
	var coverage float64
	defer func() {
		sess.logGeneration(coverage, err, startedAt)
	}()

	// 模型输出 JSON，前端只看到从 beats 字段增量提取出的正文；
	// ※ 在流式过程中就按顺序换成抽到的数字，用户不会看到占位符。
	extractor := services.NewStoryDeltaExtractor()
	injector := &markerInjector{numbers: sess.req.Numbers}
	emit := func(chunk string) error {
		if text := extractor.Feed(chunk); text != "" {
			return onDelta(injector.feed(text))
		}
		return nil
	}

	raw, streamErr := sess.svc.generator.Stream(ctx, sess.generatorRequest, emit)
	if streamErr != nil {
		return StoryResult{}, sess.streamFailure(ctx, streamErr, 0, startedAt)
	}

	payload, parseErr := services.ParseStoryPayload(raw)
	if parseErr != nil {
		sess.recordFailure(ctx, CodeContentInvalid, 0, startedAt)
		return StoryResult{}, newStoryError(CodeContentInvalid, MessageContentInvalid, 502, parseErr)
	}
	check := services.CheckStory(payload, sess.req.Numbers, sess.lineCount)
	coverage = check.Coverage
	sess.logCheckIssues(check)
	if !check.Valid() {
		sess.recordFailure(ctx, CodeContentInvalid, coverage, startedAt)
		return StoryResult{}, newStoryError(CodeContentInvalid, MessageContentInvalid, 502, nil)
	}
	if flavor := services.AnalyzeFlavor(payload.Story); !flavor.Clean() {
		slog.Info("正文通过校验但 AI 味偏重", "generationId", sess.publicID, "score", flavor.Score, "issues", flavor.Issues)
	}

	story := services.InsertDigits(payload.Beats, sess.req.Numbers)
	if index := sess.recent.NearDuplicate(story); index >= 0 {
		// 查重是全量的：只要跟最近哪一篇措辞几乎一样，这篇就不算新故事。
		slog.Warn("新正文与历史正文雷同", "generationId", sess.publicID, "recentIndex", index)
		sess.recordFailure(ctx, CodeContentInvalid, check.Coverage, startedAt)
		return StoryResult{}, newStoryError(CodeContentInvalid, MessageContentInvalid, 502, nil)
	}
	chars := services.RuneLen(story)
	createdAt, commitErr := sess.commit(ctx, story, chars, check.Coverage, startedAt)
	if commitErr != nil {
		sess.recordFailure(ctx, CodeInternalError, check.Coverage, startedAt)
		return StoryResult{}, newStoryError(CodeInternalError, MessageInternalError, 500, commitErr)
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

// logCheckIssues 记录未通过的校验缺陷，便于按提示词版本回溯内容质量问题。
func (sess *StorySession) logCheckIssues(check services.StoryCheck) {
	if check.Valid() {
		return
	}
	slog.Warn("正文未通过校验",
		"generationId", sess.publicID,
		"coverage", check.Coverage,
		"issues", check.Issues,
		"preview", previewRunes(check.Raw, 160),
	)
}

// previewRunes 截取前 n 个字符做日志预览，用于定位模型实际输出了什么。
func previewRunes(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

// markerInjector 把流式文本里的占位符按出现顺序换成抽到的数字。
// 顺序由这里的游标决定，模型写错顺序也不可能发生。
type markerInjector struct {
	numbers []int
	next    int
}

func (m *markerInjector) feed(text string) string {
	if text == "" || !strings.Contains(text, services.PlaceholderMarker) {
		return text
	}
	var b strings.Builder
	for _, r := range text {
		if string(r) == services.PlaceholderMarker {
			if m.next < len(m.numbers) {
				b.WriteString(strconv.Itoa(m.numbers[m.next]))
			}
			m.next++
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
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
		Style:            sess.storyParams.Line,
		NPC:              sess.storyParams.NPC,
		Props:            sess.storyParams.Props,
		Opening:          sess.storyParams.Opening,
		LatencyMs:        uint32(time.Since(startedAt).Milliseconds()),
		CreatedAt:        sess.svc.now(),
	}
	if err := sess.svc.db.WithContext(writeCtx).Create(&generation).Error; err != nil {
		slog.Warn("写入失败生成记录失败", "generationId", sess.publicID, "error", err)
	}
}

// commit 在单事务内写 generations、累加 devices.total_shakes 与当日统计。
func (sess *StorySession) commit(ctx context.Context, story string, chars int, coverage float64, startedAt time.Time) (time.Time, error) {
	now := sess.svc.now()
	statDate := now.In(UsageLocation).Format(dailyStatDateLayout)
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
		Style:            sess.storyParams.Line,
		NPC:              sess.storyParams.NPC,
		Props:            sess.props,
		Opening:          sess.storyParams.Opening,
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

	// 每日统计与生成记录同事务：失败生成不计数，保证卡片与趋势图口径一致。
	const dailyStatsUpsert = "INSERT INTO device_daily_stats (device_id, stat_date, shake_count, generate_count) " +
		"VALUES (?, ?, ?, 1) " +
		"ON DUPLICATE KEY UPDATE shake_count = shake_count + ?, generate_count = generate_count + 1"
	if err := tx.Exec(dailyStatsUpsert, sess.req.DeviceKey, statDate, sess.req.ShakeCount, sess.req.ShakeCount).Error; err != nil {
		return time.Time{}, fmt.Errorf("累加每日统计失败: %w", err)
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
