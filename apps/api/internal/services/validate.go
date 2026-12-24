package services

import (
	"strconv"
	"strings"
)

// 正文长度按去掉【】后的可读文本计算，见 docs/数字串生成故事.md 的【长度】180-260字。
const (
	// StoryMinRunes 故事最短字符数。
	StoryMinRunes = 180
	// StoryMaxRunes 故事最长字符数。
	StoryMaxRunes = 260
	// StoryMinSentences 最少句数：少于 4 句说明被写成了一个超长句，没有节奏。
	StoryMinSentences = 4
	// StoryMaxSentences 最多句数：超过 12 句会退化成短句清单。
	StoryMaxSentences = 12
)

// StoryCheck 一次正文校验的结果，便于失败时记录覆盖率与原因。
type StoryCheck struct {
	Chars     int
	Sentences int
	Coverage  float64
	Missing   []int
	Extra     []int
	Issues    []string
}

// Valid 判断是否满足成功判定：数字全部按序用【】包裹且仅一次、180–260 字、4–12 句、
// 无额外数字、无解释升华、收束方式与绑定信息齐全。
func (c StoryCheck) Valid() bool {
	return c.Coverage >= 1.0 &&
		c.Chars >= StoryMinRunes &&
		c.Chars <= StoryMaxRunes &&
		c.Sentences >= StoryMinSentences &&
		c.Sentences <= StoryMaxSentences &&
		len(c.Extra) == 0 &&
		len(c.Issues) == 0
}

// countSentences 按中英文句末标点统计句数。
func countSentences(story string) int {
	return strings.Count(story, "。") + strings.Count(story, "！") +
		strings.Count(story, "？") + strings.Count(story, "!") + strings.Count(story, "?")
}

// CheckStory 按数字强制叙事引擎规则校验模型输出。
func CheckStory(payload StoryPayload, numbers []int, expectedEnding string) StoryCheck {
	raw := strings.TrimSpace(payload.Story)
	stripped := StripDigitMarkers(raw)
	check := StoryCheck{
		Chars:     RuneLen(stripped),
		Sentences: countSentences(stripped),
		Extra:     FindExtraNumbers(raw, numbers),
		Issues:    make([]string, 0, 5),
	}

	tokens := BracketedTokens(raw)
	matched := 0
	missing := make([]int, 0, len(numbers))
	positionIssue := false
	for index, number := range numbers {
		want := strconv.Itoa(number)
		found := false
		for _, token := range tokens {
			if token == want {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, number)
		}
		if index < len(tokens) && tokens[index] == want {
			matched++
		} else {
			positionIssue = true
		}
	}
	check.Missing = missing
	check.Coverage = coverageOf(matched, len(numbers))

	if len(tokens) != len(numbers) {
		check.Issues = append(check.Issues, issuef("【】包裹的数字有 %d 个，要求恰好 %d 个且按输入顺序排列", len(tokens), len(numbers)))
	} else if positionIssue {
		check.Issues = append(check.Issues, "【】包裹的数字顺序或取值与输入不一致")
	}
	if len(missing) > 0 {
		check.Issues = append(check.Issues, issuef("缺少数字 %s，且必须用【】包裹", joinNumbers(missing)))
	}
	if check.Chars < StoryMinRunes || check.Chars > StoryMaxRunes {
		check.Issues = append(check.Issues, issuef("正文 %d 字，要求 %d–%d 字", check.Chars, StoryMinRunes, StoryMaxRunes))
	}
	if check.Sentences < StoryMinSentences || check.Sentences > StoryMaxSentences {
		check.Issues = append(check.Issues, issuef("正文 %d 句，要求 %d–%d 句：用逗号连长句，句子之间必须断句", check.Sentences, StoryMinSentences, StoryMaxSentences))
	}
	if ContainsExplanation(raw) {
		check.Issues = append(check.Issues, "出现解释数字含义或升华说教的表达，必须删除")
	}
	if strings.TrimSpace(payload.EndingType) != expectedEnding {
		check.Issues = append(check.Issues, issuef("ending_type 必须是 %s，实际是 %q", expectedEnding, payload.EndingType))
	}
	check.Issues = append(check.Issues, bindingIssues(payload, numbers)...)
	return check
}

// bindingIssues 校验 digit_bindings 是否覆盖全部数字且动作非空。
func bindingIssues(payload StoryPayload, numbers []int) []string {
	issues := make([]string, 0, 2)
	if len(payload.DigitBindings) != len(numbers) {
		issues = append(issues, issuef("digit_bindings 有 %d 条，要求 %d 条", len(payload.DigitBindings), len(numbers)))
		return issues
	}
	for index, binding := range payload.DigitBindings {
		if index < len(numbers) && binding.Digit != numbers[index] {
			issues = append(issues, issuef("digit_bindings 第 %d 条的数字应为 %d", index+1, numbers[index]))
			break
		}
		if strings.TrimSpace(binding.Action) == "" {
			issues = append(issues, issuef("digit_bindings 中数字 %d 缺少动作描述", binding.Digit))
			break
		}
	}
	return issues
}

// joinNumbers 把数字切片拼成中文顿号分隔的字符串。
func joinNumbers(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, "、")
}
