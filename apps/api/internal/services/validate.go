package services

import (
	"strconv"
	"strings"
)

// 正文长度按去掉占位符后的可读文本计算，见 docs/数字串生成故事.md 的【长度】。
const (
	// StoryMinRunes 故事最短字符数。
	StoryMinRunes = 110
	// StoryMaxRunes 故事最长字符数。
	// 关系链骨架靠“关系密度”而不是字数取胜：7 条 × 28 字上限约 196 字，加注入数字约 210 字。
	// 目标 130-180，上限只拦真正拖沓的加长版。
	StoryMaxRunes = 210
	// StoryMinSentences 最少句数：少于 4 句说明被写成了一个超长句，没有节奏。
	StoryMinSentences = 4
	// StoryMaxSentences 最多句数：超过 12 句会退化成短句清单。
	StoryMaxSentences = 9
)

// StoryCheck 一次正文校验的结果，便于失败时记录覆盖率与原因。
type StoryCheck struct {
	Chars     int
	Sentences int
	// Markers 模型写下的占位符数量；顺序不需要校验——数字由服务端按位注入。
	Markers  int
	Coverage float64
	Extra    []int
	Issues   []string
	// BeatCount beats 条数，对应注入的数字个数。
	BeatCount int
	// Slots 数字位总数（每条 beat 至少一个），决定能注入几个数字。
	Slots int
	// Raw 原始正文，仅在失败日志里截取预览，用于定位占位符漏写位置。
	Raw string
	// EndingOK / ExplainOK 单独暴露：占位符与收束都对的正文即便超长也值得降级采用。
	EndingOK   bool
	ExplainOK  bool
	SequenceOK bool
}

// Valid 判断是否满足成功判定：恰好 7 个占位符、无阿拉伯数字、110–240 字、4–12 句、
// 无解释升华、收束方式与请求一致。
func (c StoryCheck) Valid() bool {
	return c.SequenceOK &&
		c.Coverage >= 1.0 &&
		c.Chars >= StoryMinRunes &&
		c.Chars <= StoryMaxRunes &&
		c.Sentences >= StoryMinSentences &&
		c.Sentences <= StoryMaxSentences &&
		len(c.Extra) == 0 &&
		c.EndingOK && c.ExplainOK
}

// Salvageable 判断是否可以在全部尝试失败后降级采用：
// 占位符正好、无阿拉伯数字、收束与解释都合规，只剩字数/句数略微越界。
func (c StoryCheck) Salvageable() bool {
	return c.SequenceOK &&
		c.Coverage >= 1.0 &&
		len(c.Extra) == 0 &&
		c.EndingOK && c.ExplainOK &&
		c.Chars >= StoryMinRunes && c.Chars <= salvageMaxRunes &&
		// 句数是节奏本身：一段 200 字不分句的稿子读不下去，不给降级通道。
		c.Sentences >= StoryMinSentences && c.Sentences <= salvageMaxSentences
}

// salvageMaxRunes 降级采用的字数上限：只接受比硬上限多 20 字的“轻微超写”。
const (
	salvageMaxRunes     = 230
	salvageMaxSentences = 16
)

// Penalty 给一次尝试打分（越小越好），用于在多次重试里挑出最接近合格的那一版。
func (c StoryCheck) Penalty() int {
	penalty := len(c.Extra) * 50
	if !c.SequenceOK {
		penalty += 60
	}
	if !c.EndingOK {
		penalty += 30
	}
	if !c.ExplainOK {
		penalty += 30
	}
	if c.Chars > StoryMaxRunes {
		penalty += 10 + (c.Chars-StoryMaxRunes)/5
	} else if c.Chars < StoryMinRunes {
		penalty += 10 + (StoryMinRunes-c.Chars)/5
	}
	if c.Sentences > StoryMaxSentences {
		penalty += 5 + (c.Sentences - StoryMaxSentences)
	} else if c.Sentences < StoryMinSentences {
		penalty += 5 + (StoryMinSentences - c.Sentences)
	}
	return penalty
}

// countSentences 按中英文句末标点统计句数。
func countSentences(story string) int {
	return strings.Count(story, "。") + strings.Count(story, "！") +
		strings.Count(story, "？") + strings.Count(story, "!") + strings.Count(story, "?")
}

// identityFollowers ※ 后面允许紧跟的身份词：岁数、出生年、分数、名次、次数、金额、人数。
// 紧跟“把/条/级/届/辈/号/层/斤/双”这类物件或编号，说明数字没落在人身上，直接判失败。
var identityFollowers = map[rune]bool{
	'岁': true, '年': true, '分': true, '名': true, '次': true, '块': true, '元': true, '人': true,
}

// badMarkerAnchor 返回 ※ 后面不合法的那几个字；合法时返回空串。
func badMarkerAnchor(beat string) (string, bool) {
	runes := []rune(beat)
	for index, r := range runes {
		if string(r) != PlaceholderMarker {
			continue
		}
		if index+1 >= len(runes) {
			return "句尾", true
		}
		next := runes[index+1]
		if next == '块' {
			// “※块”既可能是钱，也可能是“※块砂糖橘”这种量词；靠本拍有没有钱的语境来区分。
			if !hasMoneyContext(beat) {
				return "块（像量词不像钱）", true
			}
			continue
		}
		if identityFollowers[next] {
			continue
		}
		// “※个人”是人数，允许；“※个塑料袋”是物件，不允许。
		if next == '个' && index+2 < len(runes) && runes[index+2] == '人' {
			continue
		}
		return string(next), true
	}
	return "", false
}

