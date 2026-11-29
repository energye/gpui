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

// anchor_theme.go — Anchor 几何/颜色（官方 prepareComponentToken verbatim）。
// linkPaddingBlock=paddingXXS=4 / linkPaddingInlineStart=padding=16 / anchorBallSize /
// 高亮色 colorPrimary。

import (
	"github.com/energye/gpui/ui/theme"
)

// AnchorResolved carries anchor geometry + colors.
type AnchorResolved struct {
	LinkPadBlock      float64 // paddingXXS = 4
	LinkPadInline     float64 // padding = 16
	BallSize          float64 // anchorBallSize（fontSizeLG/2）
	IndentStep        float64 // 嵌套缩进
	LineWidth         float64 // lineWidthBold = 2（竖线/ink/水平选中条）
	SecondaryPadBlock float64 // paddingXXS/2 = 2（嵌套链接上下内距）
	TitleMarginBlock  float64 // fontSize/14×3（组标题下边距）
	TitleColor        theme.Color
	TitleActiveColor  theme.Color
	InkColor          theme.Color
	LineColor         theme.Color
	FontSize          float64
}

// ResolveAnchor resolves anchor geometry/colors from the theme seed.
func ResolveAnchor(seed theme.Tokens) AnchorResolved {
	return AnchorResolved{
		LinkPadBlock:      seed.PaddingXXS,
		LinkPadInline:     seed.Padding,
		BallSize:          seed.FontSizeLG / 2,
		IndentStep:        seed.Padding,
		LineWidth:         seed.LineWidthBold,
		SecondaryPadBlock: seed.PaddingXXS / 2,
		TitleMarginBlock:  seed.FontSize / 14 * 3,
		TitleColor:        seed.ColorText,
		TitleActiveColor:  seed.ColorPrimary,
		InkColor:          seed.ColorPrimary,
		LineColor:         seed.ColorSplit,
		FontSize:          seed.FontSize,
	}
}
