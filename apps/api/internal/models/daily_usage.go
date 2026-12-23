package models

import "time"

// DailyUsage 每日免费配额用量，对应 daily_usage 表，按 设备 × 自然日（Asia/Shanghai）唯一。
// 仅成功生成才累加 used_count，失败不得写增量。
type DailyUsage struct {
	ID uint64 `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement" json:"id"`
	// UsageDate 用字符串承载 DATE 列，直接以 2006-01-02 读写，避免时区二次换算。
	UsageDate string    `gorm:"column:usage_date;type:date;not null;uniqueIndex:uk_daily_usage_device_date,priority:2;index:idx_daily_usage_date" json:"usageDate"`
	DeviceID  string    `gorm:"column:device_id;type:char(36);not null;uniqueIndex:uk_daily_usage_device_date,priority:1" json:"deviceId"`
	UsedCount uint32    `gorm:"column:used_count;type:int unsigned;not null;default:0" json:"usedCount"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名。
func (DailyUsage) TableName() string {
	return "daily_usage"
}
