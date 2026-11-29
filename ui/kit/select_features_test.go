package kit

import (
	"testing"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/overlay"
)

func selFeatOpts(labels ...string) []SelectOption {
	out := make([]SelectOption, len(labels))
	for i, l := range labels {
		out[i] = SelectOption{Label: l, Value: l}
	}
	return out
}

func TestSelectGroupRows(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-group"
	p.Options = []SelectOption{
		{Label: "Manager", Options: selFeatOpts("Lucy", "Tom")},
		{Label: "Engineer", Options: selFeatOpts("Jack")},
		{Label: "Solo", Value: "Solo"},
	}
	in := BuildSelect(DefaultScopeCtx(), p)
	// rows = group(Manager)+2 opts + group(Engineer)+1 opt + Solo = 6 rows
	if len(in.rows) != 6 {
		t.Fatalf("rows = %d want 6", len(in.rows))
	}
	if in.rows[0].kind != selRowGroup || in.rows[0].label != "Manager" {
		t.Fatalf("row0 = %+v want group Manager", in.rows[0])
	}
	// navSel = 4 selectable options (group headers excluded)
	if len(in.navSel) != 4 {
		t.Fatalf("navSel = %d want 4", len(in.navSel))
	}
	// nested label lookup
	if got := in.labelFor("Jack"); got != "Jack" {
		t.Fatalf("labelFor(Jack) = %q", got)
	}
}

func TestSelectGroupSearchKeepsHeader(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-group-search"
	p.ShowSearch = true
	p.Options = []SelectOption{
		{Label: "Manager", Options: selFeatOpts("Lucy", "Tom")},
		{Label: "Engineer", Options: selFeatOpts("Jack")},
	}
	in := BuildSelect(DefaultScopeCtx(), p)
	in.search = "lu" // Lucy matches only
	in.buildRows()
	// Manager header + Lucy option
	if len(in.rows) != 2 || in.rows[0].kind != selRowGroup || in.rows[0].label != "Manager" {
		t.Fatalf("rows = %+v want [group Manager, Lucy]", in.rows)
	}
	if in.rows[1].opt.Value != "Lucy" {
		t.Fatalf("row1 = %+v want Lucy", in.rows[1])
	}
}

func TestSelectFilterOptionOnSearch(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-filter"
	p.ShowSearch = true
	p.Options = selFeatOpts("Lucy", "Tom", "Jack")
	p.FilterOption = func(_ string, o SelectOption) bool { return o.Value != "Tom" }
	in := BuildSelect(DefaultScopeCtx(), p)
	in.search = "x" // filterOption runs only while searching
	in.buildRows()
	if len(in.navSel) != 2 {
		t.Fatalf("navSel = %d want 2 (Tom filtered)", len(in.navSel))
	}
	for _, o := range in.navSel {
		if o.Value == "Tom" {
			t.Fatalf("Tom should be filtered by filterOption")
		}
	}
}

func TestSelectHideSelectedHostFiltered(t *testing.T) {
	// 官方 hide-selected 演示=宿主按已选过滤 options（数据驱动），组件无需专门 prop。
	p := DefaultSelectProps()
	p.TrackID = "t-hide"
	p.Mode = SelectModeMultiple
	all := selFeatOpts("Lucy", "Tom", "Jack")
	selected := []string{"Tom"}
	var shown []SelectOption
	for _, o := range all {
		if !SelectHas(selected, o.Value) {
			shown = append(shown, o)
		}
	}
	p.Options = shown
	in := BuildSelect(DefaultScopeCtx(), p)
	if len(in.navSel) != 2 {
		t.Fatalf("navSel = %d want 2 (Tom absent from options)", len(in.navSel))
	}
}

