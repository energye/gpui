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

import "github.com/energye/gpui/ui/theme"

// buttonFace is one resolved paint face（官方 variant.ts 消费矩阵：五态
// bg/text/border 三线）.
type buttonFace struct {
	Bg, Text, Border                         theme.Color
	HoverBg, HoverText, HoverBorder          theme.Color
	ActiveBg, ActiveText, ActiveBorder       theme.Color
	DisabledBg, DisabledText, DisabledBorder theme.Color
}

// ResolvedButton is the theme-resolved Button face（官方 button/style/index.ts
// + token.ts verbatim）.
type ResolvedButton struct {
	Height     float64 // controlHeight 三档
	PadH       float64 // paddingInline=paddingContentHorizontal-lineWidth
	Radius     float64
	FontSize   float64 // contentFontSize 三档
	FontWeight float64 // 400
	IconGap    float64 // marginXS=8
	IconSize   float64 // icon-only: onlyIconSize=inherit→fontSize
	Face       buttonFace
	HasTitle   bool
	IconOnly   bool
	Loading    bool
}

// ResolveButton merges props > theme seed（color→三元组 + variant 消费矩阵）.
func ResolveButton(seed theme.Tokens, p ButtonProps) ResolvedButton {
	height := seed.ControlHeight
	fontSize := theme.ComponentTokenNumber(seed, "Button", "contentFontSize", seed.FontSize)
	fontSizeSM := theme.ComponentTokenNumber(seed, "Button", "contentFontSizeSM", seed.FontSize)
	fontSizeLG := theme.ComponentTokenNumber(seed, "Button", "contentFontSizeLG", seed.FontSizeLG)
	padH := theme.ComponentTokenNumber(seed, "Button", "paddingInline", seed.PaddingContentHorizontal-seed.LineWidth)
	padHSM := theme.ComponentTokenNumber(seed, "Button", "paddingInlineSM", 8-seed.LineWidth)
	padHLG := theme.ComponentTokenNumber(seed, "Button", "paddingInlineLG", seed.PaddingContentHorizontal-seed.LineWidth)
	// 官方 button borderRadius：medium=borderRadius(6)、large=borderRadiusLG(8)、small=borderRadiusSM(4)。
	radius := seed.Radius
	switch p.Size {
	case ButtonSizeSmall:
		height, fontSize, padH = seed.ControlHeightSM, fontSizeSM, padHSM
		radius = seed.RadiusSM
	case ButtonSizeLarge:
		height, fontSize, padH = seed.ControlHeightLG, fontSizeLG, padHLG
		radius = seed.RadiusLG
	}
	fontWeight := theme.ComponentTokenNumber(seed, "Button", "fontWeight", 400)
	iconGap := theme.ComponentTokenNumber(seed, "Button", "iconGap", seed.MarginXS)
	iconSize := theme.ComponentTokenNumber(seed, "Button", "onlyIconSize", fontSize)
	if p.Size == ButtonSizeSmall {
		iconSize = theme.ComponentTokenNumber(seed, "Button", "onlyIconSizeSM", iconSize)
	} else if p.Size == ButtonSizeLarge {
		iconSize = theme.ComponentTokenNumber(seed, "Button", "onlyIconSizeLG", iconSize)
	}
	r := ResolvedButton{
		Height: height, PadH: padH, Radius: radius, FontSize: fontSize,
		FontWeight: fontWeight, IconGap: iconGap, IconSize: iconSize,
		HasTitle: p.Title != "", IconOnly: p.Title == "" && p.Icon != "",
		Loading: p.Loading,
	}
	color := p.Color
	if color == "" {
		if p.Danger {
			color = ButtonColorDanger
		} else {
			color = ButtonColorPrimary
		}
	}
	if p.Variant == "" {
		if color == ButtonColorDefault {
			p.Variant = ButtonVariantOutlined
		} else {
			p.Variant = ButtonVariantSolid
		}
	}
	face := buttonFaceFor(seed, color, p.Variant)
	if p.Ghost {
		// ghost：底/悬停底全透明（官方 background-ghost：幽灵按钮 demo 实证
		// primary ghost = bg 透明 + primary 字/边框——solid 组合同样转 outlined
		// 式呈现）；文字/边框仅 color=default 走 container 白。
		face.Bg, face.HoverBg, face.ActiveBg = theme.Color{}, theme.Color{}, theme.Color{}
		if color == ButtonColorDefault {
			face.Text, face.Border = seed.ColorBgContainer, seed.ColorBgContainer
			face.HoverText, face.HoverBorder = seed.ColorBgContainer, seed.ColorBgContainer
			face.ActiveText, face.ActiveBorder = seed.ColorBgContainer, seed.ColorBgContainer
		} else {
			of := buttonFaceFor(seed, color, ButtonVariantOutlined)
			face.Text, face.HoverText, face.ActiveText = of.Text, of.HoverText, of.ActiveText
			face.Border, face.HoverBorder, face.ActiveBorder = of.Border, of.HoverBorder, of.ActiveBorder
		}
	}
	if p.Disabled {
		// disabled 面（官方 disabled 块）。
		face.DisabledBg = seed.ColorBgContainerDisabled
		face.DisabledText = seed.ColorTextDisabled
		face.DisabledBorder = seed.ColorBorderDisabled
		if p.Variant == ButtonVariantText || p.Variant == ButtonVariantLink {
			face.DisabledBg, face.DisabledBorder = theme.Color{}, theme.Color{}
		}
	}
	if p.Styles.Bg != nil {
		face.Bg = *p.Styles.Bg
	}
	if p.Styles.Color != nil {
		face.Text = *p.Styles.Color
	}
	face = applyButtonTokenColors(seed, color, p.Variant, p.Ghost, face)
	r.Face = face
	return r
}

