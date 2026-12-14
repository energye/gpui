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

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// ResolvedRadio is the theme-resolved Radio face（官方
// radio/style/index.ts prepareComponentToken + genRadioBasicStyle verbatim）.
type ResolvedRadio struct {
	// RadioSize=fontSizeLG=16；DotSize=radioSize-(4+lineWidth)×2=6（非
	// wireframe 默认；wireframe F6 挂账）.
	RadioSize float64
	DotSize   float64
	LineWidth float64
	// 盒：colorBgContainer 底 + colorBorder 边；checked=radioBgColor
	// (colorPrimary) 底 + colorPrimary 边；hover 边 primary、hover 已选
	// bg primaryHover + 边透明；失效 containerDisabled/colorBorder.
	BoxBg             theme.Color
	BoxBorder         theme.Color
	BoxBgChecked      theme.Color // radioBgColor
	BoxBorderChecked  theme.Color
	BoxBgCheckedHover theme.Color
	BoxBgDisabled     theme.Color
	// 圆点：radioColor=colorWhite（非 wireframe）；失效 dotColorDisabled.
	DotColor         theme.Color
	DotColorDisabled theme.Color
	// 文案：colorText；disabled colorTextDisabled；两侧 paddingXS=8；
	// wrapper 右距 marginXS（Group 内相邻间距）.
	LabelColor         theme.Color
	LabelColorDisabled theme.Color
	LabelPad           float64
	WrapperMarginEnd   float64
	TextFontSize       float64
	// Button 面（Radio.Button/radio-button-wrapper）.
	BtnHeight               float64 // controlHeight 三档
	BtnPadInline            float64 // buttonPaddingInline=padding-lineWidth（small=paddingXS-lineWidth）
	BtnRadius               float64 // borderRadius 三档
	BtnBg                   theme.Color
	BtnColor                theme.Color
	BtnBorder               theme.Color
	BtnCheckedBg            theme.Color // colorBgContainer（outline）
	BtnCheckedColor         theme.Color // colorPrimary（outline）
	BtnSolidCheckedBg       theme.Color // colorPrimary
	BtnSolidCheckedColor    theme.Color // colorTextLightSolid
	BtnCheckedDisabledBg    theme.Color // controlItemBgActiveDisabled
	BtnCheckedDisabledColor theme.Color // colorTextDisabled
	BtnDisabledBg           theme.Color // colorBgContainerDisabled
	BtnDisabledColor        theme.Color // colorTextDisabled
	BtnTextFontSize         float64     // fontSize 三档（large=fontSizeLG）
	Button                  bool
	Solid                   bool
}

// ResolveRadio merges props > theme seed（官方 prepareComponentToken 值源；
// wireframe 默认 false——F6 ConfigProvider 挂账）.
func ResolveRadio(seed theme.Tokens, p RadioProps) ResolvedRadio {
	r := ResolvedRadio{
		RadioSize:          seed.FontSizeLG,
		LineWidth:          seed.LineWidth,
		BoxBg:              seed.ColorBgContainer,
		BoxBorder:          seed.ColorBorder,
		BoxBgChecked:       seed.ColorPrimary,
		BoxBorderChecked:   seed.ColorPrimary,
		BoxBgCheckedHover:  seed.ColorPrimaryHover,
		BoxBgDisabled:      seed.ColorBgContainerDisabled,
		DotColor:           seed.ColorWhite,
		DotColorDisabled:   seed.ColorTextDisabled,
		LabelColor:         seed.ColorText,
		LabelColorDisabled: seed.ColorTextDisabled,
		LabelPad:           seed.PaddingXS,
		WrapperMarginEnd:   seed.MarginXS,
		TextFontSize:       seed.FontSize,
	}
	// dotSize = radioSize - (dotPadding=4 + lineWidth)×2（官方 Fixed value）。
	r.DotSize = r.RadioSize - (4+seed.LineWidth)*2
	if seed.Wireframe {
		// 官方 wireframe：dotPadding 4、radioColor=colorPrimary、
		// radioBgColor=colorBgContainer（选中盒保持容器底+主色边）。
		r.DotSize = r.RadioSize - 4*2
		r.DotColor = seed.ColorPrimary
		r.BoxBgChecked = seed.ColorBgContainer
		r.BoxBgCheckedHover = seed.ColorBgContainer
		r.BoxBorderChecked = seed.ColorPrimary
	}
	if p.Styles.DotColor != nil {
		r.BoxBgChecked = *p.Styles.DotColor
		r.BoxBorderChecked = *p.Styles.DotColor
		r.DotColor = *p.Styles.DotColor
	}
	if p.Styles.LabelColor != nil {
		r.LabelColor = *p.Styles.LabelColor
	}
	r.Button = p.Button
	r.Solid = false
	return r
}

