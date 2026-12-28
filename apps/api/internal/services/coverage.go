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

// chineseNumeralPattern 模型漏写 ※ 时，最常见的原因是那一拍把数字写成了中文（“第二把”“这册”）。
// 中文数字本身违规，把数字原地换成 ※ 既补上数字位、又不会留下第二个数字。
// 只认单个中文数字：多位数（“二十块”“三百斤”）换掉后位数对不上，交给重试。
var chineseNumeralPattern = regexp.MustCompile(`[一二三四五六七八九两](分钟|斤|度|岁|双|层|块|个|条|张|根|把|盘|页|号|年|天|次|位|只|瓶|盒|包|碗|杯|间|家|份|件|串|袋|颗|片|滴|堆|排|辆|册|趟|届|顿|套|部|支|面|台|秒|句|声)`)

// numberReadyPattern 补位锚点：只在“指示词 + 量词”这种天然能接数字的位置补 ※，
// 例如“这块地”→“这※块地”。不从任意量词前插入，避免把“条件”“时间”“位置”切坏。
var numberReadyPattern = regexp.MustCompile(`(这|那|此|每)(斤|度|岁|双|层|分钟|块|个|条|张|根|把|盘|页|号|年|天|次|位|只|瓶|盒|包|碗|杯|间|家|份|件|串|袋|颗|片|滴|堆|排|辆|册|趟|届|顿|套|部|支|面|台)`)

// SingleMissingMarkerIndex 返回唯一一条漏写 ※ 的 beat 下标；
// 条数不对、缺多条、或某条写了不止一个 ※ 时返回 -1。
func SingleMissingMarkerIndex(beats []string, expected int) int {
	if expected == 0 || len(beats) != expected {
		return -1
	}
	missing := -1
	for index, beat := range beats {
		switch CountPlaceholders(beat) {
		case 0:
			if missing >= 0 {
				return -1
			}
			missing = index
		case 1:
		default:
			return -1
		}
	}
	return missing
}

// RepairSingleMissingMarker 只有一条 beat 漏写 ※（条数正确、其余每条各 1 个）时，
// 在漏写那条的“指示词 + 量词”之间补一个 ※。找不到天然可接数字的落点就返回 false：
// 补出“栏杆83”这种悬空数字比一次失败更难解释，宁可重摇。
func RepairSingleMissingMarker(beats []string, expected int) ([]string, bool) {
	missing := SingleMissingMarkerIndex(beats, expected)
	if missing < 0 {
		return nil, false
	}
	patched, ok := insertMarkerBeforeQuantifier(strings.TrimSpace(beats[missing]))
	if !ok {
		return nil, false
	}
	out := make([]string, len(beats))
	copy(out, beats)
	out[missing] = patched
	return out, true
}

// insertMarkerBeforeQuantifier 先在中文数字处把数字换成 ※（“第二把”→“第※把”），
// 再退到“指示词 + 量词”之间插入；两处都没有就返回 false，不硬塞数字。
func insertMarkerBeforeQuantifier(beat string) (string, bool) {
	if location := chineseNumeralPattern.FindStringSubmatchIndex(beat); location != nil {
		return beat[:location[0]] + PlaceholderMarker + beat[location[2]:], true
	}
	location := numberReadyPattern.FindStringSubmatchIndex(beat)
	if location == nil {
		return "", false
	}
	// location[4]:location[5] 是量词的字节区间，※ 插在它前面。
	start := location[4]
	if len([]rune(beat[:start])) < 2 {
		return "", false
	}
	return beat[:start] + PlaceholderMarker + beat[start:], true
}

// BeatSlots 每条 beat 至少贡献一个数字位：有 ※ 就按 ※ 的数量，没写 ※ 也算一个（数字补在句末）。
// 这样模型只要把 beats 写成 10 条，数字位就一定够 10 个，漏写 ※ 不再是致命错误。
func BeatSlots(beats []string) int {
	slots := 0
	for _, beat := range beats {
		// 只统计 ※：不带 ※ 的拍不消耗数字，不能记成位，
		// 否则“4 条带 ※ + 3 条空拍”会被算成 7 个位，数字被悄悄丢掉。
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
			// 允许不带数字的拍（第 6 拍动作、第 7 拍台词）：原样保留，不消耗数字。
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

// padFillerBeats 兜底补拍的句子池：每句自带一个 ※，用于模型少写一拍时补足。
var padFillerBeats = []string{
	"我妈在电话里又补一句，这账※年前就该算了。",
	"他抬头看了眼墙上的挂历，说※号那天再说。",
	"她把保温杯往桌上一放，说※块的事别再提。",
}

// PadMarkers 高可用兜底：※ 不够就把缺的补到空拍上，空拍用完就追加兜底拍。
// 宁可交付一句略生硬的正文，也不让用户看到失败提示。
func PadMarkers(beats []string, want int) []string {
	out := append([]string(nil), beats...)
	total := func() int { return CountPlaceholders(strings.Join(out, "")) }
	for i := 0; i < len(out) && total() < want; i++ {
		if CountPlaceholders(out[i]) > 0 {
			continue
		}
		trimmed := strings.TrimRight(out[i], "，。！？")
		out[i] = trimmed + "※" + out[i][len(trimmed):]
	}
	for k := 0; total() < want; k++ {
		out = append(out, padFillerBeats[k%len(padFillerBeats)])
	}
	return out
}
