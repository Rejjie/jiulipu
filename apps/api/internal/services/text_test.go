package services

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRuneLen(t *testing.T) {
	cases := []struct {
		name  string
		story string
		want  int
	}{
		{name: "空串", story: "", want: 0},
		{name: "英文", story: "abc", want: 3},
		{name: "中文", story: "故事", want: 2},
		{name: "中文加数字", story: "故事 233", want: 6},
		{name: "emoji", story: "🙂🙂", want: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RuneLen(tc.story); got != tc.want {
				t.Fatalf("RuneLen(%q) = %d，期望 %d", tc.story, got, tc.want)
			}
		})
	}
}

func TestTruncateTo1500KeepsShortStory(t *testing.T) {
	story := strings.Repeat("故事", 750) // 恰好 1500 字
	if got := TruncateTo1500(story); got != story {
		t.Fatalf("1500 字以内不应截断，实际长度 %d", RuneLen(got))
	}
}

func TestTruncateTo1500StopsAtLastPeriod(t *testing.T) {
	story := strings.Repeat("故事。", 600) // 1800 字
	got := TruncateTo1500(story)

	want := strings.Repeat("故事。", 500)
	if got != want {
		t.Fatalf("应截断到最后一个完整句号，实际长度 %d", RuneLen(got))
	}
	if RuneLen(got) > MaxStoryRunes {
		t.Fatalf("截断后长度 %d 超过上限 %d", RuneLen(got), MaxStoryRunes)
	}
	if !strings.HasSuffix(got, "。") {
		t.Fatal("截断结果必须以句号结尾")
	}
}

func TestTruncateTo1500FallsBackToHardCut(t *testing.T) {
	story := strings.Repeat("故", 1600)
	got := TruncateTo1500(story)

	if want := strings.Repeat("故", MaxStoryRunes); got != want {
		t.Fatalf("无句号时按 rune 硬截断到 %d 字，实际 %d 字", MaxStoryRunes, RuneLen(got))
	}
}

func TestTruncateTo1500CountsRunes(t *testing.T) {
	story := strings.Repeat("🙂", 1600)
	got := TruncateTo1500(story)

	if length := RuneLen(got); length != MaxStoryRunes {
		t.Fatalf("emoji 截断后长度为 %d，期望 %d", length, MaxStoryRunes)
	}
	if !utf8.ValidString(got) {
		t.Fatal("截断结果必须是合法 UTF-8，不能切断字节")
	}
}
