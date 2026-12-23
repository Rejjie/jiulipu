// Package service 承载业务逻辑，本阶段只有配额查询。
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
	"gorm.io/gorm"
)

const usageDateLayout = "2006-01-02"

// UsageLocation 固定东八区。中国无夏令时，用 FixedZone 避免依赖运行环境 tzdata。
var UsageLocation = time.FixedZone("CST", 8*3600)

// Quota 配额查询结果，字段与 docs/API_CONTRACT.md 的 /api/quota data 一致。
type Quota struct {
	Date      string `json:"date"`
	Limit     int    `json:"limit"`
	Used      int    `json:"used"`
	Remaining int    `json:"remaining"`
	Reserved  int    `json:"reserved"`
}

// QuotaService 负责设备建档与每日配额查询。
type QuotaService struct {
	db    *gorm.DB
	limit int
	now   func() time.Time
}

// NewQuotaService 构造配额服务。
func NewQuotaService(db *gorm.DB, dailyLimit int) *QuotaService {
	return &QuotaService{db: db, limit: dailyLimit, now: time.Now}
}

// GetQuota 返回设备今日配额；设备不存在时先建档。
func (s *QuotaService) GetQuota(ctx context.Context, deviceKey string) (Quota, error) {
	if err := s.touchDevice(ctx, deviceKey); err != nil {
		return Quota{}, err
	}

	date := s.Today()
	var usage models.DailyUsage
	err := s.db.WithContext(ctx).
		Where("device_id = ? AND usage_date = ?", deviceKey, date).
		Take(&usage).Error

	used := 0
	switch {
	case err == nil:
		used = int(usage.UsedCount)
	case errors.Is(err, gorm.ErrRecordNotFound):
		used = 0
	default:
		return Quota{}, fmt.Errorf("读取今日用量失败: %w", err)
	}

	// 本阶段没有预占机制，reserved 恒为 0；阶段 2 接入 Redis 预占后改读真实值。
	const reserved = 0

	return Quota{
		Date:      date,
		Limit:     s.limit,
		Used:      used,
		Remaining: Remaining(s.limit, used, reserved),
		Reserved:  reserved,
	}, nil
}

// Today 返回当前自然日（东八区），格式 2006-01-02。
func (s *QuotaService) Today() string {
	return TodayString(s.now(), UsageLocation)
}

func (s *QuotaService) touchDevice(ctx context.Context, deviceKey string) error {
	// 唯一键 uk_devices_device_id 兜底，重复请求只更新 last_seen_at，不产生新行。
	const statement = "INSERT INTO devices (device_id, created_at, last_seen_at) " +
		"VALUES (?, CURRENT_TIMESTAMP(3), CURRENT_TIMESTAMP(3)) " +
		"ON DUPLICATE KEY UPDATE last_seen_at = CURRENT_TIMESTAMP(3)"

	if err := s.db.WithContext(ctx).Exec(statement, deviceKey).Error; err != nil {
		return fmt.Errorf("写入设备记录失败: %w", err)
	}
	return nil
}

// TodayString 按指定时区格式化自然日。
func TodayString(now time.Time, loc *time.Location) string {
	return now.In(loc).Format(usageDateLayout)
}

// Remaining 计算剩余次数，结果不小于 0。
func Remaining(limit, used, reserved int) int {
	remaining := limit - used - reserved
	if remaining < 0 {
		return 0
	}
	return remaining
}
