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
	"testing"

	"github.com/energye/gpui/ui/theme"
)

// Dark/compact theme consumption: components resolve against the derived
// token sets end to end (theme derivation round 2026-11-21 — the algorithms
// are not just numbers, components must actually consume them).

func TestResolveDivider_Dark(t *testing.T) {
	dark := theme.DarkTokens()
	r := ResolveDivider(dark, DefaultDividerProps())
	if r.LineColor != dark.ColorSplit {
		t.Fatalf("dark line = %+v want %+v", r.LineColor, dark.ColorSplit)
	}
	// Official dark colorSplit = rgba(253,253,253,0.12) (blend of #303030
	// over #141414, util/getAlphaColor).
	if r.LineColor.A != 0.12 || r.LineColor.R != 253.0/255 {
		t.Fatalf("dark split = %+v, want rgba(253,253,253,0.12)", r.LineColor)
	}
	p := DefaultDividerProps()
	p.Children = "Text"
	r = ResolveDivider(dark, p)
	if r.TitleColor != dark.ColorTextHeading || r.TitleColor.R != 1 || r.TitleColor.A != 0.85 {
		t.Fatalf("dark title color = %+v, want white 0.85", r.TitleColor)
	}
}

func TestResolveDivider_Compact(t *testing.T) {
	c := theme.CompactTokens()
	r := ResolveDivider(c, DefaultDividerProps())
	// compact marginLG = sizeLG = 16 (default 24).
	if !near(r.MarginBlock, 16) {
		t.Fatalf("compact margin = %v, want 16", r.MarginBlock)
	}
}

func TestResolveTypography_Dark(t *testing.T) {
	dark := theme.DarkTokens()
	p := DefaultTypographyProps()
	p.Kind = TypographyTitle
	r := ResolveTypography(dark, p, false)
	if r.Color != dark.ColorTextHeading || r.Color.R != 1 || r.Color.A != 0.85 {
		t.Fatalf("dark title = %+v, want white 0.85", r.Color)
	}
	p.Kind = TypographyLink
	r = ResolveTypography(dark, p, false)
	if r.Color != dark.ColorLink {
		t.Fatalf("dark link = %+v want %+v", r.Color, dark.ColorLink)
	}
	// disabled follows dark quaternary text (white 0.25).
	r = ResolveTypography(dark, DefaultTypographyProps(), true)
	if r.Color != dark.ColorTextDisabled || r.Color.A != 0.25 {
		t.Fatalf("dark disabled = %+v, want white 0.25", r.Color)
	}
}

func TestResolveTypography_Compact(t *testing.T) {
	c := theme.CompactTokens()
	r := ResolveTypography(c, DefaultTypographyProps(), false)
	if !near(r.FontSize, 12) {
		t.Fatalf("compact body font = %v, want 12", r.FontSize)
	}
}