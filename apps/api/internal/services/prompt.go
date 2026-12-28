package services

import (
	"fmt"
	"math/rand"
	"strings"
)

// BasePrompt 数字强制叙事引擎的系统提示词。
// 只保留一种写法：转述视角 + 七拍关系链。文风变量已整体移除——
// 结构是通的，风格只会把模型带回“场景荒诞 + 物件变形”的老路。
// 修改时必须同步 docs/PROMPT_SPEC.md。
// PromptA 寒酸付出：条件很差的人认真追人，付出→见底→被接纳，落点心酸带暖。
const PromptA = `你是“数字强制叙事引擎”。用户给一串随机数字，系统会把 beats 里的 ※ 按顺序替换成这些数字。
写一个“寒酸付出”的小故事，四句，转述口吻（像我妈在电话里跟我讲别人家的事）。

七句模板（每句正好一个 ※，单位照抄，不许换、不许合并）：
1. %s
2. 他※岁了，还一个人过。
3. 人瘦得只剩※斤。
4. 他带对方看了※场电影。
5. 积蓄花光，兜里只剩※块。
6. 对方转来※块。
7. %s

规矩：
- ※年 只允许出现在“※年生的”里，禁止写“※年工龄”“攒了※年”。
- 数字单位配对（配不上就换句子，绝不硬塞）：※岁 配人；※次/※回 配相亲、失恋、打电话；※场 配电影；※块 配钱；※斤 配体重；※分 配分数；※年生的 配出生年份；※个 配厂子、摊子。
- beats 返回正好 7 条，每条恰好 1 个 ※。
- 每一句 16-26 字（标点也算），太短就补一个具体动作或细节，别写成短句清单。七条就是七个数字，写完不用再数总数，也不用额外加。
- 不许写阿拉伯数字，也不许用中文数字写具体数量。
- 只用普通动词（带、说、给、看、算、转），不写心理、不写环境，形容词最多三个。
- 结尾必须是对方的一句台词，落在人身上，且台词里要有一个 ※；不许讲道理、不许升华、不许总结。
- ending_type 必须与 user 里的【收束方式】一字不差。
- 只输出 JSON，字段类型固定，meme_used 必须是数组，self_check 必须是对象：
{"beats":["第一句……","第二句……","……"],"ending_type":"与【收束方式】一致","meme_used":[],"self_check":{"beats":7,"no_digits":true,"no_explanation":true,"ending_ok":true}}`

// PromptB 错乱加码：家里一件正常事，一层层错下去，落点“啊？”。
const PromptB = `你是“数字强制叙事引擎”。用户给一串随机数字，系统会把 beats 里的 ※ 按顺序替换成这些数字。
写一个“错乱加码”的小故事，四句，转述口吻（像我妈跟我说亲戚家的破事）。

七句模板（关系链，每句正好一个 ※，不许换单位、不许合并）：
1. %s
2. 那人还有个※年生的儿子，正读高三。
3. 那儿子高考只考了※分。
4. 他还专喜欢※岁的，说是会疼人。
5. 我妈说这话时，那儿子正给※岁的我递烟。
%s

钱账只做背景，不写积蓄、花光、转账、余额。

规矩：
- ※年 只允许出现在“※年生的”里，禁止写“※年工龄”“攒了※年”。
- 数字单位配对（配不上就换句子，绝不硬塞）：※岁 配人；※次/※回 配相亲、失恋、打电话；※场 配电影；※块 配钱；※斤 配体重；※分 配分数；※年生的 配出生年份；※个 配厂子、摊子。
- beats 返回正好 7 条，每条恰好 1 个 ※。
- 每一句 16-26 字（标点也算），太短就补一个具体动作或细节，别写成短句清单。七条就是七个数字，写完不用再数总数，也不用额外加。
- 不许写阿拉伯数字，也不许用中文数字写具体数量。
- 只用普通动词，不写心理、不写环境，形容词最多三个；第一句必须正常，不许一上来就荒诞。
- 结尾必须是“我”的动作加一句闲话，动作里要有一个 ※；全篇只打一次电话，就在第6句，前面不许出现打电话、拨号。
- ending_type 必须与 user 里的【收束方式】一字不差。
- 只输出 JSON，字段类型固定，meme_used 必须是数组，self_check 必须是对象：
{"beats":["第一句……","第二句……","……"],"ending_type":"与【收束方式】一致","meme_used":[],"self_check":{"beats":7,"no_digits":true,"no_explanation":true,"ending_ok":true}}`

