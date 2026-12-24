package services

import (
	"math/rand"
	"strings"
	"testing"
)

var testNumbers = []int{8, 56, 44, 19, 7, 23, 88, 99, 35, 12}

func TestBuildSystemPromptCoversEngineRules(t *testing.T) {
	system := BuildSystemPrompt()
	for _, keyword := range []string{
		"数字强制叙事引擎",
		"※",
		"正好10条",
		"禁止解释数字含义",
		"只输出JSON",
		"ending_type",
		"self_check",
	} {
		if !strings.Contains(system, keyword) {
			t.Fatalf("system prompt 缺少关键规则 %q", keyword)
		}
	}
}

func TestBuildUserMessageCarriesStoryParams(t *testing.T) {
	params := StoryParams{Seed: "KTV", Twist: "身份反转", Ending: "身份错位", MemeDensity: "low"}
	user, err := BuildUserMessage(testNumbers, params)
	if err != nil {
		t.Fatalf("BuildUserMessage() 返回错误: %v", err)
	}
	for _, keyword := range []string{
		"【数字个数】10",
		"【故事种子】KTV",
		"【反转类型】身份反转",
		"【收束方式】身份错位",
		"【梗密度】low",
		"200-260字",
	} {
		if !strings.Contains(user, keyword) {
			t.Fatalf("user prompt 缺少 %q", keyword)
		}
	}
	// 数字串不下发：模型看不到具体数字，就不会把它们抄进正文或写错顺序。
	if strings.Contains(user, "8 56 44") {
		t.Fatal("user prompt 不应包含具体数字串")
	}
}

func TestBuildUserMessageRejectsInvalidNumbers(t *testing.T) {
	params := PickStoryParams(rand.New(rand.NewSource(1)))
	if _, err := BuildUserMessage([]int{8, 56}, params); err == nil {
		t.Fatal("数字数量不足时应返回错误")
	}
	if BuildPrompt([]int{8, 56}, params) != "" {
		t.Fatal("非法输入时 BuildPrompt 应返回空串")
	}
}
