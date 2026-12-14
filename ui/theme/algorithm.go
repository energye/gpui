//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package theme

import (
	"fmt"
	"math"
	"strings"
)

// Theme derivation pipeline,1:1 with antd 6.5.1:
//
//	Seed → DefaultAlgorithm (map tokens) → [Dark/Compact overrides] → alias
//
// Official sources: components/theme/themes/{default,dark,compact}/index.ts,
// themes/shared/gen*.ts, util/alias.ts, util/getAlphaColor.ts.
// Golden baselines: testdata/tokens_*.json (node extract of the real antd
// package, scripts/browserbase/extract_tokens.mjs).

// DefaultAlgorithm derives the full default (light) token set from seed —
// the equivalent of antd theme.defaultAlgorithm + formatToken.
func DefaultAlgorithm(seed Seed) Tokens {
	return applyAlias(defaultMap(seed), seed)
}

// DarkAlgorithm derives the dark token set: seed + base (the map token the
// dark derivative layers over; pass DefaultAlgorithm(seed) for the standard
// dark theme) — the equivalent of antd theme.darkAlgorithm + formatToken.
func DarkAlgorithm(seed Seed, base Tokens) Tokens {
	return applyAlias(darkMap(seed, base), seed)
}

// CompactAlgorithm derives the compact token set: smaller font base
// (fontSizeSM), controlHeight-4, tighter size ladder — the equivalent of
// antd theme.compactAlgorithm + formatToken. Compose with dark by passing
// DarkAlgorithm(seed, base) as base.
func CompactAlgorithm(seed Seed, base Tokens) Tokens {
	return applyAlias(compactMap(seed, base), seed)
}

// DarkTokens returns the antd 6.5.1 default dark theme.
func DarkTokens() Tokens { return DarkAlgorithm(DefaultSeed(), DefaultTokens()) }

// CompactTokens returns the antd 6.5.1 default compact theme.
func CompactTokens() Tokens { return CompactAlgorithm(DefaultSeed(), DefaultTokens()) }

// DarkCompactTokens returns the antd 6.5.1 dark+compact theme
// (algorithm chain [darkAlgorithm, compactAlgorithm]).
func DarkCompactTokens() Tokens {
	seed := DefaultSeed()
	return CompactAlgorithm(seed, DarkAlgorithm(seed, DefaultTokens()))
}

// ---- map layer: default ----

func defaultMap(seed Seed) Tokens {
	t := Tokens{
		FontSize:  seed.FontSize,
		Radius:    seed.BorderRadius,
		Wireframe: seed.Wireframe,

		ColorPrimary: Hex(seed.ColorPrimary),
		ColorSuccess: Hex(seed.ColorSuccess),
		ColorWarning: Hex(seed.ColorWarning),
		ColorError:   Hex(seed.ColorError),
		ColorInfo:    Hex(seed.ColorInfo),

		LineWidth:           seed.LineWidth,
		MotionDurationFast:  motionDuration(seed.MotionBase + seed.MotionUnit),
		MotionDurationMid:   motionDuration(seed.MotionBase + seed.MotionUnit*2),
		MotionDurationSlow:  motionDuration(seed.MotionBase + seed.MotionUnit*3),
		MotionEaseOutCirc:   seed.MotionEaseOutCirc,
		MotionEaseInOutCirc: seed.MotionEaseInOutCirc,
		MotionEaseOut:       seed.MotionEaseOut,
		MotionEaseInOut:     seed.MotionEaseInOut,
		MotionEaseOutBack:   seed.MotionEaseOutBack,
		MotionEaseInBack:    seed.MotionEaseInBack,
		MotionEaseInQuint:   seed.MotionEaseInQuint,
		MotionEaseOutQuint:  seed.MotionEaseOutQuint,
		ZIndexBase:          seed.ZIndexBase,
		ZIndexPopupBase:     seed.ZIndexPopupBase,
		SizePopupArrow:      seed.SizePopupArrow,
	}
	genColorMap(&t, seed, false)
	genFontMap(&t, seed.FontSize)
	genSizeMap(&t, seed.SizeUnit, seed.SizeStep)
	genControlHeight(&t, seed.ControlHeight)
	t.LineWidthBold = seed.LineWidth + 1
	genRadius(&t, seed.BorderRadius)
	return t
}

