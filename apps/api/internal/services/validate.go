package services

import "strings"

// MinStoryRunes 故事最短字符数，见 docs/PROMPT_SPEC.md 7.1。
const MinStoryRunes = 200

// StoryCheck 一次正文校验的结果，便于失败时记录覆盖率与原因。
type StoryCheck struct {
	Chars          int
	Coverage       float64
	Missing        []int
	Extra          []int
	ChineseNumeral bool
	MetaNarrative  bool
}

// Valid 判断是否满足成功判定：覆盖率 100%、200–1500 字、无数字串外数值、
// 无中文数字、无元叙事。任一条不满足都按 CONTENT_INVALID 处理（不扣次数）。
func (c StoryCheck) Valid() bool {
	return c.Coverage >= 1.0 &&
		c.Chars >= MinStoryRunes &&
		c.Chars <= MaxStoryRunes &&
		len(c.Extra) == 0 &&
		!c.ChineseNumeral &&
		!c.MetaNarrative
}

// CheckStory 按 docs/PROMPT_SPEC.md 7.1 对正文做整体校验。
func CheckStory(story string, numbers []int, tier int) StoryCheck {
	trimmed := strings.TrimSpace(story)
	coverage, missing := CheckCoverage(trimmed, numbers, tier)
	return StoryCheck{
		Chars:          RuneLen(trimmed),
		Coverage:       coverage,
		Missing:        missing,
		Extra:          FindExtraNumbers(trimmed, numbers),
		ChineseNumeral: ContainsChineseNumeral(trimmed),
		MetaNarrative:  ContainsMetaNarrative(trimmed),
	}
}
