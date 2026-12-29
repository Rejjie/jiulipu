package services

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DeepSeek 默认接口地址与模型标识，可通过环境变量覆盖。
// 模型名以官方文档为准：deepseek-flash / deepseek-v4-pro（legacy 的 deepseek-v4-flash 仍可用，但已退役）。
const (
	DefaultDeepSeekBaseURL = "https://api.deepseek.com"
	DefaultDeepSeekModel   = "deepseek-flash"
)

// defaultFirstTokenTimeout 首 token 超时阈值。上游偶发建连成功却长时间不吐词，
// 单独计时可以快速失败，避免占满 120s 全局超时并把生成锁占住两分钟。
const defaultFirstTokenTimeout = 30 * time.Second

// ErrDeltaWrite 向前端写增量文本失败，通常意味着客户端已断开。
var ErrDeltaWrite = errors.New("写增量文本失败")

// ErrFirstTokenTimeout 上游在阈值内没有返回任何文本增量。
var ErrFirstTokenTimeout = errors.New("上游首 token 超时")

// StoryRequest 一次生成所需的全部输入，mock 与真实实现共用。
type StoryRequest struct {
	Numbers      []int
	EndingType   string
	SystemPrompt string
	UserPrompt   string
	Temperature  float64
}

// StoryGenerator 故事生成器：流式生成 + 非流式重试。
// 只消费 delta.content，不做多轮对话、不做 function calling。
type StoryGenerator interface {
	// Model 返回落库用的模型标识，mock 时为 mock。
	Model() string
	// Stream 流式生成，每收到一段文本回调 onDelta，返回完整正文。
	Stream(ctx context.Context, req StoryRequest, onDelta func(string) error) (string, error)
	// Generate 非流式生成，仅用于覆盖率校验失败后的同请求内重试。
	Generate(ctx context.Context, req StoryRequest) (string, error)
}

// DeepSeekGenerator 通过 net/http 调用 DeepSeek 接口。
type DeepSeekGenerator struct {
	client            *http.Client
	baseURL           string
	model             string
	apiKey            string
	firstTokenTimeout time.Duration
}

// NewDeepSeekGenerator 构造真实生成器；baseURL、model 为空时取默认值。
func NewDeepSeekGenerator(apiKey, baseURL, model string) *DeepSeekGenerator {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultDeepSeekBaseURL
	}
	if strings.TrimSpace(model) == "" {
		model = DefaultDeepSeekModel
	}
	return &DeepSeekGenerator{
		client:            &http.Client{Timeout: 120 * time.Second},
		baseURL:           strings.TrimRight(baseURL, "/"),
		model:             model,
		apiKey:            apiKey,
		firstTokenTimeout: defaultFirstTokenTimeout,
	}
}

// Model 返回模型标识。
func (g *DeepSeekGenerator) Model() string {
	return g.model
}

// Stream 调用 stream=true 接口，逐行解析 data: 行并消费 choices[0].delta.content。
func (g *DeepSeekGenerator) Stream(ctx context.Context, req StoryRequest, onDelta func(string) error) (string, error) {
	payload, err := g.buildBody(req, true)
	if err != nil {
		return "", err
	}

	// 首 token 计时：到点就取消本次请求，调用方据此快速失败，而不是等满 120s。
	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	firstTokenTimer := time.AfterFunc(g.firstTokenTimeout, cancelStream)
	defer firstTokenTimer.Stop()
	firstTokenSeen := false
	// firstTokenFailure 仅在“父 ctx 正常、首 token 未到、流被自己取消”时判定为首 token 超时。
	firstTokenFailure := func() error {
		if !firstTokenSeen && ctx.Err() == nil && streamCtx.Err() != nil {
			return ErrFirstTokenTimeout
		}
		return nil
	}

	httpReq, err := http.NewRequestWithContext(streamCtx, http.MethodPost, g.endpoint(), bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("构造 DeepSeek 请求失败: %w", err)
	}
	g.setHeaders(httpReq)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		if timeoutErr := firstTokenFailure(); timeoutErr != nil {
			return "", timeoutErr
		}
		return "", fmt.Errorf("调用 DeepSeek 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", upstreamStatusError(resp)
	}

	var builder strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var chunk chatResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			// 单行解析失败不中断整条流，跳过即可。
			continue
		}
		content := chunk.deltaContent()
		if content == "" {
			continue
		}
		if !firstTokenSeen {
			firstTokenSeen = true
			firstTokenTimer.Stop()
		}
		builder.WriteString(content)
		if onDelta == nil {
			continue
		}
		if err := onDelta(content); err != nil {
			return builder.String(), fmt.Errorf("%w: %v", ErrDeltaWrite, err)
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return builder.String(), ctx.Err()
		}
		if timeoutErr := firstTokenFailure(); timeoutErr != nil {
			return builder.String(), timeoutErr
		}
		return builder.String(), fmt.Errorf("读取 DeepSeek 流失败: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return builder.String(), err
	}
	return builder.String(), nil
}

