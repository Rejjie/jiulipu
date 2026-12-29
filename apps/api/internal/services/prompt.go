package services

import (
	"fmt"
	"math/rand"
	"strings"
)

const (
	// StoryLineLafei 拉菲体：一个数字一张独立的怪画面，句与句之间不构成剧情。
	StoryLineLafei = "lafei"
	// StoryTemperature 荒谬靠意外撑起来，比文档略高。
	StoryTemperature = 0.9
	// StoryTopP 保留多样性。
	StoryTopP = 0.95
	// StoryMaxTokens 一句一数字，1600 足够覆盖 12 句。
	StoryMaxTokens = 1600
	// lineAttempts 换槽位的尝试次数：槽位池一打，撞不到才怪。
	lineAttempts = 40
	// planAttempts 首句撞车时最多重抽几次句表。
	planAttempts = 20
)

// StoryParams 一次生成的可调参数，落库用于按参数回溯内容质量。
type StoryParams struct {
	Line        string `json:"line"`
	Ending      string `json:"ending"`
	Seed        string `json:"seed"`
	Twist       string `json:"twist"`
	MemeDensity string `json:"memeDensity"`
	NPC         string `json:"npc"`
	Props       string `json:"props"`
	Opening     string `json:"opening"`
}

// PromptPlan 一次生成的完整提示词：系统提示词、用户消息、下发的句表与句表指纹。
type PromptPlan struct {
	System string
	User   string
	Lines  []string
	// Code 句表指纹：每行两格（梗型 + 句式序号），落库后就是查重要避开的依据。
	Code string
}

// line 句表里的一行：句子本身，以及它出自哪一句锚点句式。
type line struct {
	text string
	code string
}

// codeAlphabet 梗型与句式序号的字符表：一位字符就够。
const codeAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

// anchorCode 句式编码：梗型 + 组内序号各占一位字符。
func anchorCode(group, body int) string {
	return string(codeAlphabet[group]) + string(codeAlphabet[body])
}

// twist 一种梗型。拉菲体只有一个笑点来源：正经身份配离谱数字，两者自相矛盾；
// 但一篇里如果两个数字用同一种梗，机械味立刻出来——所以梗型必须分得够细，
// 并且一篇之内不许重复。
type twist struct {
	id string
	// units 该组句子的量词，相邻两句不许同量词：同量词挨在一起就是复读。
	units string
	// double 该梗型的句子一律带两个 ※：一句里两个数字互相打架，最出效果也最容易写崩。
	double bool
	slots  []string
	bodies []string
}

// subjectPool 人物称呼池，走日常年轻化路线：换个主语，同一句梗就是另一句。
var subjectPool = []string{
	"我室友", "我闺蜜", "我妈", "我同事", "我前任", "我表妹",
	"房东", "楼下便利店老板", "健身教练", "外卖小哥", "我组长", "隔壁工位那位",
}

// labelPool 身份标签池，给同标签互殴用：标签越具体，配上的数字越离谱。
var labelPool = []string{
	"我们实习生", "同届同学", "公司零五后", "健身群里", "宝妈群", "合租室友",
	"同班同学", "部门新人", "相亲群", "闺蜜团", "老家亲戚", "宿舍四人",
}

// rolePool 具体职业池，给身份错位用：职业越确定，跟岁数打架时越好笑。
var rolePool = []string{
	"实习生", "带教老师", "健身房教练", "外卖骑手", "小学老师", "程序员",
	"前台", "保洁阿姨", "夜班保安", "裁缝", "电工", "会计",
}

