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

func TestResolveBadge_Count(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveBadge(seed, BadgeProps{Count: 5, CountSet: true})
	if r.Mode != "count" || r.OverflowText != "5" || r.MultipleWords {
		t.Fatalf("count5 = %+v", r)
	}
	if !tagNear(r.IndicatorHeight, 20) || !tagNear(r.Radius, 10) || !tagNear(r.FontSize, 12) {
		t.Fatalf("geometry = %+v", r)
	}
	if colorString(r.Bg) != "#ff4d4f" || colorString(r.TextColor) != "#ffffff" {
		t.Fatalf("colors = %s/%s (badgeColor=colorError)", colorString(r.Bg), colorString(r.TextColor))
	}
	if colorString(r.ShadowColor) != "#ffffff" || !tagNear(r.ShadowSize, 1) {
		t.Fatalf("shadow = %s/%v", colorString(r.ShadowColor), r.ShadowSize)
	}
}

func TestResolveBadge_Overflow(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveBadge(seed, BadgeProps{Count: 100, CountSet: true})
	if r.OverflowText != "99+" || !r.MultipleWords {
		t.Fatalf("overflow = %+v", r)
	}
	r = ResolveBadge(seed, BadgeProps{Count: 99, CountSet: true, OverflowCount: 10})
	if r.OverflowText != "10+" {
		t.Fatalf("custom overflow = %v", r.OverflowText)
	}
	r = ResolveBadge(seed, BadgeProps{Count: 1000, CountSet: true, OverflowCount: 999})
	if r.OverflowText != "999+" {
		t.Fatalf("999 overflow = %v", r.OverflowText)
	}
}

func TestResolveBadge_ZeroDotSmall(t *testing.T) {
	seed := theme.DefaultTokens()
	if r := ResolveBadge(seed, BadgeProps{Count: 0, CountSet: true}); r.Mode != "hidden" {
		t.Fatalf("zero hidden = %v", r.Mode)
	}
	if r := ResolveBadge(seed, BadgeProps{Count: 0, CountSet: true, ShowZero: true}); r.Mode != "count" || r.OverflowText != "0" {
		t.Fatalf("showZero = %+v", r)
	}
	if r := ResolveBadge(seed, BadgeProps{Dot: true}); r.Mode != "dot" || !tagNear(r.DotSize, 6) {
		t.Fatalf("dot = %+v", r)
	}
	if r := ResolveBadge(seed, BadgeProps{Count: 5, CountSet: true, Size: BadgeSmall}); !tagNear(r.IndicatorHeight, 14) {
		t.Fatalf("small height = %v (indicatorHeightSM=fontSize)", r.IndicatorHeight)
	}
}

func TestResolveBadge_Status(t *testing.T) {
	seed := theme.DefaultTokens()
	cases := map[string]theme.Color{
		"success": seed.ColorSuccess, "processing": seed.ColorInfo,
		"default": seed.ColorTextPlaceholder, "error": seed.ColorError, "warning": seed.ColorWarning,
	}
	for status, want := range cases {
		r := ResolveBadge(seed, BadgeProps{Status: status})
		if r.Mode != "status" || r.Bg != want || !tagNear(r.StatusSize, 6) {
			t.Fatalf("status %s = %+v want %s", status, r, colorString(want))
		}
	}
	if r := ResolveBadge(seed, BadgeProps{Status: "processing"}); !r.Processing {
		t.Fatalf("processing flag missing")
	}
}

func TestResolveBadge_Color(t *testing.T) {
	seed := theme.DefaultTokens()
	pal := theme.GeneratePalette(theme.Hex("#1677FF"), false)
	r := ResolveBadge(seed, BadgeProps{Dot: true, Color: "blue"})
	if r.ColorKind != "preset" || r.Bg != pal[5] {
		t.Fatalf("preset = %+v", r)
	}
	r = ResolveBadge(seed, BadgeProps{Count: 5, CountSet: true, Color: "#f50"})
	if r.ColorKind != "custom" || colorString(r.Bg) != "#ff5500" {
		t.Fatalf("custom = %s", colorString(r.Bg))
	}
}

func TestResolveRibbon(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveRibbon(seed, RibbonProps{Text: "Hippies"})
	if r.Bg != seed.ColorPrimary || r.Placement != "end" || !tagNear(r.Height, 22) ||
		!tagNear(r.PaddingH, 8) || !tagNear(r.Radius, 4) || !tagNear(r.Offset, 8) {
		t.Fatalf("ribbon = %+v", r)
	}
	if colorString(r.TextColor) != "#ffffff" {
		t.Fatalf("ribbon text = %s", colorString(r.TextColor))
	}
	// corner = brightness75%
	want := theme.Color{R: r.Bg.R * 0.75, G: r.Bg.G * 0.75, B: r.Bg.B * 0.75, A: 1}
	if r.CornerColor != want {
		t.Fatalf("corner = %+v want %+v", r.CornerColor, want)
	}
	pal := theme.GeneratePalette(theme.Hex("#EB2F96"), false)
	rp := ResolveRibbon(seed, RibbonProps{Text: "x", Color: "pink"})
	if rp.Bg != pal[5] || rp.ColorKind != "preset" {
		t.Fatalf("ribbon preset = %+v", rp)
	}
	rs := ResolveRibbon(seed, RibbonProps{Text: "x", Placement: "start"})
	if rs.Placement != "start" {
		t.Fatalf("placement = %v", rs.Placement)
	}
}