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
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// DividerResolved is the theme-resolved look of one Divider.
type DividerResolved struct {
	Orientation DividerOrientation
	Variant     DividerVariant

	MarginBlock float64
	LineColor   theme.Color
	LineWidth   float64

	Title            string
	TitleFontSize    float64
	TitleLineHeight  float64
	TitleWeight      prim.FontWeight
	TitleColor       theme.Color
	TitlePadLeft     float64
	TitlePadRight    float64
	TitleMarginLeft  float64
	TitleMarginRight float64
	TitleItalic      bool

	RailStartFlex int
	RailEndFlex   int

	VerticalHeight       float64
	VerticalMarginInline float64
	VerticalOffset       float64

	Background  *theme.Color
	RootOpacity float64
	RailOpacity float64
}

// ResolveDivider merges Props.Styles > seed. (There is no per-component theme
// table yet; the merge point stays here for it.)
func ResolveDivider(seed theme.Tokens, p DividerProps) DividerResolved {
	r := DividerResolved{
		Orientation:          p.EffectiveOrientation(),
		Variant:              p.EffectiveVariant(),
		LineColor:            seed.ColorSplit,
		LineWidth:            seed.LineWidth,
		Title:                p.Children,
		TitleFontSize:        seed.FontSizeLG,
		TitleLineHeight:      seed.LineHeight,
		TitleWeight:          prim.WeightMedium,
		TitleColor:           seed.ColorTextHeading,
		RailStartFlex:        1,
		RailEndFlex:          1,
		VerticalHeight:       0.9 * seed.FontSize,
		VerticalMarginInline: seed.MarginXS,
		VerticalOffset:       -0.06 * seed.FontSize,
		RootOpacity:          1,
		RailOpacity:          1,
	}
	if r.Orientation == DividerVertical {
		r.Title = ""
	}
	if p.Plain {
		r.TitleFontSize = seed.FontSize
		r.TitleWeight = prim.WeightRegular
		r.TitleColor = seed.ColorText
	}
	if p.Styles.Content.ContentSize != nil {
		r.TitleFontSize = *p.Styles.Content.ContentSize
	}
	if p.Styles.Content.ContentColor != nil {
		r.TitleColor = *p.Styles.Content.ContentColor
	}
	// 1em inline padding follows the title font size.
	r.TitlePadLeft, r.TitlePadRight = r.TitleFontSize, r.TitleFontSize

	// Margin tier: vertical has none; with title defaults to margin (16).
	if r.Orientation != DividerVertical {
		switch p.Size {
		case DividerSizeSmall:
			r.MarginBlock = seed.MarginXS
		case DividerSizeMedium:
			r.MarginBlock = seed.Margin
		case DividerSizeLarge:
			r.MarginBlock = seed.MarginLG
		default:
			if r.Title != "" {
				r.MarginBlock = seed.Margin
			} else {
				r.MarginBlock = seed.MarginLG
			}
		}
	}

	// Orientation margin: default ratio 0.05 for start/end; explicit numeric
	// margins make the near rail 0 and push the title by that amount.
	if r.Title != "" {
		switch p.EffectiveTitlePlacement() {
		case DividerTitleStart:
			r.RailStartFlex, r.RailEndFlex = 1, 19
		case DividerTitleEnd:
			r.RailStartFlex, r.RailEndFlex = 19, 1
		}
		if m, ratio, isRatio, ok := parseDividerMargin(p.OrientationMargin, r.TitleFontSize); ok && strings.TrimSpace(p.OrientationMargin) != "" {
			switch p.EffectiveTitlePlacement() {
			case DividerTitleStart:
				if isRatio {
					r.RailStartFlex, r.RailEndFlex = flexOfRatio(ratio), flexOfRatio(1-ratio)
				} else {
					r.RailStartFlex, r.RailEndFlex = 0, 1
					r.TitlePadLeft = 0
					r.TitleMarginLeft = m
				}
			case DividerTitleEnd:
				if isRatio {
					r.RailStartFlex, r.RailEndFlex = flexOfRatio(1-ratio), flexOfRatio(ratio)
				} else {
					r.RailStartFlex, r.RailEndFlex = 1, 0
					r.TitlePadRight = 0
					r.TitleMarginRight = m
				}
			}
		}
	}
	// Styles.Content.Margin is the modern replacement for orientationMargin.
	if m := p.Styles.Content.ContentMargin; m != nil {
		r.TitleMarginLeft, r.TitleMarginRight = *m, *m
	}
	if p.Styles.Content.ContentItalic != nil {
		r.TitleItalic = *p.Styles.Content.ContentItalic
	}

	if p.Styles.Root.LineColor != nil {
		r.LineColor = *p.Styles.Root.LineColor
	}
	if p.Styles.Rail.LineColor != nil {
		r.LineColor = *p.Styles.Rail.LineColor
	}
	if p.Styles.Root.LineWidth != nil {
		r.LineWidth = *p.Styles.Root.LineWidth
	}
	if p.Styles.Rail.LineWidth != nil {
		r.LineWidth = *p.Styles.Rail.LineWidth
	}
	if p.Styles.Root.LineStyle != nil {
		r.Variant = *p.Styles.Root.LineStyle
	}
	if p.Styles.Root.Background != nil {
		r.Background = p.Styles.Root.Background
	}
	if p.Styles.Root.Opacity != nil {
		r.RootOpacity = *p.Styles.Root.Opacity
	}
	if p.Styles.Rail.Opacity != nil {
		r.RailOpacity = *p.Styles.Rail.Opacity
	}
	if p.Styles.Root.Height != nil {
		r.VerticalHeight = *p.Styles.Root.Height
	}
	if p.Styles.Root.Margin != nil {
		r.MarginBlock = *p.Styles.Root.Margin
	}
	return r
}

// parseDividerMargin parses "" (default 0.05 ratio), px/em/plain numbers
// (absolute) and percentages (ratio).
func parseDividerMargin(s string, fontSize float64) (px, ratio float64, isRatio, ok bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, 0.05, true, true
	}
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		if err != nil {
			return 0, 0.05, true, true
		}
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		return 0, v / 100, true, true
	}
	unit := 1.0
	switch {
	case strings.HasSuffix(s, "em"):
		s = strings.TrimSuffix(s, "em")
		unit = fontSize
	case strings.HasSuffix(s, "px"):
		s = strings.TrimSuffix(s, "px")
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v < 0 {
		return 0, 0.05, true, true
	}
	return v * unit, 0, false, true
}

// flexOfRatio maps a rail ratio onto integer flex weights. 1/10000 granularity
// keeps arbitrary orientationMargin ratios visually exact (default 0.05 uses
// the explicit 1:19 branch elsewhere and stays byte-exact).
func flexOfRatio(r float64) int {
	if r <= 0 {
		return 0
	}
	if r >= 1 {
		return 10000
	}
	n := int(r*10000 + 0.5)
	if n < 1 {
		n = 1
	}
	return n
}
