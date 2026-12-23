package services

import (
	"strconv"
	"strings"
	"testing"
)

// fewShotLabels 三条 few-shot 的可断言标题，取自 docs/PROMPT_SPEC.md 第 5 节标题。
var fewShotLabels = map[int]string{
	1: "Few-shot A",
	2: "Few-shot B",
	3: "Few-shot C",
}

var tierLabels = map[int]string{
	1: "[tier=1 · 一档 12 个]",
	2: "[tier=2 · 二档 20 个]",
	3: "[tier=3 · 三档 32 个]",
}

var levelLabels = map[int]string{
	1: "[L1 · 正常荒诞]",
	2: "[L2 · 开始失控]",
	3: "[L3 · 时空错乱]",
}

func TestBuildSystemPromptInjectsOnlyCurrentShot(t *testing.T) {
	for level := 1; level <= 3; level++ {
		for tier := 1; tier <= 3; tier++ {
			prompt, err := BuildSystemPrompt(tier, level)
			if err != nil {
				t.Fatalf("BuildSystemPrompt(%d,%d) 返回错误 %v", tier, level, err)
			}
			for lvl, label := range fewShotLabels {
				want := 0
				if lvl == level {
					want = 1
				}
				if got := strings.Count(prompt, label); got != want {
					t.Fatalf("tier=%d level=%d 时 %q 出现 %d 次，期望 %d 次", tier, level, label, got, want)
				}
			}
			for lvl, label := range levelLabels {
				want := 0
				if lvl == level {
					want = 1
				}
				if got := strings.Count(prompt, label); got != want {
					t.Fatalf("tier=%d level=%d 时等级指令 %q 出现 %d 次，期望 %d 次", tier, level, label, got, want)
				}
			}
			for tr, label := range tierLabels {
				want := 0
				if tr == tier {
					want = 1
				}
				if got := strings.Count(prompt, label); got != want {
					t.Fatalf("tier=%d level=%d 时档位指令 %q 出现 %d 次，期望 %d 次", tier, level, label, got, want)
				}
			}
		}
	}
}

func TestBuildSystemPromptKeepsSpecOrder(t *testing.T) {
	prompt, err := BuildSystemPrompt(2, 2)
	if err != nil {
		t.Fatalf("BuildSystemPrompt 返回错误 %v", err)
	}
	indexes := []int{
		strings.Index(prompt, BasePrompt),
		strings.Index(prompt, TierPromptTwo),
		strings.Index(prompt, LevelPromptTwo),
		strings.Index(prompt, FewShotB),
	}
	for i, index := range indexes {
		if index < 0 {
			t.Fatalf("第 %d 段缺失，提示词为：%s", i, prompt)
		}
		if i > 0 && index <= indexes[i-1] {
			t.Fatalf("第 %d 段顺序错误：索引 %d 未大于前一段 %d", i, index, indexes[i-1])
		}
	}
	if !strings.HasPrefix(prompt, BasePrompt) {
		t.Fatal("system 段必须以基础约束开头")
	}
}

func TestBuildPromptUserSection(t *testing.T) {
	prompt := BuildPrompt(digits20, 2, 2)
	if prompt == "" {
		t.Fatal("合法参数不应返回空串")
	}
	wants := []string{
		"请按上面的要求写故事。",
		"档位：二档（20 个数字）",
		"离谱等级：L2 · 开始失控（离谱值 30）",
		"数字串（顺序即出现参考，必须全部用到）：17, 86, 233, 5, 999, 620, 41, 708, 12, 330, 4, 888, 92, 155, 667, 0, 24, 521, 803, 46",
		"- 全部 20 个数字都要出现，一个不漏。",
		"- 直接给正文，不要标题与说明。",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("BuildPrompt 缺少片段 %q", want)
		}
	}
}

func TestBuildPromptAddsTierNoteWhenShotTierDiffers(t *testing.T) {
	// tier=1 + level=3 只能注入 Few-shot C（三档示例），按 PROMPT_SPEC 6.1 补一句档位要求。
	prompt := BuildPrompt(digits12, 1, 3)
	if prompt == "" {
		t.Fatal("合法参数不应返回空串")
	}
	if !strings.Contains(prompt, "Few-shot C") {
		t.Fatal("tier=1 level=3 必须注入 Few-shot C")
	}
	if strings.Contains(prompt, "Few-shot A") {
		t.Fatal("tier=1 level=3 不得注入 Few-shot A")
	}
	if !strings.Contains(prompt, "本次是一档 12 个数字") {
		t.Fatal("档位与示例档位不一致时必须补一句档位要求")
	}

	sameTier := BuildPrompt(digits32, 3, 3)
	if strings.Contains(sameTier, "本次是三档") {
		t.Fatal("档位与示例档位一致时不应补档位要求")
	}
}

func TestBuildPromptInvalidArgs(t *testing.T) {
	cases := []struct {
		name    string
		numbers []int
		tier    int
		level   int
	}{
		{name: "档位非法", numbers: digits12, tier: 4, level: 1},
		{name: "等级非法", numbers: digits12, tier: 1, level: 4},
		{name: "数量不足", numbers: digits12[:11], tier: 1, level: 1},
		{name: "数量过多", numbers: append(digits12[:0:0], digits20...), tier: 1, level: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BuildPrompt(tc.numbers, tc.tier, tc.level); got != "" {
				t.Fatalf("非法参数应返回空串，实际返回 %q", got)
			}
		})
	}
}

// TestFewShotConstantsMatchSpec 校验三条 few-shot 自洽：数字数量合规、故事覆盖全部数字、无数字串外数值、无中文数字。
func TestFewShotConstantsMatchSpec(t *testing.T) {
	cases := []struct {
		name string
		shot string
		tier int
	}{
		{name: "Few-shot A", shot: FewShotA, tier: 1},
		{name: "Few-shot B", shot: FewShotB, tier: 2},
		{name: "Few-shot C", shot: FewShotC, tier: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			numbers, story := parseFewShot(t, tc.shot)
			if err := ValidateNumbers(numbers, tc.tier); err != nil {
				t.Fatalf("%s 数字串不合法：%v", tc.name, err)
			}
			coverage, missing := CheckCoverage(story, numbers, tc.tier)
			if coverage != 1 || len(missing) != 0 {
				t.Fatalf("%s 覆盖率 = %v，缺失 %v", tc.name, coverage, missing)
			}
			if extra := FindExtraNumbers(story, numbers); len(extra) != 0 {
				t.Fatalf("%s 出现数字串外数值：%v", tc.name, extra)
			}
			if ContainsChineseNumeral(story) {
				t.Fatalf("%s 正文出现中文数字", tc.name)
			}
		})
	}
}

// parseFewShot 从 few-shot 常量中拆出数字串与故事正文。
func parseFewShot(t *testing.T, shot string) ([]int, string) {
	t.Helper()
	lines := strings.SplitN(shot, "\n", 3)
	if len(lines) != 3 {
		t.Fatalf("few-shot 结构异常，期望 3 行，实际 %d 行", len(lines))
	}
	const digitsPrefix = "数字串："
	if !strings.HasPrefix(lines[1], digitsPrefix) {
		t.Fatalf("few-shot 第二行必须以 %q 开头，实际 %q", digitsPrefix, lines[1])
	}
	parts := strings.Split(strings.TrimPrefix(lines[1], digitsPrefix), ", ")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil {
			t.Fatalf("数字串片段 %q 无法解析：%v", part, err)
		}
		numbers = append(numbers, value)
	}
	return numbers, lines[2]
}
