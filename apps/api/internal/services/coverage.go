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

// NormalizePayload 在校验前把“数字位写多了”的正文收敛到预期位数：
// 多余的数字位（多写的 ※、多出来的 beat）由代码删掉，只保留文字。
// 这一步把“11 个位”这类高频缺陷变成首版即合格，而不是浪费一次重试。
func NormalizePayload(payload StoryPayload, expected int) StoryPayload {
	beats := make([]string, 0, len(payload.Beats))
	slots := 0
	for _, beat := range payload.Beats {
		if slots >= expected {
			break
		}
		count := CountPlaceholders(beat)
		if count == 0 {
			beats = append(beats, strings.TrimSpace(beat))
			slots++
			continue
		}
		allow := expected - slots
		kept := 0
		var b strings.Builder
		for _, r := range beat {
			if string(r) == PlaceholderMarker {
				kept++
				if kept > allow {
					continue
				}
			}
			b.WriteRune(r)
		}
		beats = append(beats, strings.TrimSpace(b.String()))
		slots += min(kept, allow)
	}
	payload.Beats = beats
	payload.Story = JoinBeats(beats)
	return payload
}

// RepairExtraMarkers 占位符多于预期时，删掉多余的 ※（文字保留、前后合并），
// 找不到多余的就交给重试。
func RepairExtraMarkers(story string, expected int) (string, bool) {
	if CountPlaceholders(story) <= expected {
		return "", false
	}
	var b strings.Builder
	kept := 0
	for _, r := range story {
		if string(r) == PlaceholderMarker {
			kept++
			if kept > expected {
				continue
			}
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String()), true
}

// RepairExtraBeats beats 多于预期时，删掉最短的中间那一拍（保留开头与结尾），
// 这是可以确定性修复的缺陷；少于预期说明漏写，只能重试。
func RepairExtraBeats(beats []string, expected int) ([]string, bool) {
	if len(beats) <= expected {
		return nil, false
	}
	trimmed := make([]string, len(beats))
	copy(trimmed, beats)
	for len(trimmed) > expected {
		shortest := 1
		for index := 2; index < len(trimmed)-1; index++ {
			if RuneLen(trimmed[index]) < RuneLen(trimmed[shortest]) {
				shortest = index
			}
		}
		trimmed = append(trimmed[:shortest], trimmed[shortest+1:]...)
	}
	return trimmed, true
}

// BeatSlots 每条 beat 至少贡献一个数字位：有 ※ 就按 ※ 的数量，没写 ※ 也算一个（数字补在句末）。
// 这样模型只要把 beats 写成 10 条，数字位就一定够 10 个，漏写 ※ 不再是致命错误。
func BeatSlots(beats []string) int {
	slots := 0
	for _, beat := range beats {
		if count := CountPlaceholders(beat); count > 0 {
			slots += count
			continue
		}
		slots++
	}
	return slots
}

// InsertDigits 按 beat 顺序注入数字：写了 ※ 就落在 ※ 处，没写 ※ 就补在句末标点前。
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
			digit := take()
			if digit == "" {
				continue
			}
			// 没写 ※ 的兜底：把数字补在句末标点之前，避免数字悬在句号外面。
			runes := []rune(text)
			cut := len(runes)
			for cut > 0 && strings.ContainsRune("。！？，、；：”’」』）", runes[cut-1]) {
				cut--
			}
			b.WriteString(string(runes[:cut]))
			b.WriteString(digit)
			b.WriteString(string(runes[cut:]))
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
	if hit > total {
		hit = total
	}
	return float64(hit) / float64(total)
}

// issuef 统一格式化校验问题，便于回灌提示词。
func issuef(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
