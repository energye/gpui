//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func drawerTestCtx() ScopeCtx {
	return DefaultScopeCtx().WithTheme(theme.DefaultTokens())
}

// 拖拽手柄贴面板内缘：right=左缘、left=右缘、top=下缘、bottom=上缘，宽/高 4。
func TestDrawerResizableDraggerGeometry(t *testing.T) {
	ch := ResolveDrawerChrome(theme.DefaultTokens())
	cases := []struct {
		placement  DrawerPlacement
		minX, minY float64
		w, h       float64
	}{
		{DrawerRight, 774, 0, 4, 800},
		{DrawerLeft, 374, 0, 4, 800},
		{DrawerTop, 0, 374, 1152, 4},
		{DrawerBottom, 0, 422, 1152, 4},
	}
	for _, tc := range cases {
		p := DefaultDrawerProps()
		p.ViewportW = 1152
		p.Placement = tc.placement
		p.Resizable = true
		lay := ComputeDrawerLayout(p, ch)
		d := lay.Dragger
		if d.Min.X != tc.minX || d.Min.Y != tc.minY ||
			d.Max.X-d.Min.X != tc.w || d.Max.Y-d.Min.Y != tc.h {
			t.Fatalf("%s dragger = %+v want x=%.0f y=%.0f w=%.0f h=%.0f",
				tc.placement, d, tc.minX, tc.minY, tc.w, tc.h)
		}
	}
}

func TestDrawerResizeDragClampsAndCallbacks(t *testing.T) {
	p := DefaultDrawerProps()
	p.ViewportW = 1152
	p.Open, p.OpenSet = true, true
	p.Resizable = true
	p.MaxSize = 500
	var starts, ends int
	var sizes []float64
	p.OnResizeStart = func() { starts++ }
	p.OnResizeEnd = func() { ends++ }
	p.OnResize = func(size float64) { sizes = append(sizes, size) }

	in := BuildDrawer(drawerTestCtx(), p)
	if in.Size() != 378 {
		t.Fatalf("initial size = %v want 378", in.Size())
	}
	drag := in.Layout().Dragger
	in.onDragStart(drag.Min.X+1, 400)
	if !in.resizing || starts != 1 {
		t.Fatalf("drag start resizing=%v starts=%d", in.resizing, starts)
	}
	// right 抽屉向左拖 120 → 尺寸 +120；手柄起点 x≈775。
	in.onDragMove(655, 400)
	if in.Size() != 498 {
		t.Fatalf("size after drag = %v want 498", in.Size())
	}
	if in.Layout().Panel.Min.X != 1152-498 {
		t.Fatalf("panel x = %v want %v", in.Layout().Panel.Min.X, 1152-498)
	}
	// 继续向左超出 maxSize → 钳到 500。
	in.onDragMove(500, 400)
	if in.Size() != 500 {
		t.Fatalf("clamped size = %v want 500", in.Size())
	}
	// 向右拖回起点 → 378。
	in.onDragMove(775, 400)
	if in.Size() != 378 {
		t.Fatalf("restored size = %v want 378", in.Size())
	}
	in.onDragEnd()
	if in.resizing || ends != 1 {
		t.Fatalf("drag end resizing=%v ends=%d", in.resizing, ends)
	}
	want := []float64{498, 500, 378}
	if len(sizes) != len(want) {
		t.Fatalf("resize callbacks = %v want %v", sizes, want)
	}
	for i := range want {
		if sizes[i] != want[i] {
			t.Fatalf("resize callbacks = %v want %v", sizes, want)
		}
	}
	// 手柄外的 press 不进入拖拽。
	in.onDragStart(200, 400)
	if in.resizing {
		t.Fatal("press outside dragger must not resize")
	}
}

