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

// Color is an sRGB color in 0..1 (matches painting fill convention).
type Color struct {
	R, G, B, A float64
}

// Hex parses #rgb / #rrggbb into Color (alpha 1). Invalid input returns zero.
func Hex(s string) Color {
	hex := s
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return Color{}
	}
	atoi := func(c byte) float64 {
		var v byte
		switch {
		case c >= '0' && c <= '9':
			v = c - '0'
		case c >= 'a' && c <= 'f':
			v = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			v = c - 'A' + 10
		default:
			return -1
		}
		return float64(v)
	}
	rh, gh, bh := -1.0, -1.0, -1.0
	if a, b := atoi(hex[0]), atoi(hex[1]); a >= 0 && b >= 0 {
		rh = a*16 + b
	}
	if a, b := atoi(hex[2]), atoi(hex[3]); a >= 0 && b >= 0 {
		gh = a*16 + b
	}
	if a, b := atoi(hex[4]), atoi(hex[5]); a >= 0 && b >= 0 {
		bh = a*16 + b
	}
	if rh < 0 || gh < 0 || bh < 0 {
		return Color{}
	}
	return Color{R: rh / 255, G: gh / 255, B: bh / 255, A: 1}
}

// RGBA builds a Color from 0..255 channels and 0..1 alpha.
func RGBA(r, g, b float64, a float64) Color {
	return Color{R: r / 255, G: g / 255, B: b / 255, A: a}
}

