//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import "testing"

// TestPaintedTextObserver verifies the L0 probe hook sees detached text labels
// drawn through PaintChildAt, with absolute origin coordinates.
func TestPaintedTextObserver(t *testing.T) {
	lbl := NewRenderText("hello")
	lbl.SetColor(0, 0, 0, 1)
	lbl.Layout(Tight(40, 16))

	var gotX, gotY, gotW, gotH float64
	var seen string
	prev := SetPaintedTextObserver(func(n *RenderText, x, y, w, h float64) {
		seen = n.Text
		gotX, gotY, gotW, gotH = x, y, w, h
	})
	defer SetPaintedTextObserver(prev)

	root := NewRenderBox()
	root.FixedWidth, root.FixedHeight = 100, 50
	var pc PaintContext
	pc.Scale = 1
	pc.OriginX, pc.OriginY = 3, 4
	pc.PaintChildAt(lbl, 10, 20)

	if seen != "hello" {
		t.Fatalf("observer text=%q, want hello", seen)
	}
	if gotX != 13 || gotY != 24 || gotW != 40 || gotH != 16 {
		t.Fatalf("observer rect=(%v,%v %vx%v), want (13,24 40x16)", gotX, gotY, gotW, gotH)
	}
}
