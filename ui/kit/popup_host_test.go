//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// TestPopupHostFlipsAboveWhenNoRoomBelow 锁死 F4 核心机制：触发框贴视口底部、
// 下方放不下弹层时，overlay.Resolve 翻到触发框上方；弹层内容仍是 in-tree 节点，
// TrackedRects 可读到（审计可行）。
func TestPopupHostFlipsAboveWhenNoRoomBelow(t *testing.T) {
	const vw, vh = 400.0, 300.0
	anchor := rendering.NewRect(50, 260, 100, 32) // 底部：260+32=292，弹层 120 放不下
	host := PopupHost{
		ViewportW: vw, ViewportH: vh,
		Entries: []PopupEntry{{
			ID:     "pop-above",
			Anchor: anchor, Width: 100, Height: 120, Placement: overlay.Bottom,
			Content: SizedBox(100, 120, nil),
		}},
	}
	ro, release := HeadlessTree(host, vw, vh)
	defer release()
	p, ok := TrackedRects(ro)["pop-above"]
	if !ok {
		t.Fatal("弹层内容不在 TrackedRects（in-tree 可见性缺失）")
	}
	if p.Min.Y >= anchor.Min.Y {
		t.Fatalf("视口不足应翻到触发框上方：popup.MinY=%v anchor.Min.Y=%v", p.Min.Y, anchor.Min.Y)
	}
	if p.Min.Y < 0 || p.Max.Y > vh {
		t.Fatalf("翻转到上方后越出视口：rect=%v vh=%v", p, vh)
	}
}

// TestPopupHostStaysBelowWhenRoom 对照：上方空间足够时正常在下方。
func TestPopupHostStaysBelowWhenRoom(t *testing.T) {
	const vw, vh = 400.0, 300.0
	anchor := rendering.NewRect(50, 10, 100, 32)
	host := PopupHost{
		ViewportW: vw, ViewportH: vh,
		Entries: []PopupEntry{{
			ID:     "pop-below",
			Anchor: anchor, Width: 100, Height: 80, Placement: overlay.Bottom,
			Content: SizedBox(100, 80, nil),
		}},
	}
	ro, release := HeadlessTree(host, vw, vh)
	defer release()
	p, ok := TrackedRects(ro)["pop-below"]
	if !ok {
		t.Fatal("弹层内容不在 TrackedRects")
	}
	if p.Min.Y <= anchor.Min.Y {
		t.Fatalf("下方空间足够应保持在下方：popup.MinY=%v anchor.Min.Y=%v", p.Min.Y, anchor.Min.Y)
	}
	// 坐标空间账：弹层 rect 是窗口坐标，审计不得再做页面滚动换算。
	if !TrackedWindowSpace("pop-below") {
		t.Fatal("弹层 TrackedRect 未标记 window-space（滚动页会二次换算错位）")
	}
	if TrackedWindowSpace("page-node") {
		t.Fatal("页面节点不应被标记 window-space")
	}
}

// TestResolvePopupPlacementShift 横向跨轴夹取：弹层宽出视口右缘时向左 shift 进视口。
func TestResolvePopupPlacementShift(t *testing.T) {
	anchor := rendering.NewRect(360, 40, 32, 32) // 右缘
	res := ResolvePopupPlacement(anchor, 120, 80, 400, 300, overlay.Bottom)
	if res.X+120 > 400 {
		t.Fatalf("应横向 shift 进视口：res.X=%v w=120 vw=400", res.X)
	}
	if res.X < 0 {
		t.Fatalf("shift 后不应越左：res.X=%v", res.X)
	}
}

func TestPopupHostTrackedRectPlaced(t *testing.T) {
	entry := PopupEntry{
		ID:     "ac-popup-test",
		Anchor: rendering.Rect{Min: rendering.Point{X: 24, Y: 245.85714285714283}, Max: rendering.Point{X: 224, Y: 277.85714285714283}},
		Width:  200, Height: 96,
		Placement: overlay.Bottom,
		Content:   SizedBox(200, 96, Text("panel")),
	}
	ro, release := HeadlessTree(PopupHost{ViewportW: 800, ViewportH: 600, Entries: []PopupEntry{entry}}, 800, 600)
	defer release()
	rects := TrackedRects(ro)
	rc, ok := rects["ac-popup-test"]
	if !ok {
		t.Fatal("popup tracked rect missing")
	}
	if rc.Min.X != 24 || rc.Min.Y < 289 || rc.Min.Y > 291 {
		t.Fatalf("popup rect = %+v", rc)
	}
}
