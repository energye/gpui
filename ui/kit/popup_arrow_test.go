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

	"github.com/energye/gpui/ui/overlay"
)

func TestPopupArrowPointAtCenter(t *testing.T) {
	const (
		ow, oh        = 200.0, 100.0
		anchorCx      = 100.0
		anchorCy      = 50.0
		originX       = 0.0
		originY       = 0.0
		box           = 16.0
	)
	x, _ := PopupArrowBox(overlay.TopLeft, ow, oh, anchorCx, anchorCy, originX, originY, box)
	if x != 12 {
		t.Fatalf("default topLeft x=%v want 12", x)
	}
	x, _ = PopupArrowBoxPoint(overlay.TopLeft, ow, oh, anchorCx, anchorCy, originX, originY, box, true)
	if x != anchorCx-box/2 {
		t.Fatalf("pointAtCenter topLeft x=%v want %v", x, anchorCx-box/2)
	}
	_, y := PopupArrowBox(overlay.RightTop, ow, oh, anchorCx, anchorCy, originX, originY, box)
	if y != 8 {
		t.Fatalf("default rightTop y=%v want 8", y)
	}
	_, y = PopupArrowBoxPoint(overlay.RightTop, ow, oh, anchorCx, anchorCy, originX, originY, box, true)
	if y != anchorCy-box/2 {
		t.Fatalf("pointAtCenter rightTop y=%v want %v", y, anchorCy-box/2)
	}
	// Center placements already aim at the anchor center; flag must not move them.
	xc, _ := PopupArrowBox(overlay.Top, ow, oh, anchorCx, anchorCy, originX, originY, box)
	xp, _ := PopupArrowBoxPoint(overlay.Top, ow, oh, anchorCx, anchorCy, originX, originY, box, true)
	if xc != xp {
		t.Fatalf("top center changed: %v vs %v", xc, xp)
	}
}