// twistGroups 十二种梗型。顺序即指纹里的梗型编号，一篇里每种最多出现一次。
var twistGroups = []twist{
	{
		id:    "年龄成长",
		units: "岁",
		slots: subjectPool,
		bodies: []string{
			"%s※岁才上小学，同桌是他孙子。",
			"%s※岁那年考上大学，学校还没建好。",
			"%s※岁去相亲，对方是他小学同桌。",
			"%s※岁开家长会，老师以为他是爷爷。",
			"%s※岁开始学走路，其实早会跑了。",
			"%s※岁上幼儿园，老师是他孙女。",
			"%s今年※岁，还在等幼儿园摇号。",
			"%s※岁第一次进教室，老师喊他家长。",
			"%s※岁学骑车，摔了还顺手扶起孙子。",
		},
	},
	{
		id:    "年龄退休",
		units: "岁",
		slots: subjectPool,
		bodies: []string{
			"%s※岁就办了退休，工龄还没满月。",
			"%s※岁的生日愿望是快点退休。",
			"%s※岁参加老年合唱团，合唱团刚成立。",
			"%s※岁就想退休，单位让他再等等。",
			"%s※岁就领了养老金，还在打零工。",
			"%s※岁去跳广场舞，站的是头一排。",
			"%s※岁那年退休，同事全是新来的。",
			"%s今年※岁，退休金刚够交房租。",
			"%s※岁被人让座，让座的是他儿子。",
			"%s自称※岁，身份证不认。",
			"%s※岁就被人喊奶奶，儿子还在读托班。",
		},
	},
	{
		id:     "同标签互殴",
		units:  "岁岁",
		double: true,
		slots:  labelPool,
		bodies: []string{
			"%s里有的才※岁还在上托班，有的※岁已经退休。",
			"%s里最小的※岁刚会走路，最大的※岁在跳广场舞。",
			"%s里一个※岁等摇号，一个※岁已经住养老院。",
			"都是%s，一个※岁刚断奶，一个※岁当爷爷了。",
			"%s里同届的，一个※岁读小学，一个※岁返聘了。",
			"%s的双胞胎，一个※岁还尿床，一个※岁去相亲。",
			"%s家父子同岁，爸※岁打零工，儿子※岁领养老金。",
			"%s里俩同年退休，一位※岁带娃，一位※岁带重孙。",
			"%s这批人，一个※岁背唐诗，一个※岁背体检单。",
			"%s聚会，来的那位※岁读研，没来的※岁退休了。",
			"%s里两个属龙的，一个※岁长个，一个※岁缩水。",
			"%s同天生的，一个※岁上托班，一个※岁进养老院。",
		},
	},
	{
		id:     "身份错位",
		units:  "岁号",
		double: true,
		slots:  rolePool,
		bodies: []string{
			"※号床躺着位%s，今年才※岁。",
			"※岁的%s来面试，填的岗位是※号。",
			"※岁的%s，工龄※年，单位还没注册。",
			"他请了个%s，※岁，工龄※年。",
			"※岁的%s管着※号仓，仓库比他老。",
			"这位%s※岁，被评上※号劳模。",
			"※岁的%s带徒弟，徒弟排在※号。",
			"新来的%s※岁，工位是※号。",
			"※岁的%s值夜班，管的是※号门。",
			"这位%s※岁，领退休金的窗口是※号。",
			"※岁的%s修电梯，电梯编号※号。",
			"%s※岁，病历上的床号是※号。",
			"※岁的%s来报到，工牌编号是※号。",
			"这位%s※岁，排的床号是※号。",
			"※岁的%s管仓库，库房挂着※号牌。",
			"%s※岁，工龄※年，档案里写着待定。",
			"※岁的%s来体检，体检表编号※号。",
			"这位%s※岁，值班表上排的是※号。",
		},
	},
	{
		id:    "欠借凭证",
		units: "块",
		slots: subjectPool,
		bodies: []string{
			"%s欠了※块，欠条写在别人手上。",
			"%s借出去※块，借条上写着不用还。",
			"%s欠※块房租，中介反过来欠他钱。",
			"%s还了※块，剩下的打了白条。",
			"%s借了※块，还的时候差一大截。",
			"%s讨薪讨回※块，全是硬币。",
			"%s存款※块，取钱时发现是别人的。",
		},
	},
	{
		id:    "消费人情",
		units: "块",
		slots: subjectPool,
		bodies: []string{
			"%s花※块买了个教训，卖家还找他钱。",
			"%s押金交了※块，中介说押金不退。",
			"%s红包里包了※块，红包比钱贵。",
			"%s掏※块请客，账单上只有白开水。",
			"%s月薪※块，扣完还剩个工牌。",
			"%s中奖※块，领奖点早拆了。",
			"%s攒了※块，说要给狗办婚礼。",
			"%s随礼随了※块，酒席没他的座。",
			"%s工资※块，年终奖是张贺卡。",
			"%s赔了※块，赔的是一句道歉。",
			"%s卖废品卖了※块，收废品的倒贴车费。",
		},
	},
	{
		id:    "动物成群",
		units: "只",
		slots: subjectPool,
		bodies: []string{
			"%s养了※只鹅，鹅负责收礼金。",
			"%s买了※只猫，猫嫌他家小。",
			"%s领养※只流浪猫，猫把他领养了。",
			"%s养※只鸭，鸭子每天排队上班。",
			"%s买※只乌龟，乌龟爬得比他快。",
			"%s家※只猪挤阳台，物业说不合规。",
			"%s买※只鸡，鸡每天叫他起床。",
			"%s养※只兔，兔子把笼子啃没了。",
		},
	},
	{
		id:    "倒进瓶子",
		units: "瓶",
		slots: subjectPool,
		bodies: []string{
			"%s闷了※瓶，脸没红，杯子红了。",
			"%s存了※瓶酒，说是留给儿子结婚。",
			"%s喝了※瓶汽水，打出嗝是酒味。",
			"%s拎※瓶酱油，回家发现是醋。",
			"%s开了※瓶酒，瓶盖里写着再来一瓶。",
			"%s囤了※瓶醋，标签上写的是酱油。",
			"%s带※瓶酒去赴宴，桌上没人敢开。",
		},
	},
	{
		id:    "上秤称重",
		units: "斤",
		slots: subjectPool,
		bodies: []string{
			"%s自称※斤，上秤把秤压塌了。",
			"%s买了※斤排骨，回家全是萝卜。",
			"%s扛了※斤行李，里面全是空瓶子。",
			"%s送了※斤水果，全是他家种的。",
			"%s存※斤大米，米缸比房子还大。",
			"%s称※斤白菜，白菜自己上了秤。",
		},
	},
	{
		id:    "熬了多年",
		units: "年",
		slots: subjectPool,
		bodies: []string{
			"%s攒了※年年假，最后没敢休。",
			"%s等了※年，等的人早搬走了。",
			"%s学了※年钢琴，还是只会按黑键。",
			"%s在厂里干满※年，厂子正好关门。",
			"%s等了※年，窗口换到别的楼层。",
			"%s练了※年书法，签名还是画圈。",
			"%s存钱存了※年，存折还是空的。",
			"%s追那姑娘追了※年，人家孩子都上学了。",
		},
	},
	{
		id:    "重复次数",
		units: "次",
		slots: subjectPool,
		bodies: []string{
			"%s相亲相了※次，回回对方先走。",
			"%s考了※次驾照，车都不敢碰。",
			"%s被拒了※次，理由是经验太多。",
			"%s搬了※次家，东西越搬越少。",
			"%s修那台电视修了※次，最后买了新的。",
			"%s考※次科目二，教练先放弃了。",
			"%s退了※次货，卖家拉黑了他。",
		},
	},
	{
		id:    "门牌窗口",
		units: "号",
		slots: subjectPool,
		bodies: []string{
			"%s住※号房，屋里全是房东。",
			"%s排到※号，窗口刚好下班。",
			"%s的门牌是※号，快递从没送到过。",
			"%s住※号房，钥匙开的是隔壁。",
			"%s排※号，前面那位还没办完。",
			"%s的车牌是※号，交警看了半天没说话。",
			"%s取号取到※号，大厅已经关灯。",
			"%s家楼号是※号，外卖从没找对过。",
		},
	},
}

