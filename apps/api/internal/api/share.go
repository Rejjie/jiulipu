package api

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Rejjie/jiulipu/apps/api/internal/service"
)

// StoryDetailHandler GET /api/story/:id：按对外故事 ID 取完整故事。
func StoryDetailHandler(archive *service.ArchiveService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceKey := resolveDeviceKey(c)
		if deviceKey == "" || utf8.RuneCountInString(deviceKey) > maxDeviceKeyLength {
			respondError(c, http.StatusBadRequest, CodeInvalidDeviceID, MessageInvalidDeviceID)
			return
		}

		detail, err := archive.GetDetail(c.Request.Context(), deviceKey, c.Param("id"))
		if err != nil {
			respondStoryError(c, err)
			return
		}
		respondOK(c, detail)
	}
}

// shareRequestBody 分享请求体，storyId 为对外故事 ID。
type shareRequestBody struct {
	StoryID string `json:"storyId"`
	// StoryKey 任务卡字段别名，storyId 缺失时回落。
	StoryKey string `json:"storyKey"`
}

// CreateShareHandler POST /api/share：校验归属后返回分享解析数据。
// shareId 复用 public_id，重复调用结果一致，不产生新记录。
func CreateShareHandler(archive *service.ArchiveService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceKey := resolveDeviceKey(c)
		if deviceKey == "" || utf8.RuneCountInString(deviceKey) > maxDeviceKeyLength {
			respondError(c, http.StatusBadRequest, CodeInvalidDeviceID, MessageInvalidDeviceID)
			return
		}

		var body shareRequestBody
		if err := c.ShouldBindJSON(&body); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, MessageInvalidRequest)
			return
		}
		storyID := strings.TrimSpace(body.StoryID)
		if storyID == "" {
			storyID = strings.TrimSpace(body.StoryKey)
		}
		if storyID == "" {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, MessageInvalidRequest)
			return
		}

		link, err := archive.CreateLink(c.Request.Context(), deviceKey, storyID)
		if err != nil {
			respondStoryError(c, err)
			return
		}
		respondOK(c, link)
	}
}

// ShareHandler GET /api/share/:shareId：公开读取分享数据，不校验设备归属。
func ShareHandler(archive *service.ArchiveService) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := archive.GetShare(c.Request.Context(), c.Param("shareId"))
		if err != nil {
			respondStoryError(c, err)
			return
		}
		respondOK(c, data)
	}
}
