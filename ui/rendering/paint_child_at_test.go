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

	"github.com/energye/gpui/render/recording"
	"github.com/energye/gpui/ui/rendering"
)

// textDraw records the first text origin from a recorded paint.
func textDraw(t *testing.T, rec *recording.Recorder) (x, y float64) {
	t.Helper()
	for _, c := range rec.FinishRecording().Commands() {
		switch v := c.(type) {
		case recording.DrawGlyphsCommand:
			return v.X, v.Y
		case recording.DrawTextCommand:
			return v.X, v.Y
		}
	}
	t.Fatal("no text draw recorded")
	return 0, 0
}

// TestPaintContext_PaintChildAtAppliesLocalOffset pins the owner-managed
// decoration idiom: a detached node painted by hand lands at the supplied
// local (x, y). Before this entry point the node's own Offset was never read
// (parents apply child offsets during the tree walk, and a hand-painted node
// has no parent), so every manually painted label stacked at the box origin.
func TestPaintContext_PaintChildAtAppliesLocalOffset(t *testing.T) {
	face, _, err := rendering.TryLoadDefaultFace(16)
	if err != nil || face == nil {
		t.Skipf("no system face: %v", err)
	}
	rec := recording.NewRecorder(200, 200)
	pc := rendering.NewPaintContext(rec, 1)
	lbl := rendering.NewRenderText("probe")
	lbl.SetFace(face)
	lbl.SetFontSize(16)
	lbl.SetColor(0, 0, 0, 1)
	pc.PaintChildAt(lbl, 30, 40)

	x, y := textDraw(t, rec)
	if x != 30 {
		t.Fatalf("text origin x = %v, want 30", x)
	}
	if y < 40+10 || y > 40+25 {
		t.Fatalf("text baseline y = %v, want inside the 40-local line box", y)
	}
}

// TestPaintContext_PaintChildAtInsideOriginNests guards nesting: the offset is
// local to the current paint origin, not absolute.
func TestPaintContext_PaintChildAtInsideOriginNests(t *testing.T) {
	face, _, err := rendering.TryLoadDefaultFace(16)
	if err != nil || face == nil {
		t.Skipf("no system face: %v", err)
	}
	rec := recording.NewRecorder(400, 400)
	pc := rendering.NewPaintContext(rec, 1).WithOrigin(100, 200)
	lbl := rendering.NewRenderText("probe")
	lbl.SetFace(face)
	lbl.SetFontSize(16)
	lbl.SetColor(0, 0, 0, 1)
	pc.PaintChildAt(lbl, 7, 8)

	x, y := textDraw(t, rec)
	if x != 107 {
		t.Fatalf("text origin x = %v, want 107", x)
	}
	if y < 208+10 || y > 208+25 {
		t.Fatalf("text baseline y = %v, want inside the 208-local line box", y)
	}
}