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
)

func carouselDotDurationTestProps() CarouselProps {
	p := DefaultCarouselProps()
	p.Panels = []CarouselPanel{{Title: "1"}, {Title: "2"}, {Title: "3"}, {Title: "4"}}
	p.Autoplay = true
	p.DotDuration = true
	p.AutoplaySpeed = 5000
	p.Width, p.Height = 480, 200
	return p
}

func TestCarouselDotDurationProgress(t *testing.T) {
	in := BuildCarousel(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true}), carouselDotDurationTestProps())
	if in.dotProgress() != 0 {
		t.Fatalf("initial dot progress=%v want 0", in.dotProgress())
	}
	in.advanceMotion(2.5)
	if got := in.dotProgress(); math.Abs(got-0.5) > 0.01 {
		t.Fatalf("2.5s dot progress=%v want 0.5", got)
	}
	if !in.needsTicker() {
		t.Fatal("dotDuration autoplay must keep ticker")
	}
	rm := BuildCarousel(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true}), carouselDotDurationTestProps())
	if rm.dotDurationOn() || rm.dotProgress() != 0 {
		t.Fatal("reduced motion must freeze dotDuration")
	}
}

func TestCarouselDotDurationRaster(t *testing.T) {
	in := BuildCarousel(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true}), carouselDotDurationTestProps())
	in.advanceMotion(2.5)
	ro := in.Outer()
	ro.Layout(rendering.Tight(in.w, in.h))
	dc := render.NewContext(int(in.w), int(in.h))
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	ro.Paint(rendering.NewPaintContext(dc, 1))
	defer dc.Close()
	rc := in.dotRects[0]
	cy := int((rc.Min.Y + rc.Max.Y) / 2)
	sample := func(x int) [3]float64 {
		r, g, b, _ := dc.Image().At(x, cy).RGBA()
		return [3]float64{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
	}
	left := sample(int(rc.Min.X) + 2)
	right := sample(int(rc.Max.X) - 2)
	if left[0] < 230 || left[1] < 230 || left[2] < 230 {
		t.Fatalf("filled dot left=%v want near white", left)
	}
	if right[0] > 140 {
		t.Fatalf("unfilled dot right=%v want 20%% base over dark panel", right)
	}
}
