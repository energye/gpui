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
	"strings"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedTag is the theme-resolved appearance face of one Tag configuration
// (fact面；官方 style/index.ts + presetCmp.ts + statusCmp.ts + useColor.ts)。
type ResolvedTag struct {
	Variant     TagVariant
	ColorKind   string // default | preset | status | custom
	Bg          theme.Color
	BorderColor theme.Color
	TextColor   theme.Color
	IconColor   theme.Color
	CloseColor  theme.Color
	ShowBorder  bool
	BorderWidth float64
	// Geometry (prepareToken): paddingInline = tagPaddingHorizontal(8) -
	// lineWidth; fontSize = fontSizeSM; lineHeightPx = lineHeightSM×fontSize;
	// iconSize = fontSizeIcon -2×lineWidth; closeMargin = paddingXXS -
	// lineWidth; contentGap = paddingInline; radius = borderRadiusSM.
	PaddingInline float64
	FontSize      float64
	LineHeightPx  float64
	IconSize      float64
	Radius        float64
	CloseMargin   float64
	ContentGap    float64
	Disabled      bool
	Closable      bool
}

// tagStatusTokens maps status colors to (bg, border, text) token triples
// (statusCmp.ts: processing → Info).
func tagStatusTokens(t theme.Tokens, status string) (bg, border, text theme.Color, ok bool) {
	switch status {
	case "success":
		return t.ColorSuccessBg, t.ColorSuccessBorder, t.ColorSuccess, true
	case "processing":
		return t.ColorInfoBg, t.ColorInfoBorder, t.ColorInfo, true
	case "error":
		return t.ColorErrorBg, t.ColorErrorBorder, t.ColorError, true
	case "warning":
		return t.ColorWarningBg, t.ColorWarningBorder, t.ColorWarning, true
	}
	return theme.Color{}, theme.Color{}, theme.Color{}, false
}

// tagPresetPalette derives the official genPresetColor quadruple from the
// palette chain: lightColor=pal[0](colorKey-1), lightBorder=pal[2](colorKey-3),
// darkColor=pal[5](colorKey-6), textColor=pal[6](colorKey-7).
func tagPresetPalette(name string) (light, lightBorder, dark, text theme.Color, ok bool) {
	base, ok := theme.PresetBaseColors[name]
	if !ok {
		return theme.Color{}, theme.Color{}, theme.Color{}, theme.Color{}, false
	}
	pal := theme.GeneratePalette(theme.Hex(base), false)
	return pal[0], pal[2], pal[5], pal[6], true
}

// tagSolidTextColor mirrors prepareComponentToken: isBright(colorBgSolid)
// → #000 else #fff (perceived brightness ≥128).
func tagSolidTextColor(t theme.Tokens) theme.Color {
	s := t.ColorBgSolid
	brightness := (s.R*255*299 + s.G*255*587 + s.B*255*114) / 1000
	if brightness >= 128 {
		return theme.Hex("#000000")
	}
	return theme.Hex("#ffffff")
}

// resolveTagVariant ports useColor variant precedence.
func resolveTagVariant(p TagProps) (TagVariant, string) {
	color := p.Color
	inverse := strings.HasSuffix(color, "-inverse")
	if inverse {
		color = strings.TrimSuffix(color, "-inverse")
	}
	variant := p.Variant
	switch {
	case variant != "":
	case inverse:
		variant = TagSolid
	case p.Bordered != nil && !*p.Bordered:
		variant = TagFilled
	default:
		variant = TagFilled
	}
	if color == "" && variant == TagSolid {
		color = "default"
	}
	return variant, color
}

