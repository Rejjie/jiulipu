package services

import (
	"context"
	"fmt"
	"strings"
)

// mockSentences 每句恰好出现一个数字，按输入顺序拼成一篇连续故事，
// 保证“恰好一次、顺序递增、无额外数字、200 字以上”可通过正文校验。
var mockSentences = []string{
	"我早上揣着 %d 块钱出门，楼下早餐摊说这钱只够买走老板的叹气。",
	"我端着叹气去 %d 号窗口退，窗口说叹气概不退换，只能换成排队号码。",
	"我捏着 %d 号纸条蹲在走廊，旁边冒出来个老人问我借火，他手里攥着张彩票。",
	"彩票上的 %d 被雨水泡花了，老人说没事，反正中奖号码是他孙子随手写的。",
	"我陪老人去 %d 楼兑奖，电梯半路改口说今天只负责往上不负责往下。",
	"我们爬楼梯爬到 %d 层，撞见保洁阿姨正拿拖把给消防栓梳头。",
	"消防栓吐出一张 %d 元的发票，抬头写着我小学同桌的名字。",
	"我拿着发票找到 %d 号工位，工位上坐着个正在给仙人掌开会的组长。",
	"组长让我把发票折成 %d 只纸鹤，说这样报销流程能快一点。",
	"我折到 %d 只的时候，纸鹤自己飞起来去财务室排队了。",
}

// mockDroppedSentence 模拟“漏掉数字”的失败场景：不含任何数字。
var mockDroppedSentence = "走廊尽头的灯忽然亮起，管理员把登记簿合上又翻开，谁也没说话。"

// MockGenerator 未配置 DeepSeek key 时的本地生成器，不依赖外部网络。
type MockGenerator struct {
	dropDigits bool
}

// NewMockGenerator 构造 mock 生成器；dropDigits 为真时故意漏掉一个数字，用于验证失败不扣次。
func NewMockGenerator(dropDigits bool) *MockGenerator {
	return &MockGenerator{dropDigits: dropDigits}
}

// Model 返回 mock 标识。
func (g *MockGenerator) Model() string {
	return "mock"
}

// Stream 按固定分片推送，模拟真实流式输出。
func (g *MockGenerator) Stream(ctx context.Context, req StoryRequest, onDelta func(string) error) (string, error) {
	story := g.buildStory(req.Numbers)
	runes := []rune(story)
	const chunkSize = 24
	for start := 0; start < len(runes); start += chunkSize {
		if err := ctx.Err(); err != nil {
			return string(runes[:start]), err
		}
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		if onDelta == nil {
			continue
		}
		if err := onDelta(string(runes[start:end])); err != nil {
			return string(runes[:end]), fmt.Errorf("%w: %v", ErrDeltaWrite, err)
		}
	}
	return story, nil
}

// Generate 返回同一段确定性故事，用于“非流式重试一次”的联调。
func (g *MockGenerator) Generate(_ context.Context, req StoryRequest) (string, error) {
	return g.buildStory(req.Numbers), nil
}

// buildStory 按数字顺序拼接句子；dropDigits 时把中间一句替换成无数字句子。
func (g *MockGenerator) buildStory(numbers []int) string {
	dropIndex := -1
	if g.dropDigits && len(numbers) > 0 {
		dropIndex = len(numbers) / 2
	}

	var b strings.Builder
	for index, number := range numbers {
		if index == dropIndex {
			b.WriteString(mockDroppedSentence)
			continue
		}
		fmt.Fprintf(&b, mockSentences[index%len(mockSentences)], number)
	}
	return b.String()
}
