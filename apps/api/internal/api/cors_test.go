package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIsLoopbackOrigin(t *testing.T) {
	cases := map[string]bool{
		"http://localhost:17651":   true,
		"http://localhost:18080":   true,
		"http://127.0.0.1:18080":   true,
		"http://127.0.0.1":         true,
		"http://[::1]:19765":       true,
		"https://jiulipu.1fish.cc": false,
		"https://evil.example":     false,
		"http://192.168.1.10:8080": false,
		"null":                     false,
		"":                         false,
		"ftp://127.0.0.1":          false,
	}
	for origin, want := range cases {
		if got := isLoopbackOrigin(origin); got != want {
			t.Fatalf("isLoopbackOrigin(%q) = %v，期望 %v", origin, got, want)
		}
	}
}

// 回环地址免配置、显式白名单照旧、其它来源一律拦掉。
func TestCORSMiddlewareAllowsLoopbackAndWhitelist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(corsMiddleware([]string{"https://jiulipu.1fish.cc"}))
	router.POST("/api/story/stream", func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		origin     string
		wantStatus int
	}{
		{"http://127.0.0.1:18080", http.StatusNoContent},
		{"http://localhost:17651", http.StatusNoContent},
		{"http://localhost:19999", http.StatusNoContent},
		{"https://jiulipu.1fish.cc", http.StatusNoContent},
		{"https://evil.example", http.StatusForbidden},
	}
	for _, tc := range cases {
		request := httptest.NewRequest(http.MethodOptions, "/api/story/stream", nil)
		request.Header.Set("Origin", tc.origin)
		request.Header.Set("Access-Control-Request-Method", "POST")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != tc.wantStatus {
			t.Fatalf("Origin %s 预检返回 %d，期望 %d", tc.origin, recorder.Code, tc.wantStatus)
		}
	}
}
