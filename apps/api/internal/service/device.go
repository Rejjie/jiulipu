package service

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// UsageLocation 固定东八区。中国无夏令时，用 FixedZone 避免依赖运行环境 tzdata。
var UsageLocation = time.FixedZone("CST", 8*3600)

// touchDeviceRow 建档或刷新设备最后活跃时间。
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
