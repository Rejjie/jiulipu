package services

import (
	"context"
	"fmt"
	"strings"
)

// mock 故事模板。所有模板刻意避开中文数字字符集（一二三…零两半），
// 且除占位数字外不引入任何其他数值，保证覆盖率与硬约束校验可通过。
var (
	mockOpening = "深夜的街区忽然安静下来，风把云推得很低。"

	mockClauses = []string{
		"%d 号楼的灯在风里摇晃，管理员把登记簿合上又翻开。",
		"%d 号窗台积着雨水，路过的影子停下来听广播。",
		"%d 号信箱塞满纸条，纸条上只写着同样的门牌。",
		"%d 号走廊的脚步声忽然停住，墙上的钟跟着晃了晃。",
		"%d 号柜台后面传来叹气声，钥匙在抽屉里自己翻身。",
		"%d 号门口的人群散了又聚，雨伞滴下的水排成小路。",
		"%d 号楼道的感应灯忽明忽暗，风从拐角慢慢绕出来。",
		"%d 号窗外的树叶贴住玻璃，像在等谁点头。",
	}

	mockEnding = "天快亮时，所有声音都回到了原位，只有登记簿还摊在柜台上。"

	// mockDroppedClause 用于模拟“漏掉数字”的失败场景，本身不含任何数字。
	mockDroppedClause = "走廊尽头的灯忽然亮起，管理员把登记簿合上又翻开。"
)

// MockGenerator 未配置 DEEPSEEK_API_KEY 时的本地生成器，不依赖外部网络。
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

func (g *MockGenerator) buildStory(numbers []int) string {
	var builder strings.Builder
	builder.WriteString(mockOpening)
	dropped := false
	for _, number := range numbers {
		if g.dropDigits && !dropped {
			dropped = true
			builder.WriteString(mockDroppedClause)
			continue
		}
		template := mockClauses[number%len(mockClauses)]
		fmt.Fprintf(&builder, template, number)
	}
	builder.WriteString(mockEnding)
	return builder.String()
}
