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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// IconResolved carries theme-resolved colors (WIDGET_MODEL Theme segment).
type IconResolved struct {
	Main      theme.Color
	Secondary theme.Color
	HasSecond bool
	TwoTone   bool
	Size      float64
}

// ResolveIcon merges explicit props > global two-tone > theme seed.
// Empty color string falls back to theme colorText; disabled maps to
// colorTextDisabled. Two-tone defaults follow antd 6.x official rendering
// (DOM 读数实证 2026-11-22): primary = theme colorPrimary (#1677ff),
// secondary = generate(primary)[0] (derived in prim painter);
// setTwoToneColor(primary) switches primary + derived secondary.
func ResolveIcon(seed theme.Tokens, p IconProps) IconResolved {
	size := ResolveIconSize(p)
	twoToneImplied := p.TwoToneSet || p.Variant == "twotone"
	main := parseIconColor(p.Color)
	hasExplicitColor := p.Color != "" && main.A > 0
	if !hasExplicitColor {
		main = theme.Color{}
	}
	if p.TwoToneSet && p.TwoTonePrimary != "" {
		// Explicit twoToneColor primary wins over style color.
		if m := parseIconColor(p.TwoTonePrimary); m.A > 0 {
			main = m
			hasExplicitColor = true
		}
	}
	if main.A <= 0 {
		if twoToneImplied {
			gPrimary, _, _ := getTwoToneGlobals()
			switch {
			case parseIconColor(gPrimary).A > 0:
				main = parseIconColor(gPrimary)
			case seed.ColorPrimary.A > 0:
				main = seed.ColorPrimary
			default:
				main = seed.ColorText
			}
		} else {
			main = seed.ColorText
		}
	}
	if p.Disabled || main.A == 0 {
		if p.Disabled {
			main = seed.ColorTextDisabled
		} else if main.A == 0 {
			main = seed.ColorText
		}
	}
	twoTone := p.TwoToneSet || p.Variant == "twotone"
	second := theme.Color{}
	hasSecond := false
	if p.HasSecondary {
		second = parseIconColor(p.TwoToneSecondary)
		hasSecond = second.A > 0
	}
	if twoTone && !hasSecond && !p.TwoToneSet {
		// No explicit pair: honor an explicit global secondary, otherwise
		// leave HasSecond false so prim derives generate(primary)[0]
		// (icon.md §6.2.2) instead of a second hardcoded literal.
		if _, gSecond, _ := getTwoToneGlobals(); gSecond != "" {
			if s := parseIconColor(gSecond); s.A > 0 {
				second, hasSecond = s, true
			}
		}
	}
	return IconResolved{Main: main, Secondary: second, HasSecond: hasSecond, TwoTone: twoTone, Size: size}
}

// ResolveIconCtx resolves with Ctx theme seed.
func ResolveIconCtx(ctx scope.Ctx, p IconProps) IconResolved {
	return ResolveIcon(ctx.Normalize().Theme, p)
}

// IconSecondaryForMain derives the official two-tone secondary color
// (generate(primary)[0], opaque) — spec-auto and hosts use it to verify the
// palette chain.
func IconSecondaryForMain(main theme.Color) theme.Color {
	return prim.AntdSecondaryForMain(main)
}
