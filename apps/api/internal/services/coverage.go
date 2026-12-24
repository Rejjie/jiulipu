package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// numberTokenPattern 提取文本中的阿拉伯数字 token，见 docs/数字串生成故事.md。
var numberTokenPattern = regexp.MustCompile(`[0-9]+`)

// bracketedDigitPattern 匹配【】包裹的数字，数字强制叙事要求每个数字都必须这样出现。
var bracketedDigitPattern = regexp.MustCompile(`【([0-9]+)】`)

// numberTokens 返回正文中的全部数字 token，按出现顺序。
func numberTokens(story string) []string {
	return numberTokenPattern.FindAllString(story, -1)
}

// BracketedTokens 按出现顺序返回【】包裹的数字。
func BracketedTokens(story string) []string {
	matches := bracketedDigitPattern.FindAllStringSubmatch(story, -1)
	tokens := make([]string, 0, len(matches))
	for _, match := range matches {
		tokens = append(tokens, match[1])
	}
	return tokens
}

// FindExtraNumbers 返回【】之外出现的阿拉伯数字：正文除包裹数字外不允许任何数字。
func FindExtraNumbers(story string, numbers []int) []int {
	allowed := make(map[string]struct{}, len(numbers))
	for _, value := range numbers {
		allowed[strconv.Itoa(value)] = struct{}{}
	}
	outside := bracketedDigitPattern.ReplaceAllString(story, " ")
	seen := make(map[string]struct{})
	extra := make([]int, 0)
	for _, token := range numberTokens(outside) {
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		value, err := strconv.Atoi(token)
		if err != nil {
			continue
		}
		if _, ok := allowed[token]; !ok {
			extra = append(extra, value)
		}
	}
	return extra
}

// explanationKeywords 解释数字含义或升华说教的关键词，见文档质检器。
var explanationKeywords = []string{"意思是", "代表着", "象征着", "这个数字说明", "升华", "讲道理", "道理就是"}

// ContainsExplanation 判断正文是否出现解释数字含义或升华说教的表达。
func ContainsExplanation(story string) bool {
	for _, keyword := range explanationKeywords {
		if strings.Contains(story, keyword) {
			return true
		}
	}
	return false
}

// coverageOf 计算给定数字的命中比例。
func coverageOf(hit int, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(hit) / float64(total)
}

// issuef 统一格式化校验问题，便于回灌提示词。
func issuef(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
