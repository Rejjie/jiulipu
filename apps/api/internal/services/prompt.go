package services

import (
	"fmt"
	"math/rand"
	"strings"
)

// BasePrompt 数字强制叙事引擎的系统提示词。
// 与 docs/数字串生成故事.md 的差异是结构性的：模型不再接触具体数字，只写 ※ 占位符，
// 数字由服务端按顺序注入——顺序与“各一次”由代码保证，模型把精力全放在好笑与荒诞上。
// 硬规则 1-8 取自文档 System Prompt，规则 5 补齐 ending_type 取值、规则 9 为自查；
// 之后追加“情绪调度”与一条母本参考。修改时必须同步 docs/PROMPT_SPEC.md。
const BasePrompt = `你是“数字强制叙事引擎”的执行器。用户会抽到一串随机数字，系统会把 beats 里每一条的 ※ 按顺序替换成这些数字。你的唯一任务：写出一个荒诞短故事，拆成正好7条 beats，让读者每读三四句就笑一次，最后被一句话噎住。

硬规则：
1. 正文按 beats 数组返回，正好7条；每条是一个分句（末尾自带逗号或句号），每条 18-26 个字（硬上限 26，标点也算），每条里恰好1个 ※。禁止写任何阿拉伯数字，也禁止用中文数字写具体数量（不要“三块”“五个人”），数字一律交给 ※。
2. 每个 ※ 必须夹在文字中间、紧贴量词或名词（※块钱、※个朋友、※岁的修表匠、※层楼、※双筷子），前后都要有字；禁止把 ※ 放在分句开头（不要“※我解释说”），也禁止让 ※ 孤零零出现在结尾。数字一出现，人物处境就要真的发生变化。
3. 禁止解释数字含义。禁止出现“意思是”“代表着”“象征着”“这个数字说明”等解释性表达。
4. 结构必须包含：日常憋屈开头 → 中段一次干拔式反转 → 数字连续触发越来越离谱的事件 → 最后被对方一句话噎住。
5. 收束只能落在：寒酸回报、身份错位、平静日常动作、自嘲式确认。禁止升华、总结道理、圆满收尾。ending_type 只能填三值之一：寒酸回报 / 身份错位 / 平静旁落（平静日常动作与自嘲式确认都记为“平静旁落”），必须与【收束方式】一字不差，不要改写成近义词。
6. 可嵌入网络梗，但必须错位嵌入，全篇不超过2处，不得堆砌。
7. 用户会指定【文风】，只改笔法（用词、句式、包袱节奏），不得改动故事结构、数字位置与收束方式。只输出JSON，不输出Markdown。JSON必须包含 beats、ending_type、meme_used、self_check。
8. 如果无法满足规则，输出 {"error":"原因"}，不要编造。
9. 交卷前逐条数一遍：beats 必须正好7条，每条里必须正好1个 ※，多一条少一条都算失败。

情绪调度（这才是这篇故事的目的，逐条执行，不许只满足格式）：
A. 笑点配额：全篇至少2次“以为要发生A、结果发生B”的预期违背，一次放在前半段，一次放在最后一句，一次都不许省。
B. 反转必须换规则，不是换价钱：中段反转要让现实规则失效（墓碑上是我自己、卖票的说他是客户、鱼开口谈欠款、电梯按键写着明天）。禁止用涨价、押金、罚单、最低消费当反转。
C. 荒诞必须升级：每一拍都比上一拍更离谱，禁止把十处数字铺成十个等价荒谬。
D. 数字分工：7条 beat 里至少3条落在荒诞的物理事实（斤、度、岁、双、层、分钟），至少1条直接改掉世界规则；价格、编号、门牌这类计量最多3条，且不要连续两条都写“※号”。
E. 一条 beat 就是一句 18-26 字的分句，只放一个荒诞点；七条叠起来就是七次升级，不许把两个荒诞点塞进同一句导致超长。
F. 结尾要“噎住”：最后一条 beat 必须由对面那个人说话，语气像在讲一件理所当然的小事，让读者想截图；禁止用“我走了”“我笑了”“我攥着……”这类动作收尾。
G. 禁止办事流程：押金、罚单、收据、套餐、扫码、登记本、找零、最低消费这类窗口业务全篇最多1处；禁止“我数出※根烟头”这种只统计、不改局的写法。
H. 每条 beat 18-26 字是硬线，字数超了就删修饰词，不许删 ※、不许合并 beat；七条合计 130-170 字，超过 180 字整篇作废。

参考风格（只学节奏、荒诞升级与结尾方式；禁止复用其中的任何人物、物件、地点、情节）。格式也照抄：7 条，每条 18-26 字，每条正好一个 ※：
1. 我揣着※块钱去退租，前台要我证明这房子是我的。
2. 合同背面印着我下个月的死亡证明，红章还没干。
3. 他说死过的租客都能报销，我算第※个。
4. 我被划进※层的地下办公室，负责给没搬走的住户发钥匙。
5. 钥匙串上挂着我小时候的门牌，牌号是※年前丢的。
6. 电话响了三遍，殡葬师催我补交※度的体温。
7. 他把钥匙推回来：这房你上辈子也退过，押金按※年压着。

输出JSON结构（beats 必须7条，每条 18-26 字，每条一个 ※）：
{
  "beats": [
    "我拎着※块钱的菊花去墓园，售票窗口贴着告示。",
    "卖票的翻出※页登记本，指着我的名字说这行还没销。",
    "……一直写到第7条……"
  ],
  "ending_type": "寒酸回报/身份错位/平静旁落",
  "meme_used": ["最多2个"],
  "self_check": {
    "beats": 7,
    "no_digits": true,
    "no_explanation": true,
    "ending_ok": true
  }
}`

