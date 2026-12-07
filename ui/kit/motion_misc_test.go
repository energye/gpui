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
	"math"
	"testing"
)

// TestMotionEase pins the shared CSS ease evaluator endpoints and monotonicity.
func TestMotionEase(t *testing.T) {
	if motionEase(0) != 0 || motionEase(1) != 1 {
		t.Fatalf("ease endpoints = %v/%v", motionEase(0), motionEase(1))
	}
	last := 0.0
	for i := 1; i <= 10; i++ {
		v := motionEase(float64(i) / 10)
		if v < last {
			t.Fatalf("ease not monotonic at %.1f: %v < %v", float64(i)/10, v, last)
		}
		last = v
	}
	// cubic-bezier(0.645,0.045,0.355,1) still available via Segmented path.
	if math.Abs(segEaseInOut(0.5)-0.5) > 0.2 {
		t.Fatalf("segEaseInOut(0.5) = %v", segEaseInOut(0.5))
	}
}

// TestSkeletonActivePulse pins the active gate and 1.4s phase cycle.
func TestSkeletonActivePulse(t *testing.T) {
	p := DefaultSkeletonProps()
	p.Loading = true
	p.Active = true
	in := BuildSkeleton(DefaultScopeCtx(), p)
	if !in.motionRunning() {
		t.Fatal("active skeleton must run the pulse")
	}
	in.advanceMotion(0.7)
	if math.Abs(in.phase-0.5) > 1e-9 {
		t.Fatalf("phase = %v, want 0.5", in.phase)
	}
	in.advanceMotion(0.7)
	if math.Abs(in.phase) > 1e-9 {
		t.Fatalf("phase wrap = %v, want 0", in.phase)
	}
	p.Active = false
	if off := BuildSkeleton(DefaultScopeCtx(), p); off.motionRunning() {
		t.Fatal("inactive skeleton must stay static")
	}
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	p.Active = true
	if red := BuildSkeleton(rm, p); red.motionRunning() {
		t.Fatal("reduced-motion skeleton must stay static")
	}
}

// TestFloatButtonGroupMotionDelta pins the official placement start offsets.
func TestFloatButtonGroupMotionDelta(t *testing.T) {
	if got := floatButtonMotionDelta(FloatButtonPlaceBottom, 40, 0); got != -40 {
		t.Fatalf("bottom start delta = %v, want -40", got)
	}
	if got := floatButtonMotionDelta(FloatButtonPlaceLeft, 40, 0); got != 40 {
		t.Fatalf("left start delta = %v, want +40", got)
	}
	if got := floatButtonMotionDelta(FloatButtonPlaceRight, 40, 0); got != -40 {
		t.Fatalf("right start delta = %v, want -40", got)
	}
	if got := floatButtonMotionDelta(FloatButtonPlaceTop, 40, 0); got != 0 {
		t.Fatalf("top start delta = %v, want 0 (fade only)", got)
	}
	for _, place := range []FloatButtonGroupPlacement{FloatButtonPlaceTop, FloatButtonPlaceBottom, FloatButtonPlaceLeft, FloatButtonPlaceRight} {
		if got := floatButtonMotionDelta(place, 40, 1); got != 0 {
			t.Fatalf("%s settled delta = %v, want 0", place, got)
		}
	}
}

// TestSpinRotation pins the 1.2s rotation cycle, dot opacity alternate and gates.
func TestSpinRotation(t *testing.T) {
	in := BuildSpin(DefaultScopeCtx(), DefaultSpinProps())
	if !in.motionRunning() {
		t.Fatal("spinning dot must animate")
	}
	in.advanceMotion(0.6)
	if math.Abs(in.phase-0.6) > 1e-9 {
		t.Fatalf("phase = %v, want 0.6", in.phase)
	}
	in.advanceMotion(0.6)
	if math.Abs(in.phase) > 1e-9 {
		t.Fatalf("phase wrap = %v, want 0", in.phase)
	}
	if got := spinDotAlpha(0, 0); math.Abs(got-0.3) > 1e-9 {
		t.Fatalf("alpha t0 = %v", got)
	}
	if got := spinDotAlpha(1, 0); math.Abs(got-1) > 1e-9 {
		t.Fatalf("alpha t1 = %v", got)
	}
	if got := spinDotAlpha(1.4, 0); math.Abs(got-0.72) > 1e-9 {
		t.Fatalf("alpha alternate = %v", got)
	}
	p := DefaultSpinProps()
	p.PercentSet = true
	if pct := BuildSpin(DefaultScopeCtx(), p); pct.motionRunning() {
		t.Fatal("percent spinner must stay static")
	}
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	if red := BuildSpin(rm, DefaultSpinProps()); red.motionRunning() {
		t.Fatal("reduced-motion spin must stay static")
	}
}

