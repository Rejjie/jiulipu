package services

import (
	"context"
	"strings"
	"testing"
)

func TestMockStoryPassesValidation(t *testing.T) {
	generator := NewMockGenerator(false)
	story, err := generator.Generate(context.Background(), StoryRequest{Numbers: testNumbers})
	if err != nil {
		t.Fatalf("mock 生成失败：%v", err)
	}
	if check := CheckStory(story, testNumbers); !check.Valid() {
		t.Fatalf("mock 故事未通过校验：%+v\n%s", check, story)
	}
	if generator.Model() != "mock" {
		t.Fatalf("mock 模型标识为 %q", generator.Model())
	}
}

func TestMockStreamDeliversFullStory(t *testing.T) {
	generator := NewMockGenerator(false)
	var builder strings.Builder
	story, err := generator.Stream(context.Background(), StoryRequest{Numbers: testNumbers}, func(text string) error {
		builder.WriteString(text)
		return nil
	})
	if err != nil {
		t.Fatalf("流式生成失败：%v", err)
	}
	if builder.String() != story {
		t.Fatal("增量拼接结果与完整正文不一致")
	}
}

func TestMockDropDigitsFailsValidation(t *testing.T) {
	generator := NewMockGenerator(true)
	story, err := generator.Generate(context.Background(), StoryRequest{Numbers: testNumbers})
	if err != nil {
		t.Fatalf("mock 生成失败：%v", err)
	}
	if CheckStory(story, testNumbers).Valid() {
		t.Fatal("漏数字的 mock 故事不应通过校验")
	}
}
