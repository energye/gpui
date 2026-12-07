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

// TestHeightTransitionLayout pins natural child layout + fractional own height.
func TestHeightTransitionLayout(t *testing.T) {
	child := NewRenderBox()
	child.FixedWidth, child.FixedHeight = 120, 60
	h := NewHeightTransition(child, 0.5)
	sz := h.Layout(Constraints{MaxWidth: 200, MaxHeight: Unbounded})
	if sz.Width != 120 || sz.Height != 30 {
		t.Fatalf("height transition size = %vx%v, want 120x30", sz.Width, sz.Height)
	}
	h = NewHeightTransition(child, 0)
	if sz := h.Layout(Constraints{MaxWidth: 200, MaxHeight: Unbounded}); sz.Height != 0 {
		t.Fatalf("zero progress height = %v", sz.Height)
	}
}
