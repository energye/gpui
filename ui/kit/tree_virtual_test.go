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

import (
	"slices"
	"testing"

	"github.com/energye/gpui/ui/input"
)

// TestTreeVirtualScrollAndLoad pins height clipping, wheel clamp and loadData.
func TestTreeVirtualScrollAndLoad(t *testing.T) {
	loads := 0
	scrolled := -1.0
	p := DefaultTreeProps()
	p.Height = 60
	p.OnScroll = func(offset float64) { scrolled = offset }
	p.TreeData = []TreeNode{{Key: "a", Title: "A"}, {Key: "b", Title: "B", IsLeaf: false}, {Key: "c", Title: "C"}, {Key: "d", Title: "D"}}
	p.LoadData = func(n TreeNode) { loads++ }
	in := BuildTree(DefaultScopeCtx(), p)
	if _, h := in.Size(); h != 60 {
		t.Fatalf("tree viewport height = %v, want 60", h)
	}
	// wheel scrolls within [0, contentHeight-viewport].
	if !in.onWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 10000}) {
		t.Fatal("wheel must be consumed while scrollable")
	}
	max := float64(len(in.rows))*(in.r.TitleHeight+in.r.RowGap) - 60
	if max < 0 {
		max = 0
	}
	if in.scrollY != max {
		t.Fatalf("scrollY = %v, want clamp %v", in.scrollY, max)
	}
	if scrolled != in.scrollY {
		t.Fatalf("onScroll = %v, want %v", scrolled, in.scrollY)
	}
	// expanding a non-leaf empty node triggers loadData once.
	in.toggleExpand("b")
	if loads != 1 || in.loadingKey != "b" {
		t.Fatalf("loadData calls=%d loading=%q", loads, in.loadingKey)
	}
	// host appends children → refresh clears loading.
	p.TreeData[1].Children = []TreeNode{{Key: "b1", Title: "B1"}}
	in.updateProps(p)
	if in.loadingKey != "" {
		t.Fatal("loading must clear after children arrive")
	}
}

// TestTreeSelectVirtualScroll pins list height clipping + wheel clamp.
func TestTreeSelectVirtualScroll(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.Open, p.OpenSet = true, true
	p.ListHeight = 50
	p.TreeData = []TreeSelectNode{
		{Value: "a", Title: "A"}, {Value: "b", Title: "B"},
		{Value: "c", Title: "C"}, {Value: "d", Title: "D"},
	}
	in := BuildTreeSelect(DefaultScopeCtx(), p)
	// listH is capped to ListHeight.
	if in.listH != 50 {
		t.Fatalf("list height = %v, want 50", in.listH)
	}
	if !in.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 10000}) {
		t.Fatal("wheel must be consumed while scrollable")
	}
	rowFull := in.r.Tree.TitleHeight + in.r.Tree.RowGap
	max := float64(len(in.rows))*rowFull - 50
	if max < 0 {
		max = 0
	}
	if in.scrollY != max {
		t.Fatalf("scrollY = %v, want clamp %v", in.scrollY, max)
	}
}

// TestTreeFieldNamesTitleRender pins raw map field mapping and titleRender.
func TestTreeFieldNamesTitleRender(t *testing.T) {
	p := DefaultTreeProps()
	p.TreeDataRaw = []map[string]any{
		{"label": "Root", "id": "r", "kids": []any{map[string]any{"label": "Leaf", "id": "l"}}},
	}
	p.FieldNames = TreeFieldNames{Title: "label", Key: "id", Children: "kids"}
	p.DefaultExpandAll = true
	p.TitleRender = func(n TreeNode) string { return "[" + n.Title + "]" }
	in := BuildTree(DefaultScopeCtx(), p)
	if len(in.rows) != 2 || in.rows[0].node.Key != "r" || in.rows[1].node.Key != "l" {
		t.Fatalf("fieldNames rows = %+v", in.rows)
	}
	if got := in.titleOf(in.rows[0].node); got != "[Root]" {
		t.Fatalf("titleRender = %q", got)
	}
}

