package services

import "testing"

// 句式池轮换：最近用得最少的先上，几十篇下来每个句式出现次数应该基本持平，
// 用户才不会连着摇到同一个梗。
func TestBodyRotationStaysEven(t *testing.T) {
	numbers := []int{8, 56, 44, 19, 7, 23, 88}
	usage := make(map[string]int, 128)
	for round := 0; round < 60; round++ {
		plan, err := BuildPromptPlan(numbers, usage)
		if err != nil {
			t.Fatalf("拼装提示词失败: %v", err)
		}
		if len(plan.Code) != len(plan.Lines)*2 {
			t.Fatalf("句表指纹长度 %d 与句数 %d 对不上", len(plan.Code), len(plan.Lines))
		}
		for index := 0; index+2 <= len(plan.Code); index += 2 {
			usage[plan.Code[index:index+2]]++
		}
	}

	total := 0
	for _, count := range usage {
		total += count
	}
	// 按组比：双数字组一篇只用一次，跟单数字组不能直接比。
	for index, group := range twistGroups {
		least, most := -1, 0
		for body := range group.bodies {
			count := usage[anchorCode(index, body)]
			if least < 0 || count < least {
				least = count
			}
			if count > most {
				most = count
			}
		}
		if most-least > 2 {
			t.Fatalf("%s 组轮换不均：最多 %d 次，最少 %d 次（共 %d 句）", group.id, most, least, total)
		}
	}
}
