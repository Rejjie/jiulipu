package services

import "unicode/utf8"

// RuneLen 按 rune 统计字符数（emoji 与中文均计 1）。
func RuneLen(story string) int {
	return utf8.RuneCountInString(story)
}
