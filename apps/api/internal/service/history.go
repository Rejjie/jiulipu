package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
	"github.com/Rejjie/jiulipu/apps/api/internal/services"
)

// 历史列表分页与摘要口径。
const (
	// DefaultHistoryLimit 默认每页条数。
	DefaultHistoryLimit = 20
	// MaxHistoryLimit 单页上限。
	MaxHistoryLimit = 50
	// historyExcerptRunes 摘要截取的字符数（按 rune 计）。
	historyExcerptRunes = 60
	// CodeInvalidCursor 游标无法解析。
	CodeInvalidCursor = "INVALID_CURSOR"
	// MessageInvalidCursor 面向用户的分页参数提示。
	MessageInvalidCursor = "分页参数异常，请刷新页面后重试"
)

// ErrInvalidCursor 游标非法，供调用方用 errors.Is 区分。
var ErrInvalidCursor = newStoryError(CodeInvalidCursor, MessageInvalidCursor, 400, nil)

// HistoryItem 历史列表单条记录，字段见 docs/API_CONTRACT.md 第 4 节。
type HistoryItem struct {
	StoryID     string `json:"storyId"`
	Tier        int    `json:"tier"`
	DigitCount  int    `json:"digitCount"`
	Digits      []int  `json:"digits"`
	Level       int    `json:"level"`
	LevelName   string `json:"levelName"`
	AbsurdValue int    `json:"absurdValue"`
	Excerpt     string `json:"excerpt"`
	Chars       int    `json:"chars"`
	CreatedAt   string `json:"createdAt"`
}

// TopDigit 出现次数最多的数字；count 为 0 时列表返回 null。
type TopDigit struct {
	Value int `json:"value"`
	Count int `json:"count"`
}

// HistoryStats 设备累计统计，随历史列表一并返回。
type HistoryStats struct {
	TotalShakes      int       `json:"totalShakes"`
	TotalGenerations int       `json:"totalGenerations"`
	MaxLevel         int       `json:"maxLevel"`
	TopDigit         *TopDigit `json:"topDigit"`
}

// HistoryPage 历史列表响应体。
type HistoryPage struct {
	Items      []HistoryItem `json:"items"`
	NextCursor *string       `json:"nextCursor"`
	Stats      HistoryStats  `json:"stats"`
}

// HistoryService 只读查询设备的历史记录与累计统计，写路径不经过这里。
type HistoryService struct {
	db *gorm.DB
}

// NewHistoryService 构造历史查询服务。
func NewHistoryService(db *gorm.DB) *HistoryService {
	return &HistoryService{db: db}
}

// List 按记录倒序返回历史列表；游标为上一页最后一条的主键（不透明字符串）。
func (s *HistoryService) List(ctx context.Context, deviceKey, rawCursor string, limit int) (HistoryPage, error) {
	cursorID, err := parseHistoryCursor(rawCursor)
	if err != nil {
		return HistoryPage{}, err
	}
	limit = clampHistoryLimit(limit)

	query := s.db.WithContext(ctx).Model(&models.Generation{}).
		Where("device_id = ? AND status = ?", deviceKey, generationStatusSuccess)
	if cursorID > 0 {
		query = query.Where("id < ?", cursorID)
	}

	// 多取一条用于判断是否还有下一页，避免额外 COUNT。
	var rows []models.Generation
	if err := query.Order("id DESC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return HistoryPage{}, fmt.Errorf("读取历史记录失败: %w", err)
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	items := make([]HistoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, historyItemFrom(row))
	}

	var nextCursor *string
	if hasMore && len(rows) > 0 {
		cursor := encodeHistoryCursor(rows[len(rows)-1].ID)
		nextCursor = &cursor
	}

	stats, err := s.Stats(ctx, deviceKey)
	if err != nil {
		return HistoryPage{}, err
	}

	return HistoryPage{Items: items, NextCursor: nextCursor, Stats: stats}, nil
}

