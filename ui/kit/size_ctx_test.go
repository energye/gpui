//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

// TestButtonSwitchSizeScope proves Button & Switch follow ConfigProvider ctx size
// (「显式 > ctx > 默认」). Button has L/M/S tiers; Switch only S/medium (ctx large
// collapses to medium). Explicit size wins over ctx.
func TestButtonSwitchSizeScope(t *testing.T) {
	seed := theme.DefaultTokens()

	withCtx := func(size SizeType, w Widget) Widget {
		cp := ConfigProviderProps{Child: w}
		if size != "" {
			cp.Size, cp.SizeSet = size, true
		}
		return ConfigProvider(cp)
	}

	// Button: three tiers + explicit wins.
	{
		big := TrackedRect("b-big", withCtx("large", Button(ButtonProps{})))
		plain := TrackedRect("b-plain", withCtx("", Button(ButtonProps{})))
		small := TrackedRect("b-small", withCtx("small", Button(ButtonProps{})))
		explicit := TrackedRect("b-ex", withCtx("large", Button(ButtonProps{Size: ButtonSizeSmall})))
		ro, release := HeadlessTreeWithTheme(ColumnSpacing(8, big, plain, small, explicit), seed, 400, 600)
		rects := TrackedRects(ro)
		h := func(id string) float64 {
			r, ok := rects[id]
			if !ok {
				release()
				t.Fatalf("button rect %q missing", id)
			}
			return r.Max.Y - r.Min.Y
		}
		hb, hp, hs, he := h("b-big"), h("b-plain"), h("b-small"), h("b-ex")
		release()
		if math.Abs(hb-seed.ControlHeightLG) > 0.6 || math.Abs(hp-seed.ControlHeight) > 0.6 || math.Abs(hs-seed.ControlHeightSM) > 0.6 {
			t.Errorf("button tiers: big=%.1f(want %.1f) plain=%.1f(want %.1f) small=%.1f(want %.1f)", hb, seed.ControlHeightLG, hp, seed.ControlHeight, hs, seed.ControlHeightSM)
		}
		if math.Abs(he-hs) > 0.6 {
			t.Errorf("button explicit small should win: explicit=%.1f ctx-small=%.1f", he, hs)
		}
	}

	// Switch: only small vs medium (ctx large → medium geometry, no large tier).
	{
		big := TrackedRect("s-big", withCtx("large", Switch(SwitchProps{})))
		plain := TrackedRect("s-plain", withCtx("", Switch(SwitchProps{})))
		small := TrackedRect("s-small", withCtx("small", Switch(SwitchProps{})))
		ro, release := HeadlessTreeWithTheme(ColumnSpacing(8, big, plain, small), seed, 400, 400)
		rects := TrackedRects(ro)
		h := func(id string) float64 {
			r, ok := rects[id]
			if !ok {
				release()
				t.Fatalf("switch rect %q missing", id)
			}
			return r.Max.Y - r.Min.Y
		}
		hb, hp, hs := h("s-big"), h("s-plain"), h("s-small")
		release()
		if !(hp > hs+0.1) {
			t.Errorf("switch small should be shorter than medium: plain=%.1f small=%.1f", hp, hs)
		}
		if math.Abs(hb-hp) > 0.6 {
			t.Errorf("switch has no large tier (ctx large→medium): big=%.1f plain=%.1f", hb, hp)
		}
	}
}