func motionDuration(v float64) string { return fmt.Sprintf("%.1fs", v) }

// paletteIndexMap mirrors themes/{default,dark}/colors.ts
// generateColorPalettes: 1-based semantic index → 0-based generate()
// output index. Dark swaps positions 5/7 (hover/active) vs light.
var (
	lightPaletteIndex = [10]int{0, 1, 2, 3, 4, 5, 6, 4, 5, 6}
	darkPaletteIndex  = [10]int{0, 1, 2, 3, 6, 5, 4, 6, 5, 4}
)

// genColorMap mirrors themes/shared/genColorMapToken.ts with the light or
// dark palette generators (themes/{default,dark}/colors.ts).
func genColorMap(t *Tokens, seed Seed, dark bool) {
	idx := lightPaletteIndex
	if dark {
		idx = darkPaletteIndex
	}
	pal := func(base string) [10]Color {
		raw := GeneratePalette(Hex(base), dark)
		var out [10]Color
		for i, j := range idx {
			out[i] = raw[j]
		}
		return out
	}
	primary := pal(seed.ColorPrimary)
	success := pal(seed.ColorSuccess)
	warning := pal(seed.ColorWarning)
	err := pal(seed.ColorError)
	info := pal(seed.ColorInfo)
	linkBase := seed.ColorLink
	if linkBase == "" {
		linkBase = seed.ColorInfo
	}
	link := pal(linkBase)

	// neutral palettes
	bgBase, textBase, shadow := "#fff", "#000", "#000"
	if dark {
		bgBase, textBase, shadow = "#000", "#fff", "rgba(255,255,255,0.2)"
	}
	if seed.ColorBgBase != "" {
		bgBase = seed.ColorBgBase
	}
	if seed.ColorTextBase != "" {
		textBase = seed.ColorTextBase
	}
	bg, text := fcHex(bgBase), fcHex(textBase)
	alpha := func(c fc, a float64) Color { return c.setA(a).color() }
	// solid: light darkens the bg base, dark lightens it (getSolidColor).
	solid := func(amount float64) Color {
		if dark {
			return bg.lighten(amount).color()
		}
		return bg.darken(amount).color()
	}

	textA := 0.88
	if dark {
		textA = 0.85
	}
	t.ColorText = alpha(text, textA)
	t.ColorTextSecondary = alpha(text, 0.65)
	t.ColorTextTertiary = alpha(text, 0.45)
	t.ColorTextQuaternary = alpha(text, 0.25)

	if dark {
		t.ColorFill = alpha(text, 0.18)
		t.ColorFillSecondary = alpha(text, 0.12)
		t.ColorFillTertiary = alpha(text, 0.08)
		t.ColorFillQuaternary = alpha(text, 0.04)
		t.ColorBgSolid = alpha(text, 0.95)
		t.ColorBgSolidHover = alpha(text, 1)
		t.ColorBgSolidActive = alpha(text, 0.9)
	} else {
		t.ColorFill = alpha(text, 0.15)
		t.ColorFillSecondary = alpha(text, 0.06)
		t.ColorFillTertiary = alpha(text, 0.04)
		t.ColorFillQuaternary = alpha(text, 0.02)
		t.ColorBgSolid = alpha(text, 1)
		t.ColorBgSolidHover = alpha(text, 0.75)
		t.ColorBgSolidActive = alpha(text, 0.95)
	}

	if dark {
		t.ColorBgElevated = solid(12)
		t.ColorBgContainer = solid(8)
		t.ColorBgLayout = solid(0)
		t.ColorBgSpotlight = solid(26)
		t.ColorBorder = solid(26)
		t.ColorBorderDisabled = solid(26)
		t.ColorBorderSecondary = solid(19)
	} else {
		t.ColorBgLayout = solid(4)
		t.ColorBgContainer = solid(0)
		t.ColorBgElevated = solid(0)
		t.ColorBgSpotlight = alpha(text, 0.85)
		t.ColorBorder = solid(15)
		t.ColorBorderDisabled = solid(15)
		t.ColorBorderSecondary = solid(6)
	}
	t.ColorBgBase = bg.color()
	t.ColorBgMask = fcHex("#000").setA(0.45).color()
	t.ColorWhite = Hex("#fff")
	t.ColorShadow = parseColor(shadow).color()

	// primary ladder (palette indices are 1-based in the official source)
	t.ColorPrimaryBg = primary[0]
	t.ColorPrimaryBgHover = primary[1]
	t.ColorPrimaryBorder = primary[2]
	t.ColorPrimaryBorderHover = primary[3]
	t.ColorPrimaryHover = primary[4]
	t.ColorPrimary = primary[5]
	t.ColorPrimaryActive = primary[6]

	t.ColorSuccessBg = success[0]
	t.ColorSuccessBgHover = success[1]
	t.ColorSuccessBorder = success[2]
	t.ColorSuccessHover = success[3]
	t.ColorSuccess = success[5]
	t.ColorSuccessActive = success[6]

	t.ColorErrorBg = err[0]
	t.ColorErrorBgHover = err[1]
	t.ColorErrorBgFilledHover = fcFromColor(err[0]).mix(fcFromColor(err[2]), 50).color()
	t.ColorErrorBgActive = err[2]
	t.ColorErrorBorder = err[2]
	t.ColorErrorHover = err[4]
	t.ColorError = err[5]
	t.ColorErrorActive = err[6]

	t.ColorWarningBg = warning[0]
	t.ColorWarningBgHover = warning[1]
	t.ColorWarningBorder = warning[2]
	t.ColorWarningHover = warning[3]
	t.ColorWarning = warning[5]
	t.ColorWarningActive = warning[6]

	t.ColorInfo = info[5]
	t.ColorInfoBg = info[0]
	t.ColorInfoBorder = info[2]

	t.ColorLinkHover = link[3]
	t.ColorLink = link[5]
	t.ColorLinkActive = link[6]
	t.ColorTextLightSolid = t.ColorWhite
}

