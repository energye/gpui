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

	"github.com/energye/gpui/render/recording"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TestPaintChildAt_PositionsDetachedLabels is the regression guard for the
// manual-paint idiom used across ~30 components: labels built inside an
// OnPaint callback are positioned by the caller. If the entry point ever
// regresses, both labels stack at the box origin (the pre-fix symptom).
func TestPaintChildAt_PositionsDetachedLabels(t *testing.T) {
	face := prim.LoadSystemFace(16)
	if face == nil {
		t.Skipf("no system face available")
	}
	seed := theme.DefaultTokens()
	rec := recording.NewRecorder(300, 200)
	pc := rendering.NewPaintContext(rec, 1)

	draw := func(text string, x, y float64) {
		lbl := prim.NewLabel(prim.LabelProps{Text: text, Face: face, Seed: seed})
		pc.PaintChildAt(lbl, x, y)
	}
	draw("PAINTED_A", 10, 10)
	draw("PAINTED_B", 10, 70)

	var xs, ys []float64
	for _, c := range rec.FinishRecording().Commands() {
		switch v := c.(type) {
		case recording.DrawGlyphsCommand:
			xs, ys = append(xs, v.X), append(ys, v.Y)
		case recording.DrawTextCommand:
			xs, ys = append(xs, v.X), append(ys, v.Y)
		}
	}
	if len(ys) != 2 {
		t.Fatalf("text draws = %d, want 2", len(ys))
	}
	for i := range xs {
		if xs[i] != 10 {
			t.Fatalf("draw[%d].X = %v, want 10", i, xs[i])
		}
	}
	if d := ys[1] - ys[0]; d < 59 || d > 61 {
		t.Fatalf("baseline delta = %v, want ~60 (labels must not stack)", d)
	}
}