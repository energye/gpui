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

// flex_props.go — Flex 配置面（官方 FlexProps）。声明式布局容器：
// Flex(FlexProps{...}, children...)。

import (
	"github.com/energye/gpui/ui/rendering"
)

// FlexJustify aliases the engine main-axis distribution enum.
type FlexJustify = rendering.FlexJustify

const (
	FlexJustifyStart        = rendering.FlexJustifyStart
	FlexJustifyCenter       = rendering.FlexJustifyCenter
	FlexJustifyEnd          = rendering.FlexJustifyEnd
	FlexJustifySpaceBetween = rendering.FlexJustifySpaceBetween
	FlexJustifySpaceAround  = rendering.FlexJustifySpaceAround
	FlexJustifySpaceEvenly  = rendering.FlexJustifySpaceEvenly
)

// FlexAlign aliases the engine cross-axis alignment enum.
type FlexAlign = rendering.FlexAlign

const (
	FlexAlignStart   = rendering.FlexAlignStart
	FlexAlignCenter  = rendering.FlexAlignCenter
	FlexAlignStretch = rendering.FlexAlignStretch
)

// FlexGapSize selects a preset gap (small/medium/large per antd).
type FlexGapSize string

const (
	FlexGapSmall  FlexGapSize = "small"
	FlexGapMedium FlexGapSize = "medium"
	FlexGapLarge  FlexGapSize = "large"
)

// FlexProps configures one Flex container (official FlexProps).
type FlexProps struct {
	Vertical    bool
	Orientation string // horizontal | vertical
	Wrap        bool
	Justify     FlexJustify
	JustifySet  bool
	Align       FlexAlign
	AlignSet    bool
	Gap         FlexGapSize
	GapPx       float64 // 显式数值 gap（Gap=="" 时生效）
	GapPxSet    bool
	Inline      bool
	Width       float64
	TrackID     string
}

// DefaultFlexProps returns antd 6.5.1 aligned defaults.
func DefaultFlexProps() FlexProps {
	return FlexProps{
		Justify: FlexJustifyStart,
		Align:   FlexAlignStart,
	}
}

// ResolveFlexGap resolves the gap token to logical px
// (small=paddingXS=8, medium=padding=16, large=paddingLG=24).
func ResolveFlexGap(p FlexProps, paddingXS, padding, paddingLG float64) float64 {
	if p.GapPxSet {
		return p.GapPx
	}
	switch p.Gap {
	case FlexGapSmall:
		return paddingXS
	case FlexGapMedium:
		return padding
	case FlexGapLarge:
		return paddingLG
	}
	return 0
}

// FlexIsVertical resolves vertical from Vertical or Orientation.
func FlexIsVertical(p FlexProps) bool {
	if p.Vertical {
		return true
	}
	return p.Orientation == "vertical"
}
