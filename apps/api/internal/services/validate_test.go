package services

import (
	"strings"
	"testing"
)

// validPayload 用 mock 生成器产出一份完全合规的输出，作为校验用例的基线；
// 同时返回句表行数，校验要按它对齐。
func validPayload(t *testing.T) (StoryPayload, int) {
	t.Helper()
	req, lines := planRequest(t, testNumbers)
	payload, err := ParseStoryPayload(NewMockGenerator(false).buildPayload(req))
	if err != nil {
		t.Fatalf("解析 mock payload 失败: %v", err)
	}
	return payload, lines
}

func TestCheckStoryValid(t *testing.T) {
	payload, lines := validPayload(t)
	check := CheckStory(payload, testNumbers, lines)
	if !check.Valid() {
		t.Fatalf("合规输出应通过校验，实际问题: %v，字数 %d", check.Issues, check.Chars)
	}
	if check.Markers != len(testNumbers) {
		t.Fatalf("占位符 = %d，期望 %d", check.Markers, len(testNumbers))
	}
}

// 数字由服务端注入，因此“顺序”“漏写”“重复”不可能出现；这里锁住真正需要守的约束。
func TestCheckStoryRejectsWrongPlaceholderCount(t *testing.T) {
	payload, lines := validPayload(t)
	payload.Beats = payload.Beats[:len(payload.Beats)-1]
	payload.Story = JoinBeats(payload.Beats)
	if check := CheckStory(payload, testNumbers, lines); check.Valid() {
		t.Fatal("占位符少一个时应判定失败")
	}
	if issues := strings.Join(CheckStory(payload, testNumbers, lines).Issues, ";"); !strings.Contains(issues, "※") {
		t.Fatalf("问题描述应指出 ※ 个数不符，实际：%s", issues)
	}
}

// 一句两个数字是句表的招牌写法，模型不许把它拆成两句各一个 ※。
func TestCheckStoryRejectsSplitDoubleLine(t *testing.T) {
	payload, lines := validPayload(t)
	split := make([]string, 0, len(payload.Beats)+1)
	found := false
	for _, beat := range payload.Beats {
		index := strings.Index(beat, "，")
		if CountPlaceholders(beat) != 2 || index < 0 {
			split = append(split, beat)
			continue
		}
		found = true
		split = append(split, beat[:index+len("，")], beat[index+len("，"):])
	}
	if !found {
		t.Skip("这一版句表没有可拆的双数字句")
	}
	payload.Beats = split
	payload.Story = JoinBeats(split)
	if check := CheckStory(payload, testNumbers, lines); check.Valid() {
		t.Fatal("把双数字句拆成两句后应判定失败")
	}
}

func TestCheckStoryRejectsStrayDigits(t *testing.T) {
	payload, lines := validPayload(t)
	payload.Story = payload.Story + " 旁边还有个 500 号窗口。"
	check := CheckStory(payload, testNumbers, lines)
	if check.Valid() {
		t.Fatal("正文出现阿拉伯数字时应判定失败")
	}
	if len(check.Extra) == 0 || check.Extra[0] != 500 {
		t.Fatalf("杂散数字 = %v，期望包含 500", check.Extra)
	}
}

func TestCheckStoryRejectsExplanation(t *testing.T) {
	payload, lines := validPayload(t)
	payload.Story = payload.Story + "这一切都象征着运气。"
	if CheckStory(payload, testNumbers, lines).Valid() {
		t.Fatal("出现解释升华表达应判定失败")
	}
}

// 超长直接判失败：没有任何降级通道，不合格就是不合格。
func TestCheckStoryRejectsOverlongStory(t *testing.T) {
	payload, lines := validPayload(t)
	payload.Beats[len(payload.Beats)-1] += strings.Repeat("他又把喇叭挂在脖子上。", 20)
	payload.Story = JoinBeats(payload.Beats)

	check := CheckStory(payload, testNumbers, lines)
	if check.Valid() {
		t.Fatalf("超长正文应判定失败，实际字数 %d", check.Chars)
	}
}
