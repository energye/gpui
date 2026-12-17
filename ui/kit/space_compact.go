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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// space_compact.go — Space.Compact（antd 紧凑拼）：把多个控件贴边拼成一组，
// 相邻边框合并成一条（不双线）、首尾保留圆角、成员等高。官方向导：addon 已废弃，
// 一律用 Space.Compact 拼 `{addon}<Input/>…`；Search enterButton 亦为此拼法。

import (
	"github.com/energye/gpui/ui/rendering"
)

// SpaceCompact composes children edge to edge inside a single rounded frame
// with 1px dividers between members (border-collapse). Members should render
// borderless (e.g. Input Variant=borderless) so the frame is the only border.
func SpaceCompact(props SpaceCompactProps, children ...Widget) Widget {
	var w Widget = spaceCompactWidget{props: props, children: children}
	switch props.Size {
	case SpaceSizeLarge:
		return ConfigProvider(ConfigProviderProps{Child: w, Size: ScopeSizeLarge, SizeSet: true})
	case SpaceSizeSmall:
		return ConfigProvider(ConfigProviderProps{Child: w, Size: ScopeSizeSmall, SizeSet: true})
	}
	return w
}

type spaceCompactWidget struct {
	props    SpaceCompactProps
	children []Widget
}

func (w spaceCompactWidget) childWidgets() []Widget { return w.children }

func (w spaceCompactWidget) renderWithChildren(ctx BuildContext, kids []rendering.RenderObject) rendering.RenderObject {
	t := ctx.Theme()
	box := rendering.NewRenderCompactBox()
	box.Radius = t.Radius
	box.BorderW = t.LineWidth
	box.Border = rendering.Color{R: t.ColorBorder.R, G: t.ColorBorder.G, B: t.ColorBorder.B, A: t.ColorBorder.A}
	box.Divider = rendering.Color{R: t.ColorSplit.R, G: t.ColorSplit.G, B: t.ColorSplit.B, A: t.ColorSplit.A}
	box.Bg = rendering.Color{R: t.ColorBgContainer.R, G: t.ColorBgContainer.G, B: t.ColorBgContainer.B, A: t.ColorBgContainer.A}
	box.Vertical = SpaceCompactIsVertical(w.props)
	box.RTL = ctx.Dir() == ScopeDirRTL
	box.FillWidth = w.props.Block
	for _, k := range kids {
		if k != nil {
			box.AddChild(k)
		}
	}
	return box
}
