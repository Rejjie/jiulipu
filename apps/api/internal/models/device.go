// Package models 定义与 docs/SCHEMA.sql 一致的 GORM 模型，仅用于列映射与查询，不用于建表。
package models

import "time"

// Device 匿名设备，对应 devices 表。device_id 来自前端 localStorage 中的 UUID v4。
type Device struct {
	ID          uint64    `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement" json:"id"`
	DeviceID    string    `gorm:"column:device_id;type:char(36);not null;uniqueIndex:uk_devices_device_id" json:"deviceId"`
	TotalShakes uint32    `gorm:"column:total_shakes;type:int unsigned;not null;default:0" json:"totalShakes"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"createdAt"`
	LastSeenAt  time.Time `gorm:"column:last_seen_at;type:datetime(3);not null;autoUpdateTime" json:"lastSeenAt"`
}

// TableName 指定表名。
func (Device) TableName() string {
	return "devices"
}
