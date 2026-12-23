package services

import "testing"

func TestAbsurdValue(t *testing.T) {
	cases := []struct {
		name         string
		shakes, gens int
		want         int
	}{
		{name: "全部为零", shakes: 0, gens: 0, want: 0},
		{name: "只摇号", shakes: 6, gens: 0, want: 12},
		{name: "只生成", shakes: 0, gens: 3, want: 15},
		{name: "混合", shakes: 6, gens: 3, want: 27},
		{name: "负数按零处理", shakes: -5, gens: -3, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := AbsurdValue(tc.shakes, tc.gens); got != tc.want {
				t.Fatalf("AbsurdValue(%d,%d) = %d，期望 %d", tc.shakes, tc.gens, got, tc.want)
			}
		})
	}
}

func TestComputeLevel(t *testing.T) {
	cases := []struct {
		name         string
		shakes, gens int
		want         int
	}{
		{name: "下限 L1", shakes: 0, gens: 0, want: LevelOne},
		{name: "L1 上界 29", shakes: 12, gens: 1, want: LevelOne},
		{name: "L2 下界 30", shakes: 15, gens: 0, want: LevelTwo},
		{name: "L2 中段 42", shakes: 6, gens: 6, want: LevelTwo},
		{name: "L2 上界 79", shakes: 2, gens: 15, want: LevelTwo},
		{name: "L3 下界 80", shakes: 0, gens: 16, want: LevelThree},
		{name: "超大值钳制 L3", shakes: 100000, gens: 100000, want: LevelThree},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeLevel(tc.shakes, tc.gens); got != tc.want {
				t.Fatalf("ComputeLevel(%d,%d) = %d，期望 %d", tc.shakes, tc.gens, got, tc.want)
			}
		})
	}
}

func TestComputeLevelBoundaryByAbsurdValue(t *testing.T) {
	// 逐个离谱值验证闭区间边界，避免公式与阈值脱节。
	cases := []struct {
		absurd       int
		shakes, gens int
		want         int
	}{
		{absurd: 29, shakes: 12, gens: 1, want: LevelOne},
		{absurd: 30, shakes: 15, gens: 0, want: LevelTwo},
		{absurd: 79, shakes: 2, gens: 15, want: LevelTwo},
		{absurd: 80, shakes: 0, gens: 16, want: LevelThree},
	}
	for _, tc := range cases {
		if got := AbsurdValue(tc.shakes, tc.gens); got != tc.absurd {
			t.Fatalf("AbsurdValue(%d,%d) = %d，期望 %d", tc.shakes, tc.gens, got, tc.absurd)
		}
		if got := ComputeLevel(tc.shakes, tc.gens); got != tc.want {
			t.Fatalf("离谱值 %d 的等级 = %d，期望 %d", tc.absurd, got, tc.want)
		}
	}
}

func TestLevelName(t *testing.T) {
	cases := []struct {
		level int
		want  string
	}{
		{level: LevelOne, want: "正常荒诞"},
		{level: LevelTwo, want: "开始失控"},
		{level: LevelThree, want: "时空错乱"},
		{level: 0, want: ""},
		{level: 4, want: ""},
	}
	for _, tc := range cases {
		if got := LevelName(tc.level); got != tc.want {
			t.Fatalf("LevelName(%d) = %q，期望 %q", tc.level, got, tc.want)
		}
	}
}

func TestLevelMinAbsurdValue(t *testing.T) {
	cases := map[int]int{LevelOne: 0, LevelTwo: 30, LevelThree: 80}
	for level, want := range cases {
		if got := LevelMinAbsurdValue(level); got != want {
			t.Fatalf("LevelMinAbsurdValue(%d) = %d，期望 %d", level, got, want)
		}
	}
}

func TestStoryTemperature(t *testing.T) {
	cases := map[int]float64{LevelOne: 1.3, LevelTwo: 1.5, LevelThree: 1.7}
	for level, want := range cases {
		if got := StoryTemperature(level); got != want {
			t.Fatalf("StoryTemperature(%d) = %v，期望 %v", level, got, want)
		}
	}
}
