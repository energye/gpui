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

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
)

// TestSpinPercentArcRaster: StrokeArc 吃弧度；percent 25% 环只画上右 1/4，
// 底部必须是 20% 透明轨道而非被多圈填满（存量按 360 度当弧度画成多圈）。
func TestSpinPercentArcRaster(t *testing.T) {
	p := DefaultSpinProps()
	p.PercentSet = true
	p.Percent = 25
	in := BuildSpin(DefaultScopeCtx(), p)
	ro := in.Outer()
	ro.Layout(rendering.Tight(in.w, in.h))
	dc := render.NewContext(int(in.w), int(in.h))
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	ro.Paint(rendering.NewPaintContext(dc, 1))
	defer dc.Close()
	img := dc.Image()
	sample := func(x, y int) [3]float64 {
		r, g, b, _ := img.At(x, y).RGBA()
		return [3]float64{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
	}
	upperRight := sample(16, 4)
	if upperRight[2] < 180 || upperRight[0] > 80 {
		t.Fatalf("25%% spin ring upper-right=%v want primary fill", upperRight)
	}
	bottom := sample(10, 19)
	if bottom[2] < 200 {
		t.Fatalf("25%% spin ring bottom=%v want 20%% rail (arc overshoot)", bottom)
	}
}
