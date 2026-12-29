package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// numberTokenPattern 提取文本中的阿拉伯数字 token。
var numberTokenPattern = regexp.MustCompile(`[0-9]+`)

// PlaceholderMarker 正文里的数字占位符。
// 模型只写 ※，数字由服务端按顺序注入——顺序与“各一次”由结构保证，不依赖模型记住数字串。
const PlaceholderMarker = "※"

// CountPlaceholders 统计正文里的占位符数量。
func CountPlaceholders(story string) int {
	return strings.Count(story, PlaceholderMarker)
}

// SubstitutePlaceholders 把第 k 个占位符替换成 numbers[k]，多余的占位符直接丢弃。
func SubstitutePlaceholders(story string, numbers []int) string {
	var b strings.Builder
	index := 0
	for _, r := range story {
		if string(r) == PlaceholderMarker {
			if index < len(numbers) {
				b.WriteString(strconv.Itoa(numbers[index]))
			}
			index++
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// TextWithoutPlaceholders 去掉占位符，用于字数与句数统计（与注入数字后的可读长度一致）。
func TextWithoutPlaceholders(story string) string {
	return strings.ReplaceAll(story, PlaceholderMarker, "")
}

// StrayDigits 返回正文中出现的阿拉伯数字：模型不允许写数字，出现即违规。
func StrayDigits(story string) []int {
	seen := make(map[string]struct{})
	out := make([]int, 0, 2)
	for _, token := range numberTokenPattern.FindAllString(story, -1) {
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		if value, err := strconv.Atoi(token); err == nil {
			out = append(out, value)
		}
	}
	return out
}

// BeatSlots 统计可注入的数字位数，等于全篇 ※ 的数量。
func BeatSlots(beats []string) int {
	slots := 0
	for _, beat := range beats {
		slots += CountPlaceholders(beat)
	}
	return slots
}

// InsertDigits 按 beat 顺序注入数字：只在 ※ 处落数字，不带 ※ 的拍原样保留。
// 数字与 beat 的对应关系由代码保证，模型写不出“顺序错、重复、漏数字”。
func InsertDigits(beats []string, numbers []int) string {
	var b strings.Builder
	next := 0
	take := func() string {
		if next >= len(numbers) {
			next++
			return ""
		}
		next++
		return strconv.Itoa(numbers[next-1])
	}
	for _, beat := range beats {
		text := strings.TrimSpace(beat)
		if text == "" {
			continue
		}
		if CountPlaceholders(text) == 0 {
			b.WriteString(text)
			continue
		}
		for _, r := range text {
			if string(r) == PlaceholderMarker {
				b.WriteString(take())
				continue
			}
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// explanationKeywords 解释数字含义或升华说教的关键词。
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
	if hit > total {
		hit = total
	}
	return float64(hit) / float64(total)
}

// issuef 统一格式化校验问题。
func issuef(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
