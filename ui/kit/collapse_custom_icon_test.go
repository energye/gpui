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

func TestCollapseCustomExpandIconAndExtra(t *testing.T) {
	p := CollapseProps{
		TrackID:             "collapse-custom",
		DefaultActiveKey:    []string{"a"},
		ExpandIconPlacement: "start",
		ExpandIcon: func(active bool) Widget {
			if active {
				return Text("▼")
			}
			return Text("▶")
		},
		Items: []CollapseItem{
			{Key: "a", Label: "Panel A", Children: "Body A", ExtraWidget: Text("EXTRA")},
			{Key: "b", Label: "Panel B", Children: "Body B"},
		},
	}
	ro, release := HeadlessTreeWithTheme(Collapse(p), theme.DefaultTokens(), 500, 400)
	defer release()
	rects := TrackedRects(ro)
	if _, ok := rects["collapse-custom#icon-a"]; !ok {
		t.Fatal("custom expand icon anchor missing")
	}
	if _, ok := rects["collapse-custom#extra-a"]; !ok {
		t.Fatal("custom extra anchor missing")
	}
	if ro.Size().Width <= 0 || ro.Size().Height <= 0 {
		t.Fatalf("collapse size = %vx%v", ro.Size().Width, ro.Size().Height)
	}
}
