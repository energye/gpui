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
	"math"
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func TestImageInkFlowPhase(t *testing.T) {
	for _, b := range imageInkBlobs() {
		for i := 0; i <= 20; i++ {
			v := inkFlowPhase(float64(i)*0.37, b.Duration, b.Delay)
			if v < 0 || v > 1 || math.IsNaN(v) {
				t.Fatalf("phase out of range: %v (dur=%v delay=%v)", v, b.Duration, b.Delay)
			}
		}
	}
	if len(imageInkBlobs()) != 5 {
		t.Fatalf("ink blobs = %d want 5", len(imageInkBlobs()))
	}
}

func imageProgressRaster(elapsed float64) *render.Context {
	seed := theme.DefaultTokens()
	s := &imageProgressState{
		scope: DefaultScopeCtx().WithTheme(seed),
		seed:  seed,
		props: imageProgressWidget{Props: ImageProgressConfig{Percent: 50, PercentSet: true}, W: 200, H: 200},
		elapsed: elapsed,
	}
	dc := render.NewContext(200, 200)
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	pc := rendering.NewPaintContext(dc, 1)
	size := rendering.Size{Width: 200, Height: 200}
	s.paintInk(pc, size)
	s.paintContent(pc, size)
	return dc
}

func TestImageInkProgressRaster(t *testing.T) {
	dc := imageProgressRaster(0)
	defer dc.Close()
	img := dc.Image()
	ink := 0
	rail := 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if r8 < 245 || g8 < 245 || b8 < 245 {
				ink++
			}
			// 进度轨渐变的蓝紫段（120,170,255 ± 25）。
			if absInt(r8-120) < 30 && absInt(g8-170) < 30 && absInt(b8-255) < 30 {
				rail++
			}
		}
	}
	if ink < 2000 {
		t.Fatalf("ink pixels=%d want >=2000", ink)
	}
	if rail < 50 {
		t.Fatalf("rail pixels=%d want >=50", rail)
	}
	dc2 := imageProgressRaster(0.75)
	defer dc2.Close()
	diff := 0
	ia, ib := dc.Image(), dc2.Image()
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			r1, g1, b1, _ := ia.At(x, y).RGBA()
			r2, g2, b2, _ := ib.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				diff++
			}
		}
	}
	if diff < 500 {
		t.Fatalf("ink animation frame diff=%d want >=500", diff)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
