//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// Icon declarative surface: the probe/resolve face of the icon is pure
// functions over (ctx, props) — no instance shell (W2/W4 of the
// declarative rules). The widget State owns the spin phase and drives the
// outer transform; the glyph recording is a pure resolve of props.

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// IconSpec is the resolved paint/behavior face of one icon configuration
// (declarative replacement for IconInstance). Everything the widget and
// the spec-auto executor need comes from here.
type IconSpec struct {
	Name      string // glyph name or "__custom__<key>"
	Variant   string // outlined|filled|twotone (defaulted)
	Size      float64
	Rotate    float64 // static degrees (spin phase rides the transform layer)
	TwoTone   bool
	HasSecond bool
	Main      theme.Color
	Secondary theme.Color
	Color     theme.Color // effective text color (explicit > token; disabled maps)
	Disabled  bool
	Known     bool
	CustomKey string
	Spin      bool // ticker demand (State owns the phase accumulator)
	TabStop   bool // always false: pure icons never take Tab
	HitDefer  bool // decorative icons defer hits
}

// IconRole reports the a11y role: "img" when labeled, "" when decorative
// (icon.md §6.6 口径; the official span is always role=img — declared
// difference DIFF in spec).
func IconRole(p IconProps) string {
	if p.AriaLabel != "" {
		return "img"
	}
	return ""
}

// IconPhaseAfter returns the spin phase after one tick: 1s per revolution,
// linear (official .anticon-spin). Pure computation; the State owns the
// accumulator and the transform sync.
func IconPhaseAfter(phase, dt float64) float64 {
	phase += dt / 1.0
	for phase >= 1 {
		phase -= 1
	}
	return phase
}

// IconSpins reports whether the ticker must run for this configuration.
func IconSpins(p IconProps, motion scope.MotionConfig) bool {
	return p.Spin && motion.MotionEnabled() && !motion.ReducedMotion
}

// resolveIconSpec derives the full face from props + seed (pure).
func ResolveIconSpec(ctx scope.Ctx, p IconProps) IconSpec {
	res := ResolveIcon(ctx.Theme, p)
	variant := p.Variant
	if variant == "" {
		variant = "outlined"
	}
	name := p.Name
	custom := p.CustomPainter
	if custom == "" {
		custom = p.CustomPainterID
	}
	if custom != "" {
		name = "__custom__" + custom
	}
	twoTone := res.TwoTone || variant == "twotone"
	disabled := p.Disabled
	known := false
	if custom != "" {
		known = true
	} else if prim.IsKnownAntdIcon(p.Name, variant) || prim.IsKnownIconGlyph(p.Name) {
		known = true
	} else if _, ok := lookupIconSource(p.Name); ok {
		known = true
	}
	return IconSpec{
		Name:      name,
		Variant:   variant,
		Size:      res.Size,
		Rotate:    p.Rotate,
		TwoTone:   twoTone,
		HasSecond: res.HasSecond,
		Main:      res.Main,
		Secondary: res.Secondary,
		Color:     res.Main,
		Disabled:  disabled,
		Known:     known,
		CustomKey: custom,
		Spin:      p.Spin,
		TabStop:   false,
		// Decorative defaults true (antd aria-hidden): unset Set flag → true.
		HitDefer: (!p.DecorSet || p.Decorative) && p.AriaLabel == "",
	}
}
