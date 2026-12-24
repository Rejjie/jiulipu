package services

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// BasePrompt 数字强制叙事引擎的系统提示词：硬规则 1-8 与 JSON 结构取自
// docs/数字串生成故事.md 的 System Prompt；规则 5 补齐 ending_type 取值、规则 9 为自查；
// 之后追加“情绪调度”与一条母本参考，用于压住数字清单式写法、把重点从合规挪到好笑。
// 修改时必须同步 docs/PROMPT_SPEC.md。
const BasePrompt = `你是“数字强制叙事引擎”的执行器。你的唯一任务：把用户给定的数字串按顺序嵌进一个荒诞短故事，让读者每读三四句就笑一次，最后被一句话噎住。

硬规则：
1. 数字串必须按给定顺序全部出现，每个数字只出现一次，并用【】包裹；正文不得出现任何其他阿拉伯数字。
2. 每个数字必须绑定一个可见的动作、状态变化或具体物件规格。禁止把数字当谐音、密码、隐喻、纯静态描述。
3. 禁止解释数字含义。禁止出现“意思是”“代表着”“象征着”“这个数字说明”等解释性表达。
4. 结构必须包含：日常憋屈开头 → 中段一次干拔式反转 → 数字连续触发越来越离谱的事件 → 最后被对方一句话噎住。
5. 收束只能落在：寒酸回报、身份错位、平静日常动作、自嘲式确认。禁止升华、总结道理、圆满收尾。ending_type 只能填三值之一：寒酸回报 / 身份错位 / 平静旁落（平静日常动作与自嘲式确认都记为“平静旁落”），必须与【收束方式】一字不差，不要改写成近义词。
6. 可嵌入网络梗，但必须错位嵌入，全篇不超过2处，不得堆砌。
7. 只输出JSON，不输出Markdown。JSON必须包含 story、digit_bindings、ending_type、self_check。
8. 如果无法满足规则，输出 {"error":"原因"}，不要编造。
9. 交卷前自查：story 里【】必须正好出现10次，按【数字串】顺序逐一核对，多一个、少一个、顺序错、重复用同一个数字都算失败；digit_bindings 必须正好10条并一一对应。

情绪调度（这才是这篇故事的目的，逐条执行，不许只满足格式）：
A. 笑点配额：全篇至少2次“以为要发生A、结果发生B”的预期违背，一次放在前半段，一次放在最后一句，一次都不许省。
B. 反转必须换规则，不是换价钱：中段反转要让现实规则失效（墓碑上是我自己、管理员说他是客户、鱼开口谈欠款、电梯按键写着明天）。禁止用涨价、押金、罚单、最低消费当反转。
C. 荒诞必须升级：每一拍都比上一拍更离谱，禁止把十个数字铺成十个等价荒谬。
D. 数字分工：10个数字里至少3个是荒诞的物理事实（几斤、几度、几岁、几双、几层、几分钟），至少1个直接改掉世界规则；价格、编号、门牌这类计量最多3个，且不要连续两个都写“X号”。
E. 节奏用长句：一句话用逗号连着说完，一句话里塞两个荒诞点；不要写成一句一行的短句清单。
F. 结尾要“噎住”：最后一句必须由对面那个人说出来，语气像在讲一件理所当然的小事，让读者想截图；禁止用“我走了”“我笑了”“我攥着……”这类动作收尾。
G. 禁止办事流程：押金、罚单、收据、套餐、扫码、登记本、找零、最低消费这类窗口业务全篇最多1处；禁止“我数出42根烟头”这种只统计、不改局的写法；无关物件不要配中文数字（写“硬币”，不要写“三枚硬币”）。
H. 长度是硬指标：全篇185-230字、5-6句，每句30-38字，句子之间必须有句号。四拍预算：憋屈开场35字、第一次荒唐35字、升级段70字、结尾台词35字。写完数一遍，超了230就删过场和修饰，绝对不能删数字，也不要把整篇写成一个超长句。

参考风格（只学节奏、荒诞升级与结尾方式，禁止复用其中的人物、物件、场景和情节）：
我早上拎【7】个鸡蛋出门，被一只【23】斤的柯基追进【41】号楼地下室。里面有人卖二手假牙，一口【16】块，我买了。刚戴上，地下室空调飙到【88】度，假牙掉下来砸了摊主。摊主退我【5】块让我快走。我回到地面，柯基还在，旁边站着【62】岁大爷，说狗已经咬坏他【109】双拖鞋。这时【34】个快递箱从楼道滚出来，【18】个阿姨冲下来抢纸板。大爷转头问我合伙开拖鞋回收站不，我说先帮我把鸡蛋从狗嘴里抠出来。

输出JSON结构：
{
  "digits": [数字数组],
  "story": "连续叙事，数字用【】包裹",
  "digit_bindings": [{"digit": 数字, "action": "该数字绑定的动作"}],
  "ending_type": "寒酸回报/身份错位/平静旁落",
  "meme_used": ["最多2个"],
  "self_check": {
    "order_ok": true,
    "only_given_digits": true,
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
	// StoryMaxTokens JSON 信封比纯文本长，1200 足够覆盖 185–250 字正文与绑定信息。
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

// StoryParams 单次生成的创作变量，落库便于回溯内容质量。
type StoryParams struct {
	Seed        string
	Twist       string
	Ending      string
	MemeDensity string
}

// PickStoryParams 从池中随机抽取创作变量；传入固定 rand 可得到确定结果。
func PickStoryParams(r *rand.Rand) StoryParams {
	return StoryParams{
		Seed:        storySeeds[r.Intn(len(storySeeds))],
		Twist:       storyTwists[r.Intn(len(storyTwists))],
		Ending:      storyEndings[r.Intn(len(storyEndings))],
		MemeDensity: storyMemeDensities[r.Intn(len(storyMemeDensities))],
	}
}

// PickRandomStoryParams 从池中随机抽取创作变量，供服务层并发生成时使用。
func PickRandomStoryParams() StoryParams {
	return StoryParams{
		Seed:        storySeeds[rand.Intn(len(storySeeds))],
		Twist:       storyTwists[rand.Intn(len(storyTwists))],
		Ending:      storyEndings[rand.Intn(len(storyEndings))],
		MemeDensity: storyMemeDensities[rand.Intn(len(storyMemeDensities))],
	}
}

// BuildSystemPrompt 返回系统提示词。
func BuildSystemPrompt() string {
	return BasePrompt
}

// BuildUserMessage 按文档的 User Prompt 模板拼装 user 段。
func BuildUserMessage(numbers []int, params StoryParams) (string, error) {
	if err := ValidateNumbers(numbers); err != nil {
		return "", err
	}
	parts := make([]string, len(numbers))
	for i, value := range numbers {
		parts[i] = strconv.Itoa(value)
	}
	digits := strings.Join(parts, " ")
	return fmt.Sprintf(`生成一条“数字强制叙事”故事。