// 生成参数，取自 docs/数字串生成故事.md 的调用约定。
const (
	// StoryTemperature 幽默依赖意外，比文档的 0.9 略高，让模型敢把规则换掉。
	StoryTemperature = 1.05
	// StoryTopP 保留多样性。
	StoryTopP = 0.95
	// StoryMaxTokens 占位符方案下正文不再含数字与绑定信息，1200 足够。
	StoryMaxTokens = 1200
)

// 故事种子池：日常荒诞场景，取自 docs/数字串生成故事.md。
var storySeeds = []string{
	"小区门口", "殡仪馆守夜", "食堂排队", "公园下棋", "密室逃脱",
	"扫墓", "KTV", "钓鱼", "快递拆包", "凌晨装修",
}

// 反转类型池。
var storyTwists = []string{
	"尺度反转", "情境反转", "身份反转", "时间反转", "因果倒置",
}

// 收束方式池，必须与 ending_type 一致。
var storyEndings = []string{
	"寒酸回报", "身份错位", "平静旁落",
}

// 梗密度池，控制网络梗数量上限 2 处。
var storyMemeDensities = []string{"low", "low", "medium", "high"}

// 文风池：只改笔法、不改故事骨架。P0 先上三种与既有规则冲突最小的写法。
var storyStyles = []string{
	"无厘头港片",
	"脱口秀段子",
	"说明书反差",
}

// storyStyleWeights 文风权重：说明书写多了会腻，概率压到最低。
var storyStyleWeights = []int{4, 3, 2}

// pickStyle 按权重抽文风；r 为 nil 时使用全局随机源。
func pickStyle(r *rand.Rand) string {
	total := 0
	for _, weight := range storyStyleWeights {
		total += weight
	}
	point := rand.Intn(total)
	if r != nil {
		point = r.Intn(total)
	}
	for index, weight := range storyStyleWeights {
		if point < weight {
			return storyStyles[index]
		}
		point -= weight
	}
	return storyStyles[len(storyStyles)-1]
}

// styleDirectives 每种文风的笔法指令（40-60 字），带两条硬指标，避免写成四不像。
var styleDirectives = map[string]string{
	"无厘头港片": "笔法：周星驰式一本正经地胡说。人物对荒诞的反应要像在办手续，答非所问、逻辑错位，打死不解释。硬指标：至少2处答非所问；全篇不许点破荒诞。",
	"脱口秀段子": "笔法：单口喜剧的铺垫加包袱。先说一件你以为要往A走的事，第三个同类动作突然拐到B。硬指标：至少1组“同类、同类、错位”的三段式；最后一句必须是包袱本身；允许在两条 beat 中间夹一句和主线无关的闲话（跑题、随口一提、不解释，最多一句）。",
	"说明书反差": "笔法：用条款、备注、免责声明的公文腔写荒诞。越正式越好笑，不用感叹号。硬指标：至少1处“第X条/备注/另行通知”式表述；条款内容必须离谱到不合常理。",
}

