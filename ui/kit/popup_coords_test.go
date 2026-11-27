package kit

import (
	"testing"

	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

func TestPopupAnchorWindowScroll(t *testing.T) {
	a := rendering.NewRect(0, 628, 184, 32)
	if got := popupAnchorWindow(a, 84); got.Min.Y != 544 || got.Max.Y != 576 {
		t.Fatalf("anchor window = %+v want 544..576", got)
	}
	if got := popupAnchorWindow(a, 0); got.Min.Y != 628 {
		t.Fatalf("no-scroll anchor = %+v", got)
	}
}

func TestPopupHitInEntryWithScroll(t *testing.T) {
	e := PopupEntry{Anchor: rendering.NewRect(0, 628, 184, 32), Width: 200, Height: 100, Placement: overlay.Bottom}
	const vw, vh = 800, 600
	// 指针在触发框内（窗口 y=560 = 页面 644 - 滚动 84）：旧实现按页面坐标比较会误判外点。
	if _, inTrigger := popupHitInEntry(e, 50, 560, 84, vw, vh); !inTrigger {
		t.Fatal("pointer inside trigger (window space) must not dismiss")
	}
	// 页面坐标未换算时该点在触发框外——反向证明换算生效。
	if _, inTrigger := popupHitInEntry(e, 50, 560, 0, vw, vh); inTrigger {
		t.Fatal("without scroll, y=560 must be outside page-anchor trigger")
	}
	// 面板内：按解析结果取面板中心点验证（放置可能向上翻转，勿假定方向）。
	anchor := popupAnchorWindow(e.Anchor, 84)
	res := ResolvePopupPlacement(anchor, e.Width, e.Height, vw, vh, e.Placement)
	if inPop, _ := popupHitInEntry(e, res.X+e.Width/2, res.Y+e.Height/2, 84, vw, vh); !inPop {
		t.Fatalf("pointer in popup band must be inside (res=%+v)", res)
	}
	// 远处点 → 外点。
	if inPop, inTrig2 := popupHitInEntry(e, 700, 50, 84, vw, vh); inPop || inTrig2 {
		t.Fatal("far pointer must be outside popup/trigger")
	}
}
