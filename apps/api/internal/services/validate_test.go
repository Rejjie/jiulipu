package services

import (
	"fmt"
	"strings"
	"testing"
)

// sentenceOf 生成一句只含一个数字、无额外数字的短句。
func sentenceOf(number int) string {
	return fmt.Sprintf("我拿着%d号单据站在楼道里。", number)
}

// storyWithNumbers 按顺序各写一句，再补足 200 字以上的无数字结尾。
func storyWithNumbers(numbers []int) string {
	var b strings.Builder
	for _, number := range numbers {
		b.WriteString(sentenceOf(number))
	}
	b.WriteString(strings.Repeat("他站在窗边看着雨点落在栏杆上，谁也没说话。", 6))
	return b.String()
}

func TestCheckStoryValid(t *testing.T) {
	check := CheckStory(storyWithNumbers(testNumbers), testNumbers)
	if !check.Valid() {
		t.Fatalf("合法故事被判失败：%+v", check)
	}
}

func TestCheckStoryTooShort(t *testing.T) {
	var b strings.Builder
	for _, number := range testNumbers {
		b.WriteString(fmt.Sprintf("%d ", number))
	}
	if CheckStory(b.String(), testNumbers).Valid() {
		t.Fatal("少于 200 字应判失败")
	}
}

func TestCheckStoryRejectsRepeat(t *testing.T) {
	story := storyWithNumbers(testNumbers) + sentenceOf(testNumbers[0])
	if CheckStory(story, testNumbers).Valid() {
		t.Fatal("重复数字应判失败")
	}
}

func TestCheckStoryRejectsExtraNumbers(t *testing.T) {
	story := storyWithNumbers(testNumbers) + "楼下的牌子写着 1234。"
	if CheckStory(story, testNumbers).Valid() {
		t.Fatal("数字串外数值应判失败")
	}
}

func TestCheckStoryRejectsMetaNarrative(t *testing.T) {
	story := storyWithNumbers(testNumbers) + "这是一个故事。"
	if CheckStory(story, testNumbers).Valid() {
		t.Fatal("元叙事应判失败")
	}
}

func TestCheckStoryAllowsAdjacentMerge(t *testing.T) {
	numbers := []int{9, 8, 1, 2, 3, 4, 5, 6, 7, 0}
	story := "我98年出生。" + storyWithNumbers(numbers[2:])
	if check := CheckStory(story, numbers); !check.Valid() {
		t.Fatalf("相邻合并写法应通过：%+v", check)
	}
}
