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

// menu_theme.go — Menu 几何/颜色（官方 6.5.1 menu/style + DOM 读数）。
//
// 官方读数（2026-11-28 styletruth 四主题）：
//   纵向/内嵌：行高 controlHeightLG=40、行外边距 4、圆角 8、图标 14 + 间距 10；
//     内嵌缩进 24（子菜单标题 24、组标题 8+24×depth、组内条目 24+24×depth）；
//     组标题高 38（上下 8 + 行高 22）；选中底 colorItemBgSelected(primaryBg)、文 primary；
//     内嵌子菜单容器底 colorFillAlter；
//   横向：行高 46（lineHeight 46）、左右内距 16、选中下划线 2px primary、
//     菜单底边 1px colorSplit；
//   子菜单浮层（vertical/horizontal）：外层朝向侧 padding 8、内层圆角 8、
//     组标题 38（8/16）、条目高 40、外边距 4、左内距 28、圆角 4；浮层与触发间隙 0。

import (
	"github.com/energye/gpui/ui/theme"
)

// MenuResolved carries geometry + colors for one Menu.
type MenuResolved struct {
	ItemH       float64 // 40（纵向/内嵌）/46（横向）
	ItemMargin  float64 // 4（纵向/内嵌；横向 0）
	ItemRadius  float64 // 8（浮层条目 4）
	ItemPadH    float64 // 横向 16；纵向 16；内嵌基准 24
	IconSize    float64 // 14
	IconGap     float64 // 10
	InlineStep  float64 // 24
	GroupH      float64 // 38
	GroupPadV   float64 // 8
	GroupPadH   float64 // 内嵌 32（=8+24×depth）/浮层 16
	PopupPad    float64 // 朝向侧 8
	PopupItemH  float64 // 40
	PopupPadL   float64 // 28
	PopupRadius float64 // 8（内层）/4（条目）
	FontSize    float64
	LineHeight  float64
	Bg          theme.Color
	SubBg       theme.Color // 内嵌子菜单容器底
	TextColor   theme.Color
	GroupColor  theme.Color
	SelectedBg  theme.Color
	SelectedFg  theme.Color
	Split       theme.Color
	Disabled    theme.Color
	Dark        bool
}

// ResolveMenu resolves geometry + colors from seed + props.
func ResolveMenu(seed theme.Tokens, props MenuProps) MenuResolved {
	dark := props.Theme == "dark"
	r := MenuResolved{
		ItemH:       seed.ControlHeightLG,
		ItemMargin:  4,
		ItemRadius:  seed.RadiusLG,
		ItemPadH:    seed.Padding,
		IconSize:    14,
		IconGap:     10,
		InlineStep:  float64(props.InlineIndent),
		GroupH:      seed.FontSize*seed.LineHeight + seed.MarginXS*2,
		GroupPadV:   seed.MarginXS,
		GroupPadH:   seed.Padding,
		PopupPad:    seed.PaddingXS,
		PopupItemH:  seed.ControlHeightLG,
		PopupPadL:   16 + seed.PaddingSM,
		PopupRadius: seed.RadiusLG,
		FontSize:    seed.FontSize,
		LineHeight:  seed.LineHeight,
		Bg:          seed.ColorBgContainer,
		SubBg:       theme.RGBA(0, 0, 0, 0.02),
		TextColor:   seed.ColorText,
		GroupColor:  seed.ColorTextDescription,
		SelectedBg:  seed.ColorPrimaryBg,
		SelectedFg:  seed.ColorPrimary,
		Split:       seed.ColorSplit,
		Disabled:    seed.ColorTextDisabled,
		Dark:        dark,
	}
	if props.Mode == MenuModeHorizontal {
		r.ItemH = 46 * (seed.ControlHeightLG / 40)
		r.ItemMargin = 0
		r.ItemRadius = 0
	}
	if props.Popup {
		r.ItemRadius = seed.RadiusSM
		r.ItemPadH = seed.Padding
		r.GroupPadH = seed.Padding
	}
	if props.InlineIndent <= 0 {
		r.InlineStep = 24
	}
	if dark {
		r.Bg = theme.Hex("#001529")
		r.SubBg = theme.Hex("#000c17")
		r.TextColor = theme.RGBA(255, 255, 255, 0.65)
		r.GroupColor = theme.RGBA(255, 255, 255, 0.45)
		r.Split = theme.RGBA(255, 255, 255, 0.12)
		r.Disabled = theme.RGBA(255, 255, 255, 0.25)
	}
	return r
}

// MenuGroupPadH resolves the group title horizontal padding for one depth.
func (r MenuResolved) MenuGroupPadHAt(depth int) float64 {
	return 8 + r.InlineStep*float64(depth)
}

// MenuItemPadHAt resolves the inline item left inset for one depth.
func (r MenuResolved) MenuItemPadHAt(depth int) float64 {
	return r.InlineStep * float64(depth+1)
}
