//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import "testing"

// stackWithOverlay builds content + a same-size paint-only box layered on top.
func stackWithOverlay(transparent bool) (*RenderStack, *RenderColorBox, *RenderBox) {
	content := NewRenderColorBox(100, 50, 1, 1, 1, 1)
	overlay := NewRenderBox()
	overlay.FixedWidth, overlay.FixedHeight = 100, 50
	overlay.OnPaint = func(*PaintContext, Size) {}
	overlay.SetHitTransparent(transparent)
	s := NewRenderStack([]StackItem{{Child: content}, {Child: overlay}})
	s.Layout(Constraints{MaxWidth: 400, MaxHeight: 300})
	return s, content, overlay
}

// TestRenderBox_HitTransparentOverlayLetsContentHit pins the decoration-layer
// contract: a hit-transparent overlay still paints on top but never wins hit
// testing, so the content beneath stays clickable (CSS pointer-events:none).
func TestRenderBox_HitTransparentOverlayLetsContentHit(t *testing.T) {
	s, content, _ := stackWithOverlay(true)
	hit := s.HitTest(Point{X: 50, Y: 25})
	if hit != content.Self {
		t.Fatalf("hit = %T, want content beneath the decoration layer", hit)
	}
}

// TestRenderBox_HitTransparentDefaultUnchanged guards the default: without the
// flag the topmost overlay keeps winning, exactly as before the capability.
func TestRenderBox_HitTransparentDefaultUnchanged(t *testing.T) {
	s, _, overlay := stackWithOverlay(false)
	hit := s.HitTest(Point{X: 50, Y: 25})
	if hit != overlay.Self {
		t.Fatalf("hit = %T, want topmost overlay by default", hit)
	}
}