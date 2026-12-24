package services

import "strings"

// MinStoryRunes 故事最短字符数，见 docs/PROMPT_SPEC.md 7.1。
const MinStoryRunes = 200

// StoryCheck 一次正文校验的结果，便于失败时记录覆盖率与原因。
type StoryCheck struct {
	Chars         int
	Coverage      float64
	Missing       []int
	Extra         []int
	MetaNarrative bool
	Issues        []string
}

// Valid 判断是否满足成功判定：每个数字恰好出现一次且顺序正确、200–1500 字、
// 无数字串外数值、无元叙事。中文数量词只由提示词约束，这里不做后验校验。
func (c StoryCheck) Valid() bool {
	return c.Coverage >= 1.0 &&
		c.Chars >= MinStoryRunes &&
		c.Chars <= MaxStoryRunes &&
		len(c.Extra) == 0 &&
		!c.MetaNarrative &&
		len(c.Issues) == 0
}

// CheckStory 按 docs/PROMPT_SPEC.md 7.1 对正文做整体校验。
func CheckStory(story string, numbers []int) StoryCheck {
	trimmed := strings.TrimSpace(story)
	coverage, missing, issues := CheckSequence(trimmed, numbers)
	return StoryCheck{
		Chars:         RuneLen(trimmed),
		Coverage:      coverage,
		Missing:       missing,
		Extra:         FindExtraNumbers(trimmed, numbers),
		MetaNarrative: ContainsMetaNarrative(trimmed),
		Issues:        issues,
	}
}
