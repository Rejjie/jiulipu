package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHistoryHandlerRejectsInvalidDevice(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// 设备校验在访问 HistoryService 之前返回，传 nil 验证不触达服务层。
	router.GET("/api/history", HistoryHandler(nil))

	cases := []struct {
		name     string
		url      string
		deviceID string
	}{
		{name: "缺设备标识", url: "/api/history"},
		{name: "设备标识超长", url: "/api/history", deviceID: strings.Repeat("a", 37)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.url, nil)
			if tc.deviceID != "" {
				request.Header.Set(deviceIDHeader, tc.deviceID)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("HTTP 状态 = %d，期望 400，响应体 %s", recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), CodeInvalidDeviceID) {
				t.Fatalf("响应未包含 %s：%s", CodeInvalidDeviceID, recorder.Body.String())
			}
		})
	}
}

func TestParseHistoryLimit(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{raw: "", want: 0},
		{raw: "abc", want: 0},
		{raw: "10", want: 10},
		{raw: " 7 ", want: 7},
	}
	for _, tc := range cases {
		if got := parseHistoryLimit(tc.raw); got != tc.want {
			t.Fatalf("parseHistoryLimit(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestParseTrendDays(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{raw: "", want: 0},
		{raw: "abc", want: 0},
		{raw: "30", want: 30},
		{raw: " 7 ", want: 7},
	}
	for _, tc := range cases {
		if got := parseTrendDays(tc.raw); got != tc.want {
			t.Fatalf("parseTrendDays(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}
