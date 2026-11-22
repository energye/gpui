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
	"math"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestResolveResult_StatusIcons(t *testing.T) {
	seed := theme.DefaultTokens()
	cases := []struct {
		status, icon string
		color        theme.Color
	}{
		{ResultStatusSuccess, "check-circle", seed.ColorSuccess},
		{ResultStatusError, "close-circle", seed.ColorError},
		{ResultStatusInfo, "exclamation-circle", seed.ColorInfo},
		{ResultStatusWarning, "exclamation-circle", seed.ColorWarning},
	}
	for _, c := range cases {
		r := ResolveResult(seed, ResultProps{Status: c.status})
		if r.Kind != "icon" || r.IconName != c.icon || r.IconColor != c.color {
			t.Fatalf("%s: kind=%s icon=%s", c.status, r.Kind, r.IconName)
		}
	}
	// 默认缺省 status = info。
	r := ResolveResult(seed, ResultProps{})
	if r.Status != ResultStatusInfo {
		t.Fatalf("default status = %q", r.Status)
	}
}

func TestResolveResult_Geometry(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveResult(seed, ResultProps{Status: ResultStatusSuccess})
	// iconFontSize = fontSizeHeading3×3。
	if r.IconFontSize != seed.FontSizeHeading3*3 {
		t.Fatalf("iconFontSize = %v", r.IconFontSize)
	}
	// titleFontSize = fontSizeHeading3=24；lineHeight = heights[4] = 32/24。
	if r.TitleFontSize != seed.FontSizeHeading3 {
		t.Fatalf("titleFontSize = %v", r.TitleFontSize)
	}
	if math.Abs(r.TitleLineHeight-(seed.FontSizeHeading3+8)/seed.FontSizeHeading3) > 1e-9 {
		t.Fatalf("titleLineHeight = %v", r.TitleLineHeight)
	}
	// root padding paddingLG×2 / paddingXL；body padding 24/40 + colorFillAlter。
	if r.RootPadV != seed.PaddingLG*2 || r.RootPadH != seed.PaddingXL {
		t.Fatalf("root padding = %v/%v", r.RootPadV, r.RootPadH)
	}
	if r.BodyPadH != seed.Padding*2.5 || r.BodyBg != seed.ColorFillAlter {
		t.Fatalf("body = %v/%v", r.BodyPadH, r.BodyBg)
	}
	if r.ExtraMarginTop != seed.PaddingLG || r.ExtraItemGap != seed.PaddingXS {
		t.Fatalf("extra = %v/%v", r.ExtraMarginTop, r.ExtraItemGap)
	}
}

func TestResolveResult_Illustrations(t *testing.T) {
	seed := theme.DefaultTokens()
	for _, c := range []struct {
		status   string
		sw, sh   float64
	}{
		{ResultStatus404, resultNoFoundW, resultNoFoundH},
		{ResultStatus500, resultServerErrorW, resultServerErrorH},
		{ResultStatus403, resultUnauthorizedW, resultUnauthorizedH},
	} {
		r := ResolveResult(seed, ResultProps{Status: c.status})
		if r.Kind != "image" {
			t.Fatalf("%s kind = %s", c.status, r.Kind)
		}
		// 252×294 → 250 宽等比内缩（250/252=0.992…）。
		wantW := 250.0
		wantH := c.sh * 250.0 / c.sw
		if math.Abs(r.ImageW-wantW) > 0.01 || math.Abs(r.ImageH-wantH) > 0.01 {
			t.Fatalf("%s fit = %v×%v want %v×%v", c.status, r.ImageW, r.ImageH, wantW, wantH)
		}
	}
	if len(resultNoFound) < 50 || len(resultServerError) < 50 || len(resultUnauthorized) < 50 {
		t.Fatalf("illustration glyph sets truncated: %d/%d/%d",
			len(resultNoFound), len(resultServerError), len(resultUnauthorized))
	}
}

func TestResolveResult_Overrides(t *testing.T) {
	seed := theme.DefaultTokens()
	custom := theme.Hex("#1890ff")
	r := ResolveResult(seed, ResultProps{
		Status: ResultStatusSuccess,
		Icon:   "smile",
		Styles: ResultStyles{IconColor: &custom},
	})
	if r.IconName != "smile" || r.IconColor != custom {
		t.Fatalf("override: icon=%s color=%v", r.IconName, r.IconColor)
	}
	r = ResolveResult(seed, ResultProps{Status: ResultStatus404, Icon: "smile"})
	if r.Kind != "icon" || r.IconName != "smile" {
		t.Fatalf("icon override on image status: kind=%s", r.Kind)
	}
}
