//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering_test

import (
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scene"
)

// nestedRows builds a scroll page shaped like the kit pages: a content column
// whose rows are themselves flex containers holding one cell. Culling must use
// the same content-space coordinates as the viewport clip; comparing a child's
// parent-local offset against the clip culls every nested row once scrollY
// exceeds the row's local height (icon page lost all card glyphs while
// scrolling).
func nestedRows(n int) *rendering.RenderFlex {
	rows := make([]rendering.FlexItem, 0, n)
	for i := 0; i < n; i++ {
		cell := rendering.NewRenderColorBox(40, 20, 0.9, 0.2, 0.2, 1)
		row := rendering.NewRenderFlex(true, 0, rendering.FlexAlignStart, false, []rendering.FlexItem{{Child: cell}})
		rows = append(rows, rendering.FlexItem{Child: row})
	}
	content := rendering.NewRenderFlex(false, 0, rendering.FlexAlignStart, false, rows)
	content.MainMin = true
	return content
}

func TestViewport_CullKeepsNestedVisibleRows(t *testing.T) {
	content := nestedRows(10)
	vp := rendering.NewRenderViewport(content)
	vp.FixedWidth, vp.FixedHeight = 120, 90
	owner := rendering.NewPipelineOwner(vp)
	owner.FlushLayout(rendering.Size{Width: 120, Height: 90}, true)
	if got, want := content.Size().Height, 200.0; got != want {
		t.Fatalf("content height=%v want %v", got, want)
	}
	// Rows 5..9 occupy content y=100..200, i.e. the visible window.
	vp.SetScrollOffset(0, 100)

	dc := render.NewContext(120, 90)
	defer dc.Close()
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	vp.Paint(rendering.NewPaintContext(dc, 1))

	r, g, b, _ := dc.Image().At(10, 10).RGBA()
	if r < 0x8000 || g > 0x4000 || b > 0x4000 {
		t.Fatalf("visible nested row missing after scroll (pixel=%04x %04x %04x)", r, g, b)
	}
}

func TestViewport_CullSkipsRowsBelowViewport(t *testing.T) {
	content := nestedRows(100)
	vp := rendering.NewRenderViewport(content)
	vp.FixedWidth, vp.FixedHeight = 120, 90
	owner := rendering.NewPipelineOwner(vp)
	owner.FlushLayout(rendering.Size{Width: 120, Height: 90}, true)

	var visits int64
	pc := rendering.NewPaintContext(nil, 1)
	pc.PaintVisits = &visits
	vp.Paint(pc)
	// Unscrolled: only the first ~5 of 100 rows are visible. Without culling
	// this walk visits 1 column + 100 rows + 100 cells (201 nodes).
	if visits > 40 {
		t.Fatalf("paint visits=%d: rows below the viewport were not culled", visits)
	}
}

func markAllPaint(n rendering.RenderObject) {
	if n == nil {
		return
	}
	n.MarkNeedsPaint()
	for _, ch := range n.Children() {
		markAllPaint(ch)
	}
}

func TestBuildLayerTree_ViewportCullKeepsNestedVisiblePictures(t *testing.T) {
	content := nestedRows(10)
	vp := rendering.NewRenderViewport(content)
	vp.FixedWidth, vp.FixedHeight = 120, 90
	owner := rendering.NewPipelineOwner(vp)
	owner.FlushLayout(rendering.Size{Width: 120, Height: 90}, true)
	vp.SetScrollOffset(0, 100)
	markAllPaint(vp)

	root := rendering.NewAbsoluteBox(120, 90)
	root.Place(vp, 0, 0)
	root.Layout(rendering.Tight(120, 90))
	pkt := rendering.BuildLayerTree(root).BuildPacket(1, 1, 120, 90)
	ops, pictures := 0, 0
	scene.Walk(pkt.Root, func(l scene.Layer) {
		if pl, ok := l.(*scene.PictureLayer); ok {
			pictures++
			ops += pl.Recording.PaintOpCount()
		}
	})
	if pictures == 0 || ops == 0 {
		t.Fatalf("retained layer tree dropped the visible nested rows (pictures=%d ops=%d)", pictures, ops)
	}
}
