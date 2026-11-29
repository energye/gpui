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

// select_theme.go — Select 几何/颜色（官方 select/style/token.ts
// prepareComponentToken verbatim，复用 Input 触发框几何）。

import (
	"github.com/energye/gpui/ui/theme"
)

// SelectResolved carries geometry + colors for one Select.
type SelectResolved struct {
	InputResolved // 触发框复用 Input 几何
	OptionHeight       float64 // controlHeight=32
	OptionFontSize     float64 // fontSize=14
	OptionSelectedBg   theme.Color // controlItemBgActive
	OptionActiveBg     theme.Color // controlItemBgHover
	OptionSelectedColor theme.Color // colorText
	MultipleItemBg     theme.Color // colorFillSecondary
	MultipleItemHeight float64 // min(controlHeight-2*paddingXXS, controlHeight-2*lineWidth)
	ShowArrowPad       float64 // ceil(fontSize*1.25)
	SelectorBg         theme.Color // colorBgContainer
	ListHeight         float64 // 下拉高度（默认 256）
	// GroupTitleFontSize/Color: 官方 ant-select-item-group（fontSizeSM / colorTextDescription）；
	// 组标题行高与 option 一致（genItemStyle minHeight=optionHeight）。
	GroupTitleFontSize float64
	GroupTitleColor    theme.Color
}

// ResolveSelect resolves geometry + colors from seed + props.
func ResolveSelect(seed theme.Tokens, props SelectProps) SelectResolved {
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	multiH := minF(seed.ControlHeight-seed.PaddingXXS*2, seed.ControlHeight-seed.LineWidth*2)
	r := SelectResolved{
		InputResolved:      base,
		OptionHeight:       seed.ControlHeight,
		OptionFontSize:     seed.FontSize,
		OptionSelectedBg:   seed.ControlItemBgActive,
		OptionActiveBg:     seed.ControlItemBgHover,
		OptionSelectedColor: seed.ColorText,
		MultipleItemBg:     seed.ColorFillSecondary,
		MultipleItemHeight: multiH,
		ShowArrowPad:       ceilF(seed.FontSize * 1.25),
		SelectorBg:         seed.ColorBgContainer,
		ListHeight:         float64(props.ListHeight),
		GroupTitleFontSize: seed.FontSizeSM,
		GroupTitleColor:    seed.ColorTextDescription,
	}
	if r.ListHeight <= 0 {
		r.ListHeight = 256
	}
	return r
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func ceilF(v float64) float64 {
	i := float64(int64(v))
	if v > i {
		return i + 1
	}
	return i
}
