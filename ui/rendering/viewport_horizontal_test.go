package rendering

import "testing"

// TestViewport_HorizontalAxis pins the two-axis viewport: AllowHorizontal derives
// a width-based maxScrollX and clamps X, while the default vertical viewport keeps
// scrollX pinned to 0 (Flutter vertical ScrollView semantics).
func TestViewport_HorizontalAxis(t *testing.T) {
	wide := NewRenderColorBox(800, 40, 1, 0, 0, 1)
	v := NewRenderViewport(wide)
	v.AllowHorizontal = true
	v.FixedWidth, v.FixedHeight = 300, 100
	v.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	if got := v.MaxScrollX(); got != 500 {
		t.Fatalf("maxScrollX = %v, want 500", got)
	}
	v.SetScrollOffset(120, 0)
	if off := v.ScrollOffset(); off.X != 120 || off.Y != 0 {
		t.Fatalf("offset = %v, want (120,0)", off)
	}
	v.SetScrollOffset(900, 0)
	if off := v.ScrollOffset(); off.X != 500 {
		t.Fatalf("clamped X = %v, want 500", off.X)
	}

	plain := NewRenderViewport(NewRenderColorBox(800, 40, 0, 1, 0, 1))
	plain.FixedWidth, plain.FixedHeight = 300, 100
	plain.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	plain.SetScrollOffset(120, 0)
	if off := plain.ScrollOffset(); off.X != 0 {
		t.Fatalf("vertical viewport X = %v, want 0", off.X)
	}
	if plain.MaxScrollX() != 0 {
		t.Fatalf("vertical viewport maxScrollX = %v, want 0", plain.MaxScrollX())
	}
}
