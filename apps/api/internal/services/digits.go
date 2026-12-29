// Package services 承载纯业务模块：数字校验、提示词拼装、正文校验与文本切分。
// 本包不访问网络、数据库与 Redis，所有函数都可独立单元测试。
package services

import "fmt"

// 数字串长度不固定：每篇的句数就是数字个数，句数由前端随机决定，后端只校验区间。
// 上限不能超过校验里的句数上限，否则句表本身就会被判超长。
const (
	// MinDigitsPerStory 一篇故事最少几个数字。
	MinDigitsPerStory = 7
	// MaxDigitsPerStory 一篇故事最多几个数字。
	MaxDigitsPerStory = 12
)

// 数字取值范围：0 能做出“身上只有零元”这种笑点，四位数留给房号、年份、金额。
const (
	MinDigitValue = 0
	MaxDigitValue = 9999
	// MaxDigitRepeat 同一个数值最多出现几次：允许一次回环复读，再多就成了灌水。
	MaxDigitRepeat = 2
)

var (
	// ErrDigitsCount 数字个数不在区间内。
	ErrDigitsCount = fmt.Errorf("数字个数必须是 %d 到 %d 个", MinDigitsPerStory, MaxDigitsPerStory)
	// ErrDigitsDuplicate 同一个数字出现次数过多。
	ErrDigitsDuplicate = fmt.Errorf("同一个数字最多出现 %d 次", MaxDigitRepeat)
	// ErrDigitRange 数字超出取值范围。
	ErrDigitRange = fmt.Errorf("数字必须是 %d 到 %d 的整数", MinDigitValue, MaxDigitValue)
)

// ValidateNumbers 校验数字串：个数在区间内、取值合法、同一数值不超过两次。
func ValidateNumbers(numbers []int) error {
	if len(numbers) < MinDigitsPerStory || len(numbers) > MaxDigitsPerStory {
		return fmt.Errorf("%w，实际 %d 个", ErrDigitsCount, len(numbers))
	}
	seen := make(map[int]int, len(numbers))
	for i, value := range numbers {
		if value < MinDigitValue || value > MaxDigitValue {
			return fmt.Errorf("%w：第 %d 个是 %d", ErrDigitRange, i+1, value)
		}
		seen[value]++
		if seen[value] > MaxDigitRepeat {
			return fmt.Errorf("%w：第 %d 个是 %d", ErrDigitsDuplicate, i+1, value)
		}
	}
	return nil
}

// DigitsInRange 判断个数是否落在允许区间，供调用方在不关心数值时快速判断。
func DigitsInRange(count int) bool {
	return count >= MinDigitsPerStory && count <= MaxDigitsPerStory
}