// TestTreeExpandActionAndCallbacks pins expandAction click + double/right callbacks.
func TestTreeExpandActionAndCallbacks(t *testing.T) {
	p := DefaultTreeProps()
	p.ExpandAction = "click"
	p.TreeData = []TreeNode{{Key: "p", Title: "Parent", Children: []TreeNode{{Key: "c", Title: "Child"}}}}
	dbl, right := 0, 0
	p.OnDoubleClick = func(TreeNode) { dbl++ }
	p.OnRightClick = func(TreeNode) { right++ }
	in := BuildTree(DefaultScopeCtx(), p)
	in.onTapAt(100, 10)
	if !slices.Contains(in.expanded, "p") {
		t.Fatal("expandAction=click must expand parent row")
	}
	if in.region == nil {
		t.Fatal("region missing")
	}
	in.region.ObserveTapAt(100, 10)
	in.onPointerForward(input.PointerEvent{Kind: input.PointerDown, Button: 1, X: 100, Y: 10})
	in.onPointerForward(input.PointerEvent{Kind: input.PointerDown, Button: 1, X: 100, Y: 10})
	if dbl != 1 {
		t.Fatalf("double click = %d, want 1", dbl)
	}
	in.region.ObserveTapAt(100, 10)
	in.onPointerForward(input.PointerEvent{Kind: input.PointerDown, Button: 3, X: 100, Y: 10})
	if right != 1 {
		t.Fatalf("right click = %d, want 1", right)
	}
}

// TestTreeMotionExpandCollapse pins the official CSSMotion collapse
// (height+opacity motionDurationMid) and the motion=false snap path.
func TestTreeMotionExpandCollapse(t *testing.T) {
	p := DefaultTreeProps()
	p.TreeData = []TreeNode{{Key: "p", Title: "Parent", Children: []TreeNode{
		{Key: "c1", Title: "Child1"}, {Key: "c2", Title: "Child2"},
	}}}
	in := BuildTree(DefaultScopeCtx(), p)
	in.toggleExpand("p")
	if !in.motionRunning() {
		t.Fatal("expand must start a collapse transition")
	}
	childH := func() (float64, float64) {
		for _, r := range in.rows {
			if r.node.Key == "c1" {
				return r.h, r.alpha
			}
		}
		t.Fatal("child row missing")
		return 0, 0
	}
	if h, a := childH(); h != 0 || a != 0 {
		t.Fatalf("entering row = %v/%v, want 0/0", h, a)
	}
	in.advanceMotion(0.1)
	if h, a := childH(); h <= 0 || h >= in.r.TitleHeight || a >= 1 {
		t.Fatalf("mid row = %v/%v, want partial", h, a)
	}
	in.advanceMotion(0.2)
	if in.motionRunning() {
		t.Fatal("transition must settle")
	}
	if h, a := childH(); h != in.r.TitleHeight || a != 1 {
		t.Fatalf("settled row = %v/%v", h, a)
	}
	in.toggleExpand("p")
	if !in.motionRunning() || len(in.ghosts) == 0 {
		t.Fatal("collapse must seed leaving ghosts")
	}
	in.advanceMotion(0.5)
	if in.motionRunning() || len(in.ghosts) != 0 || len(in.rows) != 1 {
		t.Fatalf("collapse end running=%v ghosts=%d rows=%d", in.motionRunning(), len(in.ghosts), len(in.rows))
	}

	off := false
	p2 := DefaultTreeProps()
	p2.Motion = &off
	p2.TreeData = p.TreeData
	in2 := BuildTree(DefaultScopeCtx(), p2)
	in2.toggleExpand("p")
	if in2.motionRunning() || len(in2.rows) != 3 {
		t.Fatalf("motion=false must snap: running=%v rows=%d", in2.motionRunning(), len(in2.rows))
	}

	reduced := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in3 := BuildTree(reduced, p)
	in3.toggleExpand("p")
	if in3.motionRunning() || len(in3.rows) != 3 {
		t.Fatalf("reduced-motion must snap: running=%v rows=%d", in3.motionRunning(), len(in3.rows))
	}
}
