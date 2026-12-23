package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const validStreamBody = `{"tier":1,"digits":[1,56,128,991,22,33,44,66,88,11,7,200],"totalShakes":1}`

func TestStoryStreamRequestValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// 校验失败路径在访问 StoryService 之前返回，传入 nil 可验证不触达服务层。
	router.POST("/api/story/stream", StoryStreamHandler(nil))

	cases := []struct {
		name       string
		body       string
		deviceID   string
		wantStatus int
		wantCode   string
	}{
		{name: "缺设备标识", body: validStreamBody, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidDeviceID},
		{name: "设备标识超长", body: validStreamBody, deviceID: strings.Repeat("a", 37), wantStatus: http.StatusBadRequest, wantCode: CodeInvalidDeviceID},
		{name: "缺档位", body: `{"digits":[1,2,3,4,5,6,7,8,9,10,11,12]}`, deviceID: "device-test", wantStatus: http.StatusBadRequest, wantCode: CodeInvalidTier},
		{name: "档位越界", body: `{"tier":4,"digits":[1,2,3,4,5,6,7,8,9,10,11,12]}`, deviceID: "device-test", wantStatus: http.StatusBadRequest, wantCode: CodeInvalidTier},
		{name: "数字数量不符", body: `{"tier":1,"digits":[1,2,3,4,5,6,7,8,9,10,11]}`, deviceID: "device-test", wantStatus: http.StatusBadRequest, wantCode: CodeDigitsInvalid},
		{name: "数字越界", body: `{"tier":1,"digits":[1,2,3,4,5,6,7,8,9,10,11,1000]}`, deviceID: "device-test", wantStatus: http.StatusBadRequest, wantCode: CodeDigitsInvalid},
		{name: "deviceKey 别名生效", body: `{"deviceKey":"body-device","tier":4,"numbers":[1,2,3,4,5,6,7,8,9,10,11,12]}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidTier},
		{name: "请求体非法", body: `not-json`, deviceID: "device-test", wantStatus: http.StatusBadRequest, wantCode: CodeDigitsInvalid},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/story/stream", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			if tc.deviceID != "" {
				request.Header.Set(deviceIDHeader, tc.deviceID)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("HTTP 状态 = %d，期望 %d，响应体 %s", recorder.Code, tc.wantStatus, recorder.Body.String())
			}
			var envelope Envelope
			if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("解析响应体失败: %v", err)
			}
			if envelope.Code != tc.wantCode {
				t.Fatalf("错误码 = %q，期望 %q", envelope.Code, tc.wantCode)
			}
		})
	}
}
