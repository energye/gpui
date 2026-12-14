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

// calendar_theme.go — Calendar 几何/颜色（官方 calendar/style/index.ts
// prepareComponentToken + genCalendarStyles verbatim）。

import (
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// CalendarResolved carries geometry + colors for one Calendar.
type CalendarResolved struct {
	Width      float64
	Fullscreen bool

	// 头部（genCalendarStyles header：padding `${paddingSM} 0`）。
	HeaderPadV   float64 // paddingSM 12
	YearSelectW  float64 // yearControlWidth 80
	MonthSelectW float64 // monthControlWidth 70
	HeaderGap    float64 // marginXS 8

	// 根/面板。
	Radius  float64     // full=borderRadius 6；mini=borderRadiusLG 8
	Bg      theme.Color // fullBg = colorBgContainer
	PanelBg theme.Color // fullPanelBg = colorBgContainer
	RadiusL float64

	// 网格几何（mergeToken：dateValueHeight/weekHeight/dateContentHeight）。
	WeekHeight      float64 // controlHeightSM*0.75（th 行高）
	WeekRowH        float64 // WeekHeight + paddingXXS = 22（周头行高）
	DateValueHeight float64 // controlHeightSM
	DateContentH    float64 // (fontHeightSM+marginXS)*3 + lineWidth*2
	DateCellH       float64 // lineWidthBold + paddingXS/2 + value + content
	MiniCellH       float64 // (miniContentHeight - weekHeight)/6
	WeekColW        float64
	BodyPadV        float64 // paddingXS 8
	MiniContentH    float64 // miniContentHeight 256
	CellPadInline   float64 // paddingXS
	CellPadTop      float64 // paddingXS/2

	// 颜色语义。
	Text          theme.Color // colorText
	TextSecondary theme.Color // colorTextSecondary（周头）
	TextTertiary  theme.Color // colorTextTertiary（他月）
	TextDisabled  theme.Color // colorTextDisabled（禁用）
	ItemActiveBg  theme.Color // itemActiveBg = controlItemBgActive
	HoverBg       theme.Color // controlItemBgHover
	TodayColor    theme.Color // colorPrimary
	SelectedText  theme.Color // colorPrimary（选中日期值）
	Split         theme.Color // colorSplit
	FocusWidth    float64     // focus ring width（官方 lineWidthFocus）
	FocusColor    theme.Color // focus ring color
	BorderColor   theme.Color // colorBorderSecondary（卡片边框）

	LineWidth     float64
	LineWidthBold float64
	FontSize      float64
	FontSizeSM    float64
	ControlH      float64 // controlHeight（头部选择器行高）
}

// ResolveCalendar resolves geometry + colors from seed + props.
func ResolveCalendar(seed theme.Tokens, p CalendarProps) CalendarResolved {
	full := CalendarFullscreen(p)
	w := p.Width
	if w <= 0 {
		if full {
			w = 700
		} else {
			w = 320
		}
	}
	fontHeightSM := seed.FontSizeSM * seed.LineHeightSM
	dateContentH := (fontHeightSM+seed.MarginXS)*3 + seed.LineWidth*2
	dateCellH := seed.LineWidthBold + seed.PaddingXS/2 + seed.ControlHeightSM + dateContentH
	miniContentH := 256.0
	miniCellH := (miniContentH - seed.ControlHeightSM*0.75) / 6

	fr := scope.ResolveFocusRing(seed)
	r := CalendarResolved{
		Width:      w,
		Fullscreen: full,

		HeaderPadV:   seed.PaddingSM,
		YearSelectW:  80,
		MonthSelectW: 70,
		HeaderGap:    seed.MarginXS,

		Bg:      seed.ColorBgContainer,
		PanelBg: seed.ColorBgContainer,

		WeekHeight:      seed.ControlHeightSM * 0.75,
		WeekRowH:        seed.ControlHeightSM*0.75 + seed.PaddingXXS,
		DateValueHeight: seed.ControlHeightSM,
		DateContentH:    dateContentH,
		DateCellH:       dateCellH,
		MiniCellH:       miniCellH,
		WeekColW:        seed.ControlHeightSM * 1.5,
		BodyPadV:        seed.PaddingXS,
		MiniContentH:    miniContentH,
		CellPadInline:   seed.PaddingXS,
		CellPadTop:      seed.PaddingXS / 2,

		Text:          seed.ColorText,
		TextSecondary: seed.ColorTextSecondary,
		TextTertiary:  seed.ColorTextTertiary,
		TextDisabled:  seed.ColorTextDisabled,
		ItemActiveBg:  seed.ControlItemBgActive,
		HoverBg:       seed.ControlItemBgHover,
		TodayColor:    seed.ColorPrimary,
		SelectedText:  seed.ColorPrimary,
		Split:         seed.ColorSplit,
		BorderColor:   seed.ColorBorderSecondary,
		FocusWidth:    fr.Width,
		FocusColor:    fr.Color,

		LineWidth:     seed.LineWidth,
		LineWidthBold: seed.LineWidthBold,
		FontSize:      seed.FontSize,
		FontSizeSM:    seed.FontSizeSM,
		ControlH:      seed.ControlHeight,
	}
	if full {
		r.Radius = seed.Radius
		r.RadiusL = 0
	} else {
		r.Radius = seed.RadiusLG
		r.RadiusL = seed.RadiusLG
	}
	r.YearSelectW = theme.ComponentTokenNumber(seed, "Calendar", "yearControlWidth", r.YearSelectW)
	r.MonthSelectW = theme.ComponentTokenNumber(seed, "Calendar", "monthControlWidth", r.MonthSelectW)
	r.MiniContentH = theme.ComponentTokenNumber(seed, "Calendar", "miniContentHeight", r.MiniContentH)
	r.Bg = theme.ComponentTokenColor(seed, "Calendar", "fullBg", r.Bg)
	r.PanelBg = theme.ComponentTokenColor(seed, "Calendar", "fullPanelBg", r.PanelBg)
	r.ItemActiveBg = theme.ComponentTokenColor(seed, "Calendar", "itemActiveBg", r.ItemActiveBg)
	return r
}

// CalendarCellHeight returns the date-cell height for the active mode.
func CalendarCellHeight(r CalendarResolved) float64 {
	if r.Fullscreen {
		return r.DateCellH
	}
	return r.MiniCellH
}