// ResolveRadioButtonFace resolves the Radio.Button face（官方
// getRadioButtonStyle：三档高/圆角/内距 + outline/solid 消费；位次旗标消费
// 首尾圆角语义——首项圆左角/末项圆右角/中项方角）.
func ResolveRadioButtonFace(seed theme.Tokens, group RadioGroupProps, p RadioProps) ResolvedRadio {
	r := ResolveRadio(seed, RadioProps{Button: true, Styles: p.Styles})
	r.Button = true
	height, pad, radius, font := seed.ControlHeight, seed.PaddingContentHorizontal-seed.LineWidth, seed.Radius, seed.FontSize
	switch group.Size {
	case RadioSizeLarge:
		height, font, radius = seed.ControlHeightLG, seed.FontSizeLG, seed.RadiusLG
	case RadioSizeSmall:
		height, pad, radius = seed.ControlHeightSM, seed.PaddingXS-seed.LineWidth, seed.RadiusSM
	}
	if p.BtnFirst && p.BtnLast {
		// 独立/单选项：四角全圆。
	} else if p.BtnFirst {
		radius = seed.Radius // 右角方（CSS borderStart/EndStart=radius、End=0）
	} else if p.BtnLast {
		radius = seed.Radius
	} else {
		radius = 0 // 中项方角（官方 borderRadius: 0）
	}
	r.BtnHeight, r.BtnPadInline, r.BtnRadius, r.BtnTextFontSize = height, pad, radius, font
	r.BtnBg = seed.ColorBgContainer
	r.BtnColor = seed.ColorText
	r.BtnBorder = seed.ColorBorder
	r.BtnCheckedBg = seed.ColorBgContainer
	r.BtnCheckedColor = seed.ColorPrimary
	r.BtnSolidCheckedBg = seed.ColorPrimary
	r.BtnSolidCheckedColor = seed.ColorTextLightSolid
	r.BtnCheckedDisabledBg = seed.ControlItemBgActiveDisabled
	r.BtnCheckedDisabledColor = seed.ColorTextDisabled
	r.BtnDisabledBg = seed.ColorBgContainerDisabled
	r.BtnDisabledColor = seed.ColorTextDisabled
	r.Solid = group.ButtonStyle == RadioStyleSolid
	return r
}

// RadioIconEdge is the official demo label icon size (fontSize 18).
const RadioIconEdge = 18

// RadioLayout is one wrapper's resolved geometry（文案/圆盒/图标落位）.
type RadioLayout struct {
	W, H     float64
	LabelX   float64
	LabelY   float64
	CircleY  float64
	IconX    float64
	IconY    float64
	IconEdge float64
}

// resolveRadioLayout computes the wrapper geometry: 官方 inline-flex
// baseline——文本行盒与盒 16 取大；icon+text 组合纵排（icon 18 + marginXS
// gap + 文本），圆盒底边对齐 icon 底边（baseline 语义近似）.
func resolveRadioLayout(seed theme.Tokens, face Face, r ResolvedRadio, label, icon string, rtl bool) RadioLayout {
	lineH := seed.FontSize * seed.LineHeight
	textW := 0.0
	if label != "" {
		lb := prim.NewLabel(prim.LabelProps{
			Text:  label,
			Style: prim.TextStyle{FontSize: r.TextFontSize, Weight: 400, LineMult: seed.LineHeight},
			Seed:  seed,
			Face:  face,
		})
		textW = lb.MeasureWidth(label)
	}
	colW := textW
	iconEdge, gap := 0.0, 0.0
	if icon != "" {
		iconEdge = RadioIconEdge
		gap = seed.MarginXS
		if iconEdge > colW {
			colW = iconEdge
		}
	}
	lay := RadioLayout{
		W:      r.RadioSize + r.LabelPad*2 + colW,
		H:      r.RadioSize,
		LabelX: r.RadioSize + r.LabelPad,
		LabelY: (r.RadioSize - lineH) / 2,
	}
	if rtl {
		lay.LabelX = r.LabelPad
	}
	if label != "" && lineH > lay.H {
		lay.H = lineH
		lay.LabelY = (lay.H - lineH) / 2
	}
	if icon != "" {
		// 组合块高 = icon + gap + 文本行；圆盒底边对齐 icon 底边。
		blockH := iconEdge
		if label != "" {
			blockH += gap + lineH
		}
		if blockH > lay.H {
			lay.H = blockH
		}
		lay.CircleY = iconEdge - r.RadioSize
		lay.IconX = lay.LabelX + (colW-iconEdge)/2
		lay.IconY = 0
		if label != "" {
			lay.LabelY = iconEdge + gap
		}
	}
	return lay
}

// radioWrapSize reports the wrapper edges（官方 inline-flex baseline：
// 文本行盒与盒 16 取大；icon+text 组合纵排）.
func radioWrapSize(seed theme.Tokens, face Face, r ResolvedRadio, label, icon string) (float64, float64) {
	lay := resolveRadioLayout(seed, face, r, label, icon, false)
	return lay.W, lay.H
}

// RadioButtonSize reports one button face edges（官方 inline-block：
// height=controlHeight 三档、宽=文本+2×paddingInline）.
func radioButtonSize(seed theme.Tokens, face Face, r ResolvedRadio, label string) (float64, float64) {
	lb := prim.NewLabel(prim.LabelProps{
		Text:  label,
		Style: prim.TextStyle{FontSize: r.BtnTextFontSize, Weight: 400, LineMult: seed.LineHeight},
		Seed:  seed,
		Face:  face,
	})
	w := lb.MeasureWidth(label) + r.BtnPadInline*2
	return w, r.BtnHeight
}
