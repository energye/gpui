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

// DividerOrientation selects horizontal or vertical.
type DividerOrientation string

const (
	// DividerHorizontal is the default orientation.
	DividerHorizontal DividerOrientation = "horizontal"
	// DividerVertical is an inline vertical rail.
	DividerVertical DividerOrientation = "vertical"
)

// DividerSize selects the horizontal margin tier.
type DividerSize int

const (
	// DividerSizeUnset uses the antd default (24; with text 16).
	DividerSizeUnset DividerSize = iota
	// DividerSizeSmall is 8px marginBlock.
	DividerSizeSmall
	// DividerSizeMedium is 16px marginBlock.
	DividerSizeMedium
	// DividerSizeLarge is 24px marginBlock.
	DividerSizeLarge
)

// DividerVariant selects the line style.
type DividerVariant string

const (
	// DividerSolid is a continuous line.
	DividerSolid DividerVariant = "solid"
	// DividerDashed is a dashed line.
	DividerDashed DividerVariant = "dashed"
	// DividerDotted is a dotted line.
	DividerDotted DividerVariant = "dotted"
)

// DividerTitlePlacement places the title on the horizontal axis.
type DividerTitlePlacement string

const (
	// DividerTitleCenter centers the title (default).
	DividerTitleCenter DividerTitlePlacement = "center"
	// DividerTitleStart places it at the logical start.
	DividerTitleStart DividerTitlePlacement = "start"
	// DividerTitleEnd places it at the logical end.
	DividerTitleEnd DividerTitlePlacement = "end"
)

// DividerStyleOverride carries optional semantic-node style overrides.
type DividerStyleOverride struct {
	LineColor     *theme.Color
	LineWidth     *float64
	LineStyle     *DividerVariant
	Background    *theme.Color
	Opacity       *float64
	Height        *float64
	ContentColor  *theme.Color
	ContentSize   *float64
	ContentItalic *bool
	ContentMargin *float64
	Margin        *float64 // 官方 token margin（水平分割线上下间距）等价覆盖
}

// DividerStyles groups the root/rail/content semantic overrides.
type DividerStyles struct {
	Root    DividerStyleOverride
	Rail    DividerStyleOverride
	Content DividerStyleOverride
}

// DividerProps is the immutable Divider configuration.
type DividerProps struct {
	Children string
	// ChildrenWidget renders the official children ReactNode slot（优先于
	// Children 文本；horizontal 无 title 时生效）.
	ChildrenWidget    Widget
	Dashed            bool
	Orientation       DividerOrientation
	OrientationMargin string
	Plain             bool
	Styles            DividerStyles
	Size              DividerSize
	TitlePlacement    DividerTitlePlacement
	Type              DividerOrientation // deprecated alias
	Variant           DividerVariant
	Vertical          bool
	VerticalSet       bool

	// AriaLabel non-empty = separator with a name; empty = decorative.
	AriaLabel string
	// Face overrides the app font for the title.
	Face Face
}

// DefaultDividerProps returns antd defaults.
func DefaultDividerProps() DividerProps {
	return DividerProps{
		Variant:        DividerSolid,
		TitlePlacement: DividerTitleCenter,
	}
}

// EffectiveOrientation resolves orientation > explicit vertical > type > horizontal.
func (p DividerProps) EffectiveOrientation() DividerOrientation {
	if p.Orientation == DividerHorizontal || p.Orientation == DividerVertical {
		return p.Orientation
	}
	if p.VerticalSet {
		if p.Vertical {
			return DividerVertical
		}
		return DividerHorizontal
	}
	if p.Type == DividerHorizontal || p.Type == DividerVertical {
		return p.Type
	}
	return DividerHorizontal
}

// EffectiveVariant resolves dotted > dashed/dashed prop > solid.
func (p DividerProps) EffectiveVariant() DividerVariant {
	if p.Variant == DividerDotted {
		return DividerDotted
	}
	if p.Variant == DividerDashed || p.Dashed {
		return DividerDashed
	}
	return DividerSolid
}

// EffectiveTitlePlacement maps left/right aliases and defaults to center.
func (p DividerProps) EffectiveTitlePlacement() DividerTitlePlacement {
	switch p.TitlePlacement {
	case DividerTitleStart, "left":
		return DividerTitleStart
	case DividerTitleEnd, "right":
		return DividerTitleEnd
	default:
		return DividerTitleCenter
	}
}
