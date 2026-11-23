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

// tree_theme.go — Tree 几何与颜色解析（官方 initComponentToken verbatim）。
// titleHeight/switcherSize/indentSize = controlHeightSM=24；nodeHoverBg=
// controlItemBgHover；nodeSelectedBg=controlItemBgActive；node-content
// paddingInline=paddingXS=8、radius=borderRadius=6。

import (
	"github.com/energye/gpui/ui/theme"
)

// TreeResolved carries tree geometry + colors resolved from seed.
type TreeResolved struct {
	TitleHeight   float64 // controlHeightSM = 24
	SwitcherSize  float64 // = titleHeight
	IndentSize    float64 // = titleHeight
	NodePadInline float64 // paddingXS = 8
	Radius        float64 // borderRadius = 6
	RowGap        float64 // paddingXS/2 = 4
	SwitcherGap   float64 // (switcherSize - controlInteractiveSize)/2 = 4
	CheckboxSize  float64 // controlInteractiveSize = 16

	NodeBg       theme.Color
	NodeHoverBg  theme.Color
	NodeSelectBg theme.Color
	Text         theme.Color
	TextDisabled theme.Color
	TextPrimary  theme.Color
	Bg           theme.Color
}

// ResolveTree resolves tree geometry/colors from the theme seed.
func ResolveTree(seed theme.Tokens) TreeResolved {
	th := seed.ControlHeightSM
	return TreeResolved{
		TitleHeight:   th,
		SwitcherSize:  th,
		IndentSize:    th,
		NodePadInline: seed.PaddingXS,
		Radius:        seed.Radius,
		RowGap:        seed.PaddingXS / 2,
		SwitcherGap:   (th - seed.ControlInteractiveSize) / 2,
		CheckboxSize:  seed.ControlInteractiveSize,
		NodeBg:        seed.ColorBgContainer,
		NodeHoverBg:   seed.ControlItemBgHover,
		NodeSelectBg:  seed.ControlItemBgActive,
		Text:          seed.ColorText,
		TextDisabled:  seed.ColorTextDisabled,
		TextPrimary:   seed.ColorPrimary,
		Bg:            seed.ColorBgContainer,
	}
}