// doubleLineCount 一篇里允许几句带两个 ※。一句两数字是最出效果的写法，
// 也是模型最容易写崩的地方，所以最多两句。
func doubleLineCount(n int) int {
	switch {
	case n >= 11:
		return 2
	case n >= MinDigitsPerStory:
		return 1
	default:
		return 0
	}
}

// buildLines 拼出句表骨架：一篇里每种梗型只用一次、相邻两句不同量词、
// 带“岁”的句子最多两句、全篇 ※ 数正好等于数字个数。
// 贪心偶尔会把自己走死，所以整篇重来几次，不靠放宽硬规则收场。
func buildLines(n int, usage map[string]int) []line {
	if n <= 0 {
		return nil
	}
	for attempt := 0; attempt < planAttempts; attempt++ {
		if out, ok := tryBuildLines(n, usage, true); ok {
			return out
		}
	}
	out, _ := tryBuildLines(n, usage, false)
	return out
}

// tryBuildLines 拼一次句表；strict 为假时才允许放宽相邻量词与年龄配额。
func tryBuildLines(n int, usage map[string]int, strict bool) ([]line, bool) {
	doubles := doubleLineCount(n)
	sentences := n - doubles
	wants := make([]int, sentences)
	for index := range wants {
		wants[index] = 1
	}
	for _, index := range rand.Perm(sentences)[:doubles] {
		wants[index] = 2
	}

	usedGroups := make(map[int]struct{}, sentences)
	slots := newSlotPicker()
	usedBodies := make(map[string]struct{}, sentences)
	unitCount := make(map[string]int, len(twistGroups))
	// 带“岁”的句子一篇最多两句：双数字句只能是年龄梗，先把它们的名额留出来。
	ageBudget := maxAgeLines - doubles
	if ageBudget < 0 {
		ageBudget = 0
	}
	ageUsed := 0
	prevUnits := ""
	out := make([]line, 0, sentences)
	for _, want := range wants {
		kind, ok := pickTwist(want == 2, ageUsed >= ageBudget, usedGroups, prevUnits, unitCount, usage, strict)
		if !ok {
			return nil, false
		}
		group := twistGroups[kind]
		out = append(out, pickLine(kind, group, usage, slots, usedBodies))
		usedGroups[kind] = struct{}{}
		unitCount[group.units]++
		if !group.double && strings.Contains(group.units, "岁") {
			ageUsed++
		}
		prevUnits = group.units
	}
	return out, true
}

