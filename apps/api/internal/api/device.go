package api

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// deviceIDHeader 契约中的设备标识头。
const deviceIDHeader = "X-Device-Id"

// maxDeviceKeyLength 与 devices.device_id CHAR(36) 对齐。
const maxDeviceKeyLength = 36

// resolveDeviceKey 设备标识优先取 query deviceKey，缺失时回落 X-Device-Id。
func resolveDeviceKey(c *gin.Context) string {
	if key := strings.TrimSpace(c.Query("deviceKey")); key != "" {
		return key
	}
	return strings.TrimSpace(c.GetHeader(deviceIDHeader))
}
