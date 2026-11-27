//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// date_picker_theme.go — DatePicker 几何/颜色（官方 date-picker/style/token.ts
// prepareComponentToken + initPanelComponentToken verbatim）。

import (
	"math"

	"github.com/energye/gpui/ui/theme"
)

// DatePickerResolved carries geometry + colors for one DatePicker panel.
type DatePickerResolved struct {
	InputResolved           // 触发框复用 Input 几何
	CellWidth       float64 // controlHeightSM*1.5=36
	CellHeight      float64 // controlHeightSM=24
	TextHeight      float64 // controlHeightLG=40（面板 header 高）
	TimeCellHeight  float64 // 28
	TimeColumnWidth float64 // controlHeightLG*1.4=56
	PresetsWidth    float64 // 120
	PanelWidth      float64 // cellWidth*7 + 2*pickerDatePanelPaddingHorizontal = 288
	PanelHeight     float64 // textHeight + 2*paddingXS + weekday + 6 行 = 308
	PanelRadius     float64 // borderRadiusLG = 8
	CellPadV        float64 // pickerCellPaddingVertical = paddingXXS + paddingXXS/2 = 6
	DatePanelPadH   float64 // pickerDatePanelPaddingHorizontal = padding + paddingXXS/2 = 18
	BodyPadV        float64 // paddingXS = 8
	WeekdayHeight   float64 // cellHeight + 2*cellPadV = 36
	RowHeight       float64 // cellHeight + 2*cellPadV = 36
	// 面板族（官方 withoutTimeCellHeight/pickerYearMonthCellWidth/pickerQuarterPanelContentHeight）
	WithoutTimeCellHeight float64     // controlHeightLG*1.65 = 66
	YearMonthCellWidth    float64     // controlHeightLG*1.5 = 60
	QuarterContentHeight  float64     // controlHeightLG*1.4 = 56
	YearPanelCellHeight   float64     // withoutTimeCellHeight = 66（年/月面板行高）
	WeekPadH              float64     // week 面板横向 padding = paddingSM = 12
	PanelBg               theme.Color // colorBgElevated
	CellHoverBg           theme.Color // controlItemBgHover
	CellSelectedBg        theme.Color // colorPrimary
	CellSelectedColor     theme.Color // colorTextLightSolid
	CellInViewColor       theme.Color // colorText
	CellOutViewColor      theme.Color // colorTextDisabled
	CellDisabledBg        theme.Color // colorBgContainerDisabled
	TodayBorder           theme.Color // colorPrimary
}

// ResolveDatePicker resolves geometry + colors from seed + props.
func ResolveDatePicker(seed theme.Tokens, props DatePickerProps) DatePickerResolved {
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	// 选择器 small 档高度按官方口径取"内容行高 + 上下 1px"，而非 controlHeightSM
	// （compact 下官方 small=22，SM token=21；default 两者同为 24）。
	if props.Size == InputSizeSmall {
		base.Height = math.Round(base.FontSize*seed.LineHeight) + 2*seed.LineWidth
	}
	cw := seed.ControlHeightSM * 1.5
	cellPadV := seed.PaddingXXS + seed.PaddingXXS/2
	padH := seed.Padding + seed.PaddingXXS/2
	weekdayH := seed.ControlHeightSM + 2*cellPadV
	rowH := seed.ControlHeightSM + 2*cellPadV
	panelW := cw*7 + 2*padH
	panelH := seed.ControlHeightLG + 2*seed.PaddingXS + weekdayH + 6*rowH
	r := DatePickerResolved{
		InputResolved:         base,
		CellWidth:             cw,
		CellHeight:            seed.ControlHeightSM,
		TextHeight:            seed.ControlHeightLG,
		TimeCellHeight:        28,
		TimeColumnWidth:       seed.ControlHeightLG * 1.4,
		PresetsWidth:          120,
		PanelWidth:            panelW,
		PanelHeight:           panelH,
		PanelRadius:           seed.RadiusLG,
		CellPadV:              cellPadV,
		DatePanelPadH:         padH,
		BodyPadV:              seed.PaddingXS,
		WeekdayHeight:         weekdayH,
		RowHeight:             rowH,
		WithoutTimeCellHeight: seed.ControlHeightLG * 1.65,
		YearMonthCellWidth:    seed.ControlHeightLG * 1.5,
		QuarterContentHeight:  seed.ControlHeightLG * 1.4,
		YearPanelCellHeight:   seed.ControlHeightLG * 1.65,
		WeekPadH:              seed.PaddingSM,
		PanelBg:               seed.ColorBgElevated,
		CellHoverBg:           seed.ControlItemBgHover,
		CellSelectedBg:        seed.ColorPrimary,
		CellSelectedColor:     seed.ColorTextLightSolid,
		CellInViewColor:       seed.ColorText,
		CellOutViewColor:      seed.ColorTextDisabled,
		CellDisabledBg:        seed.ColorBgContainerDisabled,
		TodayBorder:           seed.ColorPrimary,
	}
	return r
}

// DatePickerPanelHeight returns the calendar panel height (official layout:
// header + body padding + weekday row + 6 cell rows).
func DatePickerPanelHeight(r DatePickerResolved) float64 { return r.PanelHeight }

// DatePickerPanelSize returns (width, height) for one panel kind.
// month/year: header + 4 rows of withoutTimeCellHeight（官方 body 只有横向
// padding）；quarter: header + pickerQuarterPanelContentHeight；date: 见上。
func DatePickerPanelSize(r DatePickerResolved, picker DatePickerPicker) (float64, float64) {
	switch picker {
	case DatePickerPickerMonth, DatePickerPickerYear:
		return r.PanelWidth, r.TextHeight + r.YearPanelCellHeight*4
	case DatePickerPickerQuarter:
		return r.PanelWidth, r.TextHeight + r.QuarterContentHeight
	case DatePickerPickerWeek:
		return r.CellWidth*8 + 2*r.WeekPadH, r.PanelHeight
	default:
		return r.PanelWidth, r.PanelHeight
	}
}