// ResolveTag merges props > preset/status/custom rules > variant base >
// theme seed, then Styles overrides (official tagStyle merge order).
func ResolveTag(seed theme.Tokens, p TagProps) ResolvedTag {
	variant, color := resolveTagVariant(p)
	r := ResolvedTag{
		Variant:       variant,
		ColorKind:     "default",
		BorderWidth:   seed.LineWidth,
		PaddingInline: 8 - seed.LineWidth,
		FontSize:      seed.FontSizeSM,
		LineHeightPx:  seed.LineHeightSM * seed.FontSizeSM,
		IconSize:      seed.FontSizeIcon - 2*seed.LineWidth,
		Radius:        seed.RadiusSM,
		CloseMargin:   seed.PaddingXXS - seed.LineWidth,
		ContentGap:    8 - seed.LineWidth,
		Disabled:      p.Disabled,
		Closable:      p.Closable,
	}

	defaultBg := theme.OnBackground(seed.ColorFillTertiary, seed.ColorBgContainer)
	white := theme.Hex("#ffffff")

	// Base (genBaseStyle): bordered default look.
	r.Bg = defaultBg
	r.BorderColor = seed.ColorBorder
	r.TextColor = seed.ColorText
	r.IconColor = seed.ColorTextTertiary // colorIcon
	r.CloseColor = seed.ColorTextTertiary
	r.ShowBorder = true

	switch variant {
	case TagFilled:
		r.ShowBorder = false
		r.Bg = defaultBg // tagBorderlessBg = defaultBg
	case TagSolid:
		r.ShowBorder = false
		r.Bg = seed.ColorBgSolid
		r.TextColor = white // colorTextLightSolid
		r.IconColor = white
		r.CloseColor = white
	}

	// Color rules (preset/status/custom), skipped when disabled.
	if !p.Disabled {
		if light, lightBorder, dark, text, ok := tagPresetPalette(color); ok {
			r.ColorKind = "preset"
			switch variant {
			case TagOutlined:
				r.Bg, r.BorderColor, r.TextColor = light, lightBorder, text
			case TagSolid:
				r.Bg, r.BorderColor, r.TextColor = dark, dark, white
			case TagFilled:
				r.Bg, r.TextColor = light, text
			}
			r.IconColor, r.CloseColor = r.TextColor, r.TextColor
		} else if bg, border, text, ok := tagStatusTokens(seed, color); ok {
			r.ColorKind = "status"
			switch variant {
			case TagOutlined:
				r.Bg, r.BorderColor, r.TextColor = bg, border, text
			case TagSolid:
				r.Bg, r.BorderColor = text, text
			case TagFilled:
				r.Bg, r.TextColor = bg, text
			}
			r.IconColor, r.CloseColor = r.TextColor, r.TextColor
		} else if color != "" && color != "default" {
			r.ColorKind = "custom"
			c := theme.Hex(color)
			if variant == TagSolid {
				r.Bg = c
			} else {
				r.Bg = theme.WithLightness(c, 0.95)
				r.TextColor = c
				if variant == TagOutlined {
					r.BorderColor = c
				}
			}
			r.IconColor, r.CloseColor = r.TextColor, r.TextColor
		}
	}

	// solid default text (prepareComponentToken solidTextColor).
	if variant == TagSolid && r.ColorKind == "default" && !p.Disabled {
		r.TextColor = tagSolidTextColor(seed)
		r.IconColor, r.CloseColor = r.TextColor, r.TextColor
	}

	// Disabled (genBaseStyle -disabled).
	if p.Disabled {
		r.TextColor = seed.ColorTextDisabled
		r.Bg = seed.ColorBgContainerDisabled
		r.IconColor = seed.ColorTextDisabled
		r.CloseColor = seed.ColorTextDisabled
		if variant == TagOutlined {
			r.BorderColor = seed.ColorBorderDisabled
		}
	}

	// Styles overrides (official tagStyle: customTagStyle then mergedStyles.root).
	if p.Styles.RootBg != nil {
		r.Bg = *p.Styles.RootBg
	}
	if p.Styles.RootBorderColor != nil {
		r.BorderColor = *p.Styles.RootBorderColor
	}
	if p.Styles.RootRadius != nil {
		r.Radius = *p.Styles.RootRadius
	}
	if p.Styles.ContentColor != nil {
		r.TextColor = *p.Styles.ContentColor
	}
	if p.Styles.IconColor != nil {
		r.IconColor = *p.Styles.IconColor
	}
	if p.Styles.CloseColor != nil {
		r.CloseColor = *p.Styles.CloseColor
	}
	return r
}

// ResolvedCheckableTag is the state-resolved CheckableTag face
// (genBaseStyle -checkable: transparent idle / primary checked / hover fill).
type ResolvedCheckableTag struct {
	Checked     bool
	Disabled    bool
	Bg          theme.Color
	TextColor   theme.Color
	BorderColor theme.Color
}

// ResolveCheckableTag resolves idle/hover/pressed × checked × disabled.
func ResolveCheckableTag(seed theme.Tokens, p CheckableTagProps, hover, pressed bool) ResolvedCheckableTag {
	r := ResolvedCheckableTag{Checked: p.Checked, Disabled: p.Disabled}
	transparent := theme.Color{}
	r.Bg, r.BorderColor = transparent, transparent
	r.TextColor = seed.ColorText
	switch {
	case p.Disabled && p.Checked:
		r.TextColor = seed.ColorTextDisabled
		r.Bg = seed.ColorBgContainerDisabled
	case p.Disabled:
		r.TextColor = seed.ColorTextDisabled
	case p.Checked && pressed:
		r.TextColor = theme.Hex("#ffffff")
		r.Bg = seed.ColorPrimaryActive
	case p.Checked && hover:
		r.TextColor = theme.Hex("#ffffff")
		r.Bg = seed.ColorPrimaryHover
	case p.Checked:
		r.TextColor = theme.Hex("#ffffff") // colorTextLightSolid
		r.Bg = seed.ColorPrimary
	case pressed:
		r.TextColor = theme.Hex("#ffffff")
		r.Bg = seed.ColorPrimaryActive
	case hover:
		r.TextColor = seed.ColorPrimary
		r.Bg = seed.ColorFillSecondary
	}
	return r
}

// ResolveGroupValues normalizes the controlled/uncontrolled value face.
func ResolveGroupValues(p CheckableTagGroupProps, stateValue []string) []string {
	if p.ValueSet {
		return p.Value
	}
	return stateValue
}

// GroupToggle ports CheckableTagGroup.handleChange: multiple appends/removes;
// single sets/clears (点击已选中 →取消).
func GroupToggle(values []string, multiple bool, option string, checked bool) []string {
	if multiple {
		out := append([]string{}, values...)
		if checked {
			for _, v := range out {
				if v == option {
					return out
				}
			}
			return append(out, option)
		}
		filtered := out[:0]
		for _, v := range out {
			if v != option {
				filtered = append(filtered, v)
			}
		}
		return filtered
	}
	if checked {
		return []string{option}
	}
	return nil
}

// GroupChecked reports whether option is selected under the value face.
func GroupChecked(values []string, option string) bool {
	for _, v := range values {
		if v == option {
			return true
		}
	}
	return false
}
