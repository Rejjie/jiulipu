package services

import (
	"math/bits"
	"strings"
	"unicode"
)

// 查重阈值：两篇正文的汉明距离小于该值，说明措辞几乎一样。
const SimHashDuplicateDistance = 6

// digitPlaceholder 统一表示“这里是一个数字”：骨架里的 ※ 与成品里的数字都归一到这里，
// 同一个梗换个数字也照样认得出来。
const digitPlaceholder = '〇'

// shapeNone 句子里没有带量词的数字时打的标签。
const shapeNone = "无"

// fingerprintUnits 结构标签只认这九个量词——锚点池的句子也只写这九个，
// 骨架与成品才能用同一套规则比较。
var fingerprintUnits = []string{"岁", "块", "万", "号", "只", "瓶", "斤", "年", "次"}

// Fingerprint 一篇正文的结构指纹：整篇措辞用 SimHash 比，
// 每句的套路用量词序列比，首句单独拎出来——用户最先看到的就是这一句。
type Fingerprint struct {
	SimHash uint64
	Shapes  []string
	Opening string
}

// Record 一条历史记录：正文 + 当时下发的句表指纹。
type Record struct {
	Story string
	// Code 句表指纹，每两句一格（组号 + 组内序号），历史数据可能为空。
	Code string
}

// Recent 最近正文的查重资料：成品查措辞，句表查最近哪个梗已经用过了。
type Recent struct {
	fingerprints []Fingerprint
	// usage 每个锚点句式最近被用过几次：句表永远优先挑最少用过的那个。
	usage map[string]int
}

// NewRecent 构造查重资料，records 需按时间倒序传入（第一篇是上一摇）。
func NewRecent(records []Record) *Recent {
	recent := &Recent{
		fingerprints: make([]Fingerprint, 0, len(records)),
		usage:        make(map[string]int, len(records)*4),
	}
	for _, record := range records {
		recent.fingerprints = append(recent.fingerprints, StoryFingerprint(record.Story))
		for index := 0; index+2 <= len(record.Code); index += 2 {
			recent.usage[record.Code[index:index+2]]++
		}
	}
	return recent
}

// NearDuplicate 在新正文里查措辞重复：返回撞车的历史下标（0 是上一篇），没有则返回 -1。
func (r *Recent) NearDuplicate(story string) int {
	if r == nil {
		return -1
	}
	fingerprint := StoryFingerprint(story)
	if fingerprint.SimHash == 0 {
		return -1
	}
	for index, other := range r.fingerprints {
		if other.SimHash == 0 {
			continue
		}
		if HammingDistance(fingerprint.SimHash, other.SimHash) < SimHashDuplicateDistance {
			return index
		}
	}
	return -1
}

// LastOpening 上一篇正文的首句结构标签，没有历史时返回空串。
func (r *Recent) LastOpening() string {
	if r == nil || len(r.fingerprints) == 0 {
		return ""
	}
	return r.fingerprints[0].Opening
}

// StoryFingerprint 从正文算结构指纹。
func StoryFingerprint(story string) Fingerprint {
	sentences := splitSentences(story)
	shapes := make([]string, 0, len(sentences))
	for _, sentence := range sentences {
		shapes = append(shapes, sentenceShape(sentence))
	}
	return Fingerprint{
		SimHash: simHash64(normalizeForSimHash(story)),
		Shapes:  shapes,
		Opening: firstShape(shapes),
	}
}

// HammingDistance 两个 64 位指纹的汉明距离。
func HammingDistance(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

// sentenceShape 给一句话打结构标签：数字后面的量词串起来，一句两数字就是 "岁+岁"。
func sentenceShape(sentence string) string {
	runes := []rune(normalizeForSimHash(sentence))
	units := make([]string, 0, 2)
	for index := 0; index < len(runes); index++ {
		if runes[index] != digitPlaceholder {
			continue
		}
		if unit := unitAt(runes[index+1:]); unit != "" {
			units = append(units, unit)
		}
	}
	if len(units) == 0 {
		return shapeNone
	}
	return strings.Join(units, "+")
}

// unitAt 判断数字后面紧跟的是哪个量词。
func unitAt(rest []rune) string {
	tail := string(rest)
	for _, unit := range fingerprintUnits {
		if strings.HasPrefix(tail, unit) {
			return unit
		}
	}
	return ""
}

// firstShape 首句的结构标签；首句没有带量词的数字就往后找。
func firstShape(shapes []string) string {
	for _, shape := range shapes {
		if shape != shapeNone {
			return shape
		}
	}
	return ""
}

// splitSentences 按中英文句末标点切句，空白句丢掉。
func splitSentences(story string) []string {
	fields := strings.FieldsFunc(story, func(r rune) bool {
		switch r {
		case '。', '！', '？', '!', '?', '；', ';', '\n':
			return true
		}
		return false
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// normalizeForSimHash 只留文字：抹掉标点、把整串数字压成一个占位符，剩下的骨架才可比。
func normalizeForSimHash(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	lastPlaceholder := false
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9', r == '※':
			// 一串数字只留一个占位符：47 和 8000 的区别不该影响“是不是同一个梗”。
			if !lastPlaceholder {
				b.WriteRune(digitPlaceholder)
			}
			lastPlaceholder = true
		case unicode.IsLetter(r):
			b.WriteRune(r)
			lastPlaceholder = false
		default:
			lastPlaceholder = false
		}
	}
	return b.String()
}

// simHash64 用 3-gram 做 64 位 SimHash：整篇措辞越接近，汉明距离越小。
func simHash64(text string) uint64 {
	runes := []rune(text)
	if len(runes) < 3 {
		return 0
	}
	var weights [64]int
	for index := 0; index+3 <= len(runes); index++ {
		hash := fnv64(string(runes[index : index+3]))
		for bit := 0; bit < 64; bit++ {
			if hash&(1<<uint(bit)) != 0 {
				weights[bit]++
			} else {
				weights[bit]--
			}
		}
	}
	var out uint64
	for bit := 0; bit < 64; bit++ {
		if weights[bit] > 0 {
			out |= 1 << uint(bit)
		}
	}
	return out
}

// fnv64 FNV-1a 64 位哈希，够快且分布可用。
func fnv64(text string) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	hash := uint64(offset)
	for _, b := range []byte(text) {
		hash ^= uint64(b)
		hash *= prime
	}
	return hash
}
