//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/focus"
)

func segOpts(labels ...string) []SegmentedOption {
	out := make([]SegmentedOption, len(labels))
	for i, l := range labels {
		out[i] = SegmentedOption{Label: l, Value: l}
	}
	return out
}

// TestSegmentedVerticalLayout pins 官方 vertical：列排布、标签高堆叠、
// thumb 全宽，orientation 优先于 vertical。
func TestSegmentedVerticalLayout(t *testing.T) {
	props := DefaultSegmentedProps()
	props.Options = []SegmentedOption{
		{Icon: "bars", Value: "List"}, {Icon: "appstore", Value: "Kanban"},
	}
	props.Orientation = "vertical"
	props.TrackID = "seg-v"
	in := BuildSegmented(DefaultScopeCtx(), props)
	w, h := in.Size()
	if w < 39.5 || w > 40.5 {
		t.Fatalf("vertical width = %v, want 40 (icon 14+2×padH11+2×2)", w)
	}
	if h < 59 || h > 61 {
		t.Fatalf("vertical height = %v, want 60 (2×28+4)", h)
	}
	if len(in.items) != 2 || in.items[1].y != 28 || in.items[0].y != 0 {
		t.Fatalf("vertical item y = %+v", in.items)
	}
	tb := in.thumbCurrent()
	if tb.x != 2 || tb.y != 2 || tb.w != w-4 || tb.h != 28 {
		t.Fatalf("vertical thumb = %+v, want x2 y2 w%v h28", tb, w-4)
	}
	// orientation=horizontal 覆盖 vertical=true。
	props.Vertical = true
	props.Orientation = "horizontal"
	in2 := BuildSegmented(DefaultScopeCtx(), props)
	if _, h2 := in2.Size(); h2 != 32 {
		t.Fatalf("orientation override height = %v, want 32", h2)
	}
}

// TestSegmentedRTLMirror pins flex-row 的 RTL 视觉镜像（首项贴右）。
func TestSegmentedRTLMirror(t *testing.T) {
	props := DefaultSegmentedProps()
	props.Options = segOpts("Daily", "Weekly", "Monthly")
	ltr := BuildSegmented(DefaultScopeCtx(), props)
	rtl := BuildSegmented(DefaultScopeCtx().WithDir(ScopeDirRTL), props)
	if len(ltr.items) != 3 || len(rtl.items) != 3 {
		t.Fatal("items missing")
	}
	if rtl.items[2].x != 0 {
		t.Fatalf("rtl last item x = %v, want 0", rtl.items[2].x)
	}
	trackW := ltr.width - ltr.r.TrackPadding*2
	if rtl.items[0].x+rtl.items[0].w != trackW {
		t.Fatalf("rtl first item right = %v, want %v", rtl.items[0].x+rtl.items[0].w, trackW)
	}
	// RTL 命中点镜像：右缘点回第一项。
	idx := rtl.itemAt(rtl.width-3, 10)
	if idx != 0 {
		t.Fatalf("rtl right-edge hit = %d, want 0", idx)
	}
}

// TestSegmentedThumbMotion pins motionDurationSlow 过渡：选中切换后从旧位
// 插值到新位；reduced-motion 直接吸附。
func TestSegmentedThumbMotion(t *testing.T) {
	props := DefaultSegmentedProps()
	props.Options = segOpts("A", "B", "C")
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	in := BuildSegmented(ctx, props)
	start := in.thumbCurrent()
	in.selectIndex(2)
	if in.thumbSettled() {
		t.Fatal("thumb must start a transition on selection flip")
	}
	// 中途：x 介于旧位与新位之间。
	in.advanceThumb(0.1)
	mid := in.thumbCurrent()
	target := in.itemThumb(2)
	if !(mid.x > start.x && mid.x < target.x) {
		t.Fatalf("mid thumb x = %v, want (%v,%v)", mid.x, start.x, target.x)
	}
	for i := 0; i < 100 && !in.thumbSettled(); i++ {
		in.advanceThumb(0.05)
	}
	if !in.thumbSettled() || in.thumbCurrent() != target {
		t.Fatalf("thumb not settled at target: %+v vs %+v", in.thumbCurrent(), target)
	}
	// reduced-motion：瞬时。
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in2 := BuildSegmented(rm, props)
	in2.selectIndex(2)
	if !in2.thumbSettled() {
		t.Fatal("reduced-motion must snap thumb")
	}
}

// TestSegmentedKeyboard pins radio-group 键盘语义：←→/↑↓ 移动并选中（跳过
// disabled、环绕），Enter/Space 激活。
func TestSegmentedKeyboard(t *testing.T) {
	props := DefaultSegmentedProps()
	props.Options = []SegmentedOption{
		{Label: "A", Value: "A"},
		{Label: "B", Value: "B", Disabled: true},
		{Label: "C", Value: "C"},
	}
	in := BuildSegmented(DefaultScopeCtx(), props)
	right := focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}
	if !in.keyDown(right) {
		t.Fatal("right arrow must be handled")
	}
	if in.Value() != "C" || in.focusIdx != 2 {
		t.Fatalf("right skip-disabled = %v idx %d, want C/2", in.Value(), in.focusIdx)
	}
	if !in.keyDown(right) {
		t.Fatal("right wrap must be handled")
	}
	if in.Value() != "A" || in.focusIdx != 0 {
		t.Fatalf("right wrap = %v idx %d, want A/0", in.Value(), in.focusIdx)
	}
	// 垂直方向：Up/Down 生效、Left/Right 无效。
	props.Orientation = "vertical"
	v := BuildSegmented(DefaultScopeCtx(), props)
	down := focus.KeyEvent{KeyCode: 0xFF54, Pressed: true}
	if !v.keyDown(down) || v.Value() != "C" {
		t.Fatalf("vertical down = %v", v.Value())
	}
	if v.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}) {
		t.Fatal("horizontal arrow must be ignored in vertical mode")
	}
	// Enter 激活当前焦点（值不变、不重复 onChange 计数）。
	enter := focus.KeyEvent{KeyCode: 0xFF0D, Pressed: true}
	if !v.keyDown(enter) {
		t.Fatal("enter must be handled")
	}
}
