package services

import (
	"errors"
	"slices"
	"testing"
)

// 测试用数字串，取自 docs/PROMPT_SPEC.md 第 5 节的三条 few-shot。
var (
	digits12 = []int{233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888}
	digits20 = []int{17, 86, 233, 5, 999, 620, 41, 708, 12, 330, 4, 888, 92, 155, 667, 0, 24, 521, 803, 46}
	digits32 = []int{3, 66, 108, 271, 404, 58, 900, 13, 745, 6, 220, 888, 47, 19, 602, 315, 0, 84, 970, 231, 55, 128, 739, 9, 500, 63, 812, 340, 21, 777, 148, 396}
)

func TestTierDigitCount(t *testing.T) {
	cases := []struct {
		name    string
		tier    int
		want    int
		wantErr error
	}{
		{name: "一档", tier: 1, want: 12},
		{name: "二档", tier: 2, want: 20},
		{name: "三档", tier: 3, want: 32},
		{name: "零档非法", tier: 0, wantErr: ErrInvalidTier},
		{name: "四档非法", tier: 4, wantErr: ErrInvalidTier},
		{name: "负档非法", tier: -1, wantErr: ErrInvalidTier},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TierDigitCount(tc.tier)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("TierDigitCount(%d) 返回错误 %v，期望 %v", tc.tier, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("TierDigitCount(%d) = %d，期望 %d", tc.tier, got, tc.want)
			}
		})
	}
}

func TestValidateNumbers(t *testing.T) {
	cases := []struct {
		name    string
		numbers []int
		tier    int
		wantErr error
	}{
		{name: "一档合法", numbers: digits12, tier: 1},
		{name: "边界值 0 与 999 合法", numbers: []int{0, 999, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, tier: 1},
		{name: "二档合法", numbers: digits20, tier: 2},
		{name: "三档合法", numbers: digits32, tier: 3},
		{name: "一档少一个", numbers: digits12[:11], tier: 1, wantErr: ErrDigitsCount},
		{name: "一档多一个", numbers: append(slices.Clone(digits12), 1), tier: 1, wantErr: ErrDigitsCount},
		{name: "跨档数量不匹配", numbers: digits20, tier: 1, wantErr: ErrDigitsCount},
		{name: "负数越界", numbers: append([]int{-1}, digits12[1:]...), tier: 1, wantErr: ErrDigitRange},
		{name: "超过 999", numbers: append([]int{1000}, digits12[1:]...), tier: 1, wantErr: ErrDigitRange},
		{name: "档位非法", numbers: digits12, tier: 9, wantErr: ErrInvalidTier},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateNumbers(tc.numbers, tc.tier)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateNumbers() 返回错误 %v，期望 %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateNumbersAllowsDuplicates(t *testing.T) {
	// 规格允许重复值（占比上限由前端保证），后端只校验数量与范围。
	numbers := []int{233, 233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42}
	if err := ValidateNumbers(numbers, 1); err != nil {
		t.Fatalf("重复值不应被拒绝，实际错误 %v", err)
	}
}