// maxUnitsPerStory 同一个量词一篇里最多出现两句：
// 三句都在说“岁”，读者照样觉得是一个套路，哪怕梗型编号不同。
const maxUnitsPerStory = 2

// maxAgeLines 带“岁”的句子一篇最多两句：整篇都是年龄梗，读者立刻觉得只会这一招。
const maxAgeLines = 2

// pickTwist 选下一个梗型：一篇里用过的不再选，量词不许连着来、也不许超过两次，
// 年龄梗不许超编，同样条件下挑最近用得最少的梗型。
func pickTwist(double, noAge bool, usedGroups map[int]struct{}, prevUnits string, unitCount map[string]int, usage map[string]int, strict bool) (int, bool) {
	candidates := twistCandidates(double, noAge, usedGroups, prevUnits, unitCount, true, true)
	if len(candidates) == 0 {
		// 量词配额用尽时先放宽配额，仍要保持相邻不同量词。
		candidates = twistCandidates(double, noAge, usedGroups, prevUnits, unitCount, false, true)
	}
	if len(candidates) == 0 && !strict {
		candidates = twistCandidates(double, noAge, usedGroups, prevUnits, unitCount, false, false)
	}
	if len(candidates) == 0 && !strict {
		candidates = twistCandidates(double, false, usedGroups, prevUnits, unitCount, false, false)
	}
	if len(candidates) == 0 {
		return 0, false
	}
	return leastUsedGroup(candidates, usage), true
}

