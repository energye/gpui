package kit

import "testing"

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
