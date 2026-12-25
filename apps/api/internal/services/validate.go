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
	// 7 条 beat × 26 字上限约 182 字，加上注入的数字约 200 字，留 40 字缓冲。
	// 超长会稀释“短平快 + 多反转”的节奏，所以这里卡死而不是兜底：20 篇抽检中位 275 字，必须压回区间。
	StoryMaxRunes = 240
	// StoryMinSentences 最少句数：少于 4 句说明被写成了一个超长句，没有节奏。
	StoryMinSentences = 4
	// StoryMaxSentences 最多句数：超过 12 句会退化成短句清单。
	StoryMaxSentences = 12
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
		// 句数只影响节奏，不该让用户看不到故事：只要不是空内容就允许降级采用。
		c.Sentences >= 1 && c.Sentences <= salvageMaxSentences
}

// salvageMaxRunes 降级采用的字数上限：只接受比硬上限多 20 字的“轻微超写”，
// 再长就说明模型没按“每条 26 字”写，宁可让用户重摇也不交付拖沓的正文。
const (
	salvageMaxRunes     = 260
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
	// 每条 beat 必须自带一个 ※：不写 ※ 就只能把数字硬塞到句末，读起来像错字，
	// 所以这里恢复成硬约束，宁可重试一次也不交付悬空数字。
	check.SequenceOK = len(payload.Beats) == len(numbers)
	if !check.SequenceOK {
		check.Issues = append(check.Issues, issuef("beats 有 %d 条，要求恰好 %d 条", len(payload.Beats), len(numbers)))
	}
	for index, beat := range payload.Beats {
		if markers := CountPlaceholders(beat); markers != 1 {
			check.SequenceOK = false
			check.Issues = append(check.Issues, issuef("第 %d 条 beat 有 %d 个 ※，要求恰好 1 个（数字必须落在量词前）", index+1, markers))
		}
	}
	if check.Slots != len(numbers) {
		check.SequenceOK = false
		check.Issues = append(check.Issues, issuef("数字位有 %d 个，要求恰好 %d 个", check.Slots, len(numbers)))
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
