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

import "testing"

// TestTooltipPopoverPopconfirmMotion pins the shared zoom-big-fast lifecycle:
// open starts opacity/scale transition, close keeps the bubble until fade ends.
func TestTooltipPopoverPopconfirmMotion(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})

	tp := DefaultTooltipProps()
	tp.Title = "tip"
	tt := BuildTooltip(ctx, tp)
	tt.SetOpen(true)
	if !tt.motionRunning() {
		t.Fatal("tooltip open must start motion")
	}
	tt.advanceMotion(0.2)
	if tt.motion < 1 || tt.motionRunning() {
		t.Fatalf("tooltip enter must settle, motion=%v", tt.motion)
	}
	tt.SetOpen(false)
	if !tt.motionRunning() || !tt.closing {
		t.Fatal("tooltip close must start leave motion")
	}
	tt.advanceMotion(0.2)
	if tt.IsOpen() || tt.motionRunning() {
		t.Fatal("tooltip must be closed after leave motion")
	}

	pp := DefaultPopoverProps()
	pp.Content = "content"
	po := BuildPopover(ctx, pp)
	po.SetOpen(true)
	if !po.motionRunning() {
		t.Fatal("popover open must start motion")
	}
	po.advanceMotion(0.2)
	po.SetOpen(false)
	po.advanceMotion(0.2)
	if po.IsOpen() {
		t.Fatal("popover must be closed after leave motion")
	}

	cp := DefaultPopconfirmProps()
	cp.Title = "confirm"
	pc := BuildPopconfirm(ctx, cp)
	pc.SetOpen(true)
	if !pc.motionRunning() {
		t.Fatal("popconfirm open must start motion")
	}
	pc.advanceMotion(0.2)
	pc.SetOpen(false)
	pc.advanceMotion(0.2)
	if pc.IsOpen() {
		t.Fatal("popconfirm must be closed after leave motion")
	}

	// reduced-motion snaps immediately.
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	tt2 := BuildTooltip(rm, tp)
	tt2.SetOpen(true)
	if tt2.motionRunning() || tt2.motion != 1 {
		t.Fatal("reduced-motion tooltip must snap open")
	}
}
