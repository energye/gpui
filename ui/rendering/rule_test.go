//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package rendering

import (
	"image/color"
	"testing"

	"github.com/energye/gpui/render"
)

// TestRuleDottedRoundDots pins the border-style:dotted contract: ROUND dots
// with dot diameter == thickness and equal gaps (browser/Chrome parity for
// the antd dotted divider; the old dash stroke drew square ticks).
// thickness=4, rail x∈[0,16]: dot centers 2 and 10, gaps (4,8) and (12,16).
func TestRuleDottedRoundDots(t *testing.T) {
	ctx := render.NewContext(20, 8)
	defer ctx.Close()
	ctx.BeginFrame()
	r := NewRenderRule(true, 4, Color{R: 1, G: 0, B: 0, A: 1}, RuleDotted)
	r.strokeAt(ctx, 0, 2, 16, 2)

	at := func(x, y int) (uint32, uint32, uint32) {
		rr, gg, bb, _ := ctx.Image().At(x, y).RGBA()
		return rr, gg, bb
	}
	inked := func(x, y int, want bool, what string) {
		r, g, b := at(x, y)
		has := r > 0x8000 || g > 0x8000 || b > 0x8000
		if has != want {
			t.Fatalf("%s: (%d,%d) inked=%v want %v (rgb=%04x %04x %04x)", what, x, y, has, want, r, g, b)
		}
	}
	inked(2, 2, true, "dot 1 center")
	inked(1, 2, true, "dot 1 left half")
	inked(6, 2, false, "gap between dots")
	inked(10, 2, true, "dot 2 center")
	inked(14, 2, false, "trailing tail (dot would overflow)")
	inked(2, 4, false, "below the rail")
}

// TestRuleDottedRoundDotsVertical pins the vertical variant: dots along the
// y axis at the same period, centered on the rail x.
func TestRuleDottedRoundDotsVertical(t *testing.T) {
	ctx := render.NewContext(8, 20)
	defer ctx.Close()
	ctx.BeginFrame()
	r := NewRenderRule(false, 4, Color{R: 0, G: 0, B: 1, A: 1}, RuleDotted)
	r.strokeAt(ctx, 3, 0, 3, 16)

	at := func(x, y int) (uint32, uint32, uint32) {
		_, gg, bb, _ := ctx.Image().At(x, y).RGBA()
		return 0, gg, bb
	}
	inked := func(x, y int, want bool, what string) {
		_, g, b := at(x, y)
		has := g > 0x8000 || b > 0x8000
		if has != want {
			t.Fatalf("%s: (%d,%d) inked=%v want %v", what, x, y, has, want)
		}
	}
	inked(3, 2, true, "dot 1 center")
	inked(3, 6, false, "gap")
	inked(3, 10, true, "dot 2 center")
	inked(0, 2, false, "left of the rail")
	_ = color.White
}
