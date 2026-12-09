package kit

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

// TestMasonryLayout_ShortestColumn pins waterfall placement: items go to the
// currently shortest column and onLayoutChange placement matches.
func TestMasonryLayout_ShortestColumn(t *testing.T) {
	items := []MasonryItem{
		{Key: "a", Height: 100}, {Key: "b", Height: 60}, {Key: "c", Height: 40},
		{Key: "d", Height: 50}, {Key: "e", Height: 30}, {Key: "f", Height: 20},
	}
	pls, h := MasonryLayout(items, 3, 10, 10, 320)
	if len(pls) != 6 {
		t.Fatalf("placements = %d", len(pls))
	}
	// colW = (320-20)/3 = 100; gapY=10.
	wantCol := []int{0, 1, 2, 2, 1, 0}
	for i, pl := range pls {
		if pl.Column != wantCol[i] {
			t.Fatalf("item %d column = %d, want %d (all=%v)", i, pl.Column, wantCol[i], pls)
		}
		if pl.W != 100 {
			t.Fatalf("item %d width = %v, want 100", i, pl.W)
		}
	}
	// 列高：col0=100, col1=60+10+50+10+20=150, col2=40+10+30=80 → H=150
	if h != 130 {
		t.Fatalf("height = %v, want 130", h)
	}
	if pls[3].Y != 50 {
		t.Fatalf("d.y = %v, want 50", pls[3].Y)
	}
}

// TestMasonryColumns_Responsive pins fixed + breakpoint column resolution.
func TestMasonryColumns_Responsive(t *testing.T) {
	p := DefaultMasonryProps()
	if got := MasonryColumns(p); got != 3 {
		t.Fatalf("default columns = %d, want 3", got)
	}
	p.Columns = 4
	if got := MasonryColumns(p); got != 4 {
		t.Fatalf("fixed columns = %d, want 4", got)
	}
	p.ResponsiveColumns = map[string]int{"md": 2, "lg": 6}
	p.Breakpoint = "lg"
	if got := MasonryColumns(p); got != 6 {
		t.Fatalf("lg columns = %d, want 6", got)
	}
	p.Breakpoint = "xs"
	if got := MasonryColumns(p); got != 4 {
		t.Fatalf("unmatched breakpoint = %d, want fallback 4", got)
	}
}

// TestMasonry_ExplicitColumn pins item.column forcing.
func TestMasonry_ExplicitColumn(t *testing.T) {
	items := []MasonryItem{{Key: "a", Height: 10, Column: 3}, {Key: "b", Height: 10}}
	pls, _ := MasonryLayout(items, 3, 0, 0, 300)
	if pls[0].Column != 2 {
		t.Fatalf("forced column = %d, want 2 (1-based→0-based)", pls[0].Column)
	}
}

// 自动测高：Height=0 的项按 itemRender 实际内容高度参与最短列布局。
func TestMasonryAutoHeightMeasurement(t *testing.T) {
	var got []MasonryPlacement
	p := DefaultMasonryProps()
	p.Columns = 2
	p.GapY = 10
	p.Width = 300
	p.Items = []MasonryItem{
		{Key: "a", Render: func(MasonryItem) Widget { return SizedBox(0, 70, nil) }},
		{Key: "b", Render: func(MasonryItem) Widget { return SizedBox(0, 40, nil) }},
	}
	p.OnLayoutChange = func(ps []MasonryPlacement) { got = append([]MasonryPlacement(nil), ps...) }
	root, release := HeadlessTree(Masonry(p), 400, 1000)
	defer release()
	if root == nil || len(got) != 2 {
		t.Fatalf("placements = %d root=%v", len(got), root != nil)
	}
	if got[0].H != 70 || got[1].H != 40 {
		t.Fatalf("auto heights = %v/%v want 70/40", got[0].H, got[1].H)
	}
}

// Fresh=true 时内容高度变化触发重新测量；false 使用首次测高缓存。
func TestMasonryFreshReMeasure(t *testing.T) {
	grow := false
	var got []MasonryPlacement
	p := DefaultMasonryProps()
	p.Columns = 1
	p.Width = 200
	p.Fresh = true
	p.Items = []MasonryItem{{Key: "a", Render: func(MasonryItem) Widget {
		h := 40.0
		if grow {
			h = 120
		}
		return SizedBox(0, h, nil)
	}}}
	p.OnLayoutChange = func(ps []MasonryPlacement) { got = append([]MasonryPlacement(nil), ps...) }
	tree := newElementTree(DefaultScopeCtx(), Masonry(p))
	defer tree.Unmount()
	layout := func() {
		ro := tree.RenderObject()
		if ro == nil {
			t.Fatal("nil masonry root")
		}
		ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 200, MinHeight: 0, MaxHeight: 1000})
	}
	layout()
	if len(got) != 1 || got[0].H != 40 {
		t.Fatalf("initial auto height = %#v want 40", got)
	}
	grow = true
	tree.SetRoot(Masonry(p))
	layout()
	if len(got) != 1 || got[0].H != 120 {
		t.Fatalf("fresh auto height = %#v want 120", got)
	}
}
