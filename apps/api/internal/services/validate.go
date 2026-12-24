package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MinStoryRunes 故事最短字符数，见 docs/PROMPT_SPEC.md 7.1。
const MinStoryRunes = 200

// blankLinePattern 段间空行（允许行内空白），用于按段切分正文。
var blankLinePattern = regexp.MustCompile(`\n[ \t]*\n+`)

// StoryCheck 一次正文校验的结果，便于失败时记录覆盖率与原因。
type StoryCheck struct {
	Chars           int
	Coverage        float64
	Missing         []int
	Extra           []int
	MetaNarrative   bool
	ParagraphCount  int
	ParagraphIssues []string
}

// Valid 判断是否满足成功判定：覆盖率 100%、200–1500 字、无数字串外数值、
// 无元叙事，且段数/每段数字/每段第一人称均符合要求。
// 中文数字与量词只由提示词约束，这里不做后验校验。
func (c StoryCheck) Valid() bool {
	return c.Coverage >= 1.0 &&
		c.Chars >= MinStoryRunes &&
		c.Chars <= MaxStoryRunes &&
		len(c.Extra) == 0 &&
		!c.MetaNarrative &&
		len(c.ParagraphIssues) == 0
}

// CheckStory 按 docs/PROMPT_SPEC.md 7.1 对正文做整体校验。
func CheckStory(story string, numbers []int, tier int) StoryCheck {
	trimmed := strings.TrimSpace(story)
	coverage, missing := CheckCoverage(trimmed, numbers, tier)
	paragraphs := splitParagraphs(trimmed, len(numbers))
	return StoryCheck{
		Chars:           RuneLen(trimmed),
		Coverage:        coverage,
		Missing:         missing,
		Extra:           FindExtraNumbers(trimmed, numbers),
		MetaNarrative:   ContainsMetaNarrative(trimmed),
		ParagraphCount:  len(paragraphs),
		ParagraphIssues: checkParagraphs(paragraphs, numbers),
	}
}

// splitParagraphs 优先按空行切段；段数不匹配时退化为按非空行切段，
// 兼容模型只用换行分段的输出。
func splitParagraphs(story string, want int) []string {
	normalized := strings.ReplaceAll(story, "\r\n", "\n")
	candidates := [][]string{
		nonEmptyParts(blankLinePattern.Split(normalized, -1)),
		nonEmptyParts(strings.Split(normalized, "\n")),
	}
	for _, candidate := range candidates {
		if len(candidate) == want {
			return candidate
		}
	}
	return candidates[0]
}

func nonEmptyParts(parts []string) []string {
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// checkParagraphs 校验段数、每段对应数字与第一人称“我”。
func checkParagraphs(paragraphs []string, numbers []int) []string {
	if len(paragraphs) != len(numbers) {
		return []string{fmt.Sprintf("段数 %d 与数字个数 %d 不一致", len(paragraphs), len(numbers))}
	}

	issues := make([]string, 0, 3)
	for index, paragraph := range paragraphs {
		want := strconv.Itoa(numbers[index])
		matched := false
		for _, token := range numberTokenPattern.FindAllString(paragraph, -1) {
			if token == want {
				matched = true
				break
			}
		}
		if !matched {
			issues = append(issues, fmt.Sprintf("第 %d 段缺少数字 %s", index+1, want))
		}
		if !strings.Contains(paragraph, "我") {
			issues = append(issues, fmt.Sprintf("第 %d 段缺少第一人称", index+1))
		}
	}
	return issues
}
