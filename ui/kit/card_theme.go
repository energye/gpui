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

import "github.com/energye/gpui/ui/theme"

// ResolvedCard is the theme-resolved Card face（官方 style/index.ts）.
type ResolvedCard struct {
	Variant         string
	Size            string
	Type            string
	HeaderHeight    float64
	HeaderFontSize  float64
	BodyPadding     float64
	HeaderPadding   float64
	Bg              theme.Color
	BorderColor     theme.Color
	BorderWidth     float64
	Radius          float64
	ShowBorder      bool
	HoverShadow     string
	ExtraColor      theme.Color
	InnerHeadBg     theme.Color
	MetaTitleColor  theme.Color
	MetaTitleWeight float64
	MetaTitleSize   float64
	MetaDescColor   theme.Color
	Hoverable       bool
	Loading         bool
}

// ResolveCard merges props > theme seed.
func ResolveCard(seed theme.Tokens, p CardProps) ResolvedCard {
	variant := p.Variant
	if variant == "" {
		if p.Bordered != nil && !*p.Bordered {
			variant = "borderless"
		} else {
			variant = "outlined"
		}
	}
	size := p.Size
	if size == "" {
		size = "medium"
	}
	r := ResolvedCard{
		Variant: variant, Size: size, Type: p.Type,
		Bg: seed.ColorBgContainer, BorderColor: seed.ColorBorderSecondary,
		BorderWidth: seed.LineWidth, Radius: seed.RadiusLG,
		ShowBorder:  variant == "outlined",
		HoverShadow: seed.BoxShadowCard, ExtraColor: seed.ColorText,
		InnerHeadBg:    seed.ColorFillAlter,
		MetaTitleColor: seed.ColorTextHeading, MetaTitleWeight: seed.FontWeightStrong,
		MetaTitleSize: seed.FontSizeLG, MetaDescColor: seed.ColorTextDescription,
		Hoverable: p.Hoverable, Loading: p.Loading,
	}
	if size == "small" {
		r.HeaderHeight = seed.FontSize*seed.LineHeight + seed.PaddingXS*2
		r.HeaderFontSize = seed.FontSize
		r.BodyPadding = 12
		r.HeaderPadding = 12
	} else {
		r.HeaderHeight = seed.FontSizeLG*seed.LineHeightLG + seed.Padding*2
		r.HeaderFontSize = seed.FontSizeLG
		r.BodyPadding = seed.PaddingLG
		r.HeaderPadding = seed.PaddingLG
	}
	if p.Type == "inner" {
		r.HeaderFontSize = seed.FontSize
	}
	if p.Styles.HeaderBg != nil {
		r.InnerHeadBg = *p.Styles.HeaderBg
	}
	if p.Styles.BodyBg != nil {
		r.Bg = *p.Styles.BodyBg
	}
	if p.Styles.BorderColor != nil {
		r.BorderColor = *p.Styles.BorderColor
	}
	return r
}

// ResolvedCardGrid is the Card.Grid face（genGridStyle）.
type ResolvedCardGrid struct {
	Padding     float64
	BorderColor theme.Color
	BorderWidth float64
	HoverShadow string
	Hoverable   bool
}

// ResolveCardGrid merges props > theme seed.
func ResolveCardGrid(seed theme.Tokens, p CardGridProps) ResolvedCardGrid {
	return ResolvedCardGrid{
		Padding: seed.PaddingLG, BorderColor: seed.ColorBorderSecondary,
		BorderWidth: seed.LineWidth, HoverShadow: seed.BoxShadowCard, Hoverable: p.Hoverable,
	}
}