// genFontMap mirrors shared/genFontMapToken.ts + genFontSizes.ts.
func genFontMap(t *Tokens, base float64) {
	sizes, heights := genFontSizes(base)
	t.FontSizeSM = sizes[0]
	t.FontSize = sizes[1]
	t.FontSizeLG = sizes[2]
	t.FontSizeXL = sizes[3]
	t.FontSizeHeading5 = sizes[2]
	t.FontSizeHeading4 = sizes[3]
	t.FontSizeHeading3 = sizes[4]
	t.FontSizeHeading2 = sizes[5]
	t.FontSizeHeading1 = sizes[6]
	t.LineHeightSM = heights[0]
	t.LineHeight = heights[1]
	t.LineHeightLG = heights[2]
	t.FontHeight = float64(jsRound(heights[1] * sizes[1]))
	t.FontHeightLG = float64(jsRound(heights[2] * sizes[2]))
	t.FontHeightSM = float64(jsRound(heights[0] * sizes[0]))
	t.LineHeightHeading5 = heights[2]
	t.LineHeightHeading4 = heights[3]
	t.LineHeightHeading3 = heights[4]
	t.LineHeightHeading2 = heights[5]
	t.LineHeightHeading1 = heights[6]
}

// genFontSizes mirrors shared/genFontSizes.ts (e-curve ladder, even sizes).
func genFontSizes(base float64) (sizes [10]float64, heights [10]float64) {
	for index := 0; index < 10; index++ {
		i := index - 1
		baseSize := base * math.Exp(float64(i)/5)
		var intSize float64
		if index > 1 {
			intSize = math.Floor(baseSize)
		} else {
			intSize = math.Ceil(baseSize)
		}
		sizes[index] = math.Floor(intSize/2) * 2
	}
	sizes[1] = base
	for i, s := range sizes {
		heights[i] = (s + 8) / s
	}
	return
}

