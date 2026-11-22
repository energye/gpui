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

// ResolvedEmpty is the theme-resolved Empty face（官方 empty/style/index.ts）.
type ResolvedEmpty struct {
	Variant           string // default | normal（simple 图触发 root -normal）
	ImgW, ImgH        float64 // viewBox 等比：100 高→121.05 宽 / 40→62.44
	MarginBlock       float64 // root 上下外距：0 默认 / normal=marginXL 40
	MarginInline      float64 // root 左右外距：marginXS 8
	ImageMarginBottom float64 // marginXS 8
	DescColor         theme.Color
	DescText          string // locale Empty.description（显式无描述时为空）
	HasDescription    bool
	FooterMarginTop   float64 // margin 16 / styles 覆盖
	ImgOpacity        float64 // seed OpacityImage
}

// ResolveEmpty merges props > theme seed（lang 选 locale 文案表）.
func ResolveEmpty(seed theme.Tokens, p EmptyProps, lang string) ResolvedEmpty {
	r := ResolvedEmpty{
		Variant:           "default",
		MarginInline:      seed.MarginXS,
		ImageMarginBottom: seed.MarginXS,
		DescColor:         seed.ColorTextDescription,
		FooterMarginTop:   seed.Margin,
		ImgOpacity:        seed.OpacityImage,
	}
	switch p.Image {
	case EmptyImageSimple:
		// PRESENTED_IMAGE_SIMPLE → root -normal：marginBlock marginXL、图高 MD。
		r.Variant = "normal"
		r.ImgH = seed.ControlHeightLG           // emptyImgHeightMD = controlHeightLG = 40
		r.ImgW = 64.0 / 41.0 * r.ImgH           // viewBox 64×41 等比
		r.MarginBlock = seed.MarginXL           // 40
	default:
		r.ImgH = seed.ControlHeightLG * 2.5     // emptyImgHeight = controlHeightLG×2.5 = 100
		r.ImgW = 184.0 / 152.0 * r.ImgH         // viewBox 184×152 等比
	}
	if p.Styles.ImageHeight != nil && *p.Styles.ImageHeight > 0 {
		ratio := *p.Styles.ImageHeight / r.ImgH
		r.ImgH = *p.Styles.ImageHeight
		r.ImgW *= ratio
	}
	if p.DescriptionSet {
		// 官方 description={false}：描述区整个 absent。
	} else if p.Description != "" {
		r.DescText = p.Description
		r.HasDescription = true
	} else {
		r.DescText = LocaleText(lang, "Empty.description")
		r.HasDescription = true
	}
	if p.Styles.DescriptionColor != nil {
		r.DescColor = *p.Styles.DescriptionColor
	}
	if p.Styles.FooterMarginTop != nil {
		r.FooterMarginTop = *p.Styles.FooterMarginTop
	}
	return r
}
