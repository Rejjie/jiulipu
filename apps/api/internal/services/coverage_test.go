package services

import (
	"testing"
)

func TestCheckSequenceExactOnceInOrder(t *testing.T) {
	coverage, missing, issues := CheckSequence(storyWithNumbers(testNumbers), testNumbers)
	if coverage != 1 || len(missing) != 0 || len(issues) != 0 {
		t.Fatalf("coverage=%v missing=%v issues=%v", coverage, missing, issues)
	}
}

func TestCheckSequenceRejectsRepeat(t *testing.T) {
	story := storyWithNumbers(testNumbers) + "我又拿起 8 号单据看了一眼。"
	_, _, issues := CheckSequence(story, testNumbers)
	if len(issues) == 0 {
		t.Fatal("重复数字必须被判定违规")
	}
}

func TestCheckSequenceRejectsMissing(t *testing.T) {
	story := storyWithNumbers(testNumbers[:9])
	coverage, missing, issues := CheckSequence(story, testNumbers)
	if coverage >= 1 || len(missing) == 0 || len(issues) == 0 {
		t.Fatalf("缺数字应判违规：coverage=%v missing=%v issues=%v", coverage, missing, issues)
	}
}

func TestCheckSequenceRejectsWrongOrder(t *testing.T) {
	story := "我拿着56号单据站在楼道里。我拿着8号单据站在楼道里。"
	for _, number := range testNumbers[2:] {
		story += sentenceOf(number)
	}
	_, _, issues := CheckSequence(story, testNumbers)
	if len(issues) == 0 {
		t.Fatal("顺序错乱必须被判定违规")
	}
}

func TestCheckSequenceAllowsAdjacentMerge(t *testing.T) {
	numbers := []int{9, 8, 1, 2, 3, 4, 5, 6, 7, 0}
	story := "我98年出生。" + storyWithNumbers(numbers[2:])
	coverage, missing, issues := CheckSequence(story, numbers)
	if coverage != 1 || len(missing) != 0 || len(issues) != 0 {
		t.Fatalf("合并写法应通过：coverage=%v missing=%v issues=%v", coverage, missing, issues)
	}
}

func TestFindExtraNumbers(t *testing.T) {
	story := storyWithNumbers(testNumbers) + "柜子上贴着 1234 号封条。"
	extra := FindExtraNumbers(story, testNumbers)
	if len(extra) != 1 || extra[0] != 1234 {
		t.Fatalf("额外数字为 %v，期望 [1234]", extra)
	}
	if extra := FindExtraNumbers("我98年出生。", []int{9, 8, 1, 2, 3, 4, 5, 6, 7, 0}); len(extra) != 0 {
		t.Fatalf("相邻合并写法不应算作额外数字：%v", extra)
	}
}
