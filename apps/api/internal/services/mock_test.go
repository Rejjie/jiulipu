package services

import (
	"context"
	"testing"
)

// planRequest 用指定数字串拼一份真实句表，并构造 mock 请求：
// mock 照抄句表，校验才能按行数对齐。
func planRequest(t *testing.T, numbers []int) (StoryRequest, int) {
	t.Helper()
	plan, err := BuildPromptPlan(numbers, nil)
	if err != nil {
		t.Fatalf("拼装提示词失败: %v", err)
	}
	return StoryRequest{
		Numbers:      numbers,
		EndingType:   "掉线收尾",
		SystemPrompt: plan.System,
		UserPrompt:   plan.User,
	}, len(plan.Lines)
}

func TestMockGeneratorProducesValidPayload(t *testing.T) {
	req, lines := planRequest(t, testNumbers)
	raw, err := NewMockGenerator(false).Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("mock Generate() 返回错误: %v", err)
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("mock 输出不是合法 JSON: %v", err)
	}
	if len(payload.Beats) != lines {
		t.Fatalf("mock 写了 %d 条 beats，句表 %d 行", len(payload.Beats), lines)
	}
	check := CheckStory(payload, testNumbers, lines)
	if !check.Valid() {
		t.Fatalf("mock 输出应通过校验，实际问题: %v，字数 %d", check.Issues, check.Chars)
	}
}

func TestMockGeneratorDropDigitsFailsCheck(t *testing.T) {
	// dropDigits 会让 beats 少一条，数字位不够，必须判失败。
	req, lines := planRequest(t, testNumbers)
	raw, err := NewMockGenerator(true).Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("mock Generate() 返回错误: %v", err)
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("mock 输出不是合法 JSON: %v", err)
	}
	if CheckStory(payload, testNumbers, lines).Valid() {
		t.Fatal("dropDigits 模式不应通过校验")
	}
}

func TestMockStreamEmitsJSON(t *testing.T) {
	req, _ := planRequest(t, testNumbers)
	var deltas []string
	raw, err := NewMockGenerator(false).Stream(context.Background(), req, func(text string) error {
		deltas = append(deltas, text)
		return nil
	})
	if err != nil {
		t.Fatalf("mock Stream() 返回错误: %v", err)
	}
	if len(deltas) < 2 {
		t.Fatalf("mock 应分片输出，实际 %d 片", len(deltas))
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("流式返回拼接后不是合法 JSON: %v", err)
	}
	if payload.EndingType != "掉线收尾" {
		t.Fatalf("ending_type = %q", payload.EndingType)
	}
}
