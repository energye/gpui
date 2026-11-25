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

// TestInputFamilyScopeSize proves「显式 props > ConfigProvider ctx > 组件默认」for
// every input/picker control that shares the Input geometry. The trigger height
// follows ctx size when unset, an explicit Size wins over ctx, and the default
// tier (no Provider) stays ControlHeight. Variant/disabled ride the same shared
// resolver (input_scope.go), so this proves the ctx→props plumbing end to end.
func TestInputFamilyScopeSize(t *testing.T) {
	seed := theme.DefaultTokens()

	cases := []struct {
		name      string
		makeSized func(InputSize) Widget
	}{
		{"select", func(s InputSize) Widget { return Select(SelectProps{Size: s}) }},
		{"input-number", func(s InputSize) Widget { return InputNumber(InputNumberProps{Size: s}) }},
		{"auto-complete", func(s InputSize) Widget { return AutoComplete(AutoCompleteProps{Size: s}) }},
		{"mentions", func(s InputSize) Widget { return Mentions(MentionsProps{Size: s}) }},
		{"cascader", func(s InputSize) Widget { return Cascader(CascaderProps{Size: s}) }},
		{"tree-select", func(s InputSize) Widget { return TreeSelect(TreeSelectProps{Size: s}) }},
		{"date-picker", func(s InputSize) Widget { return DatePicker(DatePickerProps{Size: s}) }},
		{"time-picker", func(s InputSize) Widget { return TimePicker(TimePickerProps{Size: s}) }},
		{"color-picker", func(s InputSize) Widget { return ColorPicker(ColorPickerProps{Size: s}) }},
	}

	withCtx := func(size SizeType, w Widget) Widget {
		cp := ConfigProviderProps{Child: w}
		if size != "" {
			cp.Size, cp.SizeSet = size, true
		}
		return ConfigProvider(cp)
	}

	for _, c := range cases {
		// ctx large (Size unset → follow ctx); ctx small; default (no Provider);
		// explicit small under ctx large (props wins).
		big := TrackedRect("big", withCtx(SizeType("large"), c.makeSized("")))
		small := TrackedRect("small", withCtx(SizeType("small"), c.makeSized("")))
		plain := TrackedRect("plain", withCtx("", c.makeSized("")))
		explicit := TrackedRect("explicit", withCtx(SizeType("large"), c.makeSized(InputSizeSmall)))

		ro, release := HeadlessTreeWithTheme(ColumnSpacing(8, big, small, plain, explicit), seed, 400, 800)
		rects := TrackedRects(ro)
		h := func(id string) float64 {
			r, ok := rects[id]
			if !ok {
				release()
				t.Fatalf("%s: rect %q missing", c.name, id)
			}
			return r.Max.Y - r.Min.Y
		}
		hb, hs, hp, he := h("big"), h("small"), h("plain"), h("explicit")
		release()

		// ctx drives the tier: large > default > small (strict, epsilon-guarded).
		if !(hb > hp+0.1 && hp > hs+0.1) {
			t.Errorf("%s: ctx size not applied big=%.1f plain=%.1f small=%.1f", c.name, hb, hp, hs)
		}
		// explicit props win over ctx: explicit-small under ctx-large == ctx-small.
		if math.Abs(he-hs) > 0.6 {
			t.Errorf("%s: explicit small (%.2f) should equal ctx small (%.2f) — props must win over ctx", c.name, he, hs)
		}
	}
}

// TestInputFamilySubWidgetsScope proves the Input family sub-widgets (TextArea /
// Search / Password / OTP), which build an InputProps and call BuildInput directly,
// also follow ConfigProvider ctx size. TextArea has no per-instance size knob (ctx
// always applies); Search/Password/OTP keep explicit-size precedence.
func TestInputFamilySubWidgetsScope(t *testing.T) {
	seed := theme.DefaultTokens()

	cases := []struct {
		name      string
		makeSized func(InputSize) Widget
		hasKnob   bool // controls with an explicit Size field (props can win over ctx)
	}{
		{"text-area", func(s InputSize) Widget { return InputTextArea(InputTextAreaProps{Width: 200}) }, false},
		{"search", func(s InputSize) Widget {
			return InputSearch(InputSearchProps{InputProps: InputProps{Size: s, Width: 200}})
		}, true},
		{"password", func(s InputSize) Widget {
			return InputPassword(InputPasswordProps{InputProps: InputProps{Size: s, Width: 200}})
		}, true},
		{"otp", func(s InputSize) Widget { return InputOTP(InputOTPProps{Size: s}) }, true},
	}

	withCtx := func(size SizeType, w Widget) Widget {
		cp := ConfigProviderProps{Child: w}
		if size != "" {
			cp.Size, cp.SizeSet = size, true
		}
		return ConfigProvider(cp)
	}

	for _, c := range cases {
		big := TrackedRect("big", withCtx(SizeType("large"), c.makeSized("")))
		plain := TrackedRect("plain", withCtx("", c.makeSized("")))
		small := TrackedRect("small", withCtx(SizeType("small"), c.makeSized("")))
		explicit := TrackedRect("explicit", withCtx(SizeType("large"), c.makeSized(InputSizeSmall)))

		ro, release := HeadlessTreeWithTheme(ColumnSpacing(8, big, plain, small, explicit), seed, 320, 1400)
		rects := TrackedRects(ro)
		h := func(id string) float64 {
			r, ok := rects[id]
			if !ok {
				release()
				t.Fatalf("%s: rect %q missing", c.name, id)
			}
			return r.Max.Y - r.Min.Y
		}
		hb, hp, hs, he := h("big"), h("plain"), h("small"), h("explicit")
		release()

		if !(hb > hp+0.1 && hp > hs+0.1) {
			t.Errorf("%s: ctx size not applied big=%.1f plain=%.1f small=%.1f", c.name, hb, hp, hs)
		}
		if c.hasKnob && math.Abs(he-hs) > 0.6 {
			t.Errorf("%s: explicit small (%.2f) should equal ctx small (%.2f) — props must win over ctx", c.name, he, hs)
		}
	}
}
