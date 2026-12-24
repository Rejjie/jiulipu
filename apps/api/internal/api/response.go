// Package api 组装 HTTP 路由与处理器。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 错误码，与 docs/API_CONTRACT.md 第 7 节保持一致。
const (
	CodeOK                   = "OK"
	CodeInvalidDeviceID      = "INVALID_DEVICE_ID"
	CodeDigitsInvalid        = "DIGITS_INVALID"
	CodeDigitsDuplicate      = "DIGITS_DUPLICATED"
	CodeQuotaExceeded        = "QUOTA_EXCEEDED"
	CodeRateLimited          = "RATE_LIMITED"
	CodeGenerationInProgress = "GENERATION_IN_PROGRESS"
	CodeStoryNotFound        = "STORY_NOT_FOUND"
	CodeStoryForbidden       = "STORY_FORBIDDEN"
	CodeInvalidCursor        = "INVALID_CURSOR"
	CodeInvalidRequest       = "INVALID_REQUEST"
	CodeUpstreamError        = "UPSTREAM_ERROR"
	CodeStreamAborted        = "STREAM_ABORTED"
	CodeContentInvalid       = "CONTENT_INVALID"
	CodeInternalError        = "INTERNAL_ERROR"
)

// 面向用户的中文提示，禁止技术黑话。
const (
	MessageOK                   = "ok"
	MessageInvalidDeviceID      = "设备标识异常，请刷新页面后重试"
	MessageDigitsInvalid        = "数字串不正确，请重新摇一串"
	MessageDigitsDuplicate      = "数字不能重复，请重新摇一串"
	MessageQuotaExceeded        = "今日免费次数已用完，明天再来"
	MessageRateLimited          = "请求太频繁了，歇一会儿再试"
	MessageGenerationInProgress = "上一个故事还在生成，稍等一下"
	MessageStoryNotFound        = "这条故事找不到了"
	MessageStoryForbidden       = "这条故事不属于当前设备"
	MessageInvalidCursor        = "分页参数异常，请刷新页面后重试"
	MessageInvalidRequest       = "请求参数不正确，请刷新页面后重试"
	MessageUpstreamError        = "生成服务暂时不可用，请重试"
	MessageStreamAborted        = "连接中断了，请重试"
	MessageContentInvalid       = "这次没写好，请再试一次"
	MessageInternalError        = "服务开小差了，请稍后重试"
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