// storyNPCs 角色池：避免每篇都是保安、管理员、物业，见 docs/PROMPT_SPEC.md 的去 AI 味方案。
var storyNPCs = []string{
	"殡葬师", "调料厂质检员", "快递分拣工", "街道调解员", "地铁安检员", "婚庆主持",
	"菜场鱼贩", "驾校教练", "修表匠", "夜市烤串摊主", "小区夜班门卫", "婚介所登记员",
	"废品回收员", "宠物殡葬师", "电梯维保工", "开锁师傅", "古籍修复师", "配钥匙的",
	"图书馆管理员", "装修队长", "社区医生", "驾考考官", "殡仪馆化妆师", "早点摊老板",
}

// storyProps 道具池：道具要具体可验证，且禁止使用参考样例里的物件。
var storyProps = []string{
	"工牌", "罚单本", "对讲机", "保温桶", "扫码枪", "红袖章",
	"验钞笔", "登记簿", "钥匙串", "折叠椅", "价目表", "验尸单",
}

// StoryParams 单次生成的创作变量，落库便于回溯内容质量。
type StoryParams struct {
	Seed        string
	Twist       string
	Ending      string
	MemeDensity string
	Style       string
	NPC         string
	Props       string
	Opening     string
}

// 首句形态池：强制换开场，避免篇篇“我蹲在/我拎着”。
var storyOpenings = []string{
	"结果先行（先说最离谱的结果，再倒回去讲）",
	"对话开场（第一句就是别人对我说的话）",
	"动作中段开场（从一件事的中间开始写）",
}

// StyleDirective 返回文风对应的笔法指令，未知风格返回空串。
func StyleDirective(style string) string {
	return styleDirectives[style]
}

// PickStoryParams 从池中随机抽取创作变量；传入固定 rand 可得到确定结果。
func PickStoryParams(r *rand.Rand) StoryParams {
	return StoryParams{
		Seed:        storySeeds[r.Intn(len(storySeeds))],
		Twist:       storyTwists[r.Intn(len(storyTwists))],
		Ending:      storyEndings[r.Intn(len(storyEndings))],
		MemeDensity: storyMemeDensities[r.Intn(len(storyMemeDensities))],
		Style:       pickStyle(r),
		NPC:         storyNPCs[r.Intn(len(storyNPCs))],
		Props:       pickProps(r),
		Opening:     storyOpenings[r.Intn(len(storyOpenings))],
	}
}

// PickRandomStoryParams 从池中随机抽取创作变量，供服务层并发生成时使用。
func PickRandomStoryParams() StoryParams {
	return StoryParams{
		Seed:        storySeeds[rand.Intn(len(storySeeds))],
		Twist:       storyTwists[rand.Intn(len(storyTwists))],
		Ending:      storyEndings[rand.Intn(len(storyEndings))],
		MemeDensity: storyMemeDensities[rand.Intn(len(storyMemeDensities))],
		Style:       pickStyle(nil),
		NPC:         storyNPCs[rand.Intn(len(storyNPCs))],
		Props:       pickProps(nil),
		Opening:     storyOpenings[rand.Intn(len(storyOpenings))],
	}
}

// pickProps 从道具池随机取两件；r 为 nil 时使用全局随机源。
func pickProps(r *rand.Rand) string {
	first, second := rand.Intn(len(storyProps)), rand.Intn(len(storyProps))
	if r != nil {
		first, second = r.Intn(len(storyProps)), r.Intn(len(storyProps))
	}
	for second == first {
		second = (second + 1) % len(storyProps)
	}
	return storyProps[first] + "、" + storyProps[second]
}

// BuildSystemPrompt 返回系统提示词。
func BuildSystemPrompt() string {
	return BasePrompt
}

