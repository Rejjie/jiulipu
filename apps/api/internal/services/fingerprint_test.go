package services

import "testing"

// 结构标签只认数字后面的量词：一句两数字记成 "岁+岁"。
func TestSentenceShape(t *testing.T) {
	cases := []struct {
		sentence string
		want     string
	}{
		{sentence: "老王今年47岁，还在等幼儿园摇号。", want: "岁"},
		{sentence: "这批九零后里，有的才12岁，有的已经74岁。", want: "岁+岁"},
		{sentence: "※号床躺着位退休教师，今年才※岁。", want: "号+岁"},
		{sentence: "80后今年47岁，还在等幼儿园摇号。", want: "岁"},
		{sentence: "屋里全是房东，没人交房租。", want: shapeNone},
	}
	for _, tc := range cases {
		if got := sentenceShape(tc.sentence); got != tc.want {
			t.Fatalf("sentenceShape(%q) = %q，期望 %q", tc.sentence, got, tc.want)
		}
	}
}

// 数字换了不算新故事：SimHash 把数字归一，距离为 0。
func TestSimHashIgnoresDigits(t *testing.T) {
	first := StoryFingerprint("老王今年47岁，还在等幼儿园摇号。他欠了300块，欠条写在别人手上。")
	second := StoryFingerprint("老王今年52岁，还在等幼儿园摇号。他欠了8000块，欠条写在别人手上。")
	if distance := HammingDistance(first.SimHash, second.SimHash); distance != 0 {
		t.Fatalf("只换了数字，汉明距离却是 %d", distance)
	}
	if first.Opening != "岁" {
		t.Fatalf("首句结构标签 = %q，期望 岁", first.Opening)
	}
}

// 不同的梗必须隔得够远，否则查重会把所有正文都判成同一个。
func TestSimHashSeparatesDifferentStories(t *testing.T) {
	first := StoryFingerprint("老王今年47岁，还在等幼儿园摇号。他欠了300块，欠条写在别人手上。" +
		"他养了12只鹅，鹅负责收礼金。他住88号房，屋里全是房东。")
	second := StoryFingerprint("前同事攒了9000年年假，最后没敢休。食堂师傅自称300斤，上秤把秤压塌了。" +
		"房东相亲相了12次，回回对方先走。快递员月薪5000块，扣完还剩个工牌。")
	distance := HammingDistance(first.SimHash, second.SimHash)
	if distance < SimHashDuplicateDistance {
		t.Fatalf("两篇不同正文的汉明距离只有 %d", distance)
	}
}

// 查重资料要把句表指纹统计出来，后面才可能避开它们。
func TestRecentCountsUsedJokes(t *testing.T) {
	recent := NewRecent([]Record{
		{Story: "他住88号房，屋里全是房东。老王欠了9300块，欠条写在别人手上。", Code: "0a18"},
		{Story: "他住77号房，屋里全是房东。", Code: "0a"},
	})
	if count := recent.usage["0a"]; count != 2 {
		t.Fatalf("同一个句式出现两次，统计成了 %d 次", count)
	}
	if count := recent.usage["18"]; count != 1 {
		t.Fatalf("只出现一次的句式，统计成了 %d 次", count)
	}
}

// 首句套路不许跟上一篇撞车：撞了就重抽，不靠放宽。
func TestRecentPlanAvoidsSameOpening(t *testing.T) {
	recent := NewRecent([]Record{{Story: "他住88号房，屋里全是房东。"}})
	numbers := []int{8, 56, 44, 19, 7, 23, 88, 99, 35}
	for round := 0; round < 50; round++ {
		plan, relaxed, err := recent.Plan(numbers)
		if err != nil {
			t.Fatalf("拼装提示词失败: %v", err)
		}
		if relaxed {
			t.Fatal("首句重抽不该放宽")
		}
		if opening := openingOf(plan.Lines); opening == "号" {
			t.Fatalf("首句跟上一篇同为「号」套路：%s", plan.Lines[0])
		}
	}
}

// 成品查重：同一篇正文换个数字也算雷同。
func TestRecentNearDuplicate(t *testing.T) {
	story := "老王今年47岁，还在等幼儿园摇号。他欠了300块，欠条写在别人手上。" +
		"他养了12只鹅，鹅负责收礼金。他住88号房，屋里全是房东。"
	recent := NewRecent([]Record{{Story: story}})
	if index := recent.NearDuplicate(story); index != 0 {
		t.Fatalf("同一篇正文没查出来，index = %d", index)
	}
	fresh := "前同事攒了9000年年假，最后没敢休。食堂师傅自称300斤，上秤把秤压塌了。" +
		"房东相亲相了12次，回回对方先走。快递员月薪5000块，扣完还剩个工牌。"
	if index := recent.NearDuplicate(fresh); index >= 0 {
		t.Fatalf("不同正文被误判雷同，index = %d", index)
	}
	if index := NewRecent(nil).NearDuplicate(story); index >= 0 {
		t.Fatal("没有历史正文时不该判雷同")
	}
}
