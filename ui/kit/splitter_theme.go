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

// splitter_theme.go — Splitter 几何/颜色（官方 prepareComponentToken verbatim）。
// splitBarSize=2 / splitTriggerSize=6 / splitBarDraggableSize=20 / resizeSpinnerSize=20。

import (
	"github.com/energye/gpui/ui/theme"
)

// SplitterResolved carries splitter geometry + colors.
type SplitterResolved struct {
	BarSize       float64 // 2（splitBarSize）
	TriggerSize   float64 // 6（splitTriggerSize）
	DraggableSize float64 // 20（splitBarDraggableSize / 手柄长度）
	LineColor     theme.Color // ::before 常态 controlItemBgHover
	LineHover     theme.Color // hover/active controlItemBgActive
	HandleColor   theme.Color // ::after 手柄 colorFill
	PreviewColor  theme.Color // 拖拽预览 colorPrimary
}

// ResolveSplitter resolves splitter geometry/colors from the theme seed.
func ResolveSplitter(seed theme.Tokens) SplitterResolved {
	return SplitterResolved{
		BarSize:       2,
		TriggerSize:   6,
		DraggableSize: 20,
		LineColor:     seed.ControlItemBgHover,
		LineHover:     seed.ControlItemBgActive,
		HandleColor:   seed.ColorFill,
		PreviewColor:  seed.ColorPrimary,
	}
}
