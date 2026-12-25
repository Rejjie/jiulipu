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

func TestRepairSingleMissingMarkerFillsQuantifier(t *testing.T) {
	beats := []string{
		"我揣着※块钱去退租。",
		"他说这块地归他管。",
		"我算第※个。",
		"我被划进※层的地下办公室。",
		"牌号是※年前丢的。",
		"殡葬师催我补交※度的体温。",
		"押金还按※年压着。",
	}
	repaired, ok := RepairSingleMissingMarker(beats, len(beats))
	if !ok {
		t.Fatal("只缺一条 beat 的 ※ 时应能补位")
	}
	if repaired[1] != "他说这※块地归他管。" {
		t.Fatalf("补位结果 = %q", repaired[1])
	}
	if CountPlaceholders(JoinBeats(repaired)) != len(beats) {
		t.Fatal("补位后全篇占位符应等于 beat 条数")
	}
}

// 模型漏写 ※ 最常见的原因是那一拍把数字写成了中文，补位要把中文数字原地换成 ※。
func TestRepairSingleMissingMarkerRewritesChineseNumeral(t *testing.T) {
	beats := []string{
		"我揣着※块钱去退租。",
		"验到第二把，屋里所有人都改口了。",
		"我算第※个。",
		"我被划进※层的地下办公室。",
		"牌号是※年前丢的。",
		"殡葬师催我补交※度的体温。",
		"押金还按※年压着。",
	}
	repaired, ok := RepairSingleMissingMarker(beats, len(beats))
	if !ok {
		t.Fatal("中文数字应能换成 ※ 补位")
	}
	if repaired[1] != "验到第※把，屋里所有人都改口了。" {
		t.Fatalf("补位结果 = %q", repaired[1])
	}
}

// 找不到“指示词 + 量词”这种天然落点时宁可判失败，也不补出悬空数字。
func TestRepairSingleMissingMarkerSkipsUnsafeSpot(t *testing.T) {
	beats := []string{"我揣着※块钱去退租。", "他说死过的租客都能报销。", "我算第※个。"}
	if _, ok := RepairSingleMissingMarker(beats, len(beats)); ok {
		t.Fatal("没有可接数字的落点时不应补位")
	}
	two := []string{"他说这块地是他的。", "这房也是那块地。", "我算第※个。"}
	if _, ok := RepairSingleMissingMarker(two, len(two)); ok {
		t.Fatal("缺两条 beat 时不应补位")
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
