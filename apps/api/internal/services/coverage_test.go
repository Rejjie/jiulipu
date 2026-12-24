package services

import (
	"slices"
	"testing"
)

func TestBracketedTokensKeepsOrder(t *testing.T) {
	story := "我先拿【8】块钱，又看见【56】个人，最后收到【8】块。"
	tokens := BracketedTokens(story)
	if want := []string{"8", "56", "8"}; !slices.Equal(tokens, want) {
		t.Fatalf("BracketedTokens() = %v，期望 %v", tokens, want)
	}
}

func TestFindExtraNumbersIgnoresBracketed(t *testing.T) {
	story := "【8】号窗口有 56 个人，收了我 500 块，又退了【56】块。"
	extra := FindExtraNumbers(story, []int{8, 56})
	if want := []int{500}; !slices.Equal(extra, want) {
		t.Fatalf("FindExtraNumbers() = %v，期望 %v", extra, want)
	}
}

func TestContainsExplanation(t *testing.T) {
	if !ContainsExplanation("这个数字代表着运气。") {
		t.Fatal("应识别解释性表达")
	}
	if ContainsExplanation("我抱着【8】个包子跑了一路。") {
		t.Fatal("正常叙事不应被判定为解释")
	}
}

func TestStripDigitMarkers(t *testing.T) {
	if got := StripDigitMarkers("我拿了【8】块和【56】张票"); got != "我拿了8块和56张票" {
		t.Fatalf("StripDigitMarkers() = %q", got)
	}
}
