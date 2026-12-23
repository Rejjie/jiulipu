// Package api 组装 HTTP 路由与处理器。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 错误码，与 docs/API_CONTRACT.md 第 7 节保持一致。
const (
	CodeOK              = "OK"
	CodeInvalidDeviceID = "INVALID_DEVICE_ID"
	CodeInternalError   = "INTERNAL_ERROR"
)

// 面向用户的中文提示，禁止技术黑话。
const (
	MessageOK              = "ok"
	MessageInvalidDeviceID = "设备标识异常，请刷新页面后重试"
	MessageInternalError   = "服务开小差了，请稍后重试"
)

// Envelope 非流式接口统一响应包装。
type Envelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// respondOK 返回成功包装。
func respondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Code: CodeOK, Message: MessageOK, Data: data})
}

// respondError 返回失败包装，data 固定为 null。
func respondError(c *gin.Context, status int, code string, message string) {
	c.JSON(status, Envelope{Code: code, Message: message, Data: nil})
}
