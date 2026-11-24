package rendering

import "testing"

// TestRenderBox_FillParentChildless pins the childless background contract:
// FillParent expands to bounded constraints (so a plain DecoratedBox with no
// sized child still shows its background) and stays 0 under unbounded axes.
func TestRenderBox_FillParentChildless(t *testing.T) {
	b := NewRenderBox()
	b.FillParent = true
	if sz := b.Layout(Constraints{MaxWidth: 120, MaxHeight: 54}); sz.Width != 120 || sz.Height != 54 {
		t.Fatalf("bounded fill = %v, want 120x54", sz)
	}
	b.MarkNeedsLayout()
	if sz := b.Layout(Constraints{MaxWidth: 300, MaxHeight: Unbounded}); sz.Width != 300 || sz.Height != 0 {
		t.Fatalf("unbounded fill = %v, want 300x0", sz)
	}
}
