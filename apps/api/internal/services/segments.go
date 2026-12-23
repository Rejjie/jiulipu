package services

import "strconv"

// Segment 类型取值：普通文本与高亮数字。
const (
	SegmentTypeText   = "text"
	SegmentTypeNumber = "num"
)

// Segment 是故事正文的最小切分单元，前端按 Type 决定是否高亮。
type Segment struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// BuildSegments 用数字 token 的字节区间把正文切成 text / num 交替的片段。
// 只有整串命中数字串的 token 标为 num，数字串外的数字留在 text 里，避免把违规数字高亮成合法命中。
func BuildSegments(story string, numbers []int) []Segment {
	allowed := make(map[string]struct{}, len(numbers))
	for _, value := range numbers {
		allowed[strconv.Itoa(value)] = struct{}{}
	}

	locs := numberTokenPattern.FindAllStringIndex(story, -1)
	segments := make([]Segment, 0, len(locs)*2+1)
	last := 0
	for _, loc := range locs {
		if loc[0] > last {
			segments = append(segments, Segment{Type: SegmentTypeText, Text: story[last:loc[0]]})
		}
		token := story[loc[0]:loc[1]]
		segmentType := SegmentTypeText
		if _, ok := allowed[token]; ok {
			segmentType = SegmentTypeNumber
		}
		segments = append(segments, Segment{Type: segmentType, Text: token})
		last = loc[1]
	}
	if last < len(story) {
		segments = append(segments, Segment{Type: SegmentTypeText, Text: story[last:]})
	}
	return segments
}
