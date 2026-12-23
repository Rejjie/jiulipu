package api

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/service"
)

// deviceIDHeader 契约中的设备标识头。
const deviceIDHeader = "X-Device-Id"

// maxDeviceKeyLength 与 devices.device_id CHAR(36) 对齐。
const maxDeviceKeyLength = 36

// QuotaHandler 查询当前设备今日配额。设备标识优先取 query deviceKey，缺失时回落 X-Device-Id。
func QuotaHandler(quota *service.QuotaService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceKey := resolveDeviceKey(c)
		if deviceKey == "" || utf8.RuneCountInString(deviceKey) > maxDeviceKeyLength {
			respondError(c, http.StatusBadRequest, CodeInvalidDeviceID, MessageInvalidDeviceID)
			return
		}

		result, err := quota.GetQuota(c.Request.Context(), deviceKey)
		if err != nil {
			slog.Error("查询配额失败",
				"requestId", c.GetString("requestId"),
				"deviceKey", deviceKey,
				"error", err,
			)
			respondError(c, http.StatusInternalServerError, CodeInternalError, MessageInternalError)
			return
		}

		respondOK(c, result)
	}
}

func resolveDeviceKey(c *gin.Context) string {
	if key := strings.TrimSpace(c.Query("deviceKey")); key != "" {
		return key
	}
	return strings.TrimSpace(c.GetHeader(deviceIDHeader))
}