// Tokens is the global seed token set, aligned to antd v6.5.1 default theme.
//
// Old short names (Primary/Surface/...) stay for compat and now map to the
// Ant values below. New Seed_* / Alias_* fields carry the full global seed
// so L2 assertions have numbers to check. Component-specific tokens land
// with each ui/kit/<name>/ package, not here.
type Tokens struct {
	// Compat shorthand (Ant default light).
	Primary   Color
	OnPrimary Color
	Surface   Color
	OnSurface Color
	Border    Color
	Danger    Color

	FontSize   float64 // logical px
	FontSizeSM float64
	FontSizeLG float64

	// Title ladder (antd genFontSizes(14): 38/30/24/20/16, H1..H5).
	FontSizeHeading1 float64
	FontSizeHeading2 float64
	FontSizeHeading3 float64
	FontSizeHeading4 float64
	FontSizeHeading5 float64

	// Wireframe forces the component wireframe look (seed.wireframe).
	Wireframe bool

	// Spacing unit (logical px); Space(n) = n * Spacing.
	// Equals Ant sizeXS (8).
	Spacing float64
	Radius  float64

	// Seed colors.
	ColorPrimary        Color
	ColorSuccess        Color
	ColorWarning        Color
	ColorError          Color
	ColorInfo           Color
	ColorInfoBg         Color
	ColorInfoBorder     Color
	ColorLink           Color
	ColorTextLightSolid Color
	ColorWhite          Color

	// Text hierarchy (black base with alpha).
	ColorText            Color
	ColorTextSecondary   Color
	ColorTextTertiary    Color
	ColorTextQuaternary  Color
	ColorTextPlaceholder Color
	ColorTextDisabled    Color
	ColorTextHeading     Color
	ColorTextDescription Color
	// ColorTextLabel is the antd alias for form/label text
	// (alias.ts:69 = colorTextSecondary); Segmented itemColor uses it.
	ColorTextLabel Color

	// Backgrounds.
	ColorBgBase      Color
	ColorBgLayout    Color
	ColorBgContainer Color
	ColorBgElevated  Color
	ColorBgSpotlight Color
	ColorBgMask      Color

	// Borders and fills.
	ColorBorder          Color
	ColorBorderSecondary Color
	ColorBorderDisabled  Color
	// ColorShadow is the antd map token shadows derive from
	// (light #000, dark rgba(255,255,255,0.2)).
	ColorShadow Color
	// ColorSplit is the antd alias for divider/split lines
	// (getAlphaColor(colorBorderSecondary, colorBgContainer)).
	ColorSplit                  Color
	ColorFill                   Color
	ColorFillContent            Color
	ColorFillSecondary          Color
	ColorFillTertiary           Color
	ColorFillQuaternary         Color
	ColorFillAlter              Color
	ControlItemBgActiveDisabled Color
	// ControlItemBgHover / ControlItemBgActive are the list-item hover/selected
	// fills (antd alias.ts:96/97 = colorFillTertiary / colorPrimaryBg);
	// Select optionActiveBg/optionSelectedBg use them.
	ControlItemBgHover  Color
	ControlItemBgActive Color

	// Primary #1677ff -> hover #4096ff active #0958d9.
	ColorPrimaryHover       Color
	ColorPrimaryActive      Color
	ColorPrimaryBg          Color
	ColorPrimaryBgHover     Color
	ColorPrimaryBorder      Color
	ColorPrimaryBorderHover Color
	// Danger/error #ff4d4f -> hover #ff7875 active #d9363e.
	ColorErrorHover         Color
	ColorErrorActive        Color
	ColorErrorBg            Color
	ColorErrorBgHover       Color
	ColorErrorBgFilledHover Color
	ColorErrorBgActive      Color
	ColorErrorBorder        Color
	// Success #52c41a -> hover palette[4] #95de64 active #389e0d.
	ColorSuccessHover   Color
	ColorSuccessActive  Color
	ColorSuccessBg      Color
	ColorSuccessBgHover Color
	ColorSuccessBorder  Color
	// Warning #faad14 -> hover palette[4] #ffd666 active #d48806.
	ColorWarningHover   Color
	ColorWarningActive  Color
	ColorWarningBg      Color
	ColorWarningBgHover Color
	ColorWarningBorder  Color
	// Link #1677ff -> hover palette[4] #69b1ff active #0958d9.
	ColorLinkHover  Color
	ColorLinkActive Color
	// Default solid black + disabled container.
	ColorBgSolid             Color
	ColorBgSolidHover        Color
	ColorBgSolidActive       Color
	ColorBgContainerDisabled Color

	// Type scale (base 14).
	FontSizeXL   float64
	LineHeight   float64
	LineHeightSM float64
	LineHeightLG float64
	// Heading ladder (genFontSizes heights[2..6]；Result title/Typography
	// title 等 heading 面消费).
	LineHeightHeading5 float64
	LineHeightHeading4 float64
	LineHeightHeading3 float64
	LineHeightHeading2 float64
	LineHeightHeading1 float64
	FontHeight         float64
	FontHeightSM       float64
	FontHeightLG       float64

	// Spacing scale (sizeUnit 4, sizeStep 4).
	SizeXXL float64
	SizeXL  float64
	SizeLG  float64
	SizeMD  float64
	SizeMS  float64
	Size    float64
	SizeSM  float64
	SizeXS  float64
	SizeXXS float64

	// Control heights (base 32).
	ControlHeight   float64
	ControlHeightSM float64
	ControlHeightXS float64
	ControlHeightLG float64

	// Radius scale (base 6).
	RadiusXS    float64
	RadiusSM    float64
	RadiusLG    float64
	RadiusOuter float64

	// Padding / margin (from size scale).
	PaddingXXS float64
	PaddingXS  float64
	// Content paddings (alias: paddingContentHorizontal=sizeLG、
	// paddingContentVerticalSM=sizeXS、Button defaultPadding 消费).
	PaddingContentHorizontal   float64
	PaddingContentVerticalSM   float64
	PaddingContentVertical     float64
	PaddingContentVerticalLG   float64
	PaddingContentHorizontalLG float64
	PaddingSM                  float64
	Padding                    float64
	PaddingMD                  float64
	PaddingLG                  float64
	PaddingXL                  float64
	MarginXXS                  float64
	MarginXS                   float64
	MarginSM                   float64
	Margin                     float64
	MarginMD                   float64
	MarginLG                   float64
	MarginXL                   float64
	MarginXXL                  float64

	// Lines and interaction.
	LineWidth           float64
	LineWidthBold       float64
	LineWidthFocus      float64
	ControlOutlineWidth float64
	// ControlOutline / ColorErrorOutline / ColorWarningOutline are the
	// focus/active outline ring colors (antd alias.ts getAlphaColor(colorXxxBg,
	// colorBgContainer)); Input activeShadow uses them.
	ControlOutline         Color
	ColorErrorOutline      Color
	ColorWarningOutline    Color
	ControlInteractiveSize float64
	FontWeightStrong       float64
	FontSizeIcon           float64
	OpacityLoading         float64
	OpacityImage           float64

	// Motion, zIndex, arrows (CSS-ish values kept as strings/numbers).
	MotionDurationFast string
	MotionDurationMid  string
	MotionDurationSlow string
	// Motion easing curves mirror the antd 6.5.1 seed verbatim (DEV_MODE
	// §1#2 动效 token 入层; cubic-bezier strings).
	MotionEaseOutCirc   string
	MotionEaseInOutCirc string
	MotionEaseOut       string
	MotionEaseInOut     string
	MotionEaseOutBack   string
	MotionEaseInBack    string
	MotionEaseInQuint   string
	MotionEaseOutQuint  string
	ZIndexBase          float64
	ZIndexPopupBase     float64
	SizePopupArrow      float64
	BoxShadow           string
	BoxShadowSecondary  string
	BoxShadowTertiary   string
	BoxShadowCard       string

	// Components carries per-component token overrides (ConfigProvider
	// theme.components). Pointer keeps Tokens comparable; resolve helpers live
	// in component_tokens.go.
	Components *ComponentTokenSet
}

// Space returns n × Spacing.
func (t Tokens) Space(n float64) float64 {
	if t.Spacing <= 0 {
		return n * 8
	}
	return n * t.Spacing
}

// DefaultTokens returns the Ant Design v6.5.1 default (light) token set,
// derived by the official algorithm pipeline (DefaultAlgorithm over
// DefaultSeed) — single implementation, no hardcoded transcription.
// Golden-verified field-by-field against the node-extracted official
// runtime values (testdata/tokens_default.json, see algorithm_test.go).
func DefaultTokens() Tokens {
	return DefaultAlgorithm(DefaultSeed())
}