// twistCandidates 按条件筛出可选梗型，顺序已随机。
func twistCandidates(double, noAge bool, usedGroups map[int]struct{}, prevUnits string, unitCount map[string]int, limitUnits, keepAdjacency bool) []int {
	candidates := make([]int, 0, len(twistGroups))
	for _, kind := range rand.Perm(len(twistGroups)) {
		group := twistGroups[kind]
		if group.double != double {
			continue
		}
		if _, ok := usedGroups[kind]; ok {
			continue
		}
		// 年龄梗配额只卡单数字句：双数字句本来就只有年龄梗可写。
		if noAge && !group.double && strings.Contains(group.units, "岁") {
			continue
		}
		if limitUnits && unitCount[group.units] >= maxUnitsPerStory {
			continue
		}
		if keepAdjacency && group.units == prevUnits {
			continue
		}
		candidates = append(candidates, kind)
	}
	return candidates
}

// leastUsedGroup 在候选梗型里挑“组内最少用过的句式”最少的那个，同分时取随机顺序里的第一个。
func leastUsedGroup(candidates []int, usage map[string]int) int {
	best, bestScore := candidates[0], 0
	for index, kind := range candidates {
		score := groupMinUsage(kind, usage)
		if index == 0 || score < bestScore {
			best, bestScore = kind, score
		}
	}
	return best
}

// groupMinUsage 一个梗型里最久没用的那句被用过几次。
func groupMinUsage(kind int, usage map[string]int) int {
	least := -1
	for index := range twistGroups[kind].bodies {
		count := usage[anchorCode(kind, index)]
		if least < 0 || count < least {
			least = count
		}
	}
	if least < 0 {
		return 0
	}
	return least
}

// pickLine 在梗型的句式与槽位里拼一句：句式挑最近用得最少的，身份挑本篇没用过的，
// 一篇里句式不重复，身份最多只有一个能重复一次；跨篇则轮着来，用户才会觉得越摇越新。
func pickLine(kind int, group twist, usage map[string]int, slots *slotPicker, usedBodies map[string]struct{}) line {
	index := leastUsedBody(kind, group, usage, usedBodies)
	usedBodies[group.bodies[index]] = struct{}{}
	body := group.bodies[index]
	if !strings.Contains(body, "%s") {
		return line{text: body, code: anchorCode(kind, index)}
	}
	return line{text: fmt.Sprintf(body, slots.pick(group.slots)), code: anchorCode(kind, index)}
}

// leastUsedBody 在没出现在本篇的句式里挑最近用得最少的那个，同分时随机。
func leastUsedBody(kind int, group twist, usage map[string]int, usedBodies map[string]struct{}) int {
	best := -1
	for _, index := range rand.Perm(len(group.bodies)) {
		if _, ok := usedBodies[group.bodies[index]]; ok {
			continue
		}
		if best < 0 || usage[anchorCode(kind, index)] < usage[anchorCode(kind, best)] {
			best = index
		}
	}
	if best < 0 {
		// 一组句式全被本篇用光是拼不出句子的，这里只兜住逻辑上的不可能。
		return rand.Intn(len(group.bodies))
	}
	return best
}

// slotPicker 篇内身份分配：优先用没出现过的身份，但允许一个身份多出现一次——
// 拉菲圣经里“82年拉菲”反复出场才好笑，篇内完全没有熟脸反而显得处处是陌生人。
type slotPicker struct {
	counts  map[string]int
	repeats int
}

func newSlotPicker() *slotPicker {
	return &slotPicker{counts: make(map[string]int, len(subjectPool))}
}

// pick 优先挑没出现过的身份；一个都没剩下时，允许一个身份重复一次。
func (p *slotPicker) pick(slots []string) string {
	for attempt := 0; attempt < lineAttempts; attempt++ {
		slot := slots[rand.Intn(len(slots))]
		if p.counts[slot] == 0 {
			p.counts[slot]++
			return slot
		}
	}
	if p.repeats == 0 {
		for _, index := range rand.Perm(len(slots)) {
			slot := slots[index]
			if p.counts[slot] == 1 {
				p.counts[slot]++
				p.repeats++
				return slot
			}
		}
	}
	slot := slots[rand.Intn(len(slots))]
	p.counts[slot]++
	return slot
}

func numberedLines(lines []string) string {
	var b strings.Builder
	for index, line := range lines {
		fmt.Fprintf(&b, "%d. %s\n", index+1, line)
	}
	return b.String()
}

