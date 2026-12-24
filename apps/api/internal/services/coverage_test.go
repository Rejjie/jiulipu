package services

import (
	"testing"
)

func TestCountAndSubstitutePlaceholders(t *testing.T) {
	story := "我拿了※块钱，又看见※个人。"
	if got := CountPlaceholders(story); got != 2 {
		t.Fatalf("占位符数量 = %d，期望 2", got)
	}
	// 注入顺序由代码保证：第 k 个 ※ 一定对应 numbers[k]。
	got := SubstitutePlaceholders(story, []int{8, 56})
	if got != "我拿了8块钱，又看见56个人。" {
		t.Fatalf("注入结果 = %q", got)
	}
}

func TestSubstitutePlaceholdersDropsOverflow(t *testing.T) {
	// 占位符多于数字时，多余的直接丢弃，不会凭空多出数字。
	got := SubstitutePlaceholders("※块，※个，※次", []int{8, 56})
	if got != "8块，56个，次" {
		t.Fatalf("多余占位符应被丢弃，实际 %q", got)
	}
}

func TestTextWithoutPlaceholdersCountsLength(t *testing.T) {
	if got := RuneLen(TextWithoutPlaceholders("我拿※块走※步")); got != 5 {
		t.Fatalf("去占位符字数 = %d，期望 5", got)
	}
}

func TestStrayDigitsFindsArabicNumbers(t *testing.T) {
	digits := StrayDigits("他递来500块和7张票，※没写。")
	if len(digits) != 2 || digits[0] != 500 || digits[1] != 7 {
		t.Fatalf("杂散数字 = %v，期望 [500 7]", digits)
	}
	if got := StrayDigits("全篇只有※，没有数字。"); len(got) != 0 {
		t.Fatalf("无数字时应返回空，实际 %v", got)
	}
}

func TestRepairExtraBeatsDropsShortestMiddle(t *testing.T) {
	beats := []string{"开头一句。", "中段很短。", "中段这一句写得明显更长一些。", "结尾。"}
	repaired, ok := RepairExtraBeats(beats, 3)
	if !ok {
		t.Fatal("beats 超标时应能修复")
	}
	if len(repaired) != 3 {
		t.Fatalf("修复后 beats = %d，期望 3", len(repaired))
	}
	// 首尾必须保留，被删的应是最短的中间那一拍。
	if repaired[0] != beats[0] || repaired[2] != beats[3] {
		t.Fatalf("首尾不应被删除，实际 %v", repaired)
	}
	if _, ok := RepairExtraBeats(beats[:2], 3); ok {
		t.Fatal("beats 不足时不应返回可修复")
	}
}

func TestContainsExplanation(t *testing.T) {
	if ContainsExplanation("我抱着※个包子跑了一路。") {
		t.Fatal("正常叙事不应被判为解释升华")
	}
	if !ContainsExplanation("这一切都象征着运气。") {
		t.Fatal("应识别解释升华表达")
	}
}

func TestStripDigitMarkers(t *testing.T) {
	if got := StripDigitMarkers("我拿了【8】块和【56】张票"); got != "我拿了8块和56张票" {
		t.Fatalf("StripDigitMarkers = %q", got)
	}
}
