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

func tabsDiffItems(n int) []TabItem {
	out := make([]TabItem, n)
	for i := range out {
		out[i] = TabItem{Key: string(rune('1' + i)), Label: "Tab " + string(rune('1'+i)), Children: "Content"}
	}
	return out
}

func TestTabsVerticalPlacement(t *testing.T) {
	p := DefaultTabsProps()
	p.Width = 600
	p.Items = tabsDiffItems(3)
	p.TabPlacement = "left"
	in := BuildTabs(DefaultScopeCtx(), p)
	if !in.vertical() || in.placement != "left" {
		t.Fatalf("placement = %q vertical=%v", in.placement, in.vertical())
	}
	r1, r2 := in.tabRects["1"], in.tabRects["2"]
	if r2.Min.Y <= r1.Min.Y || r2.Max.X-r2.Min.X <= 0 {
		t.Fatalf("vertical tab rects not stacked: %+v %+v", r1, r2)
	}
	if in.barW <= 0 || in.contentX <= in.barW {
		t.Fatalf("barW=%v contentX=%v", in.barW, in.contentX)
	}
}

func TestTabsOverflowMore(t *testing.T) {
	p := DefaultTabsProps()
	p.Width = 240
	p.Items = tabsDiffItems(6)
	in := BuildTabs(DefaultScopeCtx(), p)
	if !in.moreVisible || len(in.moreHidden) == 0 {
		t.Fatalf("overflow not folded: visible=%v hidden=%d", in.moreVisible, len(in.moreHidden))
	}
	if len(in.tabRects) >= len(p.Items) {
		t.Fatalf("all tabs laid out despite overflow: %d", len(in.tabRects))
	}
	if in.moreRect.Max.X <= in.moreRect.Min.X {
		t.Fatal("more hot zone missing")
	}
}

func TestTabsIndicatorAlign(t *testing.T) {
	p := DefaultTabsProps()
	p.Width = 400
	p.Items = tabsDiffItems(2)
	p.Indicator = &TabsIndicator{Size: 10, SizeSet: true, Align: "center"}
	in := BuildTabs(DefaultScopeCtx(), p)
	ink := in.inkRectCurrent()
	if got := ink.Max.X - ink.Min.X; got != 10 {
		t.Fatalf("indicator width = %v want 10", got)
	}
	rc := in.tabRects[in.ActiveKey()]
	if ink.Min.X <= rc.Min.X || ink.Max.X >= rc.Max.X {
		t.Fatalf("indicator not centered in tab: ink=%+v tab=%+v", ink, rc)
	}
}

func TestTabsCustomBarBodyOnly(t *testing.T) {
	p := DefaultTabsProps()
	p.Width = 400
	p.Items = tabsDiffItems(2)
	in := BuildTabs(DefaultScopeCtx(), p)
	bodyH := in.h
	in.SetCustomBar(30)
	if in.h != in.bodyHeight() || in.h >= bodyH {
		t.Fatalf("custom bar body height = %v (default %v body %v)", in.h, bodyH, in.bodyHeight())
	}
	if in.outer == nil || in.region != nil {
		t.Fatal("body-only mode must expose a plain face")
	}
}

func TestTabsMoreToggle(t *testing.T) {
	p := DefaultTabsProps()
	p.Width = 240
	p.Items = tabsDiffItems(6)
	in := BuildTabs(DefaultScopeCtx(), p)
	if in.moreRegion == nil {
		t.Fatal("more region missing")
	}
	in.moreRegion.OnTap()
	if !in.MoreOpen() {
		t.Fatal("more tap did not open the collapse menu")
	}
}
