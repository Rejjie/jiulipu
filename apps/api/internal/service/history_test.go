package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
)

func TestHistoryCursorRoundTrip(t *testing.T) {
	for _, id := range []uint64{1, 42, 9999999} {
		cursor := encodeHistoryCursor(id)
		got, err := parseHistoryCursor(cursor)
		if err != nil {
			t.Fatalf("parseHistoryCursor(%q) 返回错误: %v", cursor, err)
		}
		if got != id {
			t.Fatalf("游标往返后 id = %d, want %d", got, id)
		}
	}
}

func TestParseHistoryCursorEmptyMeansFirstPage(t *testing.T) {
	got, err := parseHistoryCursor("   ")
	if err != nil || got != 0 {
		t.Fatalf("空游标应返回 (0, nil)，实际 (%d, %v)", got, err)
	}
}

func TestParseHistoryCursorRejectsInvalid(t *testing.T) {
	// "MA" 是 base64url 的 "0"，主键不可能为 0；"!!!" 不是合法 base64。
	for _, raw := range []string{"!!!", "MA", "abc"} {
		if _, err := parseHistoryCursor(raw); !errors.Is(err, ErrInvalidCursor) {
			t.Fatalf("parseHistoryCursor(%q) 应返回 ErrInvalidCursor，实际 %v", raw, err)
		}
	}
}

func TestClampHistoryLimit(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{name: "非法值走默认", in: 0, want: DefaultHistoryLimit},
		{name: "负数走默认", in: -3, want: DefaultHistoryLimit},
		{name: "正常值原样返回", in: 10, want: 10},
		{name: "超上限被钳制", in: 500, want: MaxHistoryLimit},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampHistoryLimit(tc.in); got != tc.want {
				t.Fatalf("clampHistoryLimit(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestExcerptOf(t *testing.T) {
	story := strings.Repeat("离", historyExcerptRunes) + "谱"
	if got := excerptOf(story, historyExcerptRunes); len([]rune(got)) != historyExcerptRunes {
		t.Fatalf("摘要长度 = %d, want %d", len([]rune(got)), historyExcerptRunes)
	}
	if got := excerptOf("  短故事  ", historyExcerptRunes); got != "短故事" {
		t.Fatalf("摘要应去掉首尾空白，实际 %q", got)
	}
}

func TestHistoryItemFrom(t *testing.T) {
	story := "那天 233 号楼的电梯在 7 点整停了。"
	createdAt := time.Date(2026, 12, 24, 2, 0, 12, 0, time.UTC)
	row := models.Generation{
		PublicID:    "aB3dK9mQ2xY7abcdefghij",
		Tier:        1,
		DigitCount:  12,
		Digits:      nil,
		Level:       2,
		AbsurdValue: 42,
		Story:       &story,
		Chars:       18,
		CreatedAt:   createdAt,
	}

	item := historyItemFrom(row)
	if item.Digits == nil {
		t.Fatal("digits 为 null 时应回落为空数组")
	}
	if item.LevelName != "开始失控" {
		t.Fatalf("levelName = %q, want 开始失控", item.LevelName)
	}
	if item.CreatedAt != "2026-12-24T10:00:12+08:00" {
		t.Fatalf("createdAt = %q, want 东八区 RFC3339", item.CreatedAt)
	}
	if item.Excerpt != story {
		t.Fatalf("excerpt = %q, want 完整短故事", item.Excerpt)
	}
}

func TestShareTitleAndText(t *testing.T) {
	detail := StoryDetail{
		StoryID:   "aB3dK9mQ2xY7abcdefghij",
		Digits:    []int{233, 7, 404},
		Level:     2,
		LevelName: "开始失控",
		Story:     strings.Repeat("离", shareTextRunes+10),
	}

	if title := shareTitleOf(detail); title != "就离谱 · L2 开始失控" {
		t.Fatalf("shareTitleOf = %q", title)
	}
	text := shareTextOf(detail)
	if !strings.HasPrefix(text, "摇出 3 个数字，得到一段 L2「开始失控」的故事：") {
		t.Fatalf("分享文案前缀不符: %q", text)
	}
	// 摘要按 rune 截断后再拼一个省略号。
	if len([]rune(text)) != len([]rune("摇出 3 个数字，得到一段 L2「开始失控」的故事："))+shareTextRunes+1 {
		t.Fatalf("分享文案长度异常: %d", len([]rune(text)))
	}
}
