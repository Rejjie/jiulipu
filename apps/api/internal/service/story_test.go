package service

import (
	"strings"
	"testing"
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
