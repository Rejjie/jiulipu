package services

import (
	"regexp"
	"strconv"
	"strings"
)

// numberTokenPattern 提取正文中的阿拉伯数字 token：连续 0-9，整串等值比对，见 docs/PROMPT_SPEC.md 7.1。
var numberTokenPattern = regexp.MustCompile(`[0-9]+`)

// chineseNumeralChars 中文数字检测字符集，见 docs/PROMPT_SPEC.md 7.1。
const chineseNumeralChars = "一二三四五六七八九十百千万零两半壹贰叁肆伍陆柒捌玖拾佰仟"

// numberTokens 返回正文中的全部数字 token，按出现顺序。
func numberTokens(story string) []string {
	return numberTokenPattern.FindAllString(story, -1)
}

// uniqueNumbers 按首次出现顺序去重。
func uniqueNumbers(numbers []int) []int {
	seen := make(map[int]struct{}, len(numbers))
	unique := make([]int, 0, len(numbers))
	for _, value := range numbers {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}

// CheckCoverage 计算数字覆盖率，并返回未命中的数字（按首次出现顺序，已去重）。
// 命中判定为整串等值：正文里的 156 不会命中数字串中的 56，1314 不会被 13 与 14 拼凑命中。
// 分母为数字串去重后的个数，见 docs/PROMPT_SPEC.md 7.1。
// tier 用于校验数字数量与档位一致，不一致时无法给出可信覆盖率，返回 0 且全部数字视为缺失。
func CheckCoverage(story string, numbers []int, tier int) (float64, []int) {
	unique := uniqueNumbers(numbers)
	want, err := TierDigitCount(tier)
	if err != nil || len(numbers) != want {
		return 0, unique
	}

	tokens := make(map[string]struct{})
	for _, token := range numberTokens(story) {
		tokens[token] = struct{}{}
	}

	matched := 0
	missing := make([]int, 0, len(unique))
	for _, value := range unique {
		if _, ok := tokens[strconv.Itoa(value)]; ok {
			matched++
			continue
		}
		missing = append(missing, value)
	}
	return float64(matched) / float64(len(unique)), missing
}

// CoverageThreshold 返回档位的覆盖率阈值。docs/PROMPT_SPEC.md 7.1 规定所有档位都必须达到 100%。
func CoverageThreshold(tier int) float64 {
	return 1.0
}

// IsCoverageOK 判断覆盖率是否达到该档位阈值。
func IsCoverageOK(coverage float64, tier int) bool {
	return coverage >= CoverageThreshold(tier)
}

// FindExtraNumbers 返回正文中出现、但不在数字串里的数字（去重，按出现顺序）。
// 用于判定“引入数字串外的新数值”这一硬约束违规。
func FindExtraNumbers(story string, numbers []int) []int {
	allowed := make(map[string]struct{}, len(numbers))
	for _, value := range numbers {
		allowed[strconv.Itoa(value)] = struct{}{}
	}

	seen := make(map[string]struct{})
	extra := make([]int, 0)
	for _, token := range numberTokens(story) {
		if _, ok := allowed[token]; ok {
			continue
		}
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		value, err := strconv.Atoi(token)
		if err != nil {
			// 超出 int 范围的超长 token 不会出现在 0–999 的合法输出里，忽略即可。
			continue
		}
		extra = append(extra, value)
	}
	return extra
}

// ContainsChineseNumeral 判断正文是否出现中文数字。
func ContainsChineseNumeral(story string) bool {
	return strings.ContainsAny(story, chineseNumeralChars)
}

// metaNarrativeKeywords 元叙事/自指关键词，见 docs/PROMPT_SPEC.md 7.1，可增不可减。
var metaNarrativeKeywords = []string{"这是一个故事", "故事到此", "作为作者", "以上内容", "本故事"}

// ContainsMetaNarrative 判断正文是否出现元叙事或自指表达。
func ContainsMetaNarrative(story string) bool {
	for _, keyword := range metaNarrativeKeywords {
		if strings.Contains(story, keyword) {
			return true
		}
	}
	return false
}
