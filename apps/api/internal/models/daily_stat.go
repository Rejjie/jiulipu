package models

import "time"

// DailyStat 按设备、按自然日聚合的摇号与成功生成次数，对应 device_daily_stats 表。
// stat_date 用字符串承载 DATE，避免驱动做时区转换；统计日由服务层按东八区算好。
type DailyStat struct {
	ID            uint64    `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement" json:"id"`
	DeviceID      string    `gorm:"column:device_id;type:char(36);not null" json:"deviceId"`
	StatDate      string    `gorm:"column:stat_date;type:date;not null" json:"statDate"`
	ShakeCount    uint32    `gorm:"column:shake_count;type:int unsigned;not null;default:0" json:"shakeCount"`
	GenerateCount uint32    `gorm:"column:generate_count;type:int unsigned;not null;default:0" json:"generateCount"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名。
func (DailyStat) TableName() string {
	return "device_daily_stats"
}
