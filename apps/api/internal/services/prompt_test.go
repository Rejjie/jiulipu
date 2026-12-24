package services

import (
	"strconv"
	"strings"
	"testing"
)

var tierLabels = map[int]string{
	1: "[tier=1 · 一档 12 个]",
	2: "[tier=2 · 二档 20 个]",
	3: "[tier=3 · 三档 32 个]",
}

var levelLabels = []string{"[L1 · 正常荒诞]", "[L2 · 开始失控]", "[L3 · 时空错乱]"}

func TestBuildSystemPromptUsesOnlyCurrentTier(t *testing.T) {
	for tier := range tierLabels {
		prompt, err := BuildSystemPrompt(tier)
		if err != nil {
			t.Fatalf("BuildSystemPrompt(%d) 返回错误 %v", tier, err)
		}
		if !strings.HasPrefix(prompt, BasePrompt) {
			t.Fatalf("tier=%d 时 system 段必须以基础约束开头", tier)
		}
		for otherTier, otherLabel := range tierLabels {
			want := 0
			if otherTier == tier {
				want = 1
			}
			if got := strings.Count(prompt, otherLabel); got != want {
				t.Fatalf("tier=%d 时档位指令 %q 出现 %d 次，期望 %d 次", tier, otherLabel, got, want)
			}
		}
		for _, levelLabel := range levelLabels {
			if strings.Contains(prompt, levelLabel) {
				t.Fatalf("tier=%d 时不得包含等级指令 %q", tier, levelLabel)
			}
		}
		if strings.Contains(prompt, "Few-shot") {
			t.Fatalf("tier=%d 时不应包含 few-shot 示例", tier)
		}
	}
}

func TestBuildSystemPromptInvalidTier(t *testing.T) {
	for _, tier := range []int{0, 4, -1} {
		if _, err := BuildSystemPrompt(tier); err == nil {
			t.Fatalf("非法档位 %d 应返回错误", tier)
		}
	}
}

func TestBuildUserMessageListsDigitsInOrder(t *testing.T) {
	message, err := BuildUserMessage(digits20, 2)
	if err != nil {
		t.Fatalf("BuildUserMessage 返回错误 %v", err)
	}
	if !strings.Contains(message, "档位：二档（20 个数字，20 段）") {
		t.Fatalf("user 段缺少档位说明：%s", message)
	}
	if !strings.Contains(message, "数字顺序（按此顺序各写一段，不要输出这份清单）：") {
		t.Fatalf("user 段缺少数字清单说明：%s", message)
	}

	position := 0
	for _, number := range digits20 {
		line := "\n" + strconv.Itoa(number) + "\n"
		index := strings.Index(message[position:], line)
		if index < 0 {
			t.Fatalf("数字 %d 未按顺序出现在 user 段：%s", number, message)
		}
		position += index + len(line) - 1
	}

	for _, banned := range []string{"离谱等级", "L2", "开始失控"} {
		if strings.Contains(message, banned) {
			t.Fatalf("user 段不应包含等级信息 %q：%s", banned, message)
		}
	}
}

func TestBuildUserMessageRejectsWrongDigitCount(t *testing.T) {
	if _, err := BuildUserMessage(digits12[:11], 1); err == nil {
		t.Fatal("数字数量不足时应返回错误")
	}
	if _, err := BuildUserMessage(digits20, 1); err == nil {
		t.Fatal("数字数量与档位不符时应返回错误")
	}
}

func TestBuildPromptComposition(t *testing.T) {
	prompt := BuildPrompt(digits12, 1)
	if prompt == "" {
		t.Fatal("合法参数不应返回空串")
	}
	if !strings.HasPrefix(prompt, BasePrompt) {
		t.Fatal("system 段必须以基础约束开头")
	}
	if !strings.Contains(prompt, TierPromptOne) {
		t.Fatal("缺少一档指令")
	}
	for _, want := range []string{
		"共 12 段，段间空一行，不要编号。",
		"每段都要出现对应数字，并且每段都要有“我”。",
		"只允许出现上面这些数字，不允许任何其他数字或中文数字。",
		"直接给正文，不要标题与说明。",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("user 段缺少片段 %q", want)
		}
	}
}

func TestBuildPromptInvalidArgs(t *testing.T) {
	cases := []struct {
		name    string
		numbers []int
		tier    int
	}{
		{name: "档位非法", numbers: digits12, tier: 4},
		{name: "档位为零", numbers: digits12, tier: 0},
		{name: "数量不足", numbers: digits12[:11], tier: 1},
		{name: "数量过多", numbers: digits20, tier: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BuildPrompt(tc.numbers, tc.tier); got != "" {
				t.Fatalf("非法参数应返回空串，实际返回 %q", got)
			}
		})
	}
}
