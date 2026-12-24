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

// StoryBinding 数字与剧情的绑定关系。
type StoryBinding struct {
	Digit  int    `json:"digit"`
	Action string `json:"action"`
}

// StorySelfCheck 模型自检结果。
type StorySelfCheck struct {
	OrderOK         bool `json:"order_ok"`
	OnlyGivenDigits bool `json:"only_given_digits"`
	NoExplanation   bool `json:"no_explanation"`
	EndingOK        bool `json:"ending_ok"`
}

// StoryPayload 数字强制叙事引擎的 JSON 输出信封。
type StoryPayload struct {
	Digits        []int          `json:"digits"`
	Story         string         `json:"story"`
	DigitBindings []StoryBinding `json:"digit_bindings"`
	EndingType    string         `json:"ending_type"`
	MemeUsed      []string       `json:"meme_used"`
	SelfCheck     StorySelfCheck `json:"self_check"`
	Error         string         `json:"error"`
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
	if strings.TrimSpace(payload.Story) == "" {
		return StoryPayload{}, fmt.Errorf("story 为空")
	}
	return payload, nil
}

// StripDigitMarkers 去掉【】包裹符号，保留数字本身，用于展示、落库与分享。
func StripDigitMarkers(story string) string {
	replaced := strings.NewReplacer("【", "", "】", "").Replace(story)
	return strings.TrimSpace(replaced)
}

const (
	extractSeekKey = iota
	extractSeekColon
	extractSeekQuote
	extractInStory
)

var jsonStoryKey = []byte(`"story"`)

// StoryDeltaExtractor 从流式 JSON 片段中增量提取 story 字段并输出可展示文本，
// 保证前端仍能逐字追加，而不是看到半截 JSON。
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

// Feed 摄入一段上游增量，返回本次可展示的故事文本（已去掉【】）。
func (e *StoryDeltaExtractor) Feed(chunk string) string {
	if e.done || chunk == "" {
		return ""
	}
	e.buf = append(e.buf, chunk...)
	var out strings.Builder
	for e.scan < len(e.buf) {
		switch e.state {
		case extractSeekKey:
			index := bytes.Index(e.buf[e.scan:], jsonStoryKey)
			if index < 0 {
				if remain := len(e.buf) - e.scan; remain > len(jsonStoryKey) {
					e.scan = len(e.buf) - len(jsonStoryKey)
				}
				return out.String()
			}
			e.scan += index + len(jsonStoryKey)
			e.state = extractSeekColon
		case extractSeekColon:
			index := bytes.IndexByte(e.buf[e.scan:], ':')
			if index < 0 {
				return out.String()
			}
			e.scan += index + 1
			e.state = extractSeekQuote
		case extractSeekQuote:
			if e.buf[e.scan] == ' ' || e.buf[e.scan] == '\t' || e.buf[e.scan] == '\n' || e.buf[e.scan] == '\r' {
				e.scan++
				continue
			}
			if e.buf[e.scan] != '"' {
				// 结构异常，放弃流式提取，等待最终 JSON 解析兜底。
				e.done = true
				return out.String()
			}
			e.scan++
			e.state = extractInStory
		case extractInStory:
			current := e.buf[e.scan]
			switch current {
			case '"':
				e.done = true
				e.scan++
				return out.String()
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
					// 代理对需要再读一个 \uXXXX。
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
				text := string(e.buf[e.scan : e.scan+size])
				text = strings.NewReplacer("【", "", "】", "").Replace(text)
				out.WriteString(text)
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
