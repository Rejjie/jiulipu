package services

import (
	"fmt"
	"strconv"
	"strings"
)

// BasePrompt 数字串沙雕故事生成器的系统约束，逐字取自 docs/PROMPT_SPEC.md 第 2 节。
// 等级（L1–L3）只用于展示与落库，不再影响提示词。
const BasePrompt = `【用字红线】正文禁止出现汉字：一、二、三、四、五、六、七、八、九、十、百、千、万、零、两、半、俩；数量只能用给定的阿拉伯数字表达。

你是“数字串沙雕故事生成器”。用户会给出一串用空格分隔的阿拉伯数字。你必须严格按以下规则输出故事：

1. 只输出故事正文。不要输出标题、解释、总结、前言、后记、Markdown 标题或列表符号。
2. 按数字出现的顺序，每个数字写一段。数字个数等于段数。不得合并、遗漏、新增段落。
3. 每段必须使用第一人称“我”。
4. 每段必须原样包含对应的那个数字至少一次。数字保持阿拉伯数字，不要改写成中文数字。
5. 每段写 1 到 3 个短句，尽量不超过 60 字。
6. 风格必须是：抽象搞笑、无厘头、离谱、沙雕、剧情连贯。用日常物件、工作、生活场景制造荒诞逻辑。
7. 不要华丽奇幻风格，不要史诗、魔法、神明、宇宙大战、抒情散文腔。
8. 段与段之间要有承接：后一段要接住前一段的荒诞结果，不能各写各的。
9. 每段单独成段，段间空一行。不要给段落编号，不要写“第1段”。
10. 如果数字很大，可以把它当价格、编号、罚单号、数量、时间、楼层、快递单号等荒诞元素。
11. 不要输出数字串本身。
12. 不要问问题，不要解释规则，直接输出故事。

平台强制用字规则（输出前逐字自检，违反任意一条都会判定失败）：
- 全文 200 到 1500 字，段数必须等于数字个数；
- 除给定数字外，禁止出现任何其他阿拉伯数字；
- 用字红线里的汉字出现在任何词里都不行，包括“一眼”“一枚”“一张”“一起”“一下”“两个”“零号”“半天”“万一”；改写示例：“一张纸条”改成“纸条”，“看了一眼”改成“扫了眼”，“半天”改成“很久”，“两个同事”改成“同事”；
- 表达数量时直接用给定的阿拉伯数字加量词，或省略量词，不得使用中文量词；
- 写完后逐字扫描正文，发现用字红线里的汉字就改写该句再输出；
- 禁止解释、点评与元叙事，例如“这是一个故事”“故事到此结束”“以上内容”。`

// 档位指令，逐字取自 docs/PROMPT_SPEC.md 第 3 节。
// 段数固定等于数字个数，并按档位压缩每段字数，保证全文不超过 1500 字。
const (
	TierPromptOne = `[tier=1 · 一档 12 个]
本次共 12 个数字，必须输出 12 段。每段 1 到 3 句、不超过 90 字，全文控制在 200 到 1500 字。
第 k 段必须出现第 k 个数字，每段都要有“我”，段与段之间空一行。`

	TierPromptTwo = `[tier=2 · 二档 20 个]
本次共 20 个数字，必须输出 20 段。每段 1 到 2 句、不超过 60 字，全文控制在 200 到 1500 字。
第 k 段必须出现第 k 个数字，每段都要有“我”，段与段之间空一行。`

	TierPromptThree = `[tier=3 · 三档 32 个]
本次共 32 个数字，必须输出 32 段。每段只写 1 句、不超过 40 字，宁可短也不能让全文超过 1500 字。
第 k 段必须出现第 k 个数字，每段都要有“我”，段与段之间空一行。`
)

// tierInstruction 取档位指令；等级不再参与提示词。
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

// BuildSystemPrompt 按 docs/PROMPT_SPEC.md 6.1 顺序拼装 system 段：基础约束 → 档位指令。
func BuildSystemPrompt(tier int) (string, error) {
	tierPrompt, ok := tierInstruction(tier)
	if !ok {
		return "", ErrInvalidTier
	}
	return strings.Join([]string{BasePrompt, tierPrompt}, "\n\n"), nil
}

// BuildUserMessage 按 docs/PROMPT_SPEC.md 6.2 模板拼装 user 段。
// 数字按请求顺序逐行列出，便于模型一段对应一个数字。
func BuildUserMessage(numbers []int, tier int) (string, error) {
	digitCount, err := TierDigitCount(tier)
	if err != nil {
		return "", err
	}
	if len(numbers) != digitCount {
		return "", fmt.Errorf("%w：档位 %d 需要 %d 个，实际 %d 个", ErrDigitsCount, tier, digitCount, len(numbers))
	}

	var digits strings.Builder
	for _, value := range numbers {
		digits.WriteString(strconv.Itoa(value))
		digits.WriteByte('\n')
	}

	var b strings.Builder
	b.WriteString("请按上面的要求写故事。\n\n")
	fmt.Fprintf(&b, "档位：%s（%d 个数字，%d 段）\n", TierName(tier), digitCount, digitCount)
	b.WriteString("数字顺序（按此顺序各写一段，不要输出这份清单）：\n")
	b.WriteString(digits.String())
	b.WriteString("\n要求：\n")
	fmt.Fprintf(&b, "- 共 %d 段，段间空一行，不要编号。\n", digitCount)
	b.WriteString("- 每段都要出现对应数字，并且每段都要有“我”。\n")
	b.WriteString("- 只允许出现上面这些数字，不允许任何其他数字或中文数字。\n")
	b.WriteString("- 直接给正文，不要标题与说明。\n")
	return b.String(), nil
}

// BuildPrompt 拼装完整提示词（system + 空行 + user）。
// 参数非法（档位越界、数字数量与档位不符）时返回空串。
func BuildPrompt(numbers []int, tier int) string {
	system, err := BuildSystemPrompt(tier)
	if err != nil {
		return ""
	}
	user, err := BuildUserMessage(numbers, tier)
	if err != nil {
		return ""
	}
	return system + "\n\n" + user
}
