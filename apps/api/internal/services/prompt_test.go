package services

import (
	"regexp"
	"strings"
	"testing"
)

var testNumbers = []int{8, 56, 44, 19, 7, 23, 88}

// beatLinePattern 匹配句表里带编号的句子。
var beatLinePattern = regexp.MustCompile(`^\d+\. `)

// beatLines 只取【句表】段落里的句子，避开规矩列表里的编号。
func beatLines(system string) []string {
	start := strings.Index(system, "【句表】")
	if start < 0 {
		return nil
	}
	var lines []string
	for _, raw := range strings.Split(system[start:], "\n") {
		if beatLinePattern.MatchString(raw) {
			lines = append(lines, strings.TrimSpace(beatLinePattern.ReplaceAllString(raw, "")))
		}
	}
	return lines
}

// planFor 按数字个数拼一份提示词，数字随便造但保证合法。
func planFor(t *testing.T, n int) PromptPlan {
	t.Helper()
	numbers := make([]int, n)
	for index := range numbers {
		numbers[index] = index * 7
	}
	plan, err := BuildPromptPlan(numbers, nil)
	if err != nil {
		t.Fatalf("%d 个数字的提示词拼装失败: %v", n, err)
	}
	return plan
}

func TestPromptPlanCoversEngineRules(t *testing.T) {
	plan := planFor(t, len(testNumbers))
	for _, keyword := range []string{
		"数字记忆锚点生成器",
		"同标签互殴",
		"身份错位",
		"门牌窗口",
		"一篇之内绝不重复同一个梗型",
		"句表里有",
		"※ 是占位符，原样照抄",
		"全文不许出现任何数字",
		"meme_used",
	} {
		if !strings.Contains(plan.System, keyword) {
			t.Fatalf("system prompt 缺少关键规则 %q", keyword)
		}
	}
	if !strings.Contains(plan.User, "按系统提示词的句表") {
		t.Fatalf("user prompt 没让模型按句表写：%s", plan.User)
	}
}

// 句表里的 ※ 总数必须等于数字个数：少一个就漏数字，多一个就多塞一个数字。
// 一句两个 ※ 最多两句，它是最出效果的写法，也是模型最容易写崩的地方。
func TestPromptPlanMatchesDigitCount(t *testing.T) {
	for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
		for round := 0; round < 50; round++ {
			plan := planFor(t, n)
			if len(plan.Lines) != len(beatLines(plan.System)) {
				t.Fatalf("%d 个数字：plan 与提示词里的句数不一致", n)
			}
			slots, doubles := 0, 0
			for index, line := range plan.Lines {
				markers := CountPlaceholders(line)
				if markers < 1 || markers > 2 {
					t.Fatalf("第 %d 句有 %d 个 ※，只允许 1 或 2：%s", index+1, markers, line)
				}
				if markers == 2 {
					doubles++
				}
				slots += markers
			}
			if slots != n {
				t.Fatalf("%d 个数字却有 %d 个 ※", n, slots)
			}
			if doubles < 1 || doubles > 2 {
				t.Fatalf("%d 个数字带了 %d 句双数字，要求 1-2 句", n, doubles)
			}
			if len(plan.Lines) != n-doubles {
				t.Fatalf("句数 %d 与 %d 个数字、%d 句双数字对不上", len(plan.Lines), n, doubles)
			}
		}
	}
}

// 句表每一句都要短到能背：句子一长，模型改写时就会写成剧情。
func TestPromptPlanLinesAreShort(t *testing.T) {
	for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
		for _, line := range planFor(t, n).Lines {
			if runes := RuneLen(line); runes < 10 || runes > 26 {
				t.Fatalf("出现 %d 字的句子，超出 10-26：%s", runes, line)
			}
		}
	}
}

// 同一篇里绝不允许出现两句完全相同的话。
func TestPromptPlanHasNoDuplicateLines(t *testing.T) {
	for round := 0; round < 100; round++ {
		for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
			seen := make(map[string]struct{}, n)
			for _, line := range planFor(t, n).Lines {
				if _, ok := seen[line]; ok {
					t.Fatalf("%d 句出现重复句：%s", n, line)
				}
				seen[line] = struct{}{}
			}
		}
	}
}

