package services

import (
	"strings"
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
	if check.Markers != len(testNumbers) {
		t.Fatalf("占位符 = %d，期望 %d", check.Markers, len(testNumbers))
	}
}

// 数字由服务端注入，因此“顺序”“漏写”“重复”不可能出现；这里锁住真正需要守的约束。
func TestCheckStoryRejectsWrongPlaceholderCount(t *testing.T) {
	payload := validPayload(t)
	payload.Beats = payload.Beats[:len(payload.Beats)-1]
	payload.Story = JoinBeats(payload.Beats)
	if check := CheckStory(payload, testNumbers, storyEndings[0]); check.Valid() {
		t.Fatal("占位符少一个时应判定失败")
	}
	if issues := strings.Join(CheckStory(payload, testNumbers, storyEndings[0]).Issues, ";"); !strings.Contains(issues, "※") {
		t.Fatalf("问题描述应指出 ※ 个数不符，实际：%s", issues)
	}
}

func TestCheckStoryRejectsStrayDigits(t *testing.T) {
	payload := validPayload(t)
	payload.Story = payload.Story + " 旁边还有个 500 号窗口。"
	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatal("正文出现阿拉伯数字时应判定失败")
	}
	if len(check.Extra) == 0 || check.Extra[0] != 500 {
		t.Fatalf("杂散数字 = %v，期望包含 500", check.Extra)
	}
}

func TestCheckStoryRejectsWrongEnding(t *testing.T) {
	payload := validPayload(t)
	if CheckStory(payload, testNumbers, "身份错位").Valid() {
		t.Fatal("ending_type 与请求不一致时应判定失败")
	}
}

func TestCheckStoryRejectsExplanation(t *testing.T) {
	payload := validPayload(t)
	payload.Story = payload.Story + "这一切都象征着运气。"
	if CheckStory(payload, testNumbers, storyEndings[0]).Valid() {
		t.Fatal("出现解释升华表达应判定失败")
	}
}

func TestCheckStorySalvageableWhenOnlyTooLong(t *testing.T) {
	payload := validPayload(t)
	// 把最后一条 beat 补到硬上限之上 10 字：结构完好、只是轻微超写，应允许降级采用。
	base := RuneLen(TextWithoutPlaceholders(payload.Story))
	filler := []rune(strings.Repeat("他又把喇叭挂在脖子上嘴里还念着条文", 12))
	payload.Beats[len(payload.Beats)-1] += string(filler[:StoryMaxRunes+10-base])
	payload.Story = JoinBeats(payload.Beats)

	check := CheckStory(payload, testNumbers, storyEndings[0])
	if check.Valid() {
		t.Fatalf("超长正文不应判定为完全合规，实际字数 %d", check.Chars)
	}
	if !check.Salvageable() {
		t.Fatalf("结构完好、仅超长的正文应可降级采用，实际字数 %d", check.Chars)
	}
}

func TestCheckStoryNotSalvageableWhenMarkerMissing(t *testing.T) {
	payload := validPayload(t)
	payload.Beats = []string{"我早上揣着※块钱出门买早饭，摊主看了我半天。"}
	payload.Story = JoinBeats(payload.Beats)
	if CheckStory(payload, testNumbers, storyEndings[0]).Salvageable() {
		t.Fatal("占位符不足的正文不允许降级采用")
	}
}