// applyButtonTokenColors consumes official Button component-token color fields.
func applyButtonTokenColors(seed theme.Tokens, color, variant string, ghost bool, face buttonFace) buttonFace {
	get := func(key string, def theme.Color) theme.Color {
		return theme.ComponentTokenColor(seed, "Button", key, def)
	}
	if ghost {
		face.Bg = get("ghostBg", face.Bg)
		face.HoverBg = get("ghostBg", face.HoverBg)
		face.ActiveBg = get("ghostBg", face.ActiveBg)
		if color == ButtonColorDefault {
			face.Text = get("defaultGhostColor", face.Text)
			face.HoverText = get("defaultGhostColor", face.HoverText)
			face.ActiveText = get("defaultGhostColor", face.ActiveText)
			face.Border = get("defaultGhostBorderColor", face.Border)
			face.HoverBorder = get("defaultGhostBorderColor", face.HoverBorder)
			face.ActiveBorder = get("defaultGhostBorderColor", face.ActiveBorder)
		}
	}
	switch color {
	case ButtonColorDefault:
		face.Text = get("defaultColor", face.Text)
		face.Bg = get("defaultBg", face.Bg)
		face.Border = get("defaultBorderColor", face.Border)
		face.HoverBg = get("defaultHoverBg", face.HoverBg)
		face.HoverText = get("defaultHoverColor", face.HoverText)
		face.HoverBorder = get("defaultHoverBorderColor", face.HoverBorder)
		face.ActiveBg = get("defaultActiveBg", face.ActiveBg)
		face.ActiveText = get("defaultActiveColor", face.ActiveText)
		face.ActiveBorder = get("defaultActiveBorderColor", face.ActiveBorder)
	case ButtonColorPrimary:
		face.Text = get("primaryColor", face.Text)
	case ButtonColorDanger, ButtonColorDangerous:
		face.Text = get("dangerColor", face.Text)
	}
	switch variant {
	case ButtonVariantSolid:
		face.Text = get("solidTextColor", face.Text)
	case ButtonVariantText:
		face.Text = get("textTextColor", face.Text)
		face.HoverText = get("textTextHoverColor", face.HoverText)
		face.ActiveText = get("textTextActiveColor", face.ActiveText)
	}
	return face
}

