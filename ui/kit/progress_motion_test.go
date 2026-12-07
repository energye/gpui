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

func TestProgressGradientStops(t *testing.T) {
	g := &ProgressGradient{Stops: map[string]string{
		"100%": "#87d068",
		"0%":   "#108ee9",
		"50%":  "#00cc00",
	}}
	stops := progressGradientStops(g)
	if len(stops) != 3 {
		t.Fatalf("stops=%d want 3", len(stops))
	}
	if stops[0].Pos != 0 || stops[1].Pos != 50 || stops[2].Pos != 100 {
		t.Fatalf("positions=%v", stops)
	}
	mid := progressGradientColorAt(stops, 50)
	if math.Abs(mid.G-0.8) > 0.01 {
		t.Fatalf("mid color G=%v want ~0.8", mid.G)
	}
	// Missing boundary stops extend first/last colors.
	g2 := &ProgressGradient{Stops: map[string]string{"25%": "#ff0000", "75%": "#0000ff"}}
	s2 := progressGradientStops(g2)
	if s2[0].Pos != 0 || s2[len(s2)-1].Pos != 100 {
		t.Fatalf("extended stops=%v", s2)
	}
	// From/To defaults: both preset blue when object has neither.
	s3 := progressGradientStops(&ProgressGradient{})
	if s3 != nil {
		t.Fatalf("empty gradient should be nil, got %v", s3)
	}
	s4 := progressGradientStops(&ProgressGradient{From: "#ff0000"})
	if len(s4) != 2 || s4[1].Col.B <= 0.5 {
		t.Fatalf("from-only default to should be blue, got %v", s4)
	}
}

func TestProgressActiveOverlay(t *testing.T) {
	const fillW = 300.0
	if _, w, _ := progressActiveOverlay(0, fillW); w != 0 {
		t.Fatalf("phase0 width=%v want 0", w)
	}
	if _, w, _ := progressActiveOverlay(0.48, fillW); w != 0 {
		t.Fatalf("phase=20%% width=%v want 0", w)
	}
	ox, w, alpha := progressActiveOverlay(1.2, fillW)
	if w <= 0 || w >= fillW {
		t.Fatalf("mid phase width=%v want (0,%v)", w, fillW)
	}
	if ox >= 0 {
		t.Fatalf("mid phase x=%v want negative", ox)
	}
	if alpha <= 0 || alpha > 0.5 {
		t.Fatalf("mid phase alpha=%v", alpha)
	}
	if _, w2, a2 := progressActiveOverlay(2.35, fillW); w2 < fillW*0.95 || a2 > 0.01 {
		t.Fatalf("late phase width=%v alpha=%v", w2, a2)
	}
	ox1, w1, a1 := progressActiveOverlay(0.6, fillW)
	ox2, w2b, a2b := progressActiveOverlay(0.6+2.4, fillW)
	if ox1 != ox2 || w1 != w2b || a1 != a2b {
		t.Fatalf("2.4s loop not periodic")
	}
}

func TestProgressPercentTransition(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	in := BuildProgress(ctx, ProgressProps{Percent: 0})
	in.updateProps(ProgressProps{Percent: 100})
	if got := in.currentPercent(); got > 1 {
		t.Fatalf("transition start=%v want ~0", got)
	}
	in.advanceMotion(0.15)
	mid := in.currentPercent()
	if mid <= 5 || mid >= 95 {
		t.Fatalf("mid transition=%v want between", mid)
	}
	in.advanceMotion(0.2)
	if got := in.currentPercent(); math.Abs(got-100) > 0.01 {
		t.Fatalf("transition end=%v want 100", got)
	}
	if in.motionRunning() {
		t.Fatalf("ticker should stop after settlement")
	}

	reduced := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	ri := BuildProgress(reduced, ProgressProps{Percent: 10})
	ri.updateProps(ProgressProps{Percent: 90})
	if got := ri.currentPercent(); math.Abs(got-90) > 0.01 {
		t.Fatalf("reduced percent=%v want 90", got)
	}
	if ri.motionRunning() {
		t.Fatalf("reduced motion must not run ticker")
	}
}

func progressRaster(t *testing.T, p ProgressProps) *render.Context {
	t.Helper()
	in := BuildProgress(DefaultScopeCtx(), p)
	ro := in.Outer()
	ro.Layout(rendering.Tight(in.w, in.h))
	dc := render.NewContext(int(in.w), int(in.h))
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	ro.Paint(rendering.NewPaintContext(dc, 1))
	return dc
}

func pixelRGB(t *testing.T, dc *render.Context, x, y int) [3]float64 {
	t.Helper()
	r, g, b, _ := dc.Image().At(x, y).RGBA()
	return [3]float64{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
}

func TestProgressCircleGradientRaster(t *testing.T) {
	dc := progressRaster(t, ProgressProps{
		Type: "circle", Percent: 90,
		StrokeGradient: &ProgressGradient{Stops: map[string]string{"0%": "#108ee9", "100%": "#87d068"}},
	})
	defer dc.Close()
	right := pixelRGB(t, dc, 116, 60)
	left := pixelRGB(t, dc, 3, 60)
	if math.Abs(right[0]-16) > 8 || math.Abs(right[1]-142) > 8 || math.Abs(right[2]-233) > 8 {
		t.Fatalf("right ring=%v want #108ee9", right)
	}
	if math.Abs(left[0]-135) > 8 || math.Abs(left[1]-208) > 8 || math.Abs(left[2]-104) > 8 {
		t.Fatalf("left ring=%v want #87d068", left)
	}
}

func TestProgressCircleArcPercent(t *testing.T) {
	dc := progressRaster(t, ProgressProps{Type: "circle", Percent: 25})
	defer dc.Close()
	upperRight := pixelRGB(t, dc, 100, 20)
	bottom := pixelRGB(t, dc, 60, 116)
	if upperRight[2] < 200 || upperRight[0] > 60 {
		t.Fatalf("25%% arc upper-right=%v want primary fill", upperRight)
	}
	if bottom[0] < 200 && bottom[1] < 200 && bottom[2] < 200 {
		t.Fatalf("25%% arc bottom=%v want rail gray (arc overshoot)", bottom)
	}
}

func TestProgressActiveOnlyLine(t *testing.T) {
	ctx := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true})
	line := BuildProgress(ctx, ProgressProps{Percent: 50, Status: "active"})
	if !line.motionRunning() || !line.activeOn() {
		t.Fatalf("line active should run shimmer")
	}
	circle := BuildProgress(ctx, ProgressProps{Percent: 50, Status: "active", Type: "circle"})
	if circle.activeOn() {
		t.Fatalf("circle active must not shimmer (official line only)")
	}
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	frozen := BuildProgress(rm, ProgressProps{Percent: 50, Status: "active"})
	if frozen.motionRunning() {
		t.Fatalf("reduced motion active must freeze")
	}
}