// genSizeMap mirrors shared/genSizeMapToken.ts.
func genSizeMap(t *Tokens, unit, step float64) {
	t.SizeXXL = unit * (step + 8)
	t.SizeXL = unit * (step + 4)
	t.SizeLG = unit * (step + 2)
	t.SizeMD = unit * (step + 1)
	t.SizeMS = unit * step
	t.Size = unit * step
	t.SizeSM = unit * (step - 1)
	t.SizeXS = unit * (step - 2)
	t.SizeXXS = unit * (step - 3)
}

// genControlHeight mirrors shared/genControlHeight.ts.
func genControlHeight(t *Tokens, h float64) {
	t.ControlHeight = h
	t.ControlHeightSM = h * 0.75
	t.ControlHeightXS = h * 0.5
	t.ControlHeightLG = h * 1.25
}

// genRadius mirrors shared/genRadius.ts.
func genRadius(t *Tokens, base float64) {
	lg, sm, xs, outer := base, base, base, base
	switch {
	case base >= 5 && base < 6:
		lg = base + 1
	case base >= 6 && base < 16:
		lg = base + 2
	case base >= 16:
		lg = 16
	}
	switch {
	case base >= 5 && base < 7:
		sm = 4
	case base >= 7 && base < 8:
		sm = 5
	case base >= 8 && base < 14:
		sm = 6
	case base >= 14 && base < 16:
		sm = 7
	case base >= 16:
		sm = 8
	}
	switch {
	case base >= 2 && base < 6:
		xs = 1
	case base >= 6:
		xs = 2
	}
	switch {
	case base > 4 && base < 8:
		outer = 4
	case base >= 8:
		outer = 6
	}
	t.Radius = base
	t.RadiusXS = xs
	t.RadiusSM = sm
	t.RadiusLG = lg
	t.RadiusOuter = outer
}

// ---- map layer: dark overrides (themes/dark/index.ts) ----

func darkMap(seed Seed, base Tokens) Tokens {
	t := base
	genColorMap(&t, seed, true)
	// Customize selected item background color (antd issue #30524).
	t.ColorPrimaryBg = t.ColorPrimaryBorder
	t.ColorPrimaryBgHover = t.ColorPrimaryBorderHover
	return t
}

// ---- map layer: compact overrides (themes/compact/index.ts) ----

func compactMap(seed Seed, base Tokens) Tokens {
	t := base
	fontSize := base.FontSizeSM // smaller size font-size as base
	controlHeight := base.ControlHeight - 4
	step := seed.SizeStep - 2
	unit := seed.SizeUnit
	t.SizeXXL = unit * (step + 10)
	t.SizeXL = unit * (step + 6)
	t.SizeLG = unit * (step + 2)
	t.SizeMD = unit * (step + 2)
	t.SizeMS = unit * (step + 1)
	t.Size = unit * step
	t.SizeSM = unit * step
	t.SizeXS = unit * (step - 1)
	t.SizeXXS = unit * (step - 1)
	genFontMap(&t, fontSize)
	genControlHeight(&t, controlHeight)
	return t
}

// ---- alias layer (util/alias.ts) ----

