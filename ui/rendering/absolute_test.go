package rendering_test

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

func TestAbsoluteBox_PreservesOffsets(t *testing.T) {
	root := rendering.NewAbsoluteBox(200, 100)
	a := rendering.NewRenderColorBox(40, 20, 1, 0, 0, 1)
	b := rendering.NewRenderColorBox(40, 20, 0, 1, 0, 1)
	root.Place(a, 10, 15)
	root.Place(b, 80, 40)
	root.Layout(rendering.Tight(200, 100))
	if a.Offset().X != 10 || a.Offset().Y != 15 {
		t.Fatalf("a offset=%v", a.Offset())
	}
	if b.Offset().X != 80 || b.Offset().Y != 40 {
		t.Fatalf("b offset=%v", b.Offset())
	}
	// Second layout must not clobber
	root.Layout(rendering.Tight(200, 100))
	if a.Offset().X != 10 || b.Offset().Y != 40 {
		t.Fatal("offsets clobbered on second layout")
	}
}

// TestAbsoluteBox_UnboundedBoundsChildren pins the second Flutter shrink-wrap
// fix: a zero-Fixed box under an unbounded axis sizes to its placed children
// instead of expanding to 1e9 (overlay hosts used to sit off every clip).
func TestAbsoluteBox_UnboundedBoundsChildren(t *testing.T) {
	box := rendering.NewAbsoluteBox(0, 0)
	child := rendering.NewRenderColorBox(60, 24, 1, 0, 0, 1)
	box.Place(child, 0, 0)
	sz := box.Layout(rendering.Constraints{MaxWidth: 400, MaxHeight: rendering.Unbounded})
	if sz.Width != 400 || sz.Height != 24 {
		t.Fatalf("size = %v, want 400x24", sz)
	}
	if off := child.Offset(); off.X != 0 || off.Y != 0 {
		t.Fatalf("child offset moved: %v", off)
	}
	// Bounded parent still fills exactly as before (window root contract).
	root := rendering.NewAbsoluteBox(0, 0)
	root.Layout(rendering.Tight(300, 200))
	if s := root.Size(); s.Width != 300 || s.Height != 200 {
		t.Fatalf("tight root size = %v, want 300x200", s)
	}
}
