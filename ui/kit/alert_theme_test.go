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
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestResolveAlert_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveAlert(seed, AlertProps{})
	if r.Type != AlertTypeInfo {
		t.Fatalf("default type = %q", r.Type)
	}
	if r.Variant != AlertVariantOutlined {
		t.Fatalf("default variant = %q", r.Variant)
	}
	// defaultPadding = paddingContentVerticalSM(sizeXS)=8 / 12 固定。
	if r.PadV != seed.SizeXS || r.PadH != 12 {
		t.Fatalf("padding = %v/%v", r.PadV, r.PadH)
	}
	// with-description：paddingMD/sizeLG + fontSizeLG + marginSM。
	rd := ResolveAlert(seed, AlertProps{Description: "d"})
	if rd.WithDescPadV != seed.PaddingMD || rd.WithDescPadH != seed.SizeLG {
		t.Fatalf("desc padding = %v/%v", rd.WithDescPadV, rd.WithDescPadH)
	}
	if rd.TitleFontSize != seed.FontSizeLG || rd.IconMarginEnd != seed.MarginSM {
		t.Fatalf("desc title/icon = %v/%v", rd.TitleFontSize, rd.IconMarginEnd)
	}
	if rd.DescIconSize != seed.FontSizeHeading3 {
		t.Fatalf("descIconSize = %v", rd.DescIconSize)
	}
}

func TestResolveAlert_TypeColors(t *testing.T) {
	seed := theme.DefaultTokens()
	cases := []struct {
		typ  string
		bg   theme.Color
		icon theme.Color
		bd   theme.Color
		name string
	}{
		{AlertTypeSuccess, seed.ColorSuccessBg, seed.ColorSuccess, seed.ColorSuccessBorder, "check-circle"},
		{AlertTypeInfo, seed.ColorInfoBg, seed.ColorInfo, seed.ColorInfoBorder, "info-circle"},
		{AlertTypeWarning, seed.ColorWarningBg, seed.ColorWarning, seed.ColorWarningBorder, "warning-circle"},
		{AlertTypeError, seed.ColorErrorBg, seed.ColorError, seed.ColorErrorBorder, "close-circle"},
	}
	for _, c := range cases {
		r := ResolveAlert(seed, AlertProps{Type: c.typ})
		if r.Bg != c.bg || r.IconColor != c.icon || r.BorderColor != c.bd || r.IconName != c.name {
			t.Fatalf("%s: face mismatch", c.typ)
		}
	}
	// filled：边框透明。
	rf := ResolveAlert(seed, AlertProps{Type: AlertTypeError, Variant: AlertVariantFilled})
	if rf.BorderColor.A != 0 {
		t.Fatalf("filled border = %v", rf.BorderColor)
	}
	// Styles 覆盖。
	bg := theme.Hex("#123456")
	r2 := ResolveAlert(seed, AlertProps{Styles: AlertStyles{Bg: &bg}})
	if r2.Bg != bg {
		t.Fatalf("bg override broken")
	}
}