// TestBadgeZoomFrames pins enter 0→1 / leave 1→0 with EaseOutBack overshoot.
func TestBadgeZoomFrames(t *testing.T) {
	if s, a := badgeZoomFrames(0, false); s != 0 || a != 0 {
		t.Fatalf("enter start = %v/%v", s, a)
	}
	if s, a := badgeZoomFrames(1, false); math.Abs(s-1) > 1e-9 || a != 1 {
		t.Fatalf("enter end = %v/%v", s, a)
	}
	if s, a := badgeZoomFrames(0, true); s != 0 || a != 0 {
		t.Fatalf("leave end = %v/%v", s, a)
	}
	if s, a := badgeZoomFrames(1, true); math.Abs(s-1) > 1e-9 || a != 1 {
		t.Fatalf("leave start = %v/%v", s, a)
	}
	// easeOutBack overshoots above 1 before settling; opacity clamps to 1.
	if s, a := badgeZoomFrames(0.7, false); s <= 1 || a != 1 {
		t.Fatalf("easeOutBack overshoot = %v/%v", s, a)
	}
	if badgeEaseOutBack(0) != 0 || badgeEaseOutBack(1) != 1 {
		t.Fatalf("ease endpoints = %v/%v", badgeEaseOutBack(0), badgeEaseOutBack(1))
	}
}

// TestCollapseExpandTransition pins body height/opacity + arrow progress.
func TestCollapseExpandTransition(t *testing.T) {
	p := DefaultCollapseProps()
	p.Items = []CollapseItem{{Key: "a", Label: "A", Children: "body"}}
	p.DefaultActiveKey = []string{"a"}
	in := BuildCollapse(DefaultScopeCtx(), p)
	if in.motionRunning() {
		t.Fatal("initial mount must not play appear motion")
	}
	full := in.h
	in.onTapAt(10, 10) // collapse header
	if !in.motionRunning() || in.bodyPhases["a"] != 1 {
		t.Fatalf("collapse start: running=%v phase=%v", in.motionRunning(), in.bodyPhases["a"])
	}
	in.advanceMotion(0.1)
	if ph := in.bodyPhases["a"]; ph <= 0 || ph >= 1 {
		t.Fatalf("mid body phase = %v", ph)
	}
	if in.h <= 0 || in.h >= full {
		t.Fatalf("mid height = %v, want (0,%v)", in.h, full)
	}
	in.advanceMotion(0.3)
	if in.motionRunning() || in.bodyPhases["a"] != 0 || in.h >= full {
		t.Fatalf("collapsed: running=%v phase=%v h=%v", in.motionRunning(), in.bodyPhases["a"], in.h)
	}
	in.onTapAt(10, 10) // expand
	in.advanceMotion(0.5)
	if in.motionRunning() || in.bodyPhases["a"] != 1 || in.h != full {
		t.Fatalf("expanded: running=%v phase=%v h=%v want %v", in.motionRunning(), in.bodyPhases["a"], in.h, full)
	}

	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in2 := BuildCollapse(rm, p)
	in2.onTapAt(10, 10)
	if in2.motionRunning() || in2.bodyPhases["a"] != 0 {
		t.Fatalf("reduced-motion must snap: running=%v phase=%v", in2.motionRunning(), in2.bodyPhases["a"])
	}
}

// TestTabsSwitchTransition pins ink-bar slide and optional tabPane crossfade.
func TestTabsSwitchTransition(t *testing.T) {
	p := DefaultTabsProps()
	p.Items = []TabItem{{Key: "a", Label: "Alpha", Children: "content-a"}, {Key: "b", Label: "Beta", Children: "content-b"}}
	in := BuildTabs(DefaultScopeCtx(), p)
	rb := in.tabRects["b"]
	in.onTapAt(rb.Min.X+1, in.barHeight()/2)
	if !in.swechAnimating || in.swechPhase != 0 {
		t.Fatalf("ink start: anim=%v phase=%v", in.swechAnimating, in.swechPhase)
	}
	xa, _ := in.inkCurrent()
	if math.Abs(xa-in.inkFromX) > 1e-9 {
		t.Fatalf("ink start x = %v, want from %v", xa, in.inkFromX)
	}
	in.advanceSwech(0.15)
	xm, _ := in.inkCurrent()
	if xm <= in.inkFromX || xm >= rb.Min.X {
		t.Fatalf("ink mid x = %v, want (%v,%v)", xm, in.inkFromX, rb.Min.X)
	}
	in.advanceSwech(0.3)
	if in.swechRunning() {
		t.Fatal("ink transition must settle")
	}
	if x, w := in.inkCurrent(); math.Abs(x-rb.Min.X) > 1e-9 || math.Abs(w-(rb.Max.X-rb.Min.X)) > 1e-9 {
		t.Fatalf("settled ink = %v/%v", x, w)
	}

	p2 := DefaultTabsProps()
	p2.Items = p.Items
	p2.Animated = &TabsAnimated{TabPane: true}
	in2 := BuildTabs(DefaultScopeCtx(), p2)
	rb2 := in2.tabRects["b"]
	in2.onTapAt(rb2.Min.X+1, in2.barHeight()/2)
	if in2.paneOld != "content-a" || !in2.swechAnimating {
		t.Fatalf("pane crossfade not started: old=%q anim=%v", in2.paneOld, in2.swechAnimating)
	}
	in2.advanceSwech(0.3)
	if in2.paneOld != "" || in2.swechRunning() {
		t.Fatalf("pane crossfade must settle: old=%q", in2.paneOld)
	}

	off := &TabsAnimated{Disabled: true}
	p3 := DefaultTabsProps()
	p3.Items = p.Items
	p3.Animated = off
	in3 := BuildTabs(DefaultScopeCtx(), p3)
	rb3 := in3.tabRects["b"]
	in3.onTapAt(rb3.Min.X+1, in3.barHeight()/2)
	if in3.swechRunning() {
		t.Fatal("animated=false must snap")
	}
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	in4 := BuildTabs(rm, p)
	rb4 := in4.tabRects["b"]
	in4.onTapAt(rb4.Min.X+1, in4.barHeight()/2)
	if in4.swechRunning() {
		t.Fatal("reduced-motion must snap")
	}
}

