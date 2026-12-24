// Package services 承载纯业务模块：数字校验、提示词拼装、正文校验与文本切分。
// 本包不访问网络、数据库与 Redis，所有函数都可独立单元测试。
package services

import (
	"errors"
	"fmt"
)

// DigitsPerStory 每篇故事固定的数字个数，见 docs/PROMPT_SPEC.md。
const DigitsPerStory = 10

// 数字取值范围，与 docs/数字串生成故事.md 的 Agent 调度指令保持一致。
const (
	MinDigitValue = 1
	MaxDigitValue = 120
)

var (
	// ErrDigitsCount 数字数量不是固定值。
	ErrDigitsCount = errors.New("数字数量必须是 10 个")
	// ErrDigitsDuplicate 数字串存在重复项。
	ErrDigitsDuplicate = errors.New("数字不能重复")
	// ErrDigitRange 数字超出 1–120。
	ErrDigitRange = errors.New("数字必须是 1 到 120 的整数")
)

// ValidateNumbers 校验数字串：必须 10 个、取值 1–120 且互不重复。
func ValidateNumbers(numbers []int) error {
	if len(numbers) != DigitsPerStory {
		return fmt.Errorf("%w，实际 %d 个", ErrDigitsCount, len(numbers))
	}
	seen := make(map[int]struct{}, len(numbers))
	for i, value := range numbers {
		if value < MinDigitValue || value > MaxDigitValue {
			return fmt.Errorf("%w：第 %d 个是 %d", ErrDigitRange, i+1, value)
		}
		if _, ok := seen[value]; ok {
			return fmt.Errorf("%w：第 %d 个是 %d", ErrDigitsDuplicate, i+1, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}