// buttonFaceFor builds the per color×variant paint face（官方 variant.ts
// per-color triples + variant consumption verbatim）.
func buttonFaceFor(seed theme.Tokens, color, variant string) buttonFace {
	var base, hoverC, activeC, light, lightHover, lightActive theme.Color
	var shadowText theme.Color // solid 字色
	var customSolidBg bool
	var solidBg, solidBgHover, solidBgActive theme.Color
	textOverride := false
	var textOverrideC [3]theme.Color
	switch color {
	case ButtonColorPrimary, ButtonColorDanger, ButtonColorDangerous:
		// 主色三元组（danger/Dangerous legacy 别名同 error 系）。
		if color == ButtonColorPrimary {
			base, hoverC, activeC = seed.ColorPrimary, seed.ColorPrimaryHover, seed.ColorPrimaryActive
			light, lightHover, lightActive = seed.ColorPrimaryBg, seed.ColorPrimaryBgHover, seed.ColorPrimaryBorder
		} else {
			base, hoverC, activeC = seed.ColorError, seed.ColorErrorHover, seed.ColorErrorActive
			light, lightHover, lightActive = seed.ColorErrorBg, seed.ColorErrorBgFilledHover, seed.ColorErrorBgActive
		}
		shadowText = seed.ColorTextLightSolid
	case ButtonColorDefault:
		// default：边框色三元组 + solid 走 colorBgSolid 系 + text 恒 colorText
		// （hover 边/字=colorPrimaryHover/Active 官方 default 面覆盖）。
		base, hoverC, activeC = seed.ColorBorder, seed.ColorPrimaryHover, seed.ColorPrimaryActive
		light, lightHover, lightActive = seed.ColorFillTertiary, seed.ColorFillSecondary, seed.ColorFill
		solidBg, solidBgHover, solidBgActive = seed.ColorBgSolid, seed.ColorBgSolidHover, seed.ColorBgSolidActive
		customSolidBg = true
		textOverrideC = [3]theme.Color{seed.ColorText, seed.ColorPrimaryHover, seed.ColorPrimaryActive}
		textOverride = true
	default:
		if IsButtonPresetColor(color) {
			// preset：per-color ladder 三元组+light 系（buttonPresetFace 全矩阵）。
			return buttonPresetFace(seed, color, variant)
		}
		base, hoverC, activeC = seed.ColorPrimary, seed.ColorPrimaryHover, seed.ColorPrimaryActive
		light, lightHover, lightActive = seed.ColorPrimaryBg, seed.ColorPrimaryBgHover, seed.ColorPrimaryBorder
		shadowText = seed.ColorTextLightSolid
	}
	// variant 消费（per-color triple 统一覆盖；solid customBg 特例前置）。
	f := defaultFace(seed)
	if customSolidBg && variant == ButtonVariantSolid {
		f.Bg, f.HoverBg, f.ActiveBg = solidBg, solidBgHover, solidBgActive
		if seedIsBright(seed.ColorBgSolid) {
			f.Text = theme.Color{R: 0, G: 0, B: 0, A: 1}
		} else {
			f.Text = theme.Color{R: 1, G: 1, B: 1, A: 1}
		}
		f.HoverText, f.ActiveText = f.Text, f.Text
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = theme.Color{}
		return f
	}
	switch variant {
	case ButtonVariantSolid:
		f.Bg, f.HoverBg, f.ActiveBg = base, hoverC, activeC
		f.Text, f.HoverText, f.ActiveText = shadowText, shadowText, shadowText
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = theme.Color{}
	case ButtonVariantOutlined, ButtonVariantDashed:
		f.Bg, f.HoverBg, f.ActiveBg = seed.ColorBgContainer, seed.ColorBgContainer, seed.ColorBgContainer
		if color == ButtonColorDefault && textOverride {
			f.Text, f.HoverText, f.ActiveText = textOverrideC[0], textOverrideC[1], textOverrideC[2]
		} else {
			f.Text, f.HoverText, f.ActiveText = base, hoverC, activeC
		}
		f.Border, f.HoverBorder, f.ActiveBorder = base, hoverC, activeC
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = seed.ColorBorderDisabled
	case ButtonVariantFilled:
		f.Bg, f.HoverBg, f.ActiveBg = light, lightHover, lightActive
		f.Text, f.HoverText, f.ActiveText = base, base, base
		if color == ButtonColorDefault && textOverride {
			f.Text = textOverrideC[0]
		}
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = theme.Color{}
	case ButtonVariantText:
		f.Text, f.HoverText, f.ActiveText = base, hoverC, activeC
		if color == ButtonColorDefault && textOverride {
			f.Text, f.HoverText, f.ActiveText = seed.ColorText, seed.ColorText, seed.ColorText
		}
		f.Bg = theme.Color{}
		f.HoverBg, f.ActiveBg = light, lightActive
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg, f.DisabledBorder = theme.Color{}, theme.Color{}
		f.DisabledText = seed.ColorTextDisabled
	case ButtonVariantLink:
		// link 恒 colorLink 系（官方后置覆盖 per-color triple）。
		f.Text, f.HoverText, f.ActiveText = seed.ColorLink, seed.ColorLinkHover, seed.ColorLinkActive
		f.Bg, f.HoverBg, f.ActiveBg = theme.Color{}, theme.Color{}, theme.Color{}
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg, f.DisabledBorder = theme.Color{}, theme.Color{}
		f.DisabledText = seed.ColorTextDisabled
	}
	return f
}

