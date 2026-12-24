package api

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 埋点事件名：前端只上报 shake 与 save_image，
// generate_success / generate_failed 由 service 层记录，history_view 由历史接口记录。
const (
	eventShake       = "shake"
	eventSaveImage   = "save_image"
	eventHistoryView = "history_view"
)

var allowedEventNames = map[string]struct{}{
	eventShake:     {},
	eventSaveImage: {},
}

// eventBody 埋点请求体：只接受事件名，禁止自由文本。
type eventBody struct {
	Event string `json:"event"`
}

// EventsHandler POST /api/events：记录前端埋点，不落库、不返回业务数据。
func EventsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body eventBody
		if err := c.ShouldBindJSON(&body); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, MessageInvalidRequest)
			return
		}
		if _, ok := allowedEventNames[body.Event]; !ok {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, MessageInvalidRequest)
			return
		}

		slog.Info("埋点", "event", body.Event, "requestId", c.GetString("requestId"))
		respondOK(c, gin.H{})
	}
}
