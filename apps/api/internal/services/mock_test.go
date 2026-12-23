package services

import (
	"context"
	"strings"
	"testing"
)

var (
	mockNumbersTierOne   = []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200}
	mockNumbersTierTwo   = []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200, 233, 404, 520, 666, 888, 999, 0, 2}
	mockNumbersTierThree = []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200, 233, 404, 520, 666, 888, 999, 0, 2, 3, 4, 5, 6, 8, 9, 10, 12, 13, 14, 15, 16}
)

func TestMockStoryPassesStoryCheckForAllTiers(t *testing.T) {
	cases := []struct {
		name    string
		numbers []int
		tier    int
	}{
		{name: "一档", numbers: mockNumbersTierOne, tier: 1},
		{name: "二档", numbers: mockNumbersTierTwo, tier: 2},
		{name: "三档", numbers: mockNumbersTierThree, tier: 3},
	}
	generator := NewMockGenerator(false)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			story, err := generator.Generate(context.Background(), StoryRequest{Numbers: tc.numbers, Tier: tc.tier})
			if err != nil {
				t.Fatalf("Generate() 返回错误: %v", err)
			}
			check := CheckStory(story, tc.numbers, tc.tier)
			if !check.Valid() {
				t.Fatalf("mock 故事未通过校验：%+v", check)
			}
		})
	}
}

func TestMockStoryWithoutDigitsFailsCoverage(t *testing.T) {
	generator := NewMockGenerator(true)
	story, err := generator.Generate(context.Background(), StoryRequest{Numbers: mockNumbersTierOne, Tier: 1})
	if err != nil {
		t.Fatalf("Generate() 返回错误: %v", err)
	}
	check := CheckStory(story, mockNumbersTierOne, 1)
	if check.Valid() {
		t.Fatal("开启丢数字开关后不应通过覆盖率校验")
	}
	if check.Coverage >= 1.0 {
		t.Fatalf("覆盖率 = %v，期望小于 1", check.Coverage)
	}
}

func TestMockStreamChunksMatchStory(t *testing.T) {
	generator := NewMockGenerator(false)
	var chunks []string
	story, err := generator.Stream(context.Background(), StoryRequest{Numbers: mockNumbersTierOne, Tier: 1}, func(text string) error {
		chunks = append(chunks, text)
		return nil
	})
	if err != nil {
		t.Fatalf("Stream() 返回错误: %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("分片数 = %d，期望至少 2 段", len(chunks))
	}
	if joined := strings.Join(chunks, ""); joined != story {
		t.Fatalf("增量拼接与完整正文不一致")
	}
}
