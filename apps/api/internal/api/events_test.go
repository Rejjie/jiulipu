package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEventsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/events", EventsHandler())

	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "摇号事件", body: `{"event":"shake","tier":2}`, wantStatus: http.StatusOK, wantCode: CodeOK},
		{name: "保存图片事件", body: `{"event":"save_image"}`, wantStatus: http.StatusOK, wantCode: CodeOK},
		{name: "事件名不在白名单", body: `{"event":"generate_success"}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidRequest},
		{name: "档位越界", body: `{"event":"shake","tier":4}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidRequest},
		{name: "请求体非法", body: `not-json`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/events", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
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
