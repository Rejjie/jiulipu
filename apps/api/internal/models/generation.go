package models

import "time"

// Generation 故事生成记录，对应 generations 表。一条成功记录 = 一次已扣次数的生成。
type Generation struct {
	ID               uint64    `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement" json:"id"`
	PublicID         string    `gorm:"column:public_id;type:char(22);not null;uniqueIndex:uk_generations_public_id" json:"publicId"`
	DeviceID         string    `gorm:"column:device_id;type:char(36);not null;index:idx_generations_device_created,priority:1;index:idx_generations_device_status_created,priority:1" json:"deviceId"`
	Tier             uint8     `gorm:"column:tier;type:tinyint unsigned;not null" json:"tier"`
	DigitCount       uint16    `gorm:"column:digit_count;type:smallint unsigned;not null" json:"digitCount"`
	Digits           []int     `gorm:"column:digits;type:json;not null;serializer:json" json:"digits"`
	Level            uint8     `gorm:"column:level;type:tinyint unsigned;not null" json:"level"`
	AbsurdValue      uint32    `gorm:"column:absurd_value;type:int unsigned;not null;default:0" json:"absurdValue"`
	TotalShakes      uint32    `gorm:"column:total_shakes;type:int unsigned;not null;default:0" json:"totalShakes"`
	TotalGenerations uint32    `gorm:"column:total_generations;type:int unsigned;not null;default:0" json:"totalGenerations"`
	Story            *string   `gorm:"column:story;type:mediumtext" json:"story"`
	Chars            uint16    `gorm:"column:chars;type:smallint unsigned;not null;default:0" json:"chars"`
	Coverage         float64   `gorm:"column:coverage;type:decimal(5,4);not null;default:0.0000" json:"coverage"`
	Status           string    `gorm:"column:status;type:varchar(16);not null;default:success" json:"status"`
	ErrorCode        *string   `gorm:"column:error_code;type:varchar(32)" json:"errorCode"`
	PromptVersion    string    `gorm:"column:prompt_version;type:varchar(16);not null;default:v1" json:"promptVersion"`
	Model            string    `gorm:"column:model;type:varchar(64);not null;default:''" json:"model"`
	LatencyMs        uint32    `gorm:"column:latency_ms;type:int unsigned;not null;default:0" json:"latencyMs"`
	CreatedAt        time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime;index:idx_generations_device_created,priority:2;index:idx_generations_device_status_created,priority:3" json:"createdAt"`
}

// TableName 指定表名。
func (Generation) TableName() string {
	return "generations"
}
