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

func TestMenuItemLabelExtraWidget(t *testing.T) {
	p := MenuProps{
		TrackID: "menu-item-w", Width: 220,
		Items: []MenuItem{
			{Key: "a", Label: "Plain", LabelWidget: Text("Rich label"), ExtraWidget: Text("EXTRA")},
			{Key: "b", Label: "B"},
		},
	}
	ro, release := HeadlessTreeWithTheme(Menu(p), theme.DefaultTokens(), 400, 400)
	defer release()
	rects := TrackedRects(ro)
	if _, ok := rects["menu-item-w#label-a"]; !ok {
		t.Fatal("menu label widget anchor missing")
	}
	if _, ok := rects["menu-item-w#extra-a"]; !ok {
		t.Fatal("menu extra widget anchor missing")
	}
	if ro.Size().Width <= 0 || ro.Size().Height <= 0 {
		t.Fatalf("menu size = %vx%v", ro.Size().Width, ro.Size().Height)
	}
}
