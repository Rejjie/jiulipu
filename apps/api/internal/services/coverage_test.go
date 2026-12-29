package services

import (
	"strings"
	"testing"
)

func TestCountAndSubstitutePlaceholders(t *testing.T) {
	story := "他※岁，欠了※块。"
	if got := CountPlaceholders(story); got != 2 {
		t.Fatalf("占位符数量 = %d", got)
	}
	injected := SubstitutePlaceholders(story, []int{47, 250})
	if injected != "他47岁，欠了250块。" {
		t.Fatalf("注入结果 = %q", injected)
	}
}

func TestSubstitutePlaceholdersDropsOverflow(t *testing.T) {
	if got := SubstitutePlaceholders("他※岁，※块。", []int{47}); got != "他47岁，块。" {
		t.Fatalf("多余占位符应被丢弃，实际 = %q", got)
	}
}

func TestTextWithoutPlaceholdersCountsLength(t *testing.T) {
	if got := TextWithoutPlaceholders("他※岁。"); got != "他岁。" {
		t.Fatalf("去占位符结果 = %q", got)
	}
}

func TestStrayDigitsFindsArabicNumbers(t *testing.T) {
	got := StrayDigits("他47岁，欠了250块，又欠47块。")
	if len(got) != 2 || got[0] != 47 || got[1] != 250 {
		t.Fatalf("阿拉伯数字提取结果 = %v", got)
	}
}

// 一条 beat 一张画面：※ 按 beat 顺序消费，不带 ※ 的句子原样保留。
func TestInsertDigitsFollowsBeatOrder(t *testing.T) {
	beats := []string{"他※岁。", "没人接话。", "欠了※块。"}
	if got := InsertDigits(beats, []int{47, 250}); got != "他47岁。没人接话。欠了250块。" {
		t.Fatalf("注入结果 = %q", got)
	}
}

func TestContainsExplanation(t *testing.T) {
	if !ContainsExplanation("这※个数字代表着他的全部身家。") {
		t.Fatal("解释性表达应被识别")
	}
	if ContainsExplanation("他※岁，还在门口站着。") {
		t.Fatal("正常句子不应被误判")
	}
}

func TestStripDigitMarkers(t *testing.T) {
	if got := StripDigitMarkers("他【47】岁。"); strings.Contains(got, "【") || strings.Contains(got, "】") {
		t.Fatalf("包裹符号未去掉：%q", got)
	}
}