// push 与官方一致：right/top 向里推、left/bottom 反向推，距离默认 180。
func TestDrawerMultiLevelPushOffset(t *testing.T) {
	ch := ResolveDrawerChrome(theme.DefaultTokens())
	cases := []struct {
		placement  DrawerPlacement
		x, y, w, h float64
	}{
		{DrawerRight, 1152 - 378 - 180, 0, 378, 800},
		{DrawerLeft, 180, 0, 378, 800},
		{DrawerTop, 0, 180, 1152, 378},
		{DrawerBottom, 0, 800 - 378 - 180, 1152, 378},
	}
	for _, tc := range cases {
		p := DefaultDrawerProps()
		p.ViewportW = 1152
		p.Placement = tc.placement
		p.Push = true
		lay := ComputeDrawerLayout(p, ch)
		if lay.Panel.Min.X != tc.x || lay.Panel.Min.Y != tc.y ||
			lay.Panel.Max.X-lay.Panel.Min.X != tc.w || lay.Panel.Max.Y-lay.Panel.Min.Y != tc.h {
			t.Fatalf("%s pushed panel = %+v want x=%.0f y=%.0f w=%.0f h=%.0f",
				tc.placement, lay.Panel, tc.x, tc.y, tc.w, tc.h)
		}
	}
	p := DefaultDrawerProps()
	p.ViewportW = 1152
	p.Push = true
	if DrawerPushDistance(p) != 180 {
		t.Fatalf("default push distance = %v want 180", DrawerPushDistance(p))
	}
	p.PushDistance = 256
	p.Placement = DrawerRight
	if x := ComputeDrawerLayout(p, ch).Panel.Min.X; x != 1152-378-256 {
		t.Fatalf("custom push x = %v want %v", x, 1152-378-256)
	}
	p.Push = false
	if DrawerPushDistance(p) != 0 {
		t.Fatalf("push off distance = %v want 0", DrawerPushDistance(p))
	}
}

// 多级抽屉：两级独立挂载，关闭一级不改另一级开合；子级手柄/关闭只命中自身。
func TestDrawerMultiLevelIndependentClose(t *testing.T) {
	ctx := drawerTestCtx()
	parentClosed, childClosed := 0, 0
	parent := DefaultDrawerProps()
	parent.ViewportW = 1152
	parent.TrackID = "dw-parent"
	parent.Open, parent.OpenSet = true, true
	parent.Size, parent.SizeSet = 520, true
	parent.Push = true
	parent.OnClose = func() { parentClosed++ }
	child := DefaultDrawerProps()
	child.ViewportW = 1152
	child.TrackID = "dw-child"
	child.Open, child.OpenSet = true, true
	child.Size, child.SizeSet = 320, true
	child.OnClose = func() { childClosed++ }

	pi := BuildDrawer(ctx, parent)
	ci := BuildDrawer(ctx, child)
	if !pi.IsOpen() || !ci.IsOpen() {
		t.Fatalf("open states parent=%v child=%v want both", pi.IsOpen(), ci.IsOpen())
	}
	if pi.Layout().Panel.Min.X != 1152-520-180 {
		t.Fatalf("parent pushed x = %v", pi.Layout().Panel.Min.X)
	}
	if ci.Layout().Panel.Min.X != 1152-320 {
		t.Fatalf("child x = %v", ci.Layout().Panel.Min.X)
	}
	// 点击子级关闭叉只回调子级。
	closeRc := ci.Layout().Close
	ci.onTapAt(closeRc.Min.X+2, closeRc.Min.Y+2)
	if childClosed != 1 || parentClosed != 0 {
		t.Fatalf("child close callbacks child=%d parent=%d want 1/0", childClosed, parentClosed)
	}
	if !pi.IsOpen() || !ci.IsOpen() {
		t.Fatal("callbacks must not change open state")
	}
	// 点击父级左侧遮罩只回调父级。
	pi.onTapAt(200, 400)
	if parentClosed != 1 {
		t.Fatalf("parent mask callback = %d want 1", parentClosed)
	}
	if !pi.IsOpen() || !ci.IsOpen() {
		t.Fatal("multi-level open states must stay independent")
	}
}
