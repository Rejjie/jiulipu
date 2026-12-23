package service

import (
	"testing"
	"time"
)

func TestTodayStringUsesShanghaiDate(t *testing.T) {
	// UTC 2026-12-24T17:30:00Z = 东八区 2026-12-25 01:30，跨日必须按东八区算。
	utcNow := time.Date(2026, 12, 24, 17, 30, 0, 0, time.UTC)
	if got, want := TodayString(utcNow, UsageLocation), "2026-12-25"; got != want {
		t.Fatalf("TodayString() = %q, want %q", got, want)
	}
}

func TestTodayStringBeforeShanghaiMidnight(t *testing.T) {
	// UTC 2026-12-24T15:59:00Z = 东八区 2026-12-24 23:59。
	utcNow := time.Date(2026, 12, 24, 15, 59, 0, 0, time.UTC)
	if got, want := TodayString(utcNow, UsageLocation), "2026-12-24"; got != want {
		t.Fatalf("TodayString() = %q, want %q", got, want)
	}
}

func TestRemaining(t *testing.T) {
	cases := []struct {
		name                     string
		limit, used, reserved    int
		want                     int
	}{
		{name: "初始状态", limit: 5, used: 0, reserved: 0, want: 5},
		{name: "已用两次", limit: 5, used: 2, reserved: 0, want: 3},
		{name: "含预占", limit: 5, used: 2, reserved: 1, want: 2},
		{name: "用超不返回负数", limit: 5, used: 7, reserved: 0, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Remaining(tc.limit, tc.used, tc.reserved); got != tc.want {
				t.Fatalf("Remaining(%d,%d,%d) = %d, want %d", tc.limit, tc.used, tc.reserved, got, tc.want)
			}
		})
	}
}
