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
