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

func TestTabsEditableLayout(t *testing.T) {
	p := DefaultTabsProps()
	p.Type = "editable-card"
	p.Items = []TabItem{
		{Key: "1", Label: "Tab 1"},
		{Key: "2", Label: "Tab 2", Closable: false, ClosableSet: true},
		{Key: "3", Label: "Tab 3"},
	}
	in := BuildTabs(DefaultScopeCtx(), p)
	if len(in.closeRects) != 2 {
		t.Fatalf("close rects = %d want 2 (default closable, explicit false hidden)", len(in.closeRects))
	}
	if _, ok := in.closeRects["2"]; ok {
		t.Fatal("closable=false tab must not expose a close hot zone")
	}
	if got := in.addRect.Max.X - in.addRect.Min.X; got != in.r.CardHeight {
		t.Fatalf("add button width = %v want %v", got, in.r.CardHeight)
	}
	if in.addRegion == nil {
		t.Fatal("add button region missing")
	}
}

func TestTabsEditableOnEdit(t *testing.T) {
	var gotKey, gotAction string
	p := DefaultTabsProps()
	p.Type = "editable-card"
	p.Items = []TabItem{{Key: "1", Label: "Tab 1"}, {Key: "2", Label: "Tab 2"}}
	p.OnEdit = func(key, action string) { gotKey, gotAction = key, action }
	in := BuildTabs(DefaultScopeCtx(), p)
	in.addRegion.OnTap()
	if gotKey != "" || gotAction != "add" {
		t.Fatalf("add => (%q,%q), want (\"\",\"add\")", gotKey, gotAction)
	}
	in.closeRegions["1"].OnTap()
	if gotKey != "1" || gotAction != "remove" {
		t.Fatalf("remove => (%q,%q), want (\"1\",\"remove\")", gotKey, gotAction)
	}
}

func TestTabsEditableHideAddAndCustomGlyphs(t *testing.T) {
	p := DefaultTabsProps()
	p.Type = "editable-card"
	p.HideAdd = true
	p.AddIcon = "Plus"
	p.RemoveIcon = "x"
	p.Items = []TabItem{{Key: "1", Label: "Tab 1", CloseIcon: "−"}}
	in := BuildTabs(DefaultScopeCtx(), p)
	if in.addRect.Max.X > in.addRect.Min.X || in.addRegion != nil {
		t.Fatal("hideAdd must suppress the nav-add button")
	}
	if _, ok := in.closeRects["1"]; !ok {
		t.Fatal("literal closeIcon must keep the close hot zone")
	}
}
