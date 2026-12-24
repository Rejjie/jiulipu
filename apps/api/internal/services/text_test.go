package services

import "testing"

func TestRuneLen(t *testing.T) {
	cases := []struct {
		name  string
		story string
		want  int
	}{
		{name: "空串", story: "", want: 0},
		{name: "英文", story: "abc", want: 3},
		{name: "中文", story: "故事", want: 2},
		{name: "中文加数字", story: "故事 233", want: 6},
		{name: "emoji", story: "🙂🙂", want: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RuneLen(tc.story); got != tc.want {
				t.Fatalf("RuneLen(%q) = %d，期望 %d", tc.story, got, tc.want)
			}
		})
	}
}
