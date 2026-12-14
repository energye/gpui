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

	"github.com/energye/gpui/ui/rendering"
)

func TestBreadcrumbMenuToggle(t *testing.T) {
	p := BreadcrumbProps{TrackID: "bc", DropdownIcon: true, Items: []BreadcrumbItem{
		{Title: "A"},
		{Title: "B", Menu: &BreadcrumbMenu{Items: []MenuItem{{Key: "1", Label: "One"}}}},
	}}
	in := BuildBreadcrumb(DefaultScopeCtx(), p)
	in.popups = NewPopupRegistry()
	in.outerRO = in.Outer()
	in.itemRects = []rendering.Rect{{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 10, Y: 16}}, {Min: rendering.Point{X: 20, Y: 0}, Max: rendering.Point{X: 40, Y: 16}}}
	in.toggleMenu(1)
	if in.openMenu != 1 || len(in.popups.Entries()) != 1 {
		t.Fatalf("menu not opened: open=%d entries=%d", in.openMenu, len(in.popups.Entries()))
	}
	in.toggleMenu(1)
	if in.openMenu != -1 || len(in.popups.Entries()) != 0 {
		t.Fatalf("menu not closed")
	}
	if got := in.displayText(p.Items[1]); got != "B ▾" {
		t.Fatalf("dropdown text = %q", got)
	}
}
