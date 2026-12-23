// Package service 承载配额、生成锁与故事生成编排等业务逻辑。
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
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

// QuotaService 负责设备建档与每日配额查询。MySQL 是 used 的真相源，
// Redis 只提供预占数与 TTL 不超过 5s 的 used 短缓存。
type QuotaService struct {
	db    *gorm.DB
	redis *redis.Client
	limit int
	now   func() time.Time
}

// NewQuotaService 构造配额服务；redisClient 为 nil 表示 Redis 不可用。
func NewQuotaService(db *gorm.DB, redisClient *redis.Client, dailyLimit int) *QuotaService {
	return &QuotaService{db: db, redis: redisClient, limit: dailyLimit, now: time.Now}
}

// GetQuota 返回设备今日配额；设备不存在时先建档。
func (s *QuotaService) GetQuota(ctx context.Context, deviceKey string) (Quota, error) {
	if err := touchDeviceRow(ctx, s.db, deviceKey); err != nil {
		return Quota{}, err
	}

	date := s.Today()
	used, err := s.usedToday(ctx, deviceKey, date)
	if err != nil {
		return Quota{}, err
	}
	reserved := s.reservedToday(ctx, deviceKey, date)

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

// usedToday 优先读 Redis 短缓存，未命中回源 MySQL 并回填。
func (s *QuotaService) usedToday(ctx context.Context, deviceKey, date string) (int, error) {
	if s.redis != nil {
		if used, err := s.redis.Get(ctx, usedCacheKey(deviceKey, date)).Int(); err == nil {
			return used, nil
		}
	}
	used, err := usedCountFromDB(ctx, s.db, deviceKey, date)
	if err != nil {
		return 0, err
	}
	if s.redis != nil {
		_ = s.redis.Set(ctx, usedCacheKey(deviceKey, date), used, usedCacheTTL).Err()
	}
	return used, nil
}

// reservedToday 读取 Redis 中的有效预占数；Redis 不可用时按 0 处理。
func (s *QuotaService) reservedToday(ctx context.Context, deviceKey, date string) int {
	if s.redis == nil {
		return 0
	}
	reserved, err := s.redis.Get(ctx, reservationKey(deviceKey, date)).Int()
	if err != nil {
		return 0
	}
	return reserved
}

func touchDeviceRow(ctx context.Context, db *gorm.DB, deviceKey string) error {
	// 唯一键 uk_devices_device_id 兜底，重复请求只更新 last_seen_at，不产生新行。
	const statement = "INSERT INTO devices (device_id, created_at, last_seen_at) " +
		"VALUES (?, CURRENT_TIMESTAMP(3), CURRENT_TIMESTAMP(3)) " +
		"ON DUPLICATE KEY UPDATE last_seen_at = CURRENT_TIMESTAMP(3)"

	if err := db.WithContext(ctx).Exec(statement, deviceKey).Error; err != nil {
		return fmt.Errorf("写入设备记录失败: %w", err)
	}
	return nil
}

func usedCountFromDB(ctx context.Context, db *gorm.DB, deviceKey, date string) (int, error) {
	var usage models.DailyUsage
	err := db.WithContext(ctx).
		Where("device_id = ? AND usage_date = ?", deviceKey, date).
		Take(&usage).Error
	switch {
	case err == nil:
		return int(usage.UsedCount), nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return 0, nil
	default:
		return 0, fmt.Errorf("读取今日用量失败: %w", err)
	}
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
