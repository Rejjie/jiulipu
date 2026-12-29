package service

import (
	"testing"
	"time"
)

func TestClampTrendDays(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{name: "非法值走默认", in: 0, want: DefaultTrendDays},
		{name: "负数走默认", in: -7, want: DefaultTrendDays},
		{name: "正常值原样返回", in: 7, want: 7},
		{name: "超上限被钳制", in: 365, want: MaxTrendDays},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampTrendDays(tc.in); got != tc.want {
				t.Fatalf("clampTrendDays(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestFillTrendPointsPadsMissingDays(t *testing.T) {
	start := time.Date(2026, 12, 27, 0, 0, 0, 0, UsageLocation)
	rows := []dailyStatRow{
		{StatDate: "2026-12-28", Shakes: 9, Generations: 4},
	}

	points := fillTrendPoints(start, 3, rows)
	if len(points) != 3 {
		t.Fatalf("点数 = %d, want 3", len(points))
	}

	want := []TrendPoint{
		{Date: "2026-12-27", Shakes: 0, Generations: 0},
		{Date: "2026-12-28", Shakes: 9, Generations: 4},
		{Date: "2026-12-29", Shakes: 0, Generations: 0},
	}
	for index, point := range points {
		if point != want[index] {
			t.Fatalf("第 %d 个点 = %+v, want %+v", index, point, want[index])
		}
	}
}

func TestFillTrendPointsKeepsAscendingOrder(t *testing.T) {
	start := time.Date(2026, 12, 27, 0, 0, 0, 0, UsageLocation)
	// 查询本身带 ORDER BY，这里验证乱序输入也按日期序列铺开。
	rows := []dailyStatRow{
		{StatDate: "2026-12-29", Shakes: 2, Generations: 1},
		{StatDate: "2026-12-27", Shakes: 5, Generations: 3},
	}

	points := fillTrendPoints(start, 3, rows)
	if points[0].Date != "2026-12-27" || points[0].Shakes != 5 {
		t.Fatalf("首点 = %+v, want 2026-12-27/5", points[0])
	}
	if points[2].Date != "2026-12-29" || points[2].Generations != 1 {
		t.Fatalf("末点 = %+v, want 2026-12-29/1", points[2])
	}
}
