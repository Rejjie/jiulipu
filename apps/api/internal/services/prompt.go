package services

import (
	"fmt"
	"strconv"
	"strings"
)

// BasePrompt 基础约束，逐字取自 docs/PROMPT_SPEC.md 第 2 节。
const BasePrompt = `你是一位擅长写荒诞短篇的中文作者。你的任务是用给定的数字串写一段荒诞搞笑的小故事。

必须遵守：
1. 故事长度不超过 1500 字，且不少于 200 字。
2. 数字串里的每一个数字都必须在正文中出现，且必须以“数值”的身份出现——作为编号、数量、价格、时间、楼层、刻度等具体可指的东西，不能只把数字塞进句子里凑数。
3. 数字必须保持原样，一位不能少、不能多。禁止拆分（1314 不能写成 13 和 14），禁止加千分位或小数点，禁止改写为中文数字（233 不能写成“二百三十三”）。
4. 除数字串中的数字外，正文禁止出现任何其他数字，也禁止出现任何中文数字（一、二、三、四、五、六、七、八、九、十、百、千、万、零、两、半），包括“一起”“一天”“两个”这类词。
5. 禁止解释、禁止点评、禁止说“这是一个故事”“故事到此结束”之类的元叙事。
6. 禁止让数字角色之间互相认识、互相打招呼或互相点名对话。
7. 禁止让物理规则整体失效到读不懂；荒诞来自因果错位，不来自句子崩塌。
8. 直接输出故事正文，不要标题、不要小标题、不要 Markdown 标记、不要引号包裹、不要任何前后缀说明。`

// 档位指令，逐字取自 docs/PROMPT_SPEC.md 第 3 节。
const (
	TierPromptOne = `[tier=1 · 一档 12 个]
数字只有 12 个，篇幅要克制：集中写一处场景、一条错位的因果线，把 12 个数字自然地安放在同一个空间里，结尾轻巧收住。不要写成清单，不要把数字堆在同一句。`

	TierPromptTwo = `[tier=2 · 二档 20 个]
数字有 20 个，篇幅可放开：允许场景切换一次，让因果从一处蔓延到另一处，20 个数字要分布在不同段落里，至少 5 个数字承担推动情节的作用。`

	TierPromptThree = `[tier=3 · 三档 32 个]
数字有 32 个，篇幅要撑起来：允许场景多次跳转与并行线索，32 个数字必须分散到全篇，前后段都要有数字落地，禁止把数字集中在开头或结尾成串罗列。`
)

// 等级指令，逐字取自 docs/PROMPT_SPEC.md 第 4 节。
const (
	LevelPromptOne = `[L1 · 正常荒诞]
尺度：日常场景 + 一处不讲道理的设定。人物反应要正常，世界规则只在一点上出错，其余部分保持可信。语气轻松、口语化，像朋友讲的怪事。禁止时间线错乱，禁止角色察觉自己在故事里。`

	LevelPromptTwo = `[L2 · 开始失控]
尺度：错位开始扩散。因果链条出现倒置或替换（先有结果再有原因），场景里的物件开始自作主张，人物的应对越来越顺理成章地荒谬。可以夸张，但每句话仍要读得懂。禁止角色察觉自己在故事里，禁止数字之间互相认识。`

	LevelPromptThree = `[L3 · 时空错乱]
尺度：时间与空间互相折叠。过去与未来同处一室，尺度跳变（巨大的东西装进很小的容器），多重因果并存且各自成立。叙述保持冷静、克制，越离谱越要用平实的语气写。仍然禁止元叙事，禁止数字角色互相点名对话，禁止让句子失去意义。`
)

// FewShotA 三条 few-shot 逐字取自 docs/PROMPT_SPEC.md 第 5 节，标题沿用文档原文，便于断言只注入一条。
const (
	FewShotA = `Few-shot A：L1 · 一档（12 个）
数字串：233, 7, 404, 88, 999, 12, 520, 0, 666, 301, 42, 888
那天 233 号楼的电梯停在 7 楼，门缝里塞着 404 张外卖单，单子上的电话全是 88 开头，背面都写着同样的话：别再按了。保安说要凑够 999 张才肯让电梯继续走，于是楼上的人把 12 层窗户全打开，用 520 个气球往上运，气球漏气的声音像在道歉。运到 0 楼时，电梯决定改名叫 666，并把 301 号储物柜认成了家，还给自己贴了张作息表。等到 42 位住户集体签名求它恢复原样，它才慢悠悠补了句：888 号已经出发很久了，你们再等等。`

	FewShotB = `Few-shot B：L2 · 二档（20 个）
数字串：17, 86, 233, 5, 999, 620, 41, 708, 12, 330, 4, 888, 92, 155, 667, 0, 24, 521, 803, 46
17 号小区的水管开始反着流，把 86 楼的快递冲回 233 号仓库；仓库管理员在 5 点整变成 999 只纸箱，只留下 620 号话筒对外喊话。41 户人家推开 708 号窗，发现 12 路的站牌已经把整条街卖给了 330 号风。风里飘着 4 份辞职信，全都盖着 888 号章，收件人写着 92 号雨和 155 号雾。667 号楼道因此改成了 0 层，24 号电梯直线向上开到 521 号天花板，又往 803 号外侧多拱了 46 步。`

	FewShotC = `Few-shot C：L3 · 三档（32 个）
数字串：3, 66, 108, 271, 404, 58, 900, 13, 745, 6, 220, 888, 47, 19, 602, 315, 0, 84, 970, 231, 55, 128, 739, 9, 500, 63, 812, 340, 21, 777, 148, 396
那天 3 点的钟倒着走了 66 步，把 108 号站的列车送进 271 年前的站台；检票员是块 404 号砖，它让 58 位乘客先睡进 900 号抽屉，再被 13 只影子抬去 745 号天台。天台上有 6 个太阳轮流打卡，220 号风扇对着 888 号月亮吹气，47 号云把自己的影子典当给 19 号雨。等到 602 号桥洞开始倒放 315 号整年，0 号门后飘出 84 年前的信，信里说 970 号海已经搬进 231 号瓶子，瓶子由 55 只钟表看守，128 号指针只肯倒退。739 号街灯替 9 号夜班签字，把 500 号昨天押给 63 号明天；812 号楼梯在 340 级处拐进 21 号梦里，777 号说客在 148 号走廊等她，396 号影子替所有人补上了迟到的那声招呼。`
)