// Stats 汇总设备累计摇号、成功生成次数、最高等级与最常出现数字。
func (s *HistoryService) Stats(ctx context.Context, deviceKey string) (HistoryStats, error) {
	var stats HistoryStats

	var shakes uint32
	if err := s.db.WithContext(ctx).Model(&models.Device{}).
		Where("device_id = ?", deviceKey).
		Pluck("total_shakes", &shakes).Error; err != nil {
		return HistoryStats{}, fmt.Errorf("读取累计摇号次数失败: %w", err)
	}
	stats.TotalShakes = int(shakes)

	var aggregate struct {
		Total    int
		MaxLevel int
	}
	if err := s.db.WithContext(ctx).Model(&models.Generation{}).
		Select("COUNT(*) AS total, COALESCE(MAX(level), 0) AS max_level").
		Where("device_id = ? AND status = ?", deviceKey, generationStatusSuccess).
		Scan(&aggregate).Error; err != nil {
		return HistoryStats{}, fmt.Errorf("统计生成次数与最高等级失败: %w", err)
	}
	stats.TotalGenerations = aggregate.Total
	stats.MaxLevel = aggregate.MaxLevel

	top, err := s.topDigit(ctx, deviceKey)
	if err != nil {
		return HistoryStats{}, err
	}
	stats.TopDigit = top
	return stats, nil
}

// topDigit 用 JSON_TABLE 展开 digits，次数降序、数值升序取第一条。
func (s *HistoryService) topDigit(ctx context.Context, deviceKey string) (*TopDigit, error) {
	const query = "SELECT jt.digit_value AS digit_value, COUNT(*) AS digit_count " +
		"FROM generations g " +
		"JOIN JSON_TABLE(g.digits, '$[*]' COLUMNS (digit_value INT PATH '$')) AS jt " +
		"WHERE g.device_id = ? AND g.status = ? " +
		"GROUP BY jt.digit_value " +
		"ORDER BY digit_count DESC, jt.digit_value ASC LIMIT 1"

	var row struct {
		DigitValue int
		DigitCount int
	}
	if err := s.db.WithContext(ctx).Raw(query, deviceKey, generationStatusSuccess).Scan(&row).Error; err != nil {
		return nil, fmt.Errorf("统计最常出现数字失败: %w", err)
	}
	if row.DigitCount <= 0 {
		return nil, nil
	}
	return &TopDigit{Value: row.DigitValue, Count: row.DigitCount}, nil
}

func clampHistoryLimit(limit int) int {
	if limit <= 0 {
		return DefaultHistoryLimit
	}
	if limit > MaxHistoryLimit {
		return MaxHistoryLimit
	}
	return limit
}

func historyItemFrom(row models.Generation) HistoryItem {
	item := HistoryItem{
		StoryID:     row.PublicID,
		Tier:        int(row.Tier),
		DigitCount:  int(row.DigitCount),
		Digits:      nonNilDigits(row.Digits),
		Level:       int(row.Level),
		LevelName:   services.LevelName(int(row.Level)),
		AbsurdValue: int(row.AbsurdValue),
		Chars:       int(row.Chars),
		CreatedAt:   row.CreatedAt.In(UsageLocation).Format(time.RFC3339),
	}
	if row.Story != nil {
		item.Excerpt = excerptOf(*row.Story, historyExcerptRunes)
	}
	return item
}

// excerptOf 按 rune 截断正文，首尾空白先去掉。
func excerptOf(story string, limit int) string {
	runes := []rune(strings.TrimSpace(story))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit])
}

func encodeHistoryCursor(id uint64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatUint(id, 10)))
}

// parseHistoryCursor 空串表示第一页；无法解析时返回 ErrInvalidCursor。
func parseHistoryCursor(raw string) (uint64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return 0, ErrInvalidCursor
	}
	id, err := strconv.ParseUint(string(decoded), 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInvalidCursor
	}
	return id, nil
}
