//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestStepsIconRenderOverlay(t *testing.T) {
	p := StepsProps{
		TrackID: "steps-icon", Width: 400,
		Items: []StepsItem{{Title: "A"}, {Title: "B"}},
		IconRender: func(item StepsItem, index int, status StepsStatus) Widget {
			return Text("★")
		},
	}
	ro, release := HeadlessTreeWithTheme(Steps(p), theme.DefaultTokens(), 500, 300)
	defer release()
	rects := TrackedRects(ro)
	if _, ok := rects["steps-icon#icustom0"]; !ok {
		t.Fatal("steps custom icon 0 missing")
	}
	if _, ok := rects["steps-icon#icustom1"]; !ok {
		t.Fatal("steps custom icon 1 missing")
	}
	if ro.Size().Width <= 0 || ro.Size().Height <= 0 {
		t.Fatalf("steps size = %vx%v", ro.Size().Width, ro.Size().Height)
	}
}
