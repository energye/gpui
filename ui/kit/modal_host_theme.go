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
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// ModalHostResolved carries host chrome colors resolved from seed.
type ModalHostResolved struct {
	PanelBg theme.Color
	Mask    theme.Color
	Title   theme.Color
	Content theme.Color
	Focus   scope.FocusRing
}

// ResolveModalHost resolves panel/mask/text colors (props > ctx theme > seed).
func ResolveModalHost(seed theme.Tokens) ModalHostResolved {
	panel := seed.ColorBgElevated
	if panel.A <= 0 {
		panel = seed.ColorBgContainer
	}
	return ModalHostResolved{
		PanelBg: panel,
		Mask:    seed.ColorBgMask,
		Title:   seed.ColorTextHeading,
		Content: seed.ColorText,
		Focus:   scope.ResolveFocusRing(seed),
	}
}

// ModalChrome is the theme-resolved Modal geometry/colors
// (modal/style/index.ts prepareComponentToken + genModalStyle).
type ModalChrome struct {
	PadTop, PadRight, PadBottom, PadLeft float64
	Radius                               float64
	HeaderFontSize, HeaderLineHeight     float64
	HeaderMarginBottom                   float64
	BodyFontSize, BodyLineHeight         float64
	ParagraphMargin                      float64
	FooterMarginTop                      float64
	ButtonHeight, ButtonPadH             float64
	ButtonRadius, ButtonGap, ButtonFontSize float64
	CloseSize, CloseInset, CloseIconSize float64

	PanelBg, Mask, Title, Content, Icon theme.Color
	ButtonBg, ButtonBorder, ButtonText   theme.Color
	OkBg, OkBorder, OkText               theme.Color
}

// ResolveModalChrome maps the official token chain onto Modal geometry:
//
//	contentPadding = paddingMD paddingContentHorizontalLG
//	headerMarginBottom = marginXS; footerMarginTop = marginSM
//	close top/inset = (heading5 line - controlHeight) / 2
//	footer button paddingInline = paddingContentHorizontal - lineWidth
func ResolveModalChrome(seed theme.Tokens) ModalChrome {
	headerLine := seed.LineHeightHeading5 * seed.FontSizeHeading5
	closeInset := (headerLine + 2*seed.Padding - seed.ControlHeight) / 2
	return ModalChrome{
		PadTop:              seed.PaddingMD,
		PadRight:            seed.PaddingContentHorizontalLG,
		PadBottom:           seed.PaddingMD,
		PadLeft:             seed.PaddingContentHorizontalLG,
		Radius:              seed.RadiusLG,
		HeaderFontSize:      seed.FontSizeHeading5,
		HeaderLineHeight:    headerLine,
		HeaderMarginBottom:  seed.MarginXS,
		BodyFontSize:        seed.FontSize,
		BodyLineHeight:      seed.LineHeight * seed.FontSize,
		ParagraphMargin:     seed.FontSize,
		FooterMarginTop:     seed.MarginSM,
		ButtonHeight:        seed.ControlHeight,
		ButtonPadH:          seed.PaddingContentHorizontal - seed.LineWidth,
		ButtonRadius:        seed.Radius,
		ButtonGap:           seed.MarginXS,
		ButtonFontSize:      seed.FontSize,
		CloseSize:           seed.ControlHeight,
		CloseInset:          closeInset,
		CloseIconSize:       seed.FontSizeHeading5,
		PanelBg:             seed.ColorBgElevated,
		Mask:                seed.ColorBgMask,
		Title:               seed.ColorTextHeading,
		Content:             seed.ColorText,
		Icon:                seed.ColorTextTertiary,
		ButtonBg:            seed.ColorBgContainer,
		ButtonBorder:        seed.ColorBorder,
		ButtonText:          seed.ColorText,
		OkBg:                seed.ColorPrimary,
		OkBorder:            seed.ColorPrimary,
		OkText:              seed.ColorTextLightSolid,
	}
}

// ModalHostOkBg resolves the OK button fill with disabled-first lookup.
func ModalHostOkBg(seed theme.Tokens, st scope.WidgetState) theme.Color {
	r := scope.DisabledFirstResolver[theme.Color]{
		Disabled: seed.ColorBgContainerDisabled,
		Rest: scope.StateResolverFunc[theme.Color](func(s scope.WidgetState) theme.Color {
			if s.Has(scope.StatePressed) {
				return seed.ColorPrimaryActive
			}
			if s.Has(scope.StateHover) {
				return seed.ColorPrimaryHover
			}
			return seed.ColorPrimary
		}),
	}
	return r.Resolve(st)
}
