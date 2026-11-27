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

// cascader_theme.go — Cascader 几何/颜色（官方 prepareComponentToken verbatim）。
// controlWidth=184 / controlItemWidth=111 / dropdownHeight=180 /
// optionSelectedBg=controlItemBgActive / optionSelectedColor=colorText /
// optionSelectedFontWeight=fontWeightStrong / optionPadding=itemPadV paddingSM /
// menuPadding=paddingXXS。触发框复用 Input 几何。

import (
	"math"

	"github.com/energye/gpui/ui/theme"
)

// CascaderResolved carries geometry + colors for one Cascader.
type CascaderResolved struct {
	InputResolved
	ControlWidth        float64 // 184
	ControlItemWidth    float64 // 111
	DropdownHeight      float64 // 180
	OptionHeight        float64 // controlHeight = 32
	OptionPadV          float64 // round((controlHeight - fontSize*lineHeight)/2)
	OptionPadH          float64 // paddingSM = 12
	MenuPadding         float64 // paddingXXS = 4
	OptionSelectedBg    theme.Color
	OptionSelectedColor theme.Color
	OptionFontSize      float64
	ShowArrowPad        float64 // ceil(fontSize*1.25)
	SelectorBg          theme.Color
	// Multiple tag chip (official multiple selector item).
	MultipleItemBg     theme.Color
	MultipleItemHeight float64
}

// ResolveCascader resolves geometry + colors from seed + props.
func ResolveCascader(seed theme.Tokens, props CascaderProps) CascaderResolved {
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	padV := math.Round((seed.ControlHeight - seed.FontSize*seed.LineHeight) / 2)
	multiH := math.Min(seed.ControlHeight-2*seed.PaddingXXS, seed.ControlHeight-2*seed.LineWidth)
	return CascaderResolved{
		InputResolved:       base,
		ControlWidth:        184,
		ControlItemWidth:    111,
		DropdownHeight:      180,
		OptionHeight:        seed.ControlHeight,
		OptionPadV:          padV,
		OptionPadH:          seed.PaddingSM,
		MenuPadding:         seed.PaddingXXS,
		OptionSelectedBg:    seed.ControlItemBgActive,
		OptionSelectedColor: seed.ColorText,
		OptionFontSize:      seed.FontSize,
		ShowArrowPad:        ceilF(seed.FontSize * 1.25),
		SelectorBg:          seed.ColorBgContainer,
		MultipleItemBg:      seed.ColorFillSecondary,
		MultipleItemHeight:  multiH,
	}
}
