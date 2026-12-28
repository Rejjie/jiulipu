package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// mockSentences 每条 beat 恰好一个 ※ 占位符，拼起来是 180–300 字的故事，
// 与真实引擎一致：数字由服务端注入，mock 只负责写 beats。
var mockSentences = []string{
	"我揣着※块钱出门买早饭，摊主盯着我鞋底的泥看了半天。",
	"他说这点钱只够买一个袋，除非我再补※块。",
	"我只好折回去取钱，路上碰见※岁的老师傅蹲在路边修鞋。",
	"他说自己修了半辈子鞋，最年轻的徒弟今年也※岁了。",
	"我问他一天能修几双，他说顺手的※次，够买两斤肉。",
	"修完鞋我才发现鞋底没了，他说那是※块钱的旧底，本来就要掉。",
	"他翻出个信封，说里面是※块钱，让我替他交给楼下摊主。",
	"我把钱给了摊主，摊主又塞给我一张※个人签过字的欠条。",
	"欠条背面写着：凭此条可换※年免费修鞋，仅限本人。",
	"我把欠条揣兜里，第二天路过，摊子改成了※名开外的彩票站。",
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

// Stream 按固定分片推送 JSON，模拟真实流式输出；服务层会从中增量提取 story。
func (g *MockGenerator) Stream(ctx context.Context, req StoryRequest, onDelta func(string) error) (string, error) {
	payload := g.buildPayload(req)
	runes := []rune(payload)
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
	return payload, nil
}

// Generate 返回同一份确定性 JSON，用于“非流式重试”的联调。
func (g *MockGenerator) Generate(_ context.Context, req StoryRequest) (string, error) {
	return g.buildPayload(req), nil
}

// buildPayload 拼装符合引擎协议的 JSON 输出；dropDigits 时把中间一句替换成无占位符句子。
func (g *MockGenerator) buildPayload(req StoryRequest) string {
	dropIndex := -1
	if g.dropDigits && len(req.Numbers) > 0 {
		dropIndex = len(req.Numbers) / 2
	}

	var beats []string
	for index := range req.Numbers {
		if index == dropIndex {
			// 整条省略，模拟真实的“beats 少一条”失败场景。
			continue
		}
		beats = append(beats, mockSentences[index%len(mockSentences)])
	}

	ending := strings.TrimSpace(req.EndingType)
	if ending == "" {
		ending = storyEndings[0]
	}
	payload := StoryPayload{
		Beats:      beats,
		EndingType: ending,
		MemeUsed:   []string{},
		SelfCheck: StorySelfCheck{
			Beats:         len(beats),
			NoDigits:      true,
			NoExplanation: true,
			EndingOK:      true,
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return `{"error":"mock 序列化失败"}`
	}
	return string(raw)
}
