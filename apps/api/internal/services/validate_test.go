package services

import (
	"testing"
)

// validPayload 用 mock 生成器产出一份完全合规的输出，作为校验用例的基线。
func validPayload(t *testing.T) StoryPayload {
	t.Helper()
	raw := NewMockGenerator(false).buildPayload(StoryRequest{Numbers: testNumbers, EndingType: storyEndings[0]})
	payload, err := ParseStoryPayload(raw)
	if err != nil {
		t.Fatalf("解析 mock payload 失败: %v", err)
	}
	return payload
}

func TestCheckStoryValid(t *testing.T) {
	check := CheckStory(validPayload(t), testNumbers, storyEndings[0])
	if !check.Valid() {
		t.Fatalf("合规输出应通过校验，实际问题: %v，字数 %d", check.Issues, check.Chars)
	}
	if check.Coverage != 1 {
		t.Fatalf("覆盖率 = %v，期望 1", check.Coverage)
	}
}

func TestCheckStoryRejectsMissingDigit(t *testing.T) {
	payload := validPayload(t)
	payload.Story = "我早上揣着【8】块钱出门买早饭，摊主看了我半天。"
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("缺数字且字数不足时应判定失败")
	}
	if len(check.Missing) == 0 {
		t.Fatal("应记录缺失数字")
	}
}

func TestCheckStoryRejectsRepeatDigit(t *testing.T) {
	payload := validPayload(t)
	payload.Story = payload.Story + " 我又数了一遍【8】块钱。"
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("重复数字应判定失败")
	}
}

func TestCheckStoryRejectsExtraNumbers(t *testing.T) {
	payload := validPayload(t)
	payload.Story = payload.Story + " 旁边还有个 500 号窗口。"
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("【】之外出现数字应判定失败")
	}
	if len(check.Extra) == 0 || check.Extra[0] != 500 {
		t.Fatalf("额外数字 = %v，期望包含 500", check.Extra)
	}
}

func TestCheckStoryRejectsWrongEnding(t *testing.T) {
	payload := validPayload(t)
	check := CheckStory(payload, testNumbers, "身份错位")
	if check.Valid() {
		t.Fatal("ending_type 与请求不一致时应判定失败")
	}
}

func TestCheckStoryRejectsBindingMismatch(t *testing.T) {
	payload := validPayload(t)
	payload.DigitBindings = payload.DigitBindings[:len(payload.DigitBindings)-1]
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("digit_bindings 数量不足应判定失败")
	}
}

func TestCheckStoryRejectsExplanation(t *testing.T) {
	payload := validPayload(t)
	payload.Story = payload.Story + "这一切都象征着运气。"
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("出现解释升华表达应判定失败")
	}
}
