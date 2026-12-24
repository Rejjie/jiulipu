package services

import (
	"context"
	"strings"
	"testing"
)

func TestCheckStoryParagraphStructure(t *testing.T) {
	numbers := []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200}
	generator := NewMockGenerator(false)
	story, err := generator.Generate(context.Background(), StoryRequest{Numbers: numbers, Tier: 1})
	if err != nil {
		t.Fatalf("构造 mock 故事失败: %v", err)
	}

	paragraphs := strings.Split(story, "\n\n")
	if len(paragraphs) != len(numbers) {
		t.Fatalf("mock 段数 = %d，期望 %d", len(paragraphs), len(numbers))
	}

	t.Run("少一段", func(t *testing.T) {
		broken := strings.Join(paragraphs[:len(paragraphs)-1], "\n\n")
		check := CheckStory(broken, numbers, 1)
		if check.Valid() {
			t.Fatal("段数不足不应通过校验")
		}
		if len(check.ParagraphIssues) == 0 {
			t.Fatal("段数不足应产出结构问题")
		}
	})

	t.Run("段落缺少第一人称", func(t *testing.T) {
		broken := append([]string{}, paragraphs...)
		broken[0] = "楼下捡到通知单，工单号是 1 号。"
		check := CheckStory(strings.Join(broken, "\n\n"), numbers, 1)
		if check.Valid() {
			t.Fatal("缺少第一人称不应通过校验")
		}
	})

	t.Run("数字与段落错位", func(t *testing.T) {
		swapped := append([]string{}, paragraphs...)
		swapped[0], swapped[1] = swapped[1], swapped[0]
		check := CheckStory(strings.Join(swapped, "\n\n"), numbers, 1)
		if check.Valid() {
			t.Fatal("段落数字错位不应通过校验")
		}
	})
}

func TestCheckStory(t *testing.T) {
	numbers := []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200}
	mockGenerator := NewMockGenerator(false)
	validStory, err := mockGenerator.Generate(context.Background(), StoryRequest{Numbers: numbers, Tier: 1})
	if err != nil {
		t.Fatalf("构造 mock 故事失败: %v", err)
	}

	cases := []struct {
		name  string
		story string
		want  bool
	}{
		{name: "合法正文", story: validStory, want: true},
		{name: "空正文", story: "   ", want: false},
		{name: "过短正文", story: "1 号楼的风停了。", want: false},
		{name: "数字串外数值", story: validStory + " 233", want: false},
		{name: "元叙事", story: validStory + "这是一个故事", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			check := CheckStory(tc.story, numbers, 1)
			if got := check.Valid(); got != tc.want {
				t.Fatalf("CheckStory().Valid() = %v，期望 %v，详情 %+v", got, tc.want, check)
			}
		})
	}
}

func TestCheckStoryDetectsMissingDigit(t *testing.T) {
	numbers := []int{1, 56, 128, 991, 22, 33, 44, 66, 88, 11, 7, 200}
	generator := NewMockGenerator(true)
	story, err := generator.Generate(context.Background(), StoryRequest{Numbers: numbers, Tier: 1})
	if err != nil {
		t.Fatalf("Generate() 返回错误: %v", err)
	}
	check := CheckStory(story, numbers, 1)
	if len(check.Missing) == 0 {
		t.Fatal("丢数字场景应返回缺失数字列表")
	}
}
