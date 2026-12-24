package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateShareHandlerRejectsInvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// 参数校验在访问 ArchiveService 之前返回，传 nil 验证不触达服务层。
	router.POST("/api/share", CreateShareHandler(nil))

	const deviceID = "11111111-1111-4111-8111-111111111111"
	cases := []struct {
		name       string
		body       string
		deviceID   string
		wantStatus int
		wantCode   string
	}{
		{name: "缺设备标识", body: `{"storyId":"abc"}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidDeviceID},
		{name: "请求体非法", body: `not-json`, deviceID: deviceID, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidRequest},
		{name: "缺 storyId", body: `{}`, deviceID: deviceID, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/share", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			if tc.deviceID != "" {
				request.Header.Set(deviceIDHeader, tc.deviceID)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("HTTP 状态 = %d，期望 %d，响应体 %s", recorder.Code, tc.wantStatus, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), tc.wantCode) {
				t.Fatalf("响应未包含 %s：%s", tc.wantCode, recorder.Body.String())
			}
		})
	}
}

func TestStoryDetailHandlerRejectsInvalidDevice(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/story/:id", StoryDetailHandler(nil))

	request := httptest.NewRequest(http.MethodGet, "/api/story/abc", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("HTTP 状态 = %d，期望 400", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), CodeInvalidDeviceID) {
		t.Fatalf("响应未包含 %s：%s", CodeInvalidDeviceID, recorder.Body.String())
	}
}
