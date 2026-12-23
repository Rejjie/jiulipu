package services

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// buildStory 用 "N 号楼，" 形式把数字串铺成正文，保证 token 之间不会粘连。
func buildStory(skip int, numbers []int) string {
	var sb strings.Builder
	for _, value := range numbers {
		if value == skip {
			continue
		}
		fmt.Fprintf(&sb, "%d 号楼，", value)
	}
	return sb.String()
}

func TestCheckCoverageMissingOneNumber(t *testing.T) {
	story := buildStory(666, digits12)
	coverage, missing := CheckCoverage(story, digits12, 1)

	if want := 11.0 / 12.0; math.Abs(coverage-want) > 1e-9 {
		t.Fatalf("覆盖率为 %v，期望 %v", coverage, want)
	}
	if !slices.Equal(missing, []int{666}) {
		t.Fatalf("缺失数字为 %v，期望 [666]", missing)
	}
	if IsCoverageOK(coverage, 1) {
		t.Fatal("12 个数字缺 1 个必须判失败")
	}
}

func TestCheckCoverageRejectsSubstringMatch(t *testing.T) {
	// 156 不得命中 56：整串等值比对，不做子串匹配。
	numbers := []int{56, 156, 233, 7, 404, 88, 999, 12, 520, 0, 666, 301}
	story := "156 号楼、233 号楼、7 号楼、404 号楼、88 号楼、999 号楼、12 号楼、520 号楼、0 号楼、666 号楼、301 号楼"

	coverage, missing := CheckCoverage(story, numbers, 1)
	if !slices.Equal(missing, []int{56}) {
		t.Fatalf("缺失数字为 %v，期望 [56]", missing)
	}
	if want := 11.0 / 12.0; math.Abs(coverage-want) > 1e-9 {
		t.Fatalf("覆盖率为 %v，期望 %v", coverage, want)
	}
}

func TestCheckCoverageRejectsSplitNumber(t *testing.T) {
	// 1314 被拆成 13 和 14 时必须判定未命中。
	numbers := []int{1314, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888}
	story := "13 号楼和 14 号楼、" + buildStory(1314, numbers[1:])

	coverage, missing := CheckCoverage(story, numbers, 1)
	if !slices.Equal(missing, []int{1314}) {
		t.Fatalf("缺失数字为 %v，期望 [1314]", missing)
	}
	if coverage >= 1 {
		t.Fatalf("拆数字后覆盖率不应为 %v", coverage)
	}
}

func TestCheckCoverageRejectsChineseNumeral(t *testing.T) {
	// 233 写成“二百三十三”不算命中，且必须被中文数字检测捕获。
	story := "二百三十三 号楼、" + buildStory(233, digits12)

	_, missing := CheckCoverage(story, digits12, 1)
	if !slices.Equal(missing, []int{233}) {
		t.Fatalf("缺失数字为 %v，期望 [233]", missing)
	}
	if !ContainsChineseNumeral(story) {
		t.Fatal("中文数字必须被识别")
	}
}

func TestCheckCoverageDedupesDenominator(t *testing.T) {
	// 分母按去重后的个数计算：20 个数字只含 19 个不同值。
	numbers := []int{233, 233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888, 1, 2, 3, 4, 5, 6, 8}

	coverage, missing := CheckCoverage("233 号楼", numbers, 2)
	if want := 1.0 / 19.0; math.Abs(coverage-want) > 1e-9 {
		t.Fatalf("覆盖率为 %v，期望 %v", coverage, want)
	}
	if len(missing) != 18 {
		t.Fatalf("缺失数字个数为 %d，期望 18", len(missing))
	}
}

func TestCheckCoverageRejectsCountMismatch(t *testing.T) {
	coverage, missing := CheckCoverage("233 号楼", digits12[:11], 1)
	if coverage != 0 {
		t.Fatalf("数量与档位不符时覆盖率应为 0，实际 %v", coverage)
	}
	if len(missing) != 11 {
		t.Fatalf("数量与档位不符时应全部视为缺失，实际缺失 %d 个", len(missing))
	}

	if coverage, _ := CheckCoverage("233 号楼", digits12, 4); coverage != 0 {
		t.Fatalf("档位非法时覆盖率应为 0，实际 %v", coverage)
	}
}

func TestFindExtraNumbers(t *testing.T) {
	story := "233 号楼、156 号楼、156 号楼、2333 号楼"
	if got, want := FindExtraNumbers(story, digits12), []int{156, 2333}; !slices.Equal(got, want) {
		t.Fatalf("数字串外数值为 %v，期望 %v", got, want)
	}

	if got := FindExtraNumbers("233 号楼、7 号楼", digits12); len(got) != 0 {
		t.Fatalf("合法正文不应有额外数字，实际 %v", got)
	}
}

func TestContainsChineseNumeral(t *testing.T) {
	cases := []struct {
		name  string
		story string
		want  bool
	}{
		{name: "全阿拉伯数字", story: "233 号楼的 7 层", want: false},
		{name: "中文数字", story: "二百三十三", want: true},
		{name: "一起", story: "大家一起去", want: true},
		{name: "两个", story: "两个箱子", want: true},
		{name: "大写中文数字", story: "壹佰", want: true},
		{name: "空正文", story: "", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ContainsChineseNumeral(tc.story); got != tc.want {
				t.Fatalf("ContainsChineseNumeral(%q) = %v，期望 %v", tc.story, got, tc.want)
			}
		})
	}
}

func TestCoverageThresholdIsFullMark(t *testing.T) {
	// docs/PROMPT_SPEC.md 7.1：所有档位的覆盖率阈值都是 100%。
	for tier := 1; tier <= 3; tier++ {
		if got := CoverageThreshold(tier); got != 1.0 {
			t.Fatalf("档位 %d 的覆盖率阈值为 %v，期望 1.0", tier, got)
		}
	}
	if !IsCoverageOK(1.0, 2) {
		t.Fatal("覆盖率 100% 应通过")
	}
	if IsCoverageOK(0.95, 2) {
		t.Fatal("覆盖率 95% 不应通过")
	}
}
