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

// QRCodeResolved carries QR chrome colors resolved from seed.
type QRCodeResolved struct {
	Module   theme.Color
	Bg       theme.Color
	RootBg   theme.Color
	Border   theme.Color
	CoverBg  theme.Color
	CoverTxt theme.Color
	Focus    scope.FocusRing
}

// ResolveQRCode resolves module/border/cover colors (official
// genQRCodeStyle + prepareComponentToken verbatim):
//   - root bg = colorWhite (bordered) / bgColor when set;
//   - border = colorSplit;
//   - cover bg = QRCodeCoverBackgroundColor = colorBgContainer @ α0.96;
//   - cover text = QRCodeTextColor = colorText;
//   - module = colorText default, explicit color wins.
// QRCodeStyles overrides win over the token values.
func ResolveQRCode(seed theme.Tokens, colorStr, bgStr string) QRCodeResolved {
	return ResolveQRCodeStyled(seed, QRCodeProps{Color: colorStr, ColorSet: colorStr != "", BgColor: bgStr, BgColorSet: bgStr != ""})
}

// ResolveQRCodeStyled is ResolveQRCode with full props (Styles overrides).
func ResolveQRCodeStyled(seed theme.Tokens, props QRCodeProps) QRCodeResolved {
	module := seed.ColorText
	if props.ColorSet {
		if c := theme.Hex(props.Color); c.A > 0 {
			module = c
		} else {
			module = theme.Hex("#000000")
		}
	}
	bg := theme.RGBA(0, 0, 0, 0)
	rootBg := seed.ColorWhite
	if props.BgColorSet {
		if c := theme.Hex(props.BgColor); c.A > 0 {
			bg = c
			rootBg = c
		}
	}
	if props.Styles.RootBg != nil {
		if c := theme.Hex(*props.Styles.RootBg); c.A > 0 {
			rootBg = c
		}
	}
	border := seed.ColorSplit
	if props.Styles.RootBorder != nil {
		if c := theme.Hex(*props.Styles.RootBorder); c.A > 0 {
			border = c
		}
	}
	cover := seed.ColorBgContainer
	cover.A = 0.96
	if props.Styles.CoverBg != nil {
		if c := theme.Hex(*props.Styles.CoverBg); c.A > 0 {
			cover = c
		}
	}
	coverTxt := seed.ColorText
	if props.Styles.CoverColor != nil {
		if c := theme.Hex(*props.Styles.CoverColor); c.A > 0 {
			coverTxt = c
		}
	}
	return QRCodeResolved{
		Module:   module,
		Bg:       bg,
		RootBg:   rootBg,
		Border:   border,
		CoverBg:  cover,
		CoverTxt: coverTxt,
		Focus:    scope.ResolveFocusRing(seed),
	}
}

// QRCodePadSize returns the bordered inner padding = paddingSM（官方 .ant-qrcode
// padding: paddingSM → default 12 / compact 8）；borderless = 0。
func QRCodePadSize(seed theme.Tokens, bordered bool) float64 {
	if bordered {
		return seed.PaddingSM
	}
	return 0
}
