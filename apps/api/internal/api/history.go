package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/service"
)

// HistoryHandler GET /api/history：当前设备的历史生成记录与累计统计。
// 设备标识优先取 query deviceKey，缺失时回落 X-Device-Id。
func HistoryHandler(history *service.HistoryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceKey := resolveDeviceKey(c)
		if deviceKey == "" || utf8.RuneCountInString(deviceKey) > maxDeviceKeyLength {
			respondError(c, http.StatusBadRequest, CodeInvalidDeviceID, MessageInvalidDeviceID)
			return
		}

		page, err := history.List(c.Request.Context(), deviceKey, c.Query("cursor"), parseHistoryLimit(c.Query("limit")))
		if err != nil {
			var storyErr *service.StoryError
			if errors.As(err, &storyErr) {
				respondStoryError(c, err)
				return
			}
			slog.Error("查询历史记录失败",
				"requestId", c.GetString("requestId"),
				"error", err,
			)
			respondError(c, http.StatusInternalServerError, CodeInternalError, MessageInternalError)
			return
		}

		slog.Info("埋点", "event", eventHistoryView, "requestId", c.GetString("requestId"), "itemCount", len(page.Items))
		respondOK(c, page)
	}
}

// TrendHandler GET /api/history/trend：全站按日摇号与成功生成次数。
// 当前是全站口径，不按设备过滤，因此不需要设备标识。
func TrendHandler(history *service.HistoryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		series, err := history.Trend(c.Request.Context(), parseTrendDays(c.Query("days")))
		if err != nil {
			slog.Error("查询每日趋势失败",
				"requestId", c.GetString("requestId"),
				"error", err,
			)
			respondError(c, http.StatusInternalServerError, CodeInternalError, MessageInternalError)
			return
		}
		respondOK(c, series)
	}
}

// parseTrendDays 非法值交给 service 兜底为默认天数。
func parseTrendDays(raw string) int {
	days, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return days
}

// parseHistoryLimit 非法值交给 service 兜底为默认条数。
func parseHistoryLimit(raw string) int {
	limit, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return limit
}
