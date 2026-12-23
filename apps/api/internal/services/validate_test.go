package services

import (
	"context"
	"testing"
)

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
		{name: "中文数字", story: validStory + "两个影子", want: false},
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
