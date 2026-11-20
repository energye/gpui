//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package platform

import (
	"testing"
	"unsafe"
)

// wheelProbe wires a minimal wlPointerState whose events land in a bare
// wlWin queue (no libwayland involved — the callbacks are plain Go funcs).
func wheelProbe(frameCapable bool) (*wlPointerState, *wlWin) {
	win := &wlWin{}
	st := &wlPointerState{win: win, frameCapable: frameCapable}
	st.selfPtr = uintptr(unsafe.Pointer(st))
	return st, win
}

func drainScrollY(win *wlWin) []float64 {
	var ys []float64
	for _, ev := range win.ptrQ.drain() {
		if ev.Type == EventPointer && ev.Pointer == PointerScroll {
			ys = append(ys, ev.ScrollY)
		}
	}
	return ys
}

// negNotch is a runtime value so the int32(-1) uintptr conversion is legal
// (constant conversions of negative values to unsigned types are rejected).
var negNotch = int32(-1)

// wlFixedFromDouble is the wire encoding of wlFixedToDouble (24.8 signed).
func wlFixedFromDouble(v float64) uintptr {
	return uintptr(int32(v * 256.0))
}

// v5+ path: axis value 10.0 (compositor's continuous wheel unit) upgraded by
// axis_discrete=1 in the same frame → ONE integer notch reaches the app;
// wheelToScroll scales it to WheelStepPx exactly like X11's ±1 buttons.
func TestWaylandWheelDiscreteBeatsContinuous(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(10.0))
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 0, 1)
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	ys := drainScrollY(win)
	if len(ys) != 1 || ys[0] != 1 {
		t.Fatalf("scroll events = %v, want exactly one notch of 1 (got continuous 10)", ys)
	}
}

// Reverse direction keeps the sign: discrete=-1 → ScrollY=-1.
func TestWaylandWheelDiscreteReverse(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(-10.0))
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 0, uintptr(negNotch))
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	ys := drainScrollY(win)
	if len(ys) != 1 || ys[0] != -1 {
		t.Fatalf("scroll events = %v, want one notch of -1", ys)
	}
}

// Multi-notch wheel report: discrete=3 (fast spin) → 3, scaled to 3×48px by
// the consumer.
func TestWaylandWheelMultiNotch(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(30.0))
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 0, 3)
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	if ys := drainScrollY(win); len(ys) != 1 || ys[0] != 3 {
		t.Fatalf("scroll events = %v, want one sample of 3 notches", ys)
	}
}

// Touchpad smooth scroll: continuous fractional value without discrete →
// passes through unscaled for pixel-level scrolling.
func TestWaylandWheelTouchpadContinuous(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(4.25))
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	if ys := drainScrollY(win); len(ys) != 1 || ys[0] != 4.25 {
		t.Fatalf("scroll events = %v, want continuous 4.25 unscaled", ys)
	}
}

// Horizontal axis rides the same frame and lands in ScrollX.
func TestWaylandWheelHorizontalAxis(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 1, wlFixedFromDouble(10.0))
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 1, 1)
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	evs := win.ptrQ.drain()
	if len(evs) != 1 {
		t.Fatalf("events = %d, want 1", len(evs))
	}
	if evs[0].ScrollX != 1 || evs[0].ScrollY != 0 {
		t.Fatalf("scroll = (%v,%v), want x=1 y=0", evs[0].ScrollX, evs[0].ScrollY)
	}
}

// Pre-v5 pointer (no frame event exists): legacy direct dispatch — the axis
// value goes out immediately and the frame callback must not double-fire or
// hold samples back.
func TestWaylandWheelPreV5DirectDispatch(t *testing.T) {
	st, win := wheelProbe(false)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(10.0))
	if ys := drainScrollY(win); len(ys) != 1 || ys[0] != 10.0 {
		t.Fatalf("v1 scroll events = %v, want direct 10.0", ys)
	}
	// A late frame must not emit anything (no cached samples).
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)
	if ys := drainScrollY(win); len(ys) != 0 {
		t.Fatalf("v1 frame emitted %v, want nothing", ys)
	}
}

// Both axes in one frame merge into a single Scroll event.
func TestWaylandWheelBothAxesOneEvent(t *testing.T) {
	st, win := wheelProbe(true)

	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 0, wlFixedFromDouble(10.0))
	wlPtrAxisCB(uintptr(unsafe.Pointer(st)), 0, 0, 1, wlFixedFromDouble(-10.0))
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 0, 1)
	wlPtrAxisDiscreteCB(uintptr(unsafe.Pointer(st)), 0, 1, uintptr(negNotch))
	wlPtrFrameCB(uintptr(unsafe.Pointer(st)), 0)

	evs := win.ptrQ.drain()
	if len(evs) != 1 {
		t.Fatalf("events = %d, want one merged scroll", len(evs))
	}
	if evs[0].ScrollY != 1 || evs[0].ScrollX != -1 {
		t.Fatalf("scroll = (%v,%v), want (1,-1)", evs[0].ScrollY, evs[0].ScrollX)
	}
}