func applyAlias(t Tokens, seed Seed) Tokens {
	// Motion off → zero durations.
	if !seed.Motion {
		t.MotionDurationFast = "0s"
		t.MotionDurationMid = "0s"
		t.MotionDurationSlow = "0s"
	}

	t.ColorBgContainerDisabled = t.ColorFillTertiary
	t.ColorFillContent = t.ColorFillSecondary
	t.ColorFillAlter = t.ColorFillQuaternary
	// controlItemBgActiveDisabled（官方 alias.ts:99 = colorFill）。
	t.ControlItemBgActiveDisabled = t.ColorFill
	// controlItemBgHover / controlItemBgActive（官方 alias.ts:96/97 = colorFillTertiary / colorPrimaryBg）。
	t.ControlItemBgHover = t.ColorFillTertiary
	t.ControlItemBgActive = t.ColorPrimaryBg
	t.ColorSplit = blendAlphaColor(t.ColorBorderSecondary, t.ColorBgContainer)

	t.ColorTextPlaceholder = t.ColorTextQuaternary
	t.ColorTextDisabled = t.ColorTextQuaternary
	t.ColorTextHeading = t.ColorText
	t.ColorTextDescription = t.ColorTextTertiary
	// colorTextLabel = colorTextSecondary (antd alias.ts:69; Segmented itemColor).
	t.ColorTextLabel = t.ColorTextSecondary

	t.FontSizeIcon = t.FontSizeSM
	t.LineWidthFocus = t.LineWidth * 3
	t.ControlOutlineWidth = t.LineWidth * 2
	// Focus/active outline ring colors (antd alias.ts: getAlphaColor(colorXxxBg,
	// colorBgContainer)). On the white container the alpha-bg over white is the
	// bg tone itself for these pale tints; use the bg token directly.
	t.ControlOutline = t.ColorPrimaryBg
	t.ColorErrorOutline = t.ColorErrorBg
	t.ColorWarningOutline = t.ColorWarningBg
	t.ControlInteractiveSize = t.ControlHeight / 2
	t.FontWeightStrong = 600
	t.OpacityLoading = 0.65
	t.OpacityImage = 1 // antd seed opacityImage=1（Empty 插图透明度）

	t.PaddingXXS = t.SizeXXS
	t.PaddingXS = t.SizeXS
	// alias.ts: paddingContentHorizontal = sizeMS（Button paddingInline 消费），
	// paddingContentHorizontalLG = sizeLG（Modal contentPadding 消费）。
	t.PaddingContentHorizontal = t.SizeMS
	t.PaddingContentHorizontalLG = t.SizeLG
	t.PaddingContentVerticalSM = t.SizeXS
	t.PaddingContentVertical = t.SizeSM
	t.PaddingContentVerticalLG = t.SizeMS
	t.PaddingSM = t.SizeSM
	t.Padding = t.Size
	t.PaddingMD = t.SizeMD
	t.PaddingLG = t.SizeLG
	t.PaddingXL = t.SizeXL
	t.MarginXXS = t.SizeXXS
	t.MarginXS = t.SizeXS
	t.MarginSM = t.SizeSM
	t.Margin = t.Size
	t.MarginMD = t.SizeMD
	t.MarginLG = t.SizeLG
	t.MarginXL = t.SizeXL
	t.MarginXXL = t.SizeXXL

	// Shadows follow colorShadow (dark theme: white base alpha 0.2).
	shadowBase := fcFromColor(t.ColorShadow)
	shadowColor := func(alpha float64) string {
		return shadowBase.setA(shadowBase.a * alpha).rgbString()
	}
	t.BoxShadow = fmt.Sprintf(`
      0 6px 16px 0 %s,
      0 3px 6px -4px %s,
      0 9px 28px 8px %s
    `, shadowColor(0.08), shadowColor(0.12), shadowColor(0.05))
	t.BoxShadowSecondary = t.BoxShadow
	t.BoxShadowTertiary = fmt.Sprintf(`
      0 1px 2px 0 %s,
      0 1px 6px -1px %s,
      0 2px 4px 0 %s
    `, shadowColor(0.05), shadowColor(0.03), shadowColor(0.03))
	t.BoxShadowCard = fmt.Sprintf(`
      0 1px 2px -2px %s,
      0 3px 6px 0 %s,
      0 5px 12px 4px %s
    `, shadowColor(0.16), shadowColor(0.12), shadowColor(0.09))

	// Compat shorthand follows the derived semantic tokens.
	t.Primary = t.ColorPrimary
	t.OnPrimary = t.ColorWhite
	t.Surface = t.ColorBgContainer
	t.OnSurface = t.ColorText
	t.Border = t.ColorBorder
	t.Danger = t.ColorError
	t.Spacing = t.SizeXS
	return t
}

