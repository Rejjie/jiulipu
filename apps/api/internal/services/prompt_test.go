package services

import (
	"strings"
	"testing"
)

var testNumbers = []int{8, 56, 404, 199, 0, 7, 23, 88, 999, 135}

func TestBuildSystemPromptCoversEngineRules(t *testing.T) {
	system := BuildSystemPrompt()
	for _, keyword := range []string{
		"数字串酒后胡编故事机",
		"本次固定 10 个数字，互不重复",
		"每个输入数字在正文中恰好出现一次",
		"首次出现顺序必须与输入顺序严格一致",
		"相邻数字可合并",
		"不得出现输入串之外的阿拉伯数字",
		"禁止办事流程链",
		"节奏母本",
	} {
		if !strings.Contains(system, keyword) {
			t.Errorf("system 提示词缺少关键约束：%s", keyword)
		}
	}
}

func TestBuildUserMessage(t *testing.T) {
	message, err := BuildUserMessage(testNumbers)
	if err != nil {
		t.Fatalf("拼装 user 段失败：%v", err)
	}
	want := "数字串：8 56 404 199 0 7 23 88 999 135\n请直接输出故事正文。"
	if message != want {
		t.Fatalf("user 段为 %q，期望 %q", message, want)
	}
}

func TestBuildUserMessageRejectsInvalidNumbers(t *testing.T) {
	if _, err := BuildUserMessage([]int{1, 2, 3}); err == nil {
		t.Fatal("少于 10 个数字必须报错")
	}
	if _, err := BuildUserMessage([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 9}); err == nil {
		t.Fatal("重复数字必须报错")
	}
}

func TestBuildPrompt(t *testing.T) {
	prompt := BuildPrompt(testNumbers)
	if !strings.Contains(prompt, "数字串：8 56 404") {
		t.Fatal("完整提示词缺少 user 段")
	}
	if BuildPrompt([]int{1}) != "" {
		t.Fatal("非法数字串应返回空串")
	}
}
