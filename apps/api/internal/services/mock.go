package services

import (
	"context"
	"fmt"
	"strings"
)

// mock 段落模板：每段都含“我”和占位数字，且刻意避开中文数字字符集（一二三…零两半），
// 保证覆盖率、段数与第一人称结构校验可通过。
var mockParagraphs = []string{
	"我在楼下捡到 %d 号通知单，上面写着我的工位要搬到楼道。",
	"我拿着通知单去 %d 号窗口盖章，对方让我先把表格折成纸飞机。",
	"我把纸飞机放进 %d 号抽屉，抽屉里全是我昨天写废的检讨。",
	"我打开 %d 号柜子找胶带，胶带却自己滚去给保安登记。",
	"我追着胶带跑到 %d 号电梯，电梯说自己今天只走楼梯。",
	"我只好爬楼到 %d 层，发现整层同事都在给打印机喂饼干。",
	"我往打印机里塞了 %d 张纸，它吐出辞职信，签的是我的名字。",
	"我拿着辞职信去 %d 号会议室，椅子正排队等我签字。",
	"我签完字回到 %d 号工位，工位已经被改成自动售货机。",
	"我拍了拍 %d 号售货机，它掉出胸牌，胸牌上写着我的名字。",
	"我戴上胸牌去 %d 号前台报到，前台说我的岗位是给风签名。",
	"我在 %d 号窗口给风签完名，风把我的排班表吹到楼顶。",
	"我爬到楼顶捡排班表，表上多写着：负责给 %d 号云打卡。",
	"我对着 %d 号云打卡成功，整栋楼的灯同时给我鼓掌。",
}

// mockDroppedParagraph 用于模拟“漏掉数字”的失败场景：不含任何数字，也不含第一人称。
var mockDroppedParagraph = "走廊尽头的灯忽然亮起，管理员把登记簿合上又翻开。"

// MockGenerator 未配置 DeepSeek key 时的本地生成器，不依赖外部网络。
type MockGenerator struct {
	dropDigits bool
}

// NewMockGenerator 构造 mock 生成器；dropDigits 为真时故意漏掉部分数字，用于验证失败不扣次。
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

// buildStory 按数字顺序逐段生成，段间空一行；dropDigits 时把中间一段替换成无数字段落。
func (g *MockGenerator) buildStory(numbers []int) string {
	dropIndex := -1
	if g.dropDigits && len(numbers) > 0 {
		dropIndex = len(numbers) / 2
	}

	paragraphs := make([]string, 0, len(numbers))
	for index, number := range numbers {
		if index == dropIndex {
			paragraphs = append(paragraphs, mockDroppedParagraph)
			continue
		}
		paragraphs = append(paragraphs, fmt.Sprintf(mockParagraphs[index%len(mockParagraphs)], number))
	}
	return strings.Join(paragraphs, "\n\n")
}
