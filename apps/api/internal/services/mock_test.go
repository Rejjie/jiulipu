package services

import (
	"context"
	"testing"
)

func TestMockGeneratorProducesValidPayload(t *testing.T) {
	raw, err := NewMockGenerator(false).Generate(context.Background(), StoryRequest{
		Numbers:    testNumbers,
		EndingType: storyEndings[0],
	})
	if err != nil {
		t.Fatalf("mock Generate() 返回错误: %v", err)
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("mock 输出不是合法 JSON: %v", err)
	}
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if !check.Valid() {
		t.Fatalf("mock 输出应通过校验，实际问题: %v，字数 %d", check.Issues, check.Chars)
	}
}

func TestMockGeneratorDropDigitsFailsCheck(t *testing.T) {
	// dropDigits 会让 beats 少一条，数字位不够，必须判失败。
	raw, err := NewMockGenerator(true).Generate(context.Background(), StoryRequest{
		Numbers:    testNumbers,
		EndingType: storyEndings[0],
	})
	if err != nil {
		t.Fatalf("mock Generate() 返回错误: %v", err)
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("mock 输出不是合法 JSON: %v", err)
	}
	if CheckStory(payload, testNumbers, storyEndings[0]).Valid() {
		t.Fatal("dropDigits 模式不应通过校验")
	}
}

func TestMockStreamEmitsJSON(t *testing.T) {
	var deltas []string
	raw, err := NewMockGenerator(false).Stream(context.Background(), StoryRequest{
		Numbers:    testNumbers,
		EndingType: storyEndings[0],
	}, func(text string) error {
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
	if payload.EndingType != storyEndings[0] {
		t.Fatalf("ending_type = %q", payload.EndingType)
	}
}
