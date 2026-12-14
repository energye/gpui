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
	"math"

	"github.com/energye/gpui/ui/theme"
)

// table_theme.go — Table 度量/颜色（官方 prepareComponentToken verbatim：
// headerBg=colorFillAlter / headerColor=colorTextHeading /
// headerSortActiveBg=colorFillSecondary / headerSortHoverBg=colorFillContent /
// bodySortBg=colorFillAlter / rowHoverBg=colorFillAlter /
// rowSelectedBg=controlItemBgActive / rowSelectedHoverBg=controlItemBgActiveHover /
// rowExpandedBg=colorFillAlter / cellPaddingBlock=padding(16|12|8) /
// cellPaddingInline=padding(16|8|8) / borderColor=colorBorderSecondary /
// headerBorderRadius=borderRadiusLG / footerBg=colorFillAlter /
// footerColor=colorTextHeading / headerSplitColor=colorBorderSecondary /
// selectionColumnWidth=controlHeight / stickyScrollBarBg=colorTextPlaceholder).

// TableResolved carries resolved table metrics + colors.
type TableResolved struct {
	Size               string
	HeaderBg           theme.Color
	HeaderColor        theme.Color
	SortActiveBg       theme.Color
	SortHoverBg        theme.Color
	BodySortBg         theme.Color
	RowHoverBg         theme.Color
	RowSelectedBg      theme.Color
	RowSelectedHoverBg theme.Color
	RowExpandedBg      theme.Color
	FooterBg           theme.Color
	FooterColor        theme.Color
	BorderColor        theme.Color
	HeaderSplit        theme.Color
	FilterMenuBg       theme.Color
	EmptyTextColor     theme.Color
	TextColor          theme.Color
	IconColor          theme.Color
	StickyBar          theme.Color

	CellPadBlock    float64
	CellPadInline   float64
	FontSize        float64
	RowExtent       float64
	HeaderRadius    float64
	SelectionW      float64
	TreeIndent      float64
	RadiusSM        float64
	ExpandIconSize  float64
	ExpandHalfInner float64
	ExpandIconScale float64
	CheckboxSize    float64
}

func tableComponentColor(seed theme.Tokens, key string, def theme.Color) theme.Color {
	return theme.ComponentTokenColor(seed, "Table", key, def)
}

// tableSolid composites an alias color over the container bg (FastColor onBackground).
func tableSolid(c, bg theme.Color) theme.Color {
	a := c.A
	// 归一值合成后按 8bit 取整（与 CSS 合成/读数一致）。
	q := func(x float64) float64 { return math.Round(x*255) / 255 }
	return theme.Color{R: q(c.R*a + bg.R*(1-a)), G: q(c.G*a + bg.G*(1-a)), B: q(c.B*a + bg.B*(1-a)), A: 1}
}

// ResolveTable resolves geometry/colors from seed + props.
func ResolveTable(seed theme.Tokens, p TableProps) TableResolved {
	r := TableResolved{
		Size:          p.Size,
		BorderColor:   seed.ColorBorderSecondary,
		HeaderSplit:   seed.ColorBorderSecondary,
		HeaderRadius:  seed.RadiusLG,
		FontSize:      seed.FontSize,
		CellPadBlock:  seed.Padding,
		CellPadInline: seed.Padding,
		SelectionW:    seed.ControlHeight,
		TreeIndent:    seed.ControlHeightSM,
		RadiusSM:      seed.RadiusSM,
		CheckboxSize:  seed.ControlInteractiveSize,
		IconColor:     seed.ColorTextTertiary,
		StickyBar:     seed.ColorTextPlaceholder,
	}
	r.HeaderBg = tableSolid(seed.ColorFillAlter, seed.ColorBgContainer)
	r.HeaderColor = seed.ColorTextHeading
	r.SortActiveBg = tableSolid(seed.ColorFillSecondary, seed.ColorBgContainer)
	r.SortHoverBg = tableSolid(seed.ColorFillContent, seed.ColorBgContainer)
	r.BodySortBg = tableSolid(seed.ColorFillAlter, seed.ColorBgContainer)
	r.RowHoverBg = tableSolid(seed.ColorFillAlter, seed.ColorBgContainer)
	r.RowSelectedBg = seed.ControlItemBgActive
	r.RowSelectedHoverBg = seed.ColorPrimaryBgHover
	r.RowExpandedBg = seed.ColorFillAlter
	r.FooterBg = tableSolid(seed.ColorFillAlter, seed.ColorBgContainer)
	r.FooterColor = seed.ColorTextHeading
	r.FilterMenuBg = seed.ColorBgContainer
	r.EmptyTextColor = seed.ColorTextDescription
	r.TextColor = seed.ColorText
	r.HeaderBg = tableComponentColor(seed, "headerBg", r.HeaderBg)
	r.HeaderColor = tableComponentColor(seed, "headerColor", r.HeaderColor)
	r.SortActiveBg = tableComponentColor(seed, "headerSortActiveBg", r.SortActiveBg)
	r.SortHoverBg = tableComponentColor(seed, "headerSortHoverBg", r.SortHoverBg)
	r.BodySortBg = tableComponentColor(seed, "bodySortBg", r.BodySortBg)
	r.RowHoverBg = tableComponentColor(seed, "rowHoverBg", r.RowHoverBg)
	r.RowSelectedBg = tableComponentColor(seed, "rowSelectedBg", r.RowSelectedBg)
	r.RowSelectedHoverBg = tableComponentColor(seed, "rowSelectedHoverBg", r.RowSelectedHoverBg)
	r.RowExpandedBg = tableComponentColor(seed, "rowExpandedBg", r.RowExpandedBg)
	r.FooterBg = tableComponentColor(seed, "footerBg", r.FooterBg)
	r.BorderColor = tableComponentColor(seed, "borderColor", r.BorderColor)
	r.HeaderSplit = tableComponentColor(seed, "headerSplitColor", r.HeaderSplit)
	switch r.Size {
	case "middle":
		r.CellPadBlock, r.CellPadInline = seed.PaddingSM, seed.PaddingXS
	case "small":
		r.CellPadBlock, r.CellPadInline = seed.PaddingXS, seed.PaddingXS
	}
	// 官方 .ant-table-cell 高 = padding×2 + 行高 + 1px 底边线。
	r.RowExtent = r.CellPadBlock*2 + float64(int(seed.FontSize*seed.LineHeight+0.5)) + seed.LineWidth
	r.ExpandHalfInner = seed.ControlInteractiveSize/2 - seed.LineWidth
	r.ExpandIconSize = r.ExpandHalfInner*2 + seed.LineWidth*3
	if r.ExpandIconSize > 0 {
		r.ExpandIconScale = seed.ControlInteractiveSize / r.ExpandIconSize
	}
	return r
}