// 生成参数，取自 docs/数字串生成故事.md 的调用约定。
const (
	// StoryTemperature 幽默依赖意外，比文档的 0.9 略高，让模型敢把关系接错。
	StoryTemperature = 0.9
	// StoryTopP 保留多样性。
	StoryTopP = 0.95
	// StoryMaxTokens 占位符方案下正文不再含数字与绑定信息，1200 足够。
	StoryMaxTokens = 1200
)

// 故事种子池：转述视角下的家庭/熟人场景，不再用“停尸台/食堂”这类现场。
var storySeeds = []string{
	"家里来人", "相亲角", "过年吃饭", "楼下棋桌", "广场舞",
	"理发店", "菜市场", "小区门口", "老家院子", "婚礼酒席",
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

// storyRelations 关系角色池：骨架靠“关系”推进，这里给的是亲戚或熟人关系，
// 不再给职业——职业会把模型带回“柜台后面那个人”的现场写法。
var storyRelations = []string{
	"小姨", "大伯", "表姐", "堂哥", "三舅", "干爹", "师父",
	"房东", "邻居大妈", "媒人", "前院二婶", "小学同学",
	"丈母娘", "小舅子", "远房表叔", "楼下棋友", "广场舞队友", "老同事",
}

// storyProps 细节物件池：只当活人细节，不许当卖点。
var storyProps = []string{
	"砂糖橘", "保温杯", "剪子", "塑料袋", "房本", "钥匙串",
	"公交卡", "暖水壶", "瓜子", "体检单", "红包", "马扎",
	"老花镜", "搪瓷缸", "算盘", "红纸包", "毛线团", "旧挂历",
	"搪瓷脸盆", "相册", "铁皮饼干盒", "蒲扇", "半导体收音机", "铝饭盒",
}

// StoryParams 单次生成的创作变量，落库便于回溯内容质量。
type StoryParams struct {
	Seed        string
	Twist       string
	Ending      string
	MemeDensity string
	NPC         string
	Props       string
	Opening     string
}

// 首句形态池：开局只准三种，目的都是让读者快速进入阅读节奏。
var storyOpenings = []string{
	"我开场（第一句有“我”和时间锚，像桥底下讲故事）",
	"反常事实开场（熟人主语 + 一句反常结论）",
	"钩子开场（一句话把疑问抛出来，下一句给答案）",
}

// PickStoryParams 从池中随机抽取创作变量；传入固定 rand 可得到确定结果。
func PickStoryParams(r *rand.Rand) StoryParams {
	return StoryParams{
		Seed:        storySeeds[r.Intn(len(storySeeds))],
		Twist:       storyTwists[r.Intn(len(storyTwists))],
		Ending:      storyEndings[r.Intn(len(storyEndings))],
		MemeDensity: storyMemeDensities[r.Intn(len(storyMemeDensities))],
		NPC:         storyRelations[r.Intn(len(storyRelations))],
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
		NPC:         storyRelations[rand.Intn(len(storyRelations))],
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
// promptAEndings A 线结尾台词的变体，避免每篇都是同一句。
var promptAEndings = []string{
	"她补一句：这钱不用还，※年后我嫁你。",
	"她补一句：钱留着吧，※年后我上门提亲。",
	"她补一句：※块的账我记着，人我也要。",
}

// promptBCalls B 线结尾两块（拨号 + 闲话）的十个变体，每个正好两个 ※。
var promptBCalls = []string{
	"6. 我翻出※号号码，拨了过去。\n7. 我对着电话说：生日快乐，※年前你也这么打过一次。",
	"6. 我拨通※号电话。\n7. 我说了句生日快乐，顺口问他※年前那个儿子现在几岁。",
	"6. 我按着※号号码打过去。\n7. 那头没人说话，我先把生日快乐说了，又补一句※块的事别提。",
	"6. 我摸出※号纸条照着拨。\n7. 我对着话筒说生日快乐，说完问他※斤的孙子会走路没。",
	"6. 我用※号电话打过去。\n7. 那头刚喂一声，我就说生日快乐，还说※场电影我请。",
	"6. 我照※号号码拨过去。\n7. 我一句生日快乐，一句※年前的事，他都嗯。",
	"6. 我拨※个号才拨对。\n7. 我张口就是生日快乐，他问我※岁那年是不是也打过。",
	"6. 我捏着※号纸条去打电话。\n7. 生日快乐说完，我又问※岁的那个现在管谁叫爹。",
	"6. 电话我拨的是※号。\n7. 我说生日快乐，他停了两秒，问我※块的礼钱谁收的。",
	"6. 我打※号电话，通了。\n7. 我说生日快乐，说了※遍，他一遍也没应。",
}

// themeA A 线开场主题：只换第 1 句，后面的处境/投入/见底/回报骨架不动。
var themeA = []string{
	"我妈电话里说，某人※次相亲都没成。",
	"我妈电话里说，某人的对象跑了，他失恋※回了。",
	"我妈电话里说，某人摆摊被罚了※回。",
	"我妈电话里说，某人跟人借钱，※块都没借到。",
	"我妈电话里说，某人在厂里干了※天就被辞了。",
	"我妈电话里说，某人高考复读※年，还没考上。",
}

// themeB B 线开场主题：同样只换第 1 句。
var themeB = []string{
	"我妈电话里说，家里长辈带回来一个人，※岁。",
	"我妈电话里说，亲戚去相亲，领回来一个※岁的人。",
	"我妈电话里说，隔壁大娘给她闺女说了户人家，那人※岁。",
}

func BuildSystemPrompt() string {
	// 每篇随机走一条情绪路线，两条各有独立的短提示词，避免约束互相打架。
	if rand.Intn(2) == 0 {
		return fmt.Sprintf(PromptA, themeA[rand.Intn(len(themeA))], promptAEndings[rand.Intn(len(promptAEndings))])
	}
	return fmt.Sprintf(PromptB, themeB[rand.Intn(len(themeB))], promptBCalls[rand.Intn(len(promptBCalls))])
}

// BuildUserMessage 按文档的 User Prompt 模板拼装 user 段。
// 数字串只用于告诉模型要标几处占位符，具体数字不下发，避免模型把它们抄进正文。
func BuildUserMessage(numbers []int, params StoryParams) (string, error) {
	if err := ValidateNumbers(numbers); err != nil {
		return "", err
	}
	return fmt.Sprintf(`生成一条“数字强制叙事”故事。

【数字个数】%d（必须返回正好 %d 条 beats，每条恰好 1 个 ※）
【故事种子】%s
【反转类型】%s
【收束方式】%s
【角色】%s
【道具】%s（至少用到其中一件）
【首句形态】%s
【长度】全篇 110-180 字，每条 16-30 字

只输出 JSON，结构照 system 里给的那样：beats、ending_type、meme_used、self_check。`, len(numbers), len(numbers), params.Seed, params.Twist, params.Ending, params.NPC, params.Props, params.Opening), nil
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
2. 重写后的一拍恰好 1 个 ※，18-28 个字（标点也算），末尾自带逗号或句号。
3. ※ 必须定住一个人的身份（岁数、出生年份、分数、名次、辈分），不许出现在句首，也不许孤零零挂在句尾。
4. 不许写阿拉伯数字，也不许用中文数字写具体数量（不要“两把”“三块”）。
5. 保留原句的人物、动作与意思，只把某个人的身份换成能接住任意数字的位置，数字落进去关系就要变。`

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
