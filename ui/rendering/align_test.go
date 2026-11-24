package rendering

import (
	"testing"
)

// TestAlignBox_LayoutDrivenOffset verifies Flutter Align semantics: the child
// offset is derived from parent size × alignment, and re-computed when the
// parent constraints change (resize) — no imperative coordinates involved.
func TestAlignBox_LayoutDrivenOffset(t *testing.T) {
	hot := NewRenderColorBox(100, 100, 1, 0, 0, 1)
	align := NewRenderAlignBox(hot, 0.5, 0.5) // centered

	sz := align.Layout(Constraints{MinWidth: 0, MaxWidth: 900, MinHeight: 0, MaxHeight: 600})
	if sz.Width != 900 || sz.Height != 600 {
		t.Fatalf("align size = %v, want 900x600 (fills parent)", sz)
	}
	off := hot.Offset()
	if off.X != 400 || off.Y != 250 {
		t.Fatalf("centered offset = %v, want (400,250)", off)
	}

	// Parent resize → layout re-run with new constraints → offset follows.
	align.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: 300})
	off = hot.Offset()
	if off.X != 200 || off.Y != 100 {
		t.Fatalf("resized centered offset = %v, want (200,100)", off)
	}

	// Corner alignments.
	align.SetAlignment(0, 0)
	align.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: 300})
	if off = hot.Offset(); off.X != 0 || off.Y != 0 {
		t.Fatalf("top-left offset = %v, want (0,0)", off)
	}
	align.SetAlignment(1, 1)
	align.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: 300})
	if off = hot.Offset(); off.X != 400 || off.Y != 200 {
		t.Fatalf("bottom-right offset = %v, want (400,200)", off)
	}
}

// TestAlignBox_SetAlignmentDirties ensures alignment change repositions the
// child directly without paint marks: pure offset moves reuse the cached
// texture via blit old∪new damage (like AbsoluteBox.Place, d75dfe86), so
// SetAlignment must NOT dirty paint — content changes need an explicit
// MarkNeedsPaint by the caller.
func TestAlignBox_SetAlignmentDirties(t *testing.T) {
	hot := NewRenderColorBox(100, 100, 1, 0, 0, 1)
	align := NewRenderAlignBox(hot, 0.5, 0.5)
	align.Layout(Constraints{MinWidth: 0, MaxWidth: 900, MinHeight: 0, MaxHeight: 600})
	align.clearLayoutDirty()
	align.clearPaintDirty()
	hot.clearPaintDirty()

	align.SetAlignment(0.9, 0.5)
	if align.NeedsLayout() {
		t.Fatal("SetAlignment must NOT mark layout dirty (offset moves directly)")
	}
	if align.NeedsPaint() {
		t.Fatal("SetAlignment must NOT mark align paint dirty (pure move blits, no re-record)")
	}
	if hot.NeedsPaint() {
		t.Fatal("SetAlignment must NOT mark child paint dirty (pure move blits; caller marks on content change)")
	}
	if off := hot.Offset(); off.X != 720 || off.Y != 250 {
		t.Fatalf("after SetAlignment offset = %v, want (720,250)", off)
	}
}

// TestAlignBox_UnboundedShrinkWraps pins Flutter RenderPositionedBox: under an
// unbounded axis the box shrinks to the child instead of expanding to the
// constraint max (the old 1e9 expansion pushed composed content out of clips —
// Result/notification windows painted nothing).
func TestAlignBox_UnboundedShrinkWraps(t *testing.T) {
	child := NewRenderColorBox(120, 40, 1, 0, 0, 1)
	align := NewRenderAlignBox(child, 0.5, 0.5)
	sz := align.Layout(Constraints{MinWidth: 0, MaxWidth: 500, MinHeight: 0, MaxHeight: Unbounded})
	if sz.Width != 500 || sz.Height != 40 {
		t.Fatalf("size = %v, want 500x40 (width fills, height shrink-wraps)", sz)
	}
	if off := child.Offset(); off.X != 190 || off.Y != 0 {
		t.Fatalf("offset = %v, want (190,0)", off)
	}
	both := NewRenderAlignBox(NewRenderColorBox(30, 20, 0, 1, 0, 1), 0.5, 0.5)
	if s := both.Layout(Constraints{MaxWidth: Unbounded, MaxHeight: Unbounded}); s.Width != 30 || s.Height != 20 {
		t.Fatalf("both-unbounded size = %v, want 30x20", s)
	}
}
