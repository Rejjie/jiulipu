package services

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeepSeekStreamParsesDeltaContent(t *testing.T) {
	var gotPath, gotAuth, gotStream, gotThinking string
	var gotModel string
	var gotParams struct {
		Temperature float64
		TopP        float64 `json:"top_p"`
		MaxTokens   int     `json:"max_tokens"`
		Format      string  `json:"format"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Model       string  `json:"model"`
			Stream      bool    `json:"stream"`
			Temperature float64 `json:"temperature"`
			TopP        float64 `json:"top_p"`
			MaxTokens   int     `json:"max_tokens"`
			Thinking    struct {
				Type string `json:"type"`
			} `json:"thinking"`
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		gotThinking = body.Thinking.Type
		gotParams.Temperature = body.Temperature
		gotParams.TopP = body.TopP
		gotParams.MaxTokens = body.MaxTokens
		gotParams.Format = body.ResponseFormat.Type
		gotStream = "false"
		if body.Stream {
			gotStream = "true"
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunks := []string{
			"data: {\"choices\":[{\"delta\":{\"content\":\"深夜的\"}}]}\n\n",
			"data: {\"choices\":[{\"delta\":{\"content\":\"街区\"}}]}\n\n",
			"data: [DONE]\n\n",
		}
		for _, chunk := range chunks {
			_, _ = io.WriteString(w, chunk)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	generator := NewDeepSeekGenerator("unit-test-key", server.URL, "")
	var deltas []string
	story, err := generator.Stream(context.Background(), StoryRequest{
		SystemPrompt: "system",
		UserPrompt:   "user",
		Temperature:  1.3,
	}, func(text string) error {
		deltas = append(deltas, text)
		return nil
	})
	if err != nil {
		t.Fatalf("Stream() 返回错误: %v", err)
	}
	if story != "深夜的街区" {
		t.Fatalf("Stream() = %q，期望 %q", story, "深夜的街区")
	}
	if strings.Join(deltas, "") != story {
		t.Fatalf("增量拼接 = %q，期望 %q", strings.Join(deltas, ""), story)
	}
	if gotPath != "/chat/completions" {
		t.Fatalf("请求路径 = %q，期望 /chat/completions", gotPath)
	}
	if gotAuth != "Bearer unit-test-key" {
		t.Fatalf("Authorization = %q，期望 Bearer unit-test-key", gotAuth)
	}
	if gotModel != DefaultDeepSeekModel {
		t.Fatalf("model = %q，期望 %q", gotModel, DefaultDeepSeekModel)
	}
	if gotStream != "true" {
		t.Fatalf("stream = %q，期望 true", gotStream)
	}
	if gotThinking != "disabled" {
		t.Fatalf("thinking.type = %q，期望 disabled（DeepSeek 默认为 enabled）", gotThinking)
	}
	if gotParams.Temperature != 1.3 {
		t.Fatalf("temperature = %v，期望 1.3", gotParams.Temperature)
	}
	if gotParams.TopP != StoryTopP || gotParams.MaxTokens != StoryMaxTokens {
		t.Fatalf("采样参数与规范不一致：%+v", gotParams)
	}
	if gotParams.Format != "json_object" {
		t.Fatalf("response_format.type = %q，期望 json_object", gotParams.Format)
	}
	if StoryMaxTokens != 1600 || StoryTemperature != 0.9 {
		t.Fatalf("默认参数漂移：max_tokens=%d temperature=%v", StoryMaxTokens, StoryTemperature)
	}
}

func TestDeepSeekDefaultModelMatchesDocs(t *testing.T) {
	// 官方文档当前模型名为 deepseek-flash / deepseek-v4-pro。
	if DefaultDeepSeekModel != "deepseek-flash" {
		t.Fatalf("DefaultDeepSeekModel = %q，期望 deepseek-flash", DefaultDeepSeekModel)
	}
}

func TestDeepSeekStreamFirstTokenTimeout(t *testing.T) {
	// 上游接受请求后只发心跳、不发文本增量，模拟生产上“连接成功但不吐词”的情况。
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		_, _ = io.WriteString(w, ": keep-alive\n\n")
		if flusher != nil {
			flusher.Flush()
		}
		<-r.Context().Done()
	}))
	defer server.Close()

	generator := NewDeepSeekGenerator("unit-test-key", server.URL, "")
	generator.firstTokenTimeout = 100 * time.Millisecond

	startedAt := time.Now()
	_, err := generator.Stream(context.Background(), StoryRequest{
		SystemPrompt: "system",
		UserPrompt:   "user",
	}, func(string) error { return nil })
	if !errors.Is(err, ErrFirstTokenTimeout) {
		t.Fatalf("Stream() 错误 = %v，期望 ErrFirstTokenTimeout", err)
	}
	if cost := time.Since(startedAt); cost > 3*time.Second {
		t.Fatalf("首 token 超时耗时 %v，未在阈值附近快速失败", cost)
	}
}

func TestDeepSeekGenerateReadsMessageContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"重试后的正文"}}]}`)
	}))
	defer server.Close()

	generator := NewDeepSeekGenerator("unit-test-key", server.URL, "custom-model")
	story, err := generator.Generate(context.Background(), StoryRequest{
		SystemPrompt: "system",
		UserPrompt:   "user",
		Temperature:  1.5,
	})
	if err != nil {
		t.Fatalf("Generate() 返回错误: %v", err)
	}
	if story != "重试后的正文" {
		t.Fatalf("Generate() = %q，期望 %q", story, "重试后的正文")
	}
	if generator.Model() != "custom-model" {
		t.Fatalf("Model() = %q，期望 custom-model", generator.Model())
	}
}

func TestDeepSeekStreamReturnsErrorOnNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"message":"Model Not Exist"}}`)
	}))
	defer server.Close()

	generator := NewDeepSeekGenerator("unit-test-key", server.URL, "")
	_, err := generator.Stream(context.Background(), StoryRequest{}, nil)
	if err == nil {
		t.Fatal("上游返回 400 时应返回错误")
	}
	if !strings.Contains(err.Error(), "Model Not Exist") {
		t.Fatalf("错误信息应带出上游片段，实际: %v", err)
	}
}