func TestSelectTokenSeparators(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-token"
	p.Mode = SelectModeTags
	p.TokenSeparators = []string{","}
	in := BuildSelect(DefaultScopeCtx(), p)
	// 最后一个分隔符之后的段仍是"正在输入"的搜索文本，未成 tag。
	in.onSearchText("apple,banana,cherry")
	if got := in.Value(); len(got) != 2 || got[0] != "apple" || got[1] != "banana" {
		t.Fatalf("values = %v want [apple banana]", got)
	}
	if in.search != "cherry" {
		t.Fatalf("search = %q want cherry (trailing)", in.search)
	}
	// 敲入分隔符完成 cherry → 成 tag，搜索清空。
	in.onSearchText("cherry,")
	if got := in.Value(); len(got) != 3 || got[2] != "cherry" {
		t.Fatalf("values = %v want [apple banana cherry]", got)
	}
	if in.search != "" {
		t.Fatalf("search = %q want empty", in.search)
	}
	// 无分隔符的键入只更新搜索文本。
	in.onSearchText("grape")
	if in.search != "grape" || len(in.Value()) != 3 {
		t.Fatalf("typing grape: search=%q value=%v", in.search, in.Value())
	}
}

func TestSelectLabelInValue(t *testing.T) {
	var got []SelectLabeledValue
	p := DefaultSelectProps()
	p.TrackID = "t-label"
	p.Options = selFeatOpts("Lucy", "Tom")
	p.LabelInValue = true
	p.OnChangeLabeled = func(v []SelectLabeledValue) { got = v }
	in := BuildSelect(DefaultScopeCtx(), p)
	in.selectOption(SelectOption{Label: "Lucy", Value: "Lucy"})
	if len(got) != 1 || got[0].Value != "Lucy" || got[0].Label != "Lucy" {
		t.Fatalf("labeled = %+v want [{Lucy Lucy}]", got)
	}
}

func TestSelectVirtualWindowScroll(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-virtual"
	p.Open = true
	p.OpenSet = true
	p.Options = selFeatOpts("a", "b", "c", "d", "e", "f", "g", "h", "i", "j") // 10*32=320 > 256
	in := BuildSelect(DefaultScopeCtx(), p)
	if in.contentH != 320 {
		t.Fatalf("contentH = %v want 320", in.contentH)
	}
	if in.listH != in.r.ListHeight {
		t.Fatalf("listH = %v want %v (clamped)", in.listH, in.r.ListHeight)
	}
	if !in.onWheel(input.PointerEvent{ScrollY: 32}) {
		t.Fatalf("wheel down should scroll")
	}
	if in.scrollTop != 32 {
		t.Fatalf("scrollTop = %v want 32", in.scrollTop)
	}
	in.onWheel(input.PointerEvent{ScrollY: 1000})
	if in.scrollTop != in.contentH-in.listH {
		t.Fatalf("scrollTop = %v want max %v", in.scrollTop, in.contentH-in.listH)
	}
	in.onWheel(input.PointerEvent{ScrollY: -1000})
	if in.scrollTop != 0 {
		t.Fatalf("scrollTop = %v want 0", in.scrollTop)
	}
	// virtual=false paints all rows (no window), still clamped height
	p.Virtual = false
	p.VirtualSet = true
	in2 := BuildSelect(DefaultScopeCtx(), p)
	if in2.listH != in2.r.ListHeight {
		t.Fatalf("non-virtual listH = %v want clamped %v", in2.listH, in2.r.ListHeight)
	}
}

func TestSelectActiveNavigation(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "t-nav"
	p.Open = true
	p.OpenSet = true
	p.Options = selFeatOpts("a", "b", "c")
	in := BuildSelect(DefaultScopeCtx(), p)
	if in.active != 0 {
		t.Fatalf("default active = %d want 0 (defaultActiveFirstOption)", in.active)
	}
	in.onSearchKey(input.KeyEvent{Key: input.KeyArrowDown})
	if in.active != 1 {
		t.Fatalf("after down active = %d want 1", in.active)
	}
	in.onSearchKey(input.KeyEvent{Key: input.KeyEnter})
	if vals := in.Value(); len(vals) != 1 || vals[0] != "b" {
		t.Fatalf("enter selected %v want [b]", vals)
	}
}

func TestSelectPlacementMapping(t *testing.T) {
	if selectPlacement(SelectPlacementTopRight) != overlay.TopRight {
		t.Fatalf("topRight mapping wrong")
	}
	if selectPlacement(SelectPlacementBottomRight) != overlay.BottomRight {
		t.Fatalf("bottomRight mapping wrong")
	}
	if selectPlacement("") != overlay.BottomLeft { // zero value default
		t.Fatalf("empty mapping want BottomLeft")
	}
}
