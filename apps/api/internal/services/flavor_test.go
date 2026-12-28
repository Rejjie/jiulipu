package services

import (
	"strings"
	"testing"
)

func TestAnalyzeFlavorFlagsBannedWords(t *testing.T) {
	report := AnalyzeFlavor("他突然把门推开，说别急。")
	if report.Clean() {
		t.Fatalf("命中套路词应超过阈值，实际分数 %d", report.Score)
	}
	joined := strings.Join(report.Issues, ";")
	if !strings.Contains(joined, "突然") || !strings.Contains(joined, "别急") {
		t.Fatalf("问题描述应点名具体套路词，实际 %v", report.Issues)
	}
}

func TestAnalyzeFlavorPassesCleanStory(t *testing.T) {
	story := "验钞笔扫过我的脸，显示这张脸是107年前印的样张。他把价目表翻到背面，背面印着本人签名的死亡确认。我坐进33号冰柜，柜门内侧用订书钉钉着服务评价表。"
	if report := AnalyzeFlavor(story); !report.Clean() {
		t.Fatalf("干净正文不应触发重写，实际分数 %d：%v", report.Score, report.Issues)
	}
}

func TestAnalyzeFlavorFlagsDocumentToneAndOpening(t *testing.T) {
	story := "我蹲在门口撕了三张条子。第三条写着另行通知，备注又说以价目表为准，免责条款在守则背面。"
	report := AnalyzeFlavor(story)
	if report.Score < FlavorThreshold {
		t.Fatalf("条款腔超标应触发重写，实际分数 %d", report.Score)
	}
	joined := strings.Join(report.Issues, ";")
	if !strings.Contains(joined, "条款腔") {
		t.Fatalf("应指出条款腔过多，实际 %v", report.Issues)
	}
	if !strings.Contains(joined, "公式化开头") {
		t.Fatalf("应指出公式化开头，实际 %v", report.Issues)
	}
}

func TestAnalyzeFlavorFlagsLongSentencePair(t *testing.T) {
	long := "他把登记簿翻到背面又翻回来核对每一行的签名到底属于哪一位租客本人的笔迹并且坚持大声念出来给所有人听"
	report := AnalyzeFlavor(long + "。" + long + "。")
	joined := strings.Join(report.Issues, ";")
	if !strings.Contains(joined, "超过 45 字") {
		t.Fatalf("连续长句应被指出，实际 %v", report.Issues)
	}
}
