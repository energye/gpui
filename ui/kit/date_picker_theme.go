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
	"github.com/energye/gpui/ui/theme"
)

// DatePickerResolved carries geometry + colors for one DatePicker panel.
type DatePickerResolved struct {
	InputResolved // 触发框复用 Input 几何
	CellWidth       float64 // controlHeightSM*1.5=36
	CellHeight      float64 // controlHeightSM=24
	TextHeight      float64 // controlHeightLG=40
	TimeCellHeight  float64 // 28
	TimeColumnWidth float64 // controlHeightLG*1.4=56
	PresetsWidth    float64 // 120
	PanelWidth      float64 // cellWidth*7=252
	PanelBg         theme.Color // colorBgElevated
	CellHoverBg     theme.Color // controlItemBgHover
	CellSelectedBg  theme.Color // colorPrimary
	CellSelectedColor theme.Color // colorTextLightSolid
	CellInViewColor theme.Color // colorText
	CellOutViewColor theme.Color // colorTextDisabled
	CellDisabledBg  theme.Color // colorBgContainerDisabled
	TodayBorder     theme.Color // colorPrimary
}

// ResolveDatePicker resolves geometry + colors from seed + props.
func ResolveDatePicker(seed theme.Tokens, props DatePickerProps) DatePickerResolved {
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	cw := seed.ControlHeightSM * 1.5
	r := DatePickerResolved{
		InputResolved:     base,
		CellWidth:         cw,
		CellHeight:        seed.ControlHeightSM,
		TextHeight:        seed.ControlHeightLG,
		TimeCellHeight:    28,
		TimeColumnWidth:   seed.ControlHeightLG * 1.4,
		PresetsWidth:      120,
		PanelWidth:        cw * 7,
		PanelBg:           seed.ColorBgElevated,
		CellHoverBg:       seed.ControlItemBgHover,
		CellSelectedBg:    seed.ColorPrimary,
		CellSelectedColor: seed.ColorTextLightSolid,
		CellInViewColor:   seed.ColorText,
		CellOutViewColor:  seed.ColorTextDisabled,
		CellDisabledBg:    seed.ColorBgContainerDisabled,
		TodayBorder:       seed.ColorPrimary,
	}
	return r
}

// DatePickerPanelHeight returns the calendar panel height (header + 6 weeks).
func DatePickerPanelHeight(r DatePickerResolved) float64 {
	return r.TextHeight + r.CellHeight*6 + 16 // header + 6 rows + padding
}