// 相邻两句不许是同一个套路：不然读起来就是在同一句上原地复读。
func TestPromptPlanKeepsTwistsApart(t *testing.T) {
	for round := 0; round < 100; round++ {
		for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
			lines := planFor(t, n).Lines
			for index := 1; index < len(lines); index++ {
				prev, current := sentenceShape(lines[index-1]), sentenceShape(lines[index])
				if prev == current {
					t.Fatalf("%d 句第 %d、%d 句同为「%s」套路：%s / %s",
						n, index, index+1, prev, lines[index-1], lines[index])
				}
			}
		}
	}
}

// 一篇里每个数字的梗型都必须不同：两个数字撞同一个梗，机械味立刻就出来了。
func TestPromptPlanKeepsTwistTypesDistinct(t *testing.T) {
	for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
		for round := 0; round < 50; round++ {
			plan := planFor(t, n)
			seen := make(map[byte]struct{}, len(plan.Lines))
			for index := 0; index+2 <= len(plan.Code); index += 2 {
				kind := plan.Code[index]
				if _, ok := seen[kind]; ok {
					t.Fatalf("%d 个数字：梗型 %q 撞了两次，句表 %v", n, kind, plan.Lines)
				}
				seen[kind] = struct{}{}
			}
			if len(seen) != len(plan.Lines) {
				t.Fatalf("梗型数 %d 与句数 %d 不一致", len(seen), len(plan.Lines))
			}
		}
	}
}

// 同一个量词一篇最多两句：三句都在说“岁”，读起来照样是一个套路。
func TestPromptPlanLimitsSameUnit(t *testing.T) {
	unitsOf := make(map[byte]string, len(twistGroups))
	for index, group := range twistGroups {
		unitsOf[codeAlphabet[index]] = group.units
	}
	for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
		for round := 0; round < 50; round++ {
			plan := planFor(t, n)
			count := make(map[string]int, len(twistGroups))
			for index := 0; index+2 <= len(plan.Code); index += 2 {
				count[unitsOf[plan.Code[index]]]++
			}
			for units, times := range count {
				if times > maxUnitsPerStory {
					t.Fatalf("%d 个数字：量词 %q 出现了 %d 次，句表 %v", n, units, times, plan.Lines)
				}
			}
		}
	}
}

// 带“岁”的句子一篇最多两句：整篇都写年龄梗，等于只会这一招。
func TestPromptPlanLimitsAgeLines(t *testing.T) {
	for n := MinDigitsPerStory; n <= MaxDigitsPerStory; n++ {
		for round := 0; round < 50; round++ {
			plan := planFor(t, n)
			age := 0
			for _, line := range plan.Lines {
				if strings.Contains(line, "岁") {
					age++
				}
			}
			if age > maxAgeLines {
				t.Fatalf("%d 个数字：带“岁”的句子有 %d 句，上限 %d：%v", n, age, maxAgeLines, plan.Lines)
			}
		}
	}
}

// 梗库每次下发两条：梗是消耗品，给多了句子就变成梗的容器。
func TestPromptPlanGivesTwoMemes(t *testing.T) {
	plan := planFor(t, 8)
	start := strings.Index(plan.System, "【梗库】")
	end := strings.LastIndex(plan.System, "【句表】")
	if start < 0 || end < start {
		t.Fatalf("提示词缺少梗库段")
	}
	section := plan.System[start:end]
	if count := strings.Count(section, "｜"); count != memePerStory {
		t.Fatalf("梗库给了 %d 条梗，期望 %d", count, memePerStory)
	}
	if !strings.Contains(section, "至少用一条") {
		t.Fatal("梗库段缺少用法要求")
	}
}

// 连抽 200 次，同一串数字也不许给出一模一样的句表。
func TestPromptPlanStaysFresh(t *testing.T) {
	seen := make(map[string]struct{}, 200)
	for round := 0; round < 200; round++ {
		plan := planFor(t, 8)
		key := strings.Join(plan.Lines, "|")
		if _, ok := seen[key]; ok {
			t.Fatalf("第 %d 次抽到与之前完全相同的句表：%s", round, key)
		}
		seen[key] = struct{}{}
	}
}

func TestPromptPlanRejectsInvalidNumbers(t *testing.T) {
	if _, err := BuildPromptPlan([]int{8}, nil); err == nil {
		t.Fatal("数字个数不足时应返回错误")
	}
}
