package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// StorySelfCheck 模型自检结果。
type StorySelfCheck struct {
	Beats         int  `json:"beats"`
	NoDigits      bool `json:"no_digits"`
	NoExplanation bool `json:"no_explanation"`
	EndingOK      bool `json:"ending_ok"`
}

// StoryPayload 数字强制叙事引擎的 JSON 输出信封。
// 正文按 10 个 beats 返回：每条对应一个数字位置，服务端按数组下标注入数字，
// 因此“数字漏写、重复、顺序错”在结构上不可能发生。
type StoryPayload struct {
	Beats      []string       `json:"beats"`
	EndingType string         `json:"ending_type"`
	MemeUsed   []string       `json:"meme_used"`
	SelfCheck  StorySelfCheck `json:"self_check"`
	Error      string         `json:"error"`
	// Story 由 beats 顺序拼接得到，供校验与落库使用。
	Story string `json:"-"`
}

// JoinBeats 按顺序拼接各段正文；每条自带标点，因此直接相连。
func JoinBeats(beats []string) string {
	var b strings.Builder
	for _, beat := range beats {
		b.WriteString(strings.TrimSpace(beat))
	}
	return b.String()
}

// ParseStoryPayload 解析模型返回的 JSON，容忍 Markdown 代码围栏与前后噪声。
func ParseStoryPayload(raw string) (StoryPayload, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start < 0 || end <= start {
		return StoryPayload{}, fmt.Errorf("未找到 JSON 对象")
	}
	var payload StoryPayload
	if err := json.Unmarshal([]byte(trimmed[start:end+1]), &payload); err != nil {
		return StoryPayload{}, fmt.Errorf("解析 JSON 失败: %w", err)
	}
	if payload.Error != "" {
		return StoryPayload{}, fmt.Errorf("模型拒绝生成: %s", payload.Error)
	}
	payload.Story = JoinBeats(payload.Beats)
	if strings.TrimSpace(payload.Story) == "" {
		return StoryPayload{}, fmt.Errorf("beats 为空")
	}
	return payload, nil
}

// ParseBeatRepair 解析单拍重写的返回体，只认 beat 字段。
func ParseBeatRepair(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start < 0 || end <= start {
		return "", fmt.Errorf("未找到 JSON 对象")
	}
	var payload struct {
		Beat string `json:"beat"`
	}
	if err := json.Unmarshal([]byte(trimmed[start:end+1]), &payload); err != nil {
		return "", fmt.Errorf("解析单拍 JSON 失败: %w", err)
	}
	beat := strings.TrimSpace(payload.Beat)
	if beat == "" {
		return "", fmt.Errorf("单拍重写返回空内容")
	}
	return beat, nil
}

// StripDigitMarkers 去掉【】包裹符号，保留数字本身，仅用于兼容历史数据。
func StripDigitMarkers(story string) string {
	replaced := strings.NewReplacer("【", "", "】", "").Replace(story)
	return strings.TrimSpace(replaced)
}

const (
	extractSeekKey = iota
	extractSeekArray
	extractSeekItem
	extractInBeat
)

var jsonBeatsKey = []byte(`"beats"`)

// StoryDeltaExtractor 从流式 JSON 片段中增量提取 beats 数组的字符串内容，
// 逐字输出给前端，保持打字机效果；结构异常时静默停止，由最终 JSON 解析兜底。
type StoryDeltaExtractor struct {
	buf   []byte
	scan  int
	state int
	done  bool
}

// NewStoryDeltaExtractor 构造流式提取器。
func NewStoryDeltaExtractor() *StoryDeltaExtractor {
	return &StoryDeltaExtractor{state: extractSeekKey}
}

// Feed 摄入一段上游增量，返回本次可展示的故事文本（尚未注入数字）。
func (e *StoryDeltaExtractor) Feed(chunk string) string {
	if e.done || chunk == "" {
		return ""
	}
	e.buf = append(e.buf, chunk...)
	var out strings.Builder
	for e.scan < len(e.buf) {
		switch e.state {
		case extractSeekKey:
			index := bytes.Index(e.buf[e.scan:], jsonBeatsKey)
			if index < 0 {
				if remain := len(e.buf) - e.scan; remain > len(jsonBeatsKey) {
					e.scan = len(e.buf) - len(jsonBeatsKey)
				}
				return out.String()
			}
			e.scan += index + len(jsonBeatsKey)
			e.state = extractSeekArray
		case extractSeekArray:
			index := bytes.IndexByte(e.buf[e.scan:], '[')
			if index < 0 {
				e.scan = len(e.buf)
				return out.String()
			}
			e.scan += index + 1
			e.state = extractSeekItem
		case extractSeekItem:
			if e.scan >= len(e.buf) {
				return out.String()
			}
			current := e.buf[e.scan]
			switch current {
			case ' ', '\t', '\n', '\r', ',':
				e.scan++
			case '"':
				e.scan++
				e.state = extractInBeat
			default:
				// 数组已结束或结构异常，停止流式提取。
				e.done = true
				return out.String()
			}
		case extractInBeat:
			if e.scan >= len(e.buf) {
				return out.String()
			}
			current := e.buf[e.scan]
			switch current {
			case '"':
				e.scan++
				e.state = extractSeekItem
			case '\\':
				if e.scan+1 >= len(e.buf) {
					return out.String()
				}
				next := e.buf[e.scan+1]
				if next == 'u' {
					if e.scan+6 > len(e.buf) {
						return out.String()
					}
					r, ok := decodeJSONUnicode(e.buf[e.scan+2 : e.scan+6])
					if !ok {
						e.scan += 6
						continue
					}
					if utf16.IsSurrogate(r) && e.scan+12 <= len(e.buf) &&
						e.buf[e.scan+6] == '\\' && e.buf[e.scan+7] == 'u' {
						if low, ok := decodeJSONUnicode(e.buf[e.scan+8 : e.scan+12]); ok {
							if combined := utf16.DecodeRune(r, low); combined != utf8.RuneError {
								out.WriteRune(combined)
								e.scan += 12
								continue
							}
						}
					}
					out.WriteRune(r)
					e.scan += 6
					continue
				}
				switch next {
				case 'n':
					out.WriteByte('\n')
				case 'r', 't', 'b', 'f':
					// 其他控制转义不改变可读语义，忽略。
				default:
					out.WriteByte(next)
				}
				e.scan += 2
			default:
				size := 1
				if current >= utf8.RuneSelf {
					_, size = utf8.DecodeRune(e.buf[e.scan:])
					if size < 1 {
						size = 1
					}
				}
				out.WriteString(string(e.buf[e.scan : e.scan+size]))
				e.scan += size
			}
		}
	}
	return out.String()
}

// decodeJSONUnicode 解析 4 位十六进制转义。
func decodeJSONUnicode(raw []byte) (rune, bool) {
	if len(raw) < 4 {
		return 0, false
	}
	value, err := strconv.ParseUint(string(raw[:4]), 16, 32)
	if err != nil {
		return 0, false
	}
	return rune(value), true
}