// TestCarouselSwitchAndAutoplay pins scrollx/fade transitions + autoplay clock.
func TestCarouselSwitchAndAutoplay(t *testing.T) {
	p := DefaultCarouselProps()
	p.Panels = []CarouselPanel{{Title: "A", Body: "a"}, {Title: "B", Body: "b"}}
	in := BuildCarousel(DefaultScopeCtx(), p)
	in.gotoSlide(1)
	if !in.animating || in.phaze != 0 || in.prevIdx != 0 || in.cur != 1 {
		t.Fatalf("scrollx start: anim=%v phase=%v prev=%d cur=%d", in.animating, in.phaze, in.prevIdx, in.cur)
	}
	in.advanceMotion(0.25)
	if in.phaze <= 0 || in.phaze >= 1 {
		t.Fatalf("scrollx mid phase = %v", in.phaze)
	}
	in.advanceMotion(0.3)
	if in.animating || in.phaze != 1 {
		t.Fatalf("scrollx settle: anim=%v phase=%v", in.animating, in.phaze)
	}

	pf := DefaultCarouselProps()
	pf.Panels = p.Panels
	pf.Fade = true
	inf := BuildCarousel(DefaultScopeCtx(), pf)
	inf.gotoSlide(1)
	if !inf.animating || !inf.carouselFade() {
		t.Fatal("fade transition must start")
	}
	inf.advanceMotion(0.5)
	if inf.animating {
		t.Fatal("fade transition must settle")
	}

	pa := DefaultCarouselProps()
	pa.Panels = p.Panels
	pa.Autoplay = true
	pa.AutoplaySpeed = 1000
	ia := BuildCarousel(DefaultScopeCtx(), pa)
	if !ia.needsTicker() {
		t.Fatal("autoplay must keep the ticker alive")
	}
	ia.advanceMotion(1.0)
	if ia.cur != 1 || !ia.animating {
		t.Fatalf("autoplay advance: cur=%d anim=%v", ia.cur, ia.animating)
	}
	ia.advanceMotion(0.5)
	if ia.animating {
		t.Fatal("autoplay transition must settle")
	}

	pna := pa
	pna.Infinite = false
	pna.InfiniteSet = true
	ina := BuildCarousel(DefaultScopeCtx(), pna)
	ina.gotoSlide(1)
	ina.advanceMotion(0.5) // settle switch
	ina.advanceMotion(1.0) // autoplay hits last -> done
	ina.advanceMotion(1.0)
	if !ina.autoplayDone || ina.needsTicker() {
		t.Fatalf("non-infinite autoplay at end: done=%v ticker=%v", ina.autoplayDone, ina.needsTicker())
	}

	if got := carouselEase("linear", 0.37); got != 0.37 {
		t.Fatalf("linear ease = %v", got)
	}
	if carouselEase("ease-in", 0) != 0 || carouselEase("ease-in", 1) != 1 {
		t.Fatal("ease-in endpoints")
	}
	rm := DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true})
	ir := BuildCarousel(rm, pa)
	ir.gotoSlide(1)
	if ir.animating || ir.needsTicker() {
		t.Fatalf("reduced carousel must snap and stop autoplay: anim=%v ticker=%v", ir.animating, ir.needsTicker())
	}
}

// TestAlertCloseEase pins the official EaseInOutCirc endpoints used by smooth-closed.
func TestAlertCloseEase(t *testing.T) {
	if alertEaseInOutCirc(0) != 0 || alertEaseInOutCirc(1) != 1 {
		t.Fatalf("alert ease endpoints = %v/%v", alertEaseInOutCirc(0), alertEaseInOutCirc(1))
	}
	if p := alertEaseInOutCirc(0.5); p <= 0 || p >= 1 {
		t.Fatalf("alert ease mid = %v", p)
	}
}