// defaultFace seeds the shared default face（root 块：bg container/border
// colorBorder/text colorText + hover/active 颜色留白由 per-color 覆盖）.
func defaultFace(seed theme.Tokens) buttonFace {
	return buttonFace{
		Bg:             seed.ColorBgContainer,
		Text:           seed.ColorText,
		Border:         seed.ColorBorder,
		HoverBg:        seed.ColorBgContainer,
		HoverText:      seed.ColorText,
		HoverBorder:    seed.ColorBorder,
		ActiveBg:       seed.ColorBgContainer,
		ActiveText:     seed.ColorText,
		ActiveBorder:   seed.ColorBorder,
		DisabledBg:     seed.ColorBgContainerDisabled,
		DisabledText:   seed.ColorTextDisabled,
		DisabledBorder: seed.ColorBorderDisabled,
	}
}

// seedIsBright approximates antd isBright（solid 底亮度判字色）.
func seedIsBright(c theme.Color) bool {
	lum := 0.299*c.R + 0.587*c.G + 0.114*c.B
	return lum > 0.6
}

// buttonPresetColors mirrors antd PresetColors（pink=magenta deprecated alias
// 合并——同一色阶）。
var buttonPresetColors = []string{
	"blue", "purple", "cyan", "green", "magenta", "pink", "red",
	"orange", "yellow", "volcano", "geekblue", "lime", "gold",
}

// IsButtonPresetColor reports whether color is an official preset key.
func IsButtonPresetColor(color string) bool {
	for _, k := range buttonPresetColors {
		if k == color {
			return true
		}
	}
	return false
}

// buttonPresetFace builds the per preset-color paint face（官方 PresetColors
// ladder：base=colorKey6=pal[5]、hover=colorKeyHover=pal[4]、active=
// colorKeyActive=pal[6]、light 系=colorKey1/2/3=pal[0]/[1]/[2]——
// generateColorPalettes 映射 1..10→colors[0,1,2,3,4,5,6,4,5,6]）.
func buttonPresetFace(seed theme.Tokens, color, variant string) buttonFace {
	base := theme.Hex(theme.PresetBaseColors[color])
	pal := theme.GeneratePalette(base, false)
	baseC, hoverC, activeC := pal[5], pal[4], pal[6]
	light, lightHover, lightActive := pal[0], pal[1], pal[2]
	f := defaultFace(seed)
	switch variant {
	case ButtonVariantSolid:
		f.Bg, f.HoverBg, f.ActiveBg = baseC, hoverC, activeC
		f.Text, f.HoverText, f.ActiveText = seed.ColorTextLightSolid, seed.ColorTextLightSolid, seed.ColorTextLightSolid
		f.Border = theme.Color{}
		f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = theme.Color{}
	case ButtonVariantFilled:
		f.Bg, f.HoverBg, f.ActiveBg = light, lightHover, lightActive
		f.Text, f.HoverText, f.ActiveText = baseC, baseC, baseC
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = theme.Color{}
	case ButtonVariantText:
		f.Text, f.HoverText, f.ActiveText = baseC, hoverC, activeC
		f.Bg = theme.Color{}
		f.HoverBg, f.ActiveBg = light, lightActive
		f.Border, f.HoverBorder, f.ActiveBorder = theme.Color{}, theme.Color{}, theme.Color{}
		f.DisabledBg, f.DisabledBorder = theme.Color{}, theme.Color{}
		f.DisabledText = seed.ColorTextDisabled
	default: // outlined/dashed
		f.Text, f.HoverText, f.ActiveText = baseC, hoverC, activeC
		f.Border, f.HoverBorder, f.ActiveBorder = baseC, hoverC, activeC
		f.DisabledBg = seed.ColorBgContainerDisabled
		f.DisabledText = seed.ColorTextDisabled
		f.DisabledBorder = seed.ColorBorderDisabled
	}
	return f
}
