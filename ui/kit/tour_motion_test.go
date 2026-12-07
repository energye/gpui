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
)

func tourMotionTestProps() TourProps {
	p := DefaultTourProps()
	p.Open = true
	p.ViewportW, p.ViewportH = 800, 600
	p.Steps = []TourStepProps{
		{Target: TourMaskRect{X: 100, Y: 100, W: 100, H: 50}, TargetSet: true, Title: "a"},
		{Target: TourMaskRect{X: 400, Y: 300, W: 200, H: 80}, TargetSet: true, Title: "b"},
	}
	return p
}

func TestTourHoleTransition(t *testing.T) {
	in := BuildTour(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true}), tourMotionTestProps())
	start := in.shownHole
	in.SetCurrent(1)
	if !in.motionRunning() {
		t.Fatal("step change must start hole transition")
	}
	if tourHoleEqual(in.shownHole, in.hole) {
		t.Fatal("hole jumped to target without transition")
	}
	in.advanceMotion(0.15)
	mid := in.shownHole
	if mid.X <= start.X || mid.X >= in.hole.X {
		t.Fatalf("mid hole x=%v want between %v and %v", mid.X, start.X, in.hole.X)
	}
	in.advanceMotion(0.2)
	if !tourHoleEqual(in.shownHole, in.hole) {
		t.Fatalf("hole not settled: %+v want %+v", in.shownHole, in.hole)
	}
	if in.motionRunning() {
		t.Fatal("ticker should stop after settle")
	}
}

func TestTourHoleReducedSnap(t *testing.T) {
	in := BuildTour(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true}), tourMotionTestProps())
	in.SetCurrent(1)
	if in.motionRunning() {
		t.Fatal("reduced motion must not animate hole")
	}
	if !tourHoleEqual(in.shownHole, in.hole) {
		t.Fatalf("reduced hole=%+v want %+v", in.shownHole, in.hole)
	}
}

func TestTourHoleEaseMonotonic(t *testing.T) {
	prev := -1.0
	for i := 0; i <= 10; i++ {
		v := motionEase(float64(i) / 10)
		if v < prev {
			t.Fatalf("ease not monotonic at %d", i)
		}
		prev = v
	}
	if math.Abs(motionEase(0)) > 1e-9 || math.Abs(motionEase(1)-1) > 1e-9 {
		t.Fatal("ease endpoints")
	}
}
