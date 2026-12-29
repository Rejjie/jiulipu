package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// MockGenerator 未配置 DeepSeek key 时的本地生成器，不依赖外部网络。
type MockGenerator struct {
	dropDigits bool
}

// NewMockGenerator 构造 mock 生成器；dropDigits 为真时故意漏一条 beat，用于验证失败不扣次。
func NewMockGenerator(dropDigits bool) *MockGenerator {
	return &MockGenerator{dropDigits: dropDigits}
}

// Model 返回 mock 标识。
func (g *MockGenerator) Model() string {
	return "mock"
}

// Stream 按固定分片推送 JSON，模拟真实流式输出；服务层会从中增量提取 story。
func (g *MockGenerator) Stream(ctx context.Context, req StoryRequest, onDelta func(string) error) (string, error) {
	payload := g.buildPayload(req)
	runes := []rune(payload)
	const chunkSize = 24
	for start := 0; start < len(runes); start += chunkSize {
		if err := ctx.Err(); err != nil {
			return string(runes[:start]), err
		}
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		if onDelta == nil {
			continue
		}
		if err := onDelta(string(runes[start:end])); err != nil {
			return string(runes[:end]), fmt.Errorf("%w: %v", ErrDeltaWrite, err)
		}
	}
	return payload, nil
}

// Generate 返回同一份确定性 JSON，用于“非流式重试”的联调。
func (g *MockGenerator) Generate(_ context.Context, req StoryRequest) (string, error) {
	return g.buildPayload(req), nil
}

// buildPayload 照抄系统提示词里的句表：mock 的条数、※ 数与真实引擎完全一致，
// 校验按句表行数对齐时不会被误判。dropDigits 时整条省一条，模拟真实失败场景。
func (g *MockGenerator) buildPayload(req StoryRequest) string {
	beats := skeletonLines(req.SystemPrompt)
	if g.dropDigits && len(beats) > 1 {
		middle := len(beats) / 2
		beats = append(append([]string{}, beats[:middle]...), beats[middle+1:]...)
	}

	payload := StoryPayload{
		Beats:      beats,
		EndingType: strings.TrimSpace(req.EndingType),
		MemeUsed:   []string{},
		SelfCheck: StorySelfCheck{
			Beats:         len(beats),
			NoDigits:      true,
			NoExplanation: true,
			EndingOK:      true,
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return `{"error":"mock 序列化失败"}`
	}
	return string(raw)
}

// skeletonLines 从系统提示词末尾的【句表】段取回句子，编号与正文分开。
func skeletonLines(system string) []string {
	start := strings.LastIndex(system, "【句表】")
	if start < 0 {
		return nil
	}
	var lines []string
	for _, raw := range strings.Split(system[start:], "\n") {
		trimmed := strings.TrimSpace(raw)
		index := strings.Index(trimmed, ". ")
		if index <= 0 {
			continue
		}
		if _, err := strconv.Atoi(trimmed[:index]); err != nil {
			continue
		}
		text := strings.TrimSpace(trimmed[index+2:])
		// 双数字句末尾有 ★ 标记，是给模型看的，不属于正文。
		if mark := strings.Index(text, "★"); mark >= 0 {
			text = strings.TrimSpace(text[:mark])
		}
		lines = append(lines, text)
	}
	return lines
}