// promptHeader 系统提示词。规矩压在 7 条：条数一多，模型就顾此失彼。
const promptHeader = `你是“数字记忆锚点生成器”。用户给一串随机数字，系统会把 beats 里的 ※ 按顺序换成这些数字。

你要做的只有一件事：给每个数字配一句独立的荒诞断言。
句与句之间不构成故事，不承接、不解释、不总结；每一句单独拎出来都得让人笑。

笑点只有一个来源：一个正经身份，配一个离谱数字，两者自相矛盾。
“家人们谁懂啊，八零后今年※岁，还在等幼儿园摇号”就是标准样子。

句表里每一句都是不同的梗型，一篇之内绝不重复同一个梗型。常见梗型长这样：
年龄成长：家人们谁懂啊，八零后今年※岁，还在等幼儿园摇号。
年龄退休：九零后今年※岁，退休金刚够交房租，绝了。
同标签互殴：这批九零后里，有的才※岁还在上托班，有的※岁已经领退休金。
身份错位：※号床躺着位退休教师，今年才※岁，离谱。
欠借凭证：我室友欠了※块，欠条写在别人手上，我裂开。
动物成群：她养了※只鹅，鹅负责收礼金，笑不活了。
门牌窗口：房东住※号房，屋里全是房东，谁懂啊。

规矩：
1. beats 必须正好 %d 条，一行句表配一条；每条都是一整句，句末必须带句号，多一条少一条都算废稿。
   全文不许出现任何数字：阿拉伯数字不行，“二十五”这类汉字数字也不行；“八零后”这种标签照抄句表写法。
2. 每条 10-24 字，前半句像件正常事，后半句拐个弯，必须有一个能笑出来的荒谬点。
   句表是骨架，用自己的话重写，但 ※ 的位置一个都不许动。
3. 数字必须落在能指认的东西上：病房号、门牌、车牌、年份、工龄、斤两、瓶数、次数。
   同时要给一个正常刻度作对照，让人当场算出离谱在哪：才、就、已经、还、反而是、居然、结果、说好的……呢，至少用上一个。
   只写“某人几岁”却不给具体场面，算废稿。
4. ※ 是占位符，原样照抄，不许换成数字，也不许换成“二十五”这类汉字数字。
   全篇 ※ 必须正好 %d 个：句表里有 %d 行末尾标了 ★，你就有 %d 句必须写两个 ※，一个都不能少。
5. 一句里带两个 ※ 时，写成两种行为的对照：一个岁数小得不可能却在干老事，一个岁数大得不可能还在干小孩子的动作。
   不许只比两个数字谁大。
6. 句与句之间不许有剧情，也不许解释数字含义。整篇最多两处口头语（啊、我天、唉、嘿），
   而且两处不许重复同一个词，别每句都挂尾巴。
   最后一句可以突然拐到不相干的场面收住，不总结、不升华。
7. 语体要像小红书笔记或推送文案，不像中年人在讲段子：
   可以喊“家人们谁懂啊”，可以甩“救命、我裂开、绝了、离谱、笑不活了”，情绪先出来，事情后补。
   也可以写成推送体：“震惊！※岁的他还在等幼儿园摇号。”“恭喜您，※块已到账。”
   句子短，允许反问和自我打断：“说好的※岁呢？”“这不是※岁该干的事吧。”
   禁止老派讲段子腔：愣是、当年、偏偏、话说、竟是、您猜怎么着、这不。
   【梗库】给的梗至少用一个、最多两个，必须塞进带 ※ 的句子里，不解释、不加引号、不许单独成句。
   禁止 AI 腔：不禁、仿佛、诉说着、充满着……的气息、不仅是……更是、让人、在这个……的时代、值得我们深思。

只输出 JSON，不要任何解释，字段一个都不能少：
{"beats":["第1句","第2句"],"meme_used":[]}`