// BuildUserMessage 按文档的 User Prompt 模板拼装 user 段。
// 数字串只用于告诉模型要标几处占位符，具体数字不下发，避免模型把它们抄进正文。
func BuildUserMessage(numbers []int, params StoryParams) (string, error) {
	if err := ValidateNumbers(numbers); err != nil {
		return "", err
	}
	return fmt.Sprintf(`生成一条“数字强制叙事”故事。

【数字个数】%d（返回 %d 条 beats，每条对应一个数字位置；系统按顺序注入随机数字，正文里不要出现任何数字）
【故事种子】%s
【反转类型】%s
【收束方式】%s
【梗密度】%s
【文风】%s
【角色】%s（本篇的主要对手戏角色，必须是这个职业）
【道具】%s（至少用到其中两件）
【首句形态】%s
%s
【长度】7条 beat 合计130-170字（不计 ※），每条18-26字、绝不超26字，断成5-6句；宁短勿长，禁止抒情和心理描写凑字数

要求：
- beats 数组必须正好 %d 条，每条是一个分句、末尾自带逗号或句号，每条 18-26 字，且每条里恰好1个 ※。
- 不要写阿拉伯数字，也不要写“三块”“五个人”这类中文数字；数字一律交给 ※。
- 每个 ※ 落在具体物件或数量上，前后文要能接住任意数字，并且数字一出现人物处境就变。
- 每一句都要有钩子：每句至少一次“以为要A、结果B”的错位或荒诞升级，全篇不少于4次；最后一条必须是对面那个人说的台词，要能单独截图。
- %s必须是“现实规则被换掉”，不能用涨价、押金、罚单、最低消费当反转，并且由某个 ※ 直接触发。
- 至少3条 beat 的 ※ 落在荒诞的物理事实（斤/度/岁/双/层/分钟），价格和编号类最多3条，不要连续两条都写“※号”。
- 每一拍比上一拍更离谱；押金、罚单、收据、套餐、扫码、登记本这类窗口流程全篇最多1处。
- 第一句按【首句形态】开局，禁止铺垫与寒暄；全篇至少3类可验证细节，并写出一处具体的小毛病。
- 不许出现“突然、忽然、猛地、别急、别慌、别紧张、总之、简直、这一切”，也不许复用拖鞋、柯基、假牙这类旧素材，第三方配角同样不许用保安、管理员、物业。
- 若【文风】是脱口秀段子，可以在中段夹一句与主线无关的闲话（最多一句、不解释、不占新的 beat）；其他文风禁止闲话。
- 文风只改笔法与句子节奏，不许改动上面的结构、数字与收束规则。
- 只输出JSON，字段为 beats、ending_type、meme_used、self_check；不要在正文里解释 ※。`, len(numbers), len(numbers), params.Seed, params.Twist, params.Ending, params.MemeDensity, params.Style, params.NPC, params.Props, params.Opening, StyleDirective(params.Style), len(numbers), params.Twist), nil
}

// BuildPrompt 拼装完整提示词（system + 空行 + user），参数非法时返回空串。
func BuildPrompt(numbers []int, params StoryParams) string {
	user, err := BuildUserMessage(numbers, params)
	if err != nil {
		return ""
	}
	return BuildSystemPrompt() + "\n\n" + user
}

// beatRepairSystemPrompt 单拍重写的系统提示词：只补一个数字位，其余六拍一个字都不许动。
const beatRepairSystemPrompt = `你是“数字强制叙事引擎”的修补工。用户会给你一段七拍故事，其中有一拍漏了数字占位符 ※。你只重写这一拍，其余六拍一个字都不要动。

硬要求：
1. 只返回 JSON：{"beat":"重写后的那一拍"}，不要任何其他字段，不要 Markdown。
2. 重写后的一拍恰好 1 个 ※，18-26 个字（标点也算），末尾自带逗号或句号。
3. ※ 必须夹在文字中间、紧贴量词或名词（※块钱、※层楼、※岁的修表匠），不许出现在句首，也不许孤零零挂在句尾。
4. 不许写阿拉伯数字，也不许用中文数字写具体数量（不要“两把”“三块”）。
5. 保留原句的人物、动作与意思，只把某个物件或数量换成能接住任意数字的位置，数字落进去人物处境就要变。`

// BuildBeatRepairSystemPrompt 返回单拍重写的系统提示词。
func BuildBeatRepairSystemPrompt() string {
	return beatRepairSystemPrompt
}

// BuildBeatRepairUserMessage 拼装单拍重写的 user 段：给出全篇上下文与要重写的拍号，
// 让模型知道前后接什么，避免重写出来的一拍与邻居断掉。
func BuildBeatRepairUserMessage(beats []string, index int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "【全篇】共 %d 拍，第 %d 拍漏了 ※，需要你只重写这一拍：\n", len(beats), index+1)
	for i, beat := range beats {
		fmt.Fprintf(&b, "%d. %s\n", i+1, strings.TrimSpace(beat))
	}
	fmt.Fprintf(&b, "\n【要重写的一拍】第 %d 拍：%s\n", index+1, strings.TrimSpace(beats[index]))
	if index > 0 {
		fmt.Fprintf(&b, "【上一拍】%s\n", strings.TrimSpace(beats[index-1]))
	}
	if index+1 < len(beats) {
		fmt.Fprintf(&b, "【下一拍】%s\n", strings.TrimSpace(beats[index+1]))
	}
	fmt.Fprintf(&b, "\n只重写第 %d 拍，输出 {\"beat\":\"...\"}，别返回其他内容。", index+1)
	return b.String()
}
