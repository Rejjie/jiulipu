package services

import "unicode/utf8"

// MaxStoryRunes 故事正文字符数上限，见 docs/SPEC.md 5。
const MaxStoryRunes = 1500

// RuneLen 按 rune 统计字符数（emoji 与中文均计 1）。
func RuneLen(story string) int {
	return utf8.RuneCountInString(story)
}

// TruncateTo1500 把超长正文截断到 1500 字以内，并尽量停在最后一个完整句号。
// 仅作为纯函数工具使用：docs/PROMPT_SPEC.md 7.2 禁止在生成成功路径上静默截断后返回，
// 超长正文必须如实判失败（CONTENT_INVALID）。
func TruncateTo1500(story string) string {
	runes := []rune(story)
	if len(runes) <= MaxStoryRunes {
		return story
	}
	head := runes[:MaxStoryRunes]
	for i := len(head) - 1; i >= 0; i-- {
		if head[i] == '。' {
			return string(head[:i+1])
		}
	}
	// 全文没有句号时退化为硬截断，保证不超过 1500 字。
	return string(head)
}