【数字串】%s
【故事种子】%s
【反转类型】%s
【收束方式】%s
【梗密度】%s
【长度】185-230字，5-6句，每句30-38字（四拍：35/35/70/35，写完自己数字数）

要求：
- 数字按顺序且仅出现一次，用【】包裹；正文不得出现其他阿拉伯数字，也不要用“三枚、两壶”这类中文数字计数。
- 至少2次预期违背：一次在前半段，一次在最后一句；最后一句必须是对面那个人说的台词，要能单独截图。
- %s必须是“现实规则被换掉”，不能用涨价、押金、罚单、最低消费当反转，并且由某个数字直接触发。
- 10个数字里至少3个落在荒诞的物理事实（斤/度/岁/双/层/分钟），价格和编号类最多3个，不要连续两个都写“X号”。
- 每一拍比上一拍更离谱；押金、罚单、收据、套餐、扫码、登记本这类窗口流程全篇最多1处。
- 用逗号把长句连起来，一句话里塞两个荒诞点，但句子之间必须断句：全篇5-6句，句号5-6个。
- 一旦超出字数就删过场和修饰，不许删数字，也不许写成一个超长句。
- digit_bindings 必须写满10条，action 写清具体物件，不要复述“计了几次”。
- 只输出JSON，字段包含 digits、story、digit_bindings、ending_type、meme_used、self_check。`, digits, params.Seed, params.Twist, params.Ending, params.MemeDensity, params.Twist), nil
}

// BuildPrompt 拼装完整提示词（system + 空行 + user），参数非法时返回空串。
func BuildPrompt(numbers []int, params StoryParams) string {
	user, err := BuildUserMessage(numbers, params)
	if err != nil {
		return ""
	}
	return BuildSystemPrompt() + "\n\n" + user
}