// moneyContexts 判断“※块”是不是在讲钱；“剥了※块砂糖橘”这类量词用法会被拦住。
var moneyContexts = []string{
	"钱", "家当", "工钱", "押金", "房租", "工资", "零钱", "积蓄", "身家", "元", "块儿",
	"红包", "份子", "礼金", "压岁", "钞票", "票子", "零花", "身价", "彩礼",
}

// hasMoneyContext 本拍里是否出现与钱有关的词。
func hasMoneyContext(beat string) bool {
	for _, word := range moneyContexts {
		if strings.Contains(beat, word) {
			return true
		}
	}
	return false
}

// hasComparison 是否有一拍同时带“比”和 ※：这是“数字互算”的最小可判定形式，
// 例如“投给徒弟的※块比房租还多一成”。
func hasComparison(beats []string) bool {
	for _, beat := range beats {
		if strings.Contains(beat, "比") && CountPlaceholders(beat) > 0 {
			return true
		}
	}
	return false
}

// minMarkerBeats 至少要带数字的拍数：7 拍里留 2 拍给动作与台词，其余 5 拍必须落在人身上。
func minMarkerBeats(total int) int {
	if total <= 3 {
		return total
	}
	return total - 3
}

// CheckStory 按数字强制叙事引擎规则校验模型输出。
// 数字不在模型手里：它只负责写 ※ 占位符，服务端按顺序注入，因此不存在“漏数字/顺序错/数字重复”，
// 唯一需要守的是占位符数量与格式性约束。
func CheckStory(payload StoryPayload, numbers []int, expectedEnding string) StoryCheck {
	raw := strings.TrimSpace(payload.Story)
	plain := TextWithoutPlaceholders(raw)
	check := StoryCheck{
		Chars:     RuneLen(plain),
		Sentences: countSentences(plain),
		Markers:   CountPlaceholders(raw),
		BeatCount: len(payload.Beats),
		Extra:     StrayDigits(raw),
		Raw:       raw,
		Issues:    make([]string, 0, 5),
		EndingOK:  true,
		ExplainOK: true,
	}
	// 唯一的结构硬约束是“数字位”总数：每条 beat 至少一个位（※ 或句末补位），
	// 位数够就直接注入，模型不会写错顺序、也不会漏掉数字。
	check.Slots = BeatSlots(payload.Beats)
	check.Coverage = coverageOf(check.Slots, len(numbers))
	// 每条 beat 自带 ※ 或整拍不带数字都可以，但 ※ 总数必须等于数字个数；
	// 不带数字的拍原样保留，绝不把数字硬塞到句末。
	// 每条 beat 恰好 1 个 ※，所以条数必须等于数字个数，“七个数字全用上”是结构性的。
	check.SequenceOK = len(payload.Beats) >= 4 && len(payload.Beats) <= 9
	if !check.SequenceOK {
		check.Issues = append(check.Issues, issuef("beats 有 %d 条，要求恰好 %d 条（每条一个 ※）", len(payload.Beats), len(numbers)))
	}
	// 每条 beat 可以塞 0-3 个 ※：画像那一句常常一次给三个数字（58岁，身高92cm，智商6岁），
	// 收尾那句可能一个都不带。总数由后面的 Markers 校验兜住。
	for index, beat := range payload.Beats {
		if markers := CountPlaceholders(beat); markers > 3 {
			check.SequenceOK = false
			check.Issues = append(check.Issues, issuef("第 %d 条 beat 有 %d 个 ※，要求恰好 1 个", index+1, markers))
		}
	}
	if check.Slots != len(numbers) {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("数字位有 %d 个，要求恰好 %d 个", check.Slots, len(numbers)))
	}
	// 全篇 ※ 总数必须等于数字个数：少了会丢数字，多了会多出数字。
	if check.Markers != len(numbers) {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("全篇 ※ 有 %d 个，要求恰好 %d 个", check.Markers, len(numbers)))
	}
	if len(check.Extra) > 0 {
		check.Issues = append(check.Issues, issuef("正文出现了阿拉伯数字 %s：数字由系统注入，正文里一个都不许写", joinNumbers(check.Extra)))
	}
	if check.Chars < StoryMinRunes || check.Chars > StoryMaxRunes {
		check.Issues = append(check.Issues, issuef("正文 %d 字，要求 %d–%d 字", check.Chars, StoryMinRunes, StoryMaxRunes))
	}
	if check.Sentences < StoryMinSentences || check.Sentences > StoryMaxSentences {
		check.Issues = append(check.Issues, issuef("正文 %d 句，要求 %d–%d 句：用逗号连长句，句子之间必须断句", check.Sentences, StoryMinSentences, StoryMaxSentences))
	}
	if ContainsExplanation(raw) {
		check.ExplainOK = false
		check.Issues = append(check.Issues, "出现解释数字含义或升华说教的表达，必须删除")
	}
	if strings.TrimSpace(payload.EndingType) != expectedEnding {
		check.EndingOK = false
		check.Issues = append(check.Issues, issuef("ending_type 必须是 %s，实际是 %q", expectedEnding, payload.EndingType))
	}
	return check
}

// joinNumbers 把数字切片拼成中文顿号分隔的字符串。
func joinNumbers(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, "、")
}
