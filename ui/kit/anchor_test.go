//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

// anchorTestTree builds: row[ anchorA(box 10x10 at 0,0), anchorB(box 20x20 at 10,0), nested: anchorB(box at 30,5) ]
// and verifies enumeration order (build order), index assignment, absolute
// rects and frac→point resolution.
func anchorTestTree() rendering.RenderObject {
	box := func(w, h float64) rendering.RenderObject {
		return rendering.NewRenderColorBox(w, h, 0, 0, 0, 0)
	}
	a := box(10, 10)
	TagAnchor(a, "t-a", AnchorInteractive)
	b1 := box(20, 20)
	TagAnchor(b1, "t-b", AnchorPassive)
	b2 := box(5, 5)
	TagAnchor(b2, "t-b", AnchorInteractive)
	row := rendering.NewRenderFlex(true, 0, 0, false, []rendering.FlexItem{
		{Child: a}, {Child: b1}, {Child: b2},
	})
	row.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 50})
	return row
}

func TestAnchorCollectOrderAndRects(t *testing.T) {
	root := anchorTestTree()
	hits := AnchorHits(root)
	if len(hits) != 3 {
		t.Fatalf("want 3 anchors, got %d (%v)", len(hits), hits)
	}
	// Build order: t-a, t-b(passive), t-b(interactive).
	want := []struct {
		name  string
		index int
		kind  rendering.AnchorKind
		rect  rendering.Rect
	}{
		{"t-a", 0, AnchorInteractive, rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 10, Y: 10}}},
		{"t-b", 0, AnchorPassive, rendering.Rect{Min: rendering.Point{X: 10, Y: 0}, Max: rendering.Point{X: 30, Y: 20}}},
		{"t-b", 1, AnchorInteractive, rendering.Rect{Min: rendering.Point{X: 30, Y: 0}, Max: rendering.Point{X: 35, Y: 5}}},
	}
	for i, w := range want {
		h := hits[i]
		if h.Name != w.name || h.Index != w.index || h.Kind != w.kind {
			t.Fatalf("hit[%d] = %v, want %s#%d kind %v", i, h, w.name, w.index, w.kind)
		}
		if h.Rect != w.rect {
			t.Fatalf("hit[%d] rect = %v, want %v", i, h.Rect, w.rect)
		}
	}
}

func TestAnchorResolveTarget(t *testing.T) {
	root := anchorTestTree()
	// Center of t-a → (5,5).
	p, _, ok := ResolveTarget(root, AnchorTarget{Anchor: "t-a"})
	if !ok || p != (rendering.Point{X: 5, Y: 5}) {
		t.Fatalf("t-a center = %v ok=%v, want (5,5)", p, ok)
	}
	// t-b index 1, frac (0,0) → top-left of second t-b → (30,0).
	p, _, ok = ResolveTarget(root, AnchorTarget{Anchor: "t-b", Index: 1, Frac: &[2]float64{0, 0}})
	if !ok || p != (rendering.Point{X: 30, Y: 0}) {
		t.Fatalf("t-b#1 frac0 = %v ok=%v, want (30,0)", p, ok)
	}
	// t-b index -1 → last occurrence (index 1).
	_, rect, ok := ResolveTarget(root, AnchorTarget{Anchor: "t-b", Index: -1})
	if !ok || rect.Min.X != 30 {
		t.Fatalf("t-b last = %v ok=%v, want rect at x=30", rect, ok)
	}
	// Unknown anchor → false.
	if _, _, ok = ResolveTarget(root, AnchorTarget{Anchor: "nope"}); ok {
		t.Fatal("unknown anchor must not resolve")
	}
}

func TestAnchorTagMetadataOnly(t *testing.T) {
	// Tagging must not change size/layout/paint flags.
	b := rendering.NewRenderColorBox(0, 0, 0, 0, 0, 0)
	before := b.Size()
	TagAnchor(b, "x", AnchorPassive)
	if b.Size() != before || b.NeedsLayout() != true || b.AnchorName() != "x" || b.AnchorKind() != AnchorPassive {
		t.Fatalf("tagging changed node state: size=%v needsLayout=%v anchor=%s/%v", b.Size(), b.NeedsLayout(), b.AnchorName(), b.AnchorKind())
	}
	if _, kind := rendering.AnchorOf(nil); kind != rendering.AnchorNone {
		t.Fatal("AnchorOf(nil) must be none")
	}
}
