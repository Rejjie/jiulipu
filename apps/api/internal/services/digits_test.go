package services

import (
	"errors"
	"testing"
)

func TestValidateNumbersAcceptsTenUniqueInRange(t *testing.T) {
	if err := ValidateNumbers(testNumbers); err != nil {
		t.Fatalf("合法数字串不应报错: %v", err)
	}
	if err := ValidateNumbers([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 120}); err != nil {
		t.Fatalf("端点值 1 与 120 应合法: %v", err)
	}
}

func TestValidateNumbersRejectsCount(t *testing.T) {
	if err := ValidateNumbers([]int{1, 2, 3}); !errors.Is(err, ErrDigitsCount) {
		t.Fatalf("数量不足应返回 ErrDigitsCount，实际 %v", err)
	}
}

func TestValidateNumbersRejectsDuplicate(t *testing.T) {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 9}
	if err := ValidateNumbers(numbers); !errors.Is(err, ErrDigitsDuplicate) {
		t.Fatalf("重复数字应返回 ErrDigitsDuplicate，实际 %v", err)
	}
}

func TestValidateNumbersRejectsOutOfRange(t *testing.T) {
	for _, value := range []int{0, 121, -1, 999} {
		numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, value}
		if err := ValidateNumbers(numbers); !errors.Is(err, ErrDigitRange) {
			t.Fatalf("%d 应被判定越界，实际 %v", value, err)
		}
	}
}
