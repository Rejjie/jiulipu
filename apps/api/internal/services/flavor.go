package services

import (
	"fmt"
	"strings"
)

// FlavorThreshold 去 AI 味阈值：评分达到该值就触发一次针对性重写。
const FlavorThreshold = 20

// flavorBannedWords 套路词：命中一次扣 10 分，见 docs/PROMPT_SPEC.md 规则 13。
var flavorBannedWords = []string{
	"突然", "忽然", "猛地", "别急", "别慌", "别紧张", "说真的",
	"不得不说", "总之", "说到底", "这一切", "让人意想不到", "简直", "离谱到", "太魔幻了",
}

// flavorFillerWords 万能形容词：命中一次扣 5 分。
var flavorFillerWords = []string{"非常", "特别", "超级", "极其", "完全", "十分", "真的"}

// flavorDocumentPhrases 条款腔：说明书写多了会读成同一套，超过 2 处扣分。
var flavorDocumentPhrases = []string{"第", "备注", "另行通知", "价目表", "免责", "条款", "须知", "守则"}

// FlavorReport 一次去 AI 味体检结果。
type FlavorReport struct {
	Score  int
	Issues []string
}

// Clean 判断是否达到交付标准。
func (r FlavorReport) Clean() bool {
	return r.Score < FlavorThreshold
}

// AnalyzeFlavor 给正文做去 AI 味体检：套路词、万能形容词、条款腔、开头公式、长句与感叹号。
// 只打分不否决——达标与否交给重试，避免把合格正文判死。
func AnalyzeFlavor(story string) FlavorReport {
	report := FlavorReport{Issues: make([]string, 0, 4)}

	for _, word := range flavorBannedWords {
		if strings.Contains(story, word) {
			report.Score += 10
			report.Issues = append(report.Issues, fmt.Sprintf("出现套路词“%s”，换成具体动作或直接删掉", word))
		}
	}

	fillerCount := 0
	for _, word := range flavorFillerWords {
		fillerCount += strings.Count(story, word)
	}
	if fillerCount > 0 {
		report.Score += fillerCount * 5
		report.Issues = append(report.Issues, fmt.Sprintf("出现 %d 个万能形容词，改成可验证的细节", fillerCount))
	}

	documentCount := 0
	for _, word := range flavorDocumentPhrases {
		documentCount += strings.Count(story, word)
	}
	if documentCount > 2 {
		report.Score += 15
		report.Issues = append(report.Issues, fmt.Sprintf("条款腔用了 %d 处，最多保留 2 处，其余换成动作或对话", documentCount))
	}

	// 开头公式：我蹲在/我拎着/我端着/我在——连续出现会形成公式感。
	for _, prefix := range []string{"我蹲在", "我拎着", "我端着", "我站在"} {
		if strings.HasPrefix(strings.TrimSpace(story), prefix) {
			report.Score += 15
			report.Issues = append(report.Issues, "首句用了公式化开头，改成一个不合常理的具体动作")
			break
		}
	}

	if countRune(story, '！') > 1 || countRune(story, '!') > 1 {
		report.Score += 5
		report.Issues = append(report.Issues, "感叹号超过 1 个，全部改成句号")
	}

	if hasLongSentencePair(story) {
		report.Score += 10
		report.Issues = append(report.Issues, "有两句连着超过 45 字，把其中一句拆短")
	}

	return report
}

// countRune 统计某个字符出现次数。
func countRune(story string, target rune) int {
	return strings.Count(story, string(target))
}

// hasLongSentencePair 判断是否出现“连续两句都超过 45 字”。
// 字数政策放宽到每条 beat 26-34 字后，30 字以上的句子是常态，这里只抓真正拖沓的。
func hasLongSentencePair(story string) bool {
	long := 0
	for _, sentence := range splitOnSentenceEnd(story) {
		if RuneLen(sentence) > 45 {
			long++
			if long >= 2 {
				return true
			}
			continue
		}
		long = 0
	}
	return false
}

// splitOnSentenceEnd 按句末标点粗切句。
func splitOnSentenceEnd(story string) []string {
	fields := strings.FieldsFunc(story, func(r rune) bool {
		return r == '。' || r == '！' || r == '？' || r == '!' || r == '?'
	})
	return fields
}
