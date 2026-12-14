package rendering

import "testing"

// TestRenderCompactBoxLayout pins the compact border-collapse layout: children
// sit edge to edge (offsets cumulative, no gap), the box sizes to the sum of
// widths × tallest member, and dividers land on member right edges (excluding
// the last).
func TestRenderCompactBoxLayout(t *testing.T) {
	b := NewRenderCompactBox()
	c1 := NewRenderColorBox(100, 32, 1, 0, 0, 1)
	c2 := NewRenderColorBox(60, 32, 0, 1, 0, 1)
	c3 := NewRenderColorBox(40, 32, 0, 0, 1, 1)
	b.AddChild(c1)
	b.AddChild(c2)
	b.AddChild(c3)

	loose := Constraints{MinWidth: 0, MaxWidth: 1000, MinHeight: 0, MaxHeight: 1000}
	sz := b.Layout(loose)
	if sz.Width != 200 || sz.Height != 32 {
		t.Fatalf("size = %.0fx%.0f want 200x32", sz.Width, sz.Height)
	}
	if c1.Offset().X != 0 || c2.Offset().X != 100 || c3.Offset().X != 160 {
		t.Fatalf("offsets = %.0f,%.0f,%.0f want 0,100,160", c1.Offset().X, c2.Offset().X, c3.Offset().X)
	}
	bd := b.boundaries()
	if len(bd) != 2 || bd[0] != 100 || bd[1] != 160 {
		t.Fatalf("boundaries = %v want [100 160]", bd)
	}
}

func TestRenderCompactBoxVerticalAndRTL(t *testing.T) {
	v := NewRenderCompactBox()
	v.Vertical = true
	v.AddChild(NewRenderColorBox(80, 20, 1, 0, 0, 1))
	v.AddChild(NewRenderColorBox(60, 30, 0, 1, 0, 1))
	sz := v.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: 500})
	if sz.Width != 80 || sz.Height != 50 {
		t.Fatalf("vertical size = %.0fx%.0f", sz.Width, sz.Height)
	}
	if bd := v.boundaries(); len(bd) != 1 || bd[0] != 20 {
		t.Fatalf("vertical boundaries = %v", bd)
	}
	r := NewRenderCompactBox()
	r.RTL = true
	c1 := NewRenderColorBox(100, 32, 1, 0, 0, 1)
	c2 := NewRenderColorBox(60, 32, 0, 1, 0, 1)
	r.AddChild(c1)
	r.AddChild(c2)
	r.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: 500})
	if c1.Offset().X != 60 || c2.Offset().X != 0 {
		t.Fatalf("rtl offsets = %.0f,%.0f", c1.Offset().X, c2.Offset().X)
	}
}
