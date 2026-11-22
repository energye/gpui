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

func TestResolveCard_Default(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveCard(seed, CardProps{Title: "T"})
	if !tagNear(r.HeaderHeight, 56) || !tagNear(r.HeaderFontSize, 16) || !tagNear(r.BodyPadding, 24) || !tagNear(r.Radius, 8) {
		t.Fatalf("geometry = %+v", r)
	}
	if r.Bg != seed.ColorBgContainer || r.BorderColor != seed.ColorBorderSecondary || !r.ShowBorder {
		t.Fatalf("colors = %+v", r)
	}
	if r.MetaTitleWeight != 600 || !tagNear(r.MetaTitleSize, 16) || r.MetaDescColor != seed.ColorTextDescription {
		t.Fatalf("meta = %+v", r)
	}
}

func TestResolveCard_Variants(t *testing.T) {
	seed := theme.DefaultTokens()
	s := ResolveCard(seed, CardProps{Size: "small"})
	if !tagNear(s.HeaderHeight, 38) || !tagNear(s.BodyPadding, 12) || !tagNear(s.HeaderFontSize, 14) {
		t.Fatalf("small = %+v", s)
	}
	bl := ResolveCard(seed, CardProps{Variant: "borderless"})
	if bl.ShowBorder {
		t.Fatalf("borderless showBorder")
	}
	bf := false
	bl2 := ResolveCard(seed, CardProps{Bordered: &bf})
	if bl2.Variant != "borderless" {
		t.Fatalf("bordered=false → %v", bl2.Variant)
	}
	in := ResolveCard(seed, CardProps{Type: "inner"})
	if in.InnerHeadBg != seed.ColorFillAlter || !tagNear(in.HeaderFontSize, 14) {
		t.Fatalf("inner = %+v", in)
	}
}

func TestResolveCardGrid(t *testing.T) {
	seed := theme.DefaultTokens()
	g := ResolveCardGrid(seed, CardGridProps{Hoverable: true})
	if !tagNear(g.Padding, 24) || g.BorderColor != seed.ColorBorderSecondary || !g.Hoverable {
		t.Fatalf("grid = %+v", g)
	}
}
