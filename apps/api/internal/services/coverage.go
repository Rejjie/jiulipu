package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// numberTokenPattern 提取正文中的阿拉伯数字 token：连续 0-9，整串等值比对，
// 见 docs/数字串生成故事.md 与 docs/PROMPT_SPEC.md 7.1。
var numberTokenPattern = regexp.MustCompile(`[0-9]+`)

// numberTokens 返回正文中的全部数字 token，按出现顺序。
func numberTokens(story string) []string {
	return numberTokenPattern.FindAllString(story, -1)
}

// allowedTokens 允许出现的数字 token：输入项本身，以及相邻两项的合并写法（9 8 → 98）。
func allowedTokens(numbers []int) map[string]struct{} {
	allowed := make(map[string]struct{}, len(numbers)*2)
	for _, value := range numbers {
		allowed[strconv.Itoa(value)] = struct{}{}
	}
	for i := 0; i+1 < len(numbers); i++ {
		allowed[strconv.Itoa(numbers[i])+strconv.Itoa(numbers[i+1])] = struct{}{}
	}
	return allowed
}

// CheckSequence 校验“每个数字恰好出现一次、首次出现顺序严格递增”，支持相邻数字合并。
// 返回覆盖率、缺失数字与违规说明；顺序按贪心消费，合并项视为两项各出现一次。
func CheckSequence(story string, numbers []int) (float64, []int, []string) {
	counts := make([]int, len(numbers))
	next := 0
	for _, token := range numberTokens(story) {
		if next < len(numbers) && token == strconv.Itoa(numbers[next]) {
			counts[next]++
			next++
			continue
		}
		if next+1 < len(numbers) && token == strconv.Itoa(numbers[next])+strconv.Itoa(numbers[next+1]) {
			counts[next]++
			counts[next+1]++
			next += 2
			continue
		}
		for i := 0; i < next; i++ {
			if token == strconv.Itoa(numbers[i]) {
				counts[i]++
				break
			}
		}
	}

	matched := 0
	missing := make([]int, 0, len(numbers))
	issues := make([]string, 0, 2)
	for i, number := range numbers {
		if counts[i] == 0 {
			missing = append(missing, number)
		} else {
			matched++
		}
		if counts[i] > 1 {
			issues = append(issues, fmt.Sprintf("数字 %d 出现 %d 次，应恰好一次", number, counts[i]))
		}
	}
	if next != len(numbers) {
		issues = append(issues, "数字首次出现顺序与输入不一致或存在缺失")
	}

	var coverage float64
	if matched > 0 {
		coverage = float64(matched) / float64(len(numbers))
	}
	return coverage, missing, issues
}

// FindExtraNumbers 返回正文中出现、但不属于输入项或相邻合并写法的数字（去重，按出现顺序）。
func FindExtraNumbers(story string, numbers []int) []int {
	allowed := allowedTokens(numbers)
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