// blendAlphaColor mirrors util/getAlphaColor.ts: find the smallest alpha
// (0.01 steps) whose un-premultiplied foreground stays in 0..255 over the
// background. Opaque inputs pass through unchanged.
func blendAlphaColor(front, background Color) Color {
	f := fcFromColor(front)
	if f.a < 1 {
		return front
	}
	b := fcFromColor(background)
	for i := 1; i <= 100; i++ {
		fA := float64(i) / 100
		r := jsRound((float64(f.r) - float64(b.r)*(1-fA)) / fA)
		g := jsRound((float64(f.g) - float64(b.g)*(1-fA)) / fA)
		bl := jsRound((float64(f.b) - float64(b.b)*(1-fA)) / fA)
		if r >= 0 && r <= 255 && g >= 0 && g <= 255 && bl >= 0 && bl <= 255 {
			return fc{r: r, g: g, b: bl, a: float64(jsRound(fA*100)) / 100}.color()
		}
	}
	return fc{r: f.r, g: f.g, b: f.b, a: 1}.color()
}

// BlendAlphaColor exposes the official util/getAlphaColor blend (smallest
// alpha whose un-premultiplied foreground stays in gamut over background).
// Consumed by component token derivation (Tag defaultBg = colorFillTertiary
// onBackground colorBgContainer).
func BlendAlphaColor(front, background Color) Color {
	return blendAlphaColor(front, background)
}

// WithLightness returns c with HSL lightness set to l (0..1), hue and
// HSL saturation preserved — the antd custom-color Tag background rule
// (useColor: hsl.l = 0.95).
func WithLightness(c Color, l float64) Color {
	f := fcFromColor(c)
	return fcFromHSL(f.hue(), f.hslS(), l, c.A).color()
}

// OnBackground mirrors FastColor.onBackground: alpha-composite front over
// background (premultiplied sum / result alpha, channels rounded). Consumed
// by Tag defaultBg (prepareComponentToken: colorFillTertiary.onBackground
// (colorBgContainer)).
func OnBackground(front, background Color) Color {
	f, b := fcFromColor(front), fcFromColor(background)
	alpha := f.a + b.a*(1-f.a)
	if alpha <= 0 {
		return Color{}
	}
	calc := func(fc, bc int) int {
		return jsRound((float64(fc)*f.a + float64(bc)*b.a*(1-f.a)) / alpha)
	}
	return fc{r: calc(f.r, b.r), g: calc(f.g, b.g), b: calc(f.b, b.b), a: alpha}.color()
}

// ParseCSSColor parses CSS color syntax（FastColor 等价：#hex/rgb()/rgba()/
// hsl()/hsla()/hwb()）——Badge 自定义色官方支持全 CSS 色语法（colorful demo
// hsl/hwb 真源）。非法输入返回零色。
func ParseCSSColor(s string) Color {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "#"):
		return Hex(s)
	case strings.HasPrefix(lower, "rgb"):
		return parseColor(s).color()
	case strings.HasPrefix(lower, "hsl"):
		inner := s[strings.Index(s, "(")+1 : strings.LastIndex(s, ")")]
		parts := strings.FieldsFunc(inner, func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
		if len(parts) < 3 {
			return Color{}
		}
		h := cssNum(parts[0])
		sat := cssPct(parts[1])
		l := cssPct(parts[2])
		a := 1.0
		if len(parts) > 3 {
			a = cssPct(parts[3])
		}
		return fcFromHSL(h, sat, l, a).color()
	case strings.HasPrefix(lower, "hwb"):
		inner := s[strings.Index(s, "(")+1 : strings.LastIndex(s, ")")]
		parts := strings.FieldsFunc(inner, func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
		if len(parts) < 3 {
			return Color{}
		}
		h := cssNum(parts[0])
		w := cssPct(parts[1])
		b := cssPct(parts[2])
		if w+b >= 1 {
			g := w / (w + b)
			return Color{R: g, G: g, B: g, A: 1}
		}
		v := 1 - b
		sat := 1 - w/v
		return fcFromHSV(h, sat, v, 1).color()
	}
	return Color{}
}

func cssNum(s string) float64 {
	var v float64
	fmt.Sscanf(strings.TrimSpace(s), "%g", &v)
	return v
}

func cssPct(s string) float64 {
	s = strings.TrimSpace(s)
	var v float64
	fmt.Sscanf(s, "%g", &v)
	if strings.HasSuffix(s, "%") {
		return v / 100
	}
	return v
}