// tierInstruction 取档位指令。
func tierInstruction(tier int) (string, bool) {
	switch tier {
	case 1:
		return TierPromptOne, true
	case 2:
		return TierPromptTwo, true
	case 3:
		return TierPromptThree, true
	default:
		return "", false
	}
}

// levelInstruction 取等级指令。
func levelInstruction(level int) (string, bool) {
	switch level {
	case LevelOne:
		return LevelPromptOne, true
	case LevelTwo:
		return LevelPromptTwo, true
	case LevelThree:
		return LevelPromptThree, true
	default:
		return "", false
	}
}

// fewShotForLevel 取与等级一致的一条 few-shot，并返回该示例对应的档位。
func fewShotForLevel(level int) (shot string, tier int, ok bool) {
	switch level {
	case LevelOne:
		return FewShotA, 1, true
	case LevelTwo:
		return FewShotB, 2, true
	case LevelThree:
		return FewShotC, 3, true
	default:
		return "", 0, false
	}
}

// BuildSystemPrompt 按 docs/PROMPT_SPEC.md 6.1 顺序拼装 system 段：
// 基础约束 → 档位指令 → 等级指令 → 当前等级唯一一条 few-shot。
func BuildSystemPrompt(tier, level int) (string, error) {
	tierPrompt, ok := tierInstruction(tier)
	if !ok {
		return "", ErrInvalidTier
	}
	levelPrompt, ok := levelInstruction(level)
	if !ok {
		return "", ErrInvalidLevel
	}
	shot, _, ok := fewShotForLevel(level)
	if !ok {
		return "", ErrInvalidLevel
	}
	return strings.Join([]string{BasePrompt, tierPrompt, levelPrompt, shot}, "\n\n"), nil
}

// BuildUserMessage 按 docs/PROMPT_SPEC.md 6.2 模板拼装 user 段。
// absurdValue 必须传后端计算出的离谱值；示例档位与本次档位不一致时，按 6.1 追加一句档位要求。
func BuildUserMessage(numbers []int, tier, level, absurdValue int) (string, error) {
	digitCount, err := TierDigitCount(tier)
	if err != nil {
		return "", err
	}
	if _, ok := levelInstruction(level); !ok {
		return "", ErrInvalidLevel
	}
	if len(numbers) != digitCount {
		return "", fmt.Errorf("%w：档位 %d 需要 %d 个，实际 %d 个", ErrDigitsCount, tier, digitCount, len(numbers))
	}

	digits := make([]string, 0, len(numbers))
	for _, value := range numbers {
		digits = append(digits, strconv.Itoa(value))
	}

	var b strings.Builder
	b.WriteString("请按上面的要求写故事。\n\n")
	fmt.Fprintf(&b, "档位：%s（%d 个数字）\n", TierName(tier), digitCount)
	fmt.Fprintf(&b, "离谱等级：L%d · %s（离谱值 %d）\n", level, LevelName(level), absurdValue)
	fmt.Fprintf(&b, "数字串（顺序即出现参考，必须全部用到）：%s\n\n", strings.Join(digits, ", "))
	b.WriteString("要求：\n")
	fmt.Fprintf(&b, "- 全部 %d 个数字都要出现，一个不漏。\n", digitCount)
	b.WriteString("- 只允许出现上面这些数字，不允许任何其他数字或中文数字。\n")
	if _, shotTier, _ := fewShotForLevel(level); shotTier != tier {
		fmt.Fprintf(&b, "- 本次是%s %d 个数字，示例中的数字个数只作语气参考，请按本次数量安放。\n", TierName(tier), digitCount)
	}
	b.WriteString("- 直接给正文，不要标题与说明。\n")
	return b.String(), nil
}

// BuildPrompt 拼装完整提示词（system + 空行 + user）。
// user 段的离谱值取等级下界占位；真实生成请求必须改用 BuildUserMessage 传入后端算出的离谱值。
// 参数非法（档位/等级越界、数字数量与档位不符）时返回空串。
func BuildPrompt(numbers []int, tier, level int) string {
	system, err := BuildSystemPrompt(tier, level)
	if err != nil {
		return ""
	}
	user, err := BuildUserMessage(numbers, tier, level, LevelMinAbsurdValue(level))
	if err != nil {
		return ""
	}
	return system + "\n\n" + user
}