// memePool 网感梗库。只放当下还在用的网络语与推送话术，每条都是“梗名｜怎么用”：
// 梗是消耗品，一篇给两条就够，给多了句子会变成梗的容器。
var memePool = []string{
	"家人们谁懂啊｜先喊人再讲事",
	"谁懂啊｜句尾收情绪",
	"救命｜被离谱到当场喊",
	"我裂开了｜听完数字当场裂",
	"这就很离谱｜给一句定性",
	"绝了｜一句话盖章",
	"笑不活了｜自己先笑场",
	"硬控我三秒｜被数字定在原地",
	"社死现场｜当众丢人",
	"破防了｜嘴上说没事",
	"一整个大无语｜无话可说",
	"这很难评｜我祝你成功吧",
	"已读不回｜用冷漠收尾",
	"震惊｜推送体开头",
	"99%的人不知道｜推送体钩子",
	"恭喜您已到账｜推送体话术",
}

// memePerStory 一篇最多给两条梗。
const memePerStory = 2

// pickMemes 抽几条不重复的梗下发。
func pickMemes(count int) []string {
	pool := append([]string(nil), memePool...)
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	if count > len(pool) {
		count = len(pool)
	}
	return pool[:count]
}

// BuildPromptPlan 按数字个数拼一次提示词：句表骨架、系统提示词与用户消息一起产出，
// 句表同时交给查重使用。usage 是最近正文里每个句式被用过几次。
func BuildPromptPlan(numbers []int, usage map[string]int) (PromptPlan, error) {
	if err := ValidateNumbers(numbers); err != nil {
		return PromptPlan{}, err
	}
	lines := buildLines(len(numbers), usage)
	texts := make([]string, len(lines))
	var code strings.Builder
	code.Grow(len(lines) * 2)
	doubles := 0
	for index, item := range lines {
		texts[index] = item.text
		code.WriteString(item.code)
		if CountPlaceholders(item.text) > 1 {
			doubles++
		}
	}
	header := fmt.Sprintf(promptHeader, len(texts), len(numbers), doubles, doubles)
	memes := "【梗库】\n这次可以从这两条里挑，至少用一条：\n" + numberedLines(pickMemes(memePerStory))
	// 双数字句在句表里标 ★：光靠数 ※，模型经常漏掉一个。
	var table strings.Builder
	for index, text := range texts {
		mark := ""
		if CountPlaceholders(text) > 1 {
			mark = "　★这句两个 ※"
		}
		fmt.Fprintf(&table, "%d. %s%s\n", index+1, text, mark)
	}
	user := fmt.Sprintf(
		"【数字个数】%d\n按系统提示词的句表写 %d 条 beats，一行句表一条；正文里一个数字都不许写。",
		len(numbers), len(texts),
	)
	return PromptPlan{
		System: header + "\n\n" + memes + "\n【句表】\n" + table.String(),
		User:   user,
		Lines:  texts,
		Code:   code.String(),
	}, nil
}

// Plan 拼一份跟前一篇不像的提示词：首句套路不许跟上一篇相同，撞了就重抽。
// relaxed 表示重抽上限用完、只能用最后一次。
func (r *Recent) Plan(numbers []int) (plan PromptPlan, relaxed bool, err error) {
	var (
		usage  map[string]int
		latest string
	)
	if r != nil {
		usage, latest = r.usage, r.LastOpening()
	}
	for attempt := 0; attempt < planAttempts; attempt++ {
		plan, err = BuildPromptPlan(numbers, usage)
		if err != nil {
			return PromptPlan{}, false, err
		}
		if latest == "" || openingOf(plan.Lines) != latest {
			return plan, false, nil
		}
	}
	return plan, true, nil
}

// openingOf 句表首句的结构标签。
func openingOf(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return sentenceShape(lines[0])
}

// PickStoryParams 只保留落库需要的参数。
func PickStoryParams(r *rand.Rand) StoryParams {
	return StoryParams{Line: StoryLineLafei}
}

// PickRandomStoryParams 用全局随机源抽一次参数。
func PickRandomStoryParams() StoryParams {
	return PickStoryParams(rand.New(rand.NewSource(rand.Int63())))
}
