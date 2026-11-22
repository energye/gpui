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

func TestResolveEmpty_Default(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveEmpty(seed, EmptyProps{}, "zh-CN")
	if r.Variant != "default" {
		t.Fatalf("variant = %q", r.Variant)
	}
	// emptyImgHeight = controlHeightLG×2.5 = 100；宽按 viewBox 184×152 等比。
	if math.Abs(r.ImgH-100) > 0.01 || math.Abs(r.ImgW-184.0/152.0*100) > 0.01 {
		t.Fatalf("img size = %v×%v", r.ImgW, r.ImgH)
	}
	if r.MarginBlock != 0 || r.MarginInline != seed.MarginXS {
		t.Fatalf("margins = %v/%v", r.MarginBlock, r.MarginInline)
	}
	if r.ImageMarginBottom != seed.MarginXS || r.FooterMarginTop != seed.Margin {
		t.Fatalf("spacings = %v/%v", r.ImageMarginBottom, r.FooterMarginTop)
	}
	if r.ImgOpacity != 1 {
		t.Fatalf("imgOpacity = %v", r.ImgOpacity)
	}
	if !r.HasDescription || r.DescText != "暂无数据" {
		t.Fatalf("desc = %q set=%v", r.DescText, r.HasDescription)
	}
	if r.DescColor != seed.ColorTextDescription {
		t.Fatalf("descColor mismatch")
	}
}

func TestResolveEmpty_Simple(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveEmpty(seed, EmptyProps{Image: EmptyImageSimple}, "zh-CN")
	if r.Variant != "normal" {
		t.Fatalf("variant = %q", r.Variant)
	}
	// emptyImgHeightMD = controlHeightLG = 40；宽按 viewBox 64×41 等比。
	if math.Abs(r.ImgH-40) > 0.01 || math.Abs(r.ImgW-64.0/41.0*40) > 0.01 {
		t.Fatalf("img size = %v×%v", r.ImgW, r.ImgH)
	}
	if r.MarginBlock != seed.MarginXL {
		t.Fatalf("normal marginBlock = %v want marginXL %v", r.MarginBlock, seed.MarginXL)
	}
}

func TestResolveEmpty_DescriptionFaces(t *testing.T) {
	seed := theme.DefaultTokens()
	// description={false}：描述区整个 absent。
	r := ResolveEmpty(seed, EmptyProps{DescriptionSet: true}, "zh-CN")
	if r.HasDescription || r.DescText != "" {
		t.Fatalf("absent face violated: set=%v text=%q", r.HasDescription, r.DescText)
	}
	// 显式描述覆盖 locale。
	r = ResolveEmpty(seed, EmptyProps{Description: "自定义"}, "zh-CN")
	if !r.HasDescription || r.DescText != "自定义" {
		t.Fatalf("custom desc = %q", r.DescText)
	}
	// en-US locale 默认。
	r = ResolveEmpty(seed, EmptyProps{}, "en-US")
	if r.DescText != "No data" {
		t.Fatalf("en desc = %q", r.DescText)
	}
}

func TestResolveEmpty_Styles(t *testing.T) {
	seed := theme.DefaultTokens()
	h := 60.0
	rad := 8.0
	bg := theme.Hex("#f5f5f5")
	dc := theme.Hex("#1890ff")
	fm := 24.0
	r := ResolveEmpty(seed, EmptyProps{
		Styles: EmptyStyles{
			ImageHeight:      &h,
			RootRadius:       &rad,
			RootBg:           &bg,
			DescriptionColor: &dc,
			FooterMarginTop:  &fm,
		},
	}, "zh-CN")
	if math.Abs(r.ImgH-60) > 0.01 {
		t.Fatalf("imgH override = %v", r.ImgH)
	}
	// 宽随高同比例缩：121.05×0.6 = 72.63。
	if math.Abs(r.ImgW-184.0/152.0*60) > 0.01 {
		t.Fatalf("imgW ratio = %v", r.ImgW)
	}
	if r.FooterMarginTop != 24 || r.DescColor != dc {
		t.Fatalf("styles override broken: footer=%v desc=%v", r.FooterMarginTop, r.DescColor)
	}
}
