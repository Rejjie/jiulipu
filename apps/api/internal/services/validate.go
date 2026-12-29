package services

import (
	"strconv"
	"strings"
)

// 正文长度按去掉占位符后的可读文本计算。一句 10-20 字，7 句起、12 句止。
const (
	// StoryMinRunes 故事最短字符数。
	StoryMinRunes = 90
	// StoryMaxRunes 故事最长字符数：12 句 × 20 字，再留注入数字的余量。
	StoryMaxRunes = 320
	// StoryMinSentences 最少句数：少于 4 句说明被写成了一个超长句，没有节奏。
	StoryMinSentences = 4
	// StoryMaxSentences 最多句数：12 句数字再加一句掉线，14 是硬顶。
	StoryMaxSentences = 14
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
	// Slots 数字位总数，决定能注入几个数字。
	Slots int
	// Raw 原始正文，仅在失败日志里截取预览。
	Raw string
	// ExplainOK 单独暴露，便于日志定位是哪一类不合规。
	ExplainOK  bool
	SequenceOK bool
}

// Valid 判断是否满足成功判定：位数等于数字个数、无阿拉伯数字、字数与句数在区间内、
// 无解释升华、收束方式与请求一致。
func (c StoryCheck) Valid() bool {
	return c.SequenceOK &&
		c.Coverage >= 1.0 &&
		c.Chars >= StoryMinRunes &&
		c.Chars <= StoryMaxRunes &&
		c.Sentences >= StoryMinSentences &&
		c.Sentences <= StoryMaxSentences &&
		len(c.Extra) == 0 &&
		c.ExplainOK
}

// countSentences 按中英文句末标点统计句数。
func countSentences(story string) int {
	return strings.Count(story, "。") + strings.Count(story, "！") +
		strings.Count(story, "？") + strings.Count(story, "!") + strings.Count(story, "?")
}

// CheckStory 按数字记忆引擎的规则校验模型输出。
// 数字不在模型手里：它只负责写 ※ 占位符，服务端按顺序注入，
// 因此不存在“漏数字/顺序错/数字重复”，唯一要守的是占位符数量与格式性约束。
// lines 是下发的句表行数：一行配一条 beat，拆句并句都算废稿（双数字句不许拆成两句）。
func CheckStory(payload StoryPayload, numbers []int, lines int) StoryCheck {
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
		ExplainOK: true,
	}
	check.Slots = BeatSlots(payload.Beats)
	check.Coverage = coverageOf(check.Slots, len(numbers))
	// 一条 beat 一张画面，条数上限跟着数字个数走。
	check.SequenceOK = len(payload.Beats) >= 4 && len(payload.Beats) <= MaxDigitsPerStory+2
	if !check.SequenceOK {
		check.Issues = append(check.Issues, issuef("beats 有 %d 条，要求 %d 条（每个数字一条）", len(payload.Beats), len(numbers)))
	}
	if len(payload.Beats) != lines {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("beats 有 %d 条，句表有 %d 行，必须一行一条", len(payload.Beats), lines))
	}
	for index, beat := range payload.Beats {
		// 句表最多给一句两个 ※，多写就是把别的句子的数字抢过来了。
		if markers := CountPlaceholders(beat); markers < 1 || markers > 2 {
			check.SequenceOK = false
			check.Issues = append(check.Issues, issuef("第 %d 条 beat 有 %d 个 ※，要求 1 或 2 个", index+1, markers))
		}
	}
	if check.Slots != len(numbers) {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("数字位有 %d 个，要求 %d 个", check.Slots, len(numbers)))
	}
	if check.Markers != len(numbers) {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("全篇 ※ 有 %d 个，要求 %d 个", check.Markers, len(numbers)))
	}
	if len(check.Extra) > 0 {
		check.Issues = append(check.Issues, issuef("正文出现了阿拉伯数字 %s：数字由系统注入，正文里一个都不许写", joinNumbers(check.Extra)))
	}
	if check.Chars < StoryMinRunes || check.Chars > StoryMaxRunes {
		check.Issues = append(check.Issues, issuef("正文 %d 字，要求 %d–%d 字", check.Chars, StoryMinRunes, StoryMaxRunes))
	}
	if check.Sentences < StoryMinSentences || check.Sentences > StoryMaxSentences {
		check.Issues = append(check.Issues, issuef("正文 %d 句，要求 %d–%d 句", check.Sentences, StoryMinSentences, StoryMaxSentences))
	}
	if ContainsExplanation(raw) {
		check.ExplainOK = false
		check.Issues = append(check.Issues, "出现解释数字含义或升华说教的表达，必须删除")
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
