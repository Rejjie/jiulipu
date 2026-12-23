package service

import (
	"strings"
	"testing"
	"time"
)

func TestNewPublicID(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		id, err := newPublicID()
		if err != nil {
			t.Fatalf("newPublicID() 返回错误: %v", err)
		}
		if len(id) != publicIDLength {
			t.Fatalf("publicID 长度 = %d，期望 %d", len(id), publicIDLength)
		}
		for _, char := range id {
			if !strings.ContainsRune(base62Alphabet, char) {
				t.Fatalf("publicID 含非 base62 字符: %q", char)
			}
		}
		seen[id] = struct{}{}
	}
	if len(seen) != 100 {
		t.Fatalf("100 次生成出现重复 publicID，去重后 %d 个", len(seen))
	}
}

func TestReservationExpiryCoversNextDay(t *testing.T) {
	// 东八区 23:59 时，预占应至少活到次日 00:05，避免跨日提前失效。
	now := time.Date(2026, 12, 24, 23, 59, 0, 0, UsageLocation)
	if got, want := reservationExpiry(now), 6*time.Minute; got != want {
		t.Fatalf("reservationExpiry() = %v，期望 %v", got, want)
	}
}
