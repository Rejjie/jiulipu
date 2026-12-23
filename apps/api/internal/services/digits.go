// Package services 承载纯业务模块：数字校验、等级计算、提示词拼装、覆盖率校验与文本切分。
// 本包不访问网络、数据库与 Redis，所有函数都可独立单元测试。
package services

import (
	"errors"
	"fmt"
)

// 档位与数字数量的固定映射，见 docs/SPEC.md 3.1。
const (
	DigitsPerTierOne   = 12
	DigitsPerTierTwo   = 20
	DigitsPerTierThree = 32
)

// 数字取值范围，见 docs/SPEC.md 3.1。
const (
	MinDigitValue = 0
	MaxDigitValue = 999
)

var (
	// ErrInvalidTier 档位不是 1/2/3。
	ErrInvalidTier = errors.New("档位只能是 1、2、3")
	// ErrDigitsCount 数字数量与档位不匹配。
	ErrDigitsCount = errors.New("数字数量与档位不匹配")
	// ErrDigitRange 数字超出 0–999。
	ErrDigitRange = errors.New("数字必须是 0 到 999 的整数")
)

// TierDigitCount 返回档位要求的数字数量。
func TierDigitCount(tier int) (int, error) {
	switch tier {
	case 1:
		return DigitsPerTierOne, nil
	case 2:
		return DigitsPerTierTwo, nil
	case 3:
		return DigitsPerTierThree, nil
	default:
		return 0, ErrInvalidTier
	}
}

// TierName 返回档位中文名，非法档位返回空串。
func TierName(tier int) string {
	switch tier {
	case 1:
		return "一档"
	case 2:
		return "二档"
	case 3:
		return "三档"
	default:
		return ""
	}
}

// ValidateNumbers 校验数字串：数量必须等于档位要求，取值必须是 0–999 的整数。
func ValidateNumbers(numbers []int, tier int) error {
	want, err := TierDigitCount(tier)
	if err != nil {
		return err
	}
	if len(numbers) != want {
		return fmt.Errorf("%w：档位 %d 需要 %d 个，实际 %d 个", ErrDigitsCount, tier, want, len(numbers))
	}
	for i, value := range numbers {
		if value < MinDigitValue || value > MaxDigitValue {
			return fmt.Errorf("%w：第 %d 个是 %d", ErrDigitRange, i+1, value)
		}
	}
	return nil
}
