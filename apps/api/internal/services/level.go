package services

import "errors"

// 等级编号，只有 L1–L3，见 docs/SPEC.md 4.2。
const (
	LevelOne   = 1
	LevelTwo   = 2
	LevelThree = 3
)

// 离谱值区间上界：0–29 为 L1，30–79 为 L2，80 及以上为 L3。
const (
	MaxAbsurdValueLevelOne = 29
	MaxAbsurdValueLevelTwo = 79
)

// ErrInvalidLevel 等级不在 L1–L3。
var ErrInvalidLevel = errors.New("等级只能是 L1、L2、L3")

// AbsurdValue 计算离谱值：totalShakes*2 + totalGenerations*5，负数按 0 处理。
func AbsurdValue(totalShakes, totalGenerations int) int {
	if totalShakes < 0 {
		totalShakes = 0
	}
	if totalGenerations < 0 {
		totalGenerations = 0
	}
	return totalShakes*2 + totalGenerations*5
}

// ComputeLevel 由摇号次数与累计生成次数算出等级，结果钳制在 L1–L3。
func ComputeLevel(totalShakes, totalGenerations int) int {
	switch value := AbsurdValue(totalShakes, totalGenerations); {
	case value <= MaxAbsurdValueLevelOne:
		return LevelOne
	case value <= MaxAbsurdValueLevelTwo:
		return LevelTwo
	default:
		return LevelThree
	}
}

// LevelName 返回等级中文名，非法等级返回空串。
func LevelName(level int) string {
	switch level {
	case LevelOne:
		return "正常荒诞"
	case LevelTwo:
		return "开始失控"
	case LevelThree:
		return "时空错乱"
	default:
		return ""
	}
}

// StoryTemperature 按等级返回生成温度，见 docs/PROMPT_SPEC.md 第 1 节。
func StoryTemperature(level int) float64 {
	switch level {
	case LevelTwo:
		return 1.5
	case LevelThree:
		return 1.7
	default:
		return 1.3
	}
}

// LevelMinAbsurdValue 返回等级的离谱值下界（0/30/80）。
// 仅用于 BuildPrompt 的占位输出，真实请求必须走 BuildUserMessage 传入后端算出的离谱值。
func LevelMinAbsurdValue(level int) int {
	switch level {
	case LevelOne:
		return 0
	case LevelTwo:
		return MaxAbsurdValueLevelOne + 1
	case LevelThree:
		return MaxAbsurdValueLevelTwo + 1
	default:
		return 0
	}
}
