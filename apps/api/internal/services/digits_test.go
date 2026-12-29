package services

import (
	"errors"
	"testing"
)

func TestValidateNumbersAcceptsRange(t *testing.T) {
	if err := ValidateNumbers(testNumbers); err != nil {
		t.Fatalf("合法数字串不应报错: %v", err)
	}
	if err := ValidateNumbers([]int{0, 1, 82, 250, 502, 998, 9999}); err != nil {
		t.Fatalf("端点值 0 与 9999 应合法: %v", err)
	}
}

// 长度不再固定：7 到 12 个都要能通过，越界才拒绝。
func TestValidateNumbersAcceptsVariableLength(t *testing.T) {
	for count := MinDigitsPerStory; count <= MaxDigitsPerStory; count++ {
		numbers := make([]int, count)
		for i := range numbers {
			numbers[i] = i * 7 % 9999
		}
		if err := ValidateNumbers(numbers); err != nil {
			t.Fatalf("%d 个数字应合法: %v", count, err)
		}
	}
	if !DigitsInRange(MinDigitsPerStory) || !DigitsInRange(MaxDigitsPerStory) {
		t.Fatal("区间端点应被 DigitsInRange 接受")
	}
}

func TestValidateNumbersRejectsCount(t *testing.T) {
	if err := ValidateNumbers([]int{1, 2, 3}); !errors.Is(err, ErrDigitsCount) {
		t.Fatalf("数量不足应返回 ErrDigitsCount，实际 %v", err)
	}
	tooMany := make([]int, MaxDigitsPerStory+1)
	for i := range tooMany {
		tooMany[i] = i
	}
	if err := ValidateNumbers(tooMany); !errors.Is(err, ErrDigitsCount) {
		t.Fatalf("数量超出应返回 ErrDigitsCount，实际 %v", err)
	}
}

// 允许一次回环复读（同一个数字出现两次），三次就算灌水。
func TestValidateNumbersRepeatLimit(t *testing.T) {
	if err := ValidateNumbers([]int{1, 2, 3, 4, 5, 6, 6}); err != nil {
		t.Fatalf("同一个数字出现两次应允许: %v", err)
	}
	if err := ValidateNumbers([]int{1, 2, 3, 4, 5, 6, 6, 6}); !errors.Is(err, ErrDigitsDuplicate) {
		t.Fatalf("同一个数字出现三次应返回 ErrDigitsDuplicate，实际 %v", err)
	}
}

func TestValidateNumbersRejectsOutOfRange(t *testing.T) {
	for _, value := range []int{-1, 10000, 99999} {
		numbers := []int{1, 2, 3, 4, 5, 6, value}
		if err := ValidateNumbers(numbers); !errors.Is(err, ErrDigitRange) {
			t.Fatalf("%d 应被判定越界，实际 %v", value, err)
		}
	}
}
