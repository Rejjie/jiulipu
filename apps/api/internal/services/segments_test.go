package services

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestBuildSegmentsSplitsTextAndNumbers(t *testing.T) {
	story := "那天 8 号楼，有 56 个 156 号。"
	segments := BuildSegments(story, testNumbers)

	var joined strings.Builder
	var numberTexts []string
	for _, segment := range segments {
		if segment.Text == "" {
			t.Fatal("不应产生空片段")
		}
		if segment.Type != SegmentTypeText && segment.Type != SegmentTypeNumber {
			t.Fatalf("出现未知片段类型 %q", segment.Type)
		}
		joined.WriteString(segment.Text)
		if segment.Type == SegmentTypeNumber {
			numberTexts = append(numberTexts, segment.Text)
		}
	}

	if joined.String() != story {
		t.Fatalf("片段拼接结果与正文不一致：%q", joined.String())
	}
	// 156 不在数字串里，只能留在 text 片段中，不能被高亮成 num。
	if want := []string{"8", "56"}; !slices.Equal(numberTexts, want) {
		t.Fatalf("高亮数字为 %v，期望 %v", numberTexts, want)
	}
}

func TestBuildSegmentsCoversMockStory(t *testing.T) {
	raw, err := NewMockGenerator(false).Generate(context.Background(), StoryRequest{
		Numbers:    testNumbers,
		EndingType: storyEndings[0],
	})
	if err != nil {
		t.Fatalf("构造 mock 故事失败: %v", err)
	}
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("mock 输出不是合法 JSON: %v", err)
	}
	// mock 只写占位符，注入数字后才是用户看到的正文。
	story := SubstitutePlaceholders(payload.Story, testNumbers)
	segments := BuildSegments(story, testNumbers)

	var joined strings.Builder
	numberCount := 0
	for _, segment := range segments {
		joined.WriteString(segment.Text)
		if segment.Type == SegmentTypeNumber {
			numberCount++
		}
	}

	if joined.String() != story {
		t.Fatal("mock 故事片段拼接后与原文不一致")
	}
	if numberCount != len(testNumbers) {
		t.Fatalf("高亮数字个数为 %d，期望 %d", numberCount, len(testNumbers))
	}
}

func TestBuildSegmentsHandlesEdges(t *testing.T) {
	if segments := BuildSegments("", testNumbers); len(segments) != 0 {
		t.Fatalf("空正文应返回空片段，实际 %d 个", len(segments))
	}

	segments := BuildSegments("8 号楼 56", testNumbers)
	if len(segments) != 3 {
		t.Fatalf("首尾均为数字时应切成 3 段，实际 %d 段", len(segments))
	}
	if segments[0].Type != SegmentTypeNumber || segments[2].Type != SegmentTypeNumber {
		t.Fatalf("首尾片段应为 num，实际 %v", segments)
	}
	if segments[1].Type != SegmentTypeText {
		t.Fatalf("中间片段应为 text，实际 %v", segments)
	}
}