// Generate 非流式调用，读取 choices[0].message.content。
func (g *DeepSeekGenerator) Generate(ctx context.Context, req StoryRequest) (string, error) {
	payload, err := g.buildBody(req, false)
	if err != nil {
		return "", err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint(), bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("构造 DeepSeek 请求失败: %w", err)
	}
	g.setHeaders(httpReq)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("调用 DeepSeek 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", upstreamStatusError(resp)
	}

	var result chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析 DeepSeek 响应失败: %w", err)
	}
	return result.messageContent(), nil
}

func (g *DeepSeekGenerator) endpoint() string {
	return g.baseURL + "/chat/completions"
}

func (g *DeepSeekGenerator) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatThinking 控制思考模式。DeepSeek 默认 enabled，此时 temperature 不生效且会先输出思维链；
// 故事生成关闭思考，保证温度生效并减少首字延迟。
type chatThinking struct {
	Type string `json:"type"`
}

type chatRequestBody struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Stream         bool            `json:"stream"`
	Temperature    float64         `json:"temperature"`
	TopP           float64         `json:"top_p"`
	MaxTokens      int             `json:"max_tokens"`
	ResponseFormat chatResponseFmt `json:"response_format"`
	// Thinking 官方原生字段；OpenAI SDK 里的 extra_body 只是包装，裸 HTTP 直接放在 body 顶层。
	Thinking chatThinking `json:"thinking"`
}

// chatResponseFmt 强制模型输出 JSON，避免 Markdown 围栏与前后噪声。
type chatResponseFmt struct {
	Type string `json:"type"`
}

func (g *DeepSeekGenerator) buildBody(req StoryRequest, stream bool) ([]byte, error) {
	body := chatRequestBody{
		Model: g.model,
		Messages: []chatMessage{
			{Role: "system", Content: req.SystemPrompt},
			{Role: "user", Content: req.UserPrompt},
		},
		Stream:         stream,
		Temperature:    req.Temperature,
		TopP:           StoryTopP,
		MaxTokens:      StoryMaxTokens,
		ResponseFormat: chatResponseFmt{Type: "json_object"},
		Thinking:       chatThinking{Type: "disabled"},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化 DeepSeek 请求失败: %w", err)
	}
	return payload, nil
}

// upstreamStatusError 带出上游错误片段，便于定位模型名错误等问题；不包含请求头与 key。
func upstreamStatusError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	snippet := strings.TrimSpace(string(body))
	if snippet == "" {
		return fmt.Errorf("DeepSeek 返回状态码 %d", resp.StatusCode)
	}
	return fmt.Errorf("DeepSeek 返回状态码 %d: %s", resp.StatusCode, snippet)
}

type chatChoice struct {
	Delta struct {
		Content string `json:"content"`
	} `json:"delta"`
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
}

func (r chatResponse) deltaContent() string {
	if len(r.Choices) == 0 {
		return ""
	}
	return r.Choices[0].Delta.Content
}

func (r chatResponse) messageContent() string {
	if len(r.Choices) == 0 {
		return ""
	}
	return r.Choices[0].Message.Content
}
