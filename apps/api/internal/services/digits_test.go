package services

import (
	"errors"
	"testing"
)

func TestValidateNumbers(t *testing.T) {
	valid := []int{8, 56, 404, 199, 0, 7, 23, 88, 999, 135}
	if err := ValidateNumbers(valid); err != nil {
		t.Fatalf("合法数字串被拒绝：%v", err)
	}

	cases := []struct {
		name    string
		numbers []int
		want    error
	}{
		{name: "少一个", numbers: valid[:9], want: ErrDigitsCount},
		{name: "多一个", numbers: append(append([]int{}, valid...), 12), want: ErrDigitsCount},
		{name: "重复", numbers: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 9}, want: ErrDigitsDuplicate},
		{name: "负数", numbers: []int{-1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: ErrDigitRange},
		{name: "超过999", numbers: []int{1000, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: ErrDigitRange},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateNumbers(tc.numbers)
			if !errors.Is(err, tc.want) {
				t.Fatalf("校验结果 %v，期望 %v", err, tc.want)
			}
		})
	}
}
