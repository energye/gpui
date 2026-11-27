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

// tree_select_theme.go — TreeSelect 几何/颜色（官方 prepareComponentToken =
// Tree initComponentToken verbatim）。触发框复用 Input 几何；树行复用 Tree
// 几何（titleHeight=controlHeightSM=24、indentSize=24、nodeSelectedBg=
// controlItemBgActive、nodeHoverBg=controlItemBgHover）。

import (
	"github.com/energye/gpui/ui/theme"
)

// TreeSelectResolved carries geometry + colors for one TreeSelect.
type TreeSelectResolved struct {
	InputResolved
	Tree               TreeResolved // 树行几何复用
	ListHeight         float64      // 256
	SelectorBg         theme.Color
	MultipleItemBg     theme.Color // colorFillSecondary（多选 tag 底）
	MultipleItemHeight float64     // min(controlHeight-2*paddingXXS, controlHeight-2*lineWidth)
}

// ResolveTreeSelect resolves geometry + colors from seed + props.
func ResolveTreeSelect(seed theme.Tokens, props TreeSelectProps) TreeSelectResolved {
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	lh := props.ListHeight
	if lh <= 0 {
		lh = 256
	}
	multiH := minF(seed.ControlHeight-seed.PaddingXXS*2, seed.ControlHeight-seed.LineWidth*2)
	return TreeSelectResolved{
		InputResolved:      base,
		Tree:               ResolveTree(seed),
		ListHeight:         lh,
		SelectorBg:         seed.ColorBgElevated,
		MultipleItemBg:     seed.ColorFillSecondary,
		MultipleItemHeight: multiH,
	}
}
