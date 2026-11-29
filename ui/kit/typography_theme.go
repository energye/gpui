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
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// ResolvedTypography is the theme-resolved look for one build: everything
// the Render segment needs, merged through the three tiers (this call's
// props > Ctx component theme > global seed). No colors or sizes live in
// the Render segment.
type ResolvedTypography struct {
	// FontSize resolves the kind ladder: Title picks FontSizeHeading{Level},
	// everything else uses the seed body size (14).
	FontSize float64
	// LineMult is the line-height multiplier: Title uses
	// lineHeightHeading{Level}, Paragraph uses lineHeight; inline forms leave
	// 0 so the label keeps the seed default.
	LineMult float64
	// Color resolves kind + type: Link uses the link color, Type picks the
	// semantic color, disabled wins over both (or-rule).
	Color theme.Color
	// Decoration carries underline / line-through from the modifier props
	// (prim facade enum).
	Decoration prim.TextDecorationAlias
	// Weight is the requested stroke-thickness grade: Title and Strong both
	// resolve to fontWeightStrong (antd 600, alias.ts); other forms stay 0
	// (face default, normal).
	Weight text.FontWeight
	// MarkBg is the mark highlight background (gold[2] component constant).
	MarkBg theme.Color
	// ChipRadius is the code/keyboard corner radius (component constant 3).
	ChipRadius float64
	// ChipBg / ChipBorder dress code and keyboard chrome.
	ChipBg     theme.Color
	ChipBorder theme.Color
	// KbdBg is the keyboard chip background (rgba(150,150,150,0.06)).
	KbdBg theme.Color
	// OperatorGap is the operator spacing (marginXXS = 4).
	OperatorGap float64
	// ExpandCopy / CollapseCopy are the locale-driven operator labels
	// (antd defaults 展开/收起).
	ExpandCopy   string
	CollapseCopy string
}

// Typography decoration bits (prim facade re-export for spec hosts).
const (
	TypographyDecorationNone        = prim.DecorationNone
	TypographyDecorationUnderline   = prim.DecorationUnderline
	TypographyDecorationLineThrough = prim.DecorationLineThrough
)

// ResolveTypography merges the three tiers. There is no per-component
// theme override table yet (F0 seed only), so this is props-over-seed;
// the merge point stays here so component tokens slot in without touching
// call sites.
func ResolveTypography(seed theme.Tokens, p TypographyProps, disabled bool) ResolvedTypography {
	r := ResolvedTypography{
		FontSize:     seed.FontSize,
		MarkBg:       theme.Hex("#ffe58f"),                                                // antd gold-2, component constant
		ChipRadius:   3,                                                                   // antd code/kbd radius, style constant
		ChipBg:       theme.Color{R: 150.0 / 255, G: 150.0 / 255, B: 150.0 / 255, A: 0.1}, // code bg: rgba(150,150,150,0.1) 官方 getResetStyles
		ChipBorder:   theme.Color{R: 100.0 / 255, G: 100.0 / 255, B: 100.0 / 255, A: 0.2}, // code/kbd border: rgba(100,100,100,0.2)
		OperatorGap:  4,                                                                   // marginXXS
		ExpandCopy:   "展开",
		CollapseCopy: "收起",
	}
	if p.Ellipsis.Symbol != "" {
		r.ExpandCopy = p.Ellipsis.Symbol
	}
	// kbd 底色 rgba(150,150,150,0.06)+底边 2px（getResetStyles kbd）：
	// 沿用 ChipBg/Border 通道但保留差异由渲染段区分（kbd 用 KbdBg）。
	r.KbdBg = theme.Color{R: 150.0 / 255, G: 150.0 / 255, B: 150.0 / 255, A: 0.06}
	// Size ladder: Title picks the heading token for its level (1..5,
	// clamped), everything else keeps the body size.
	if p.Kind == TypographyTitle {
		switch clampLevel(p.Level) {
		case 1:
			r.FontSize, r.LineMult = seed.FontSizeHeading1, seed.LineHeightHeading1
		case 2:
			r.FontSize, r.LineMult = seed.FontSizeHeading2, seed.LineHeightHeading2
		case 3:
			r.FontSize, r.LineMult = seed.FontSizeHeading3, seed.LineHeightHeading3
		case 4:
			r.FontSize, r.LineMult = seed.FontSizeHeading4, seed.LineHeightHeading4
		default:
			r.FontSize, r.LineMult = seed.FontSizeHeading5, seed.LineHeightHeading5
		}
	} else if p.Kind == TypographyParagraph {
		r.LineMult = seed.LineHeight
	}
	// Color: disabled wins (or-rule), then kind, then type semantics.
	switch {
	case disabled:
		r.Color = seed.ColorTextDisabled
	case p.Kind == TypographyLink:
		r.Color = seed.ColorLink
	case p.Type == TypographyTypeSecondary:
		// 官方 typography/style/index.ts：-secondary → colorTextDescription
		// （0.45），不是 colorTextSecondary（0.65）。
		r.Color = seed.ColorTextDescription
	case p.Type == TypographyTypeSuccess:
		r.Color = seed.ColorSuccess
	case p.Type == TypographyTypeWarning:
		r.Color = seed.ColorWarning
	case p.Type == TypographyTypeDanger:
		r.Color = seed.ColorError
	default:
		if p.Kind == TypographyTitle {
			r.Color = seed.ColorTextHeading
		} else {
			r.Color = seed.ColorText
		}
	}
	if p.Underline {
		r.Decoration |= prim.DecorationUnderline
	}
	if p.Delete {
		r.Decoration |= prim.DecorationLineThrough
	}
	// Stroke weight: Title and Strong both render fontWeightStrong (antd
	// alias fontWeightStrong=600, typography mixins getTitleStyle/getOps):
	// real cuts first (family member), synthetic embolden as fallback.
	if p.Kind == TypographyTitle || p.Strong {
		r.Weight = 600
	}
	return r
}

// clampLevel pins Title level into 1..5 (antd maps unknown levels to the
// h1 default).
func clampLevel(l int) int {
	if l < 1 || l > 5 {
		return 1
	}
	return l
}

// TypographyLabelStyle projects the resolved look onto the prim TextStyle
// (the L1 facade vocabulary).
func (r ResolvedTypography) TypographyLabelStyle() prim.TextStyle {
	return prim.TextStyle{
		FontSize: r.FontSize,
		Color:    r.Color,
		HasColor: true,
		Weight:   r.Weight,
	}
}
