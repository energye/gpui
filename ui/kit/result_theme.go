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

// ResolvedResult is the theme-resolved Result face（官方 result/style/index.ts）.
type ResolvedResult struct {
	Status     string
	Kind       string // icon | image（404/500/403 插画态）
	IconName   string // filled 图标名（kit Icon 消费）
	IconColor  theme.Color
	TitleColor theme.Color
	BodyBg     theme.Color // colorFillAlter

	TitleFontSize    float64 // fontSizeHeading3
	TitleLineHeight  float64 // lineHeightHeading3（genFontSizes heights[4]）
	SubTitleFontSize float64 // fontSize
	IconFontSize     float64 // fontSizeHeading3×3=72

	RootPadV, RootPadH float64 // paddingLG×2=32 / paddingXL=48
	IconMarginBottom   float64 // paddingLG=24
	TitleMarginBlock   float64 // marginXS=8
	BodyMarginTop      float64 // paddingLG=24
	BodyPadV, BodyPadH float64 // paddingLG=24 / padding×2.5=40
	ExtraMarginTop     float64 // extraMargin `paddingLG 0 0 0`=24
	ExtraItemGap       float64 // paddingXS=8（extra 子项间距）

	ImageW, ImageH float64 // 插画等比绘制面（官方 image token 250×295 内缩）
	HasTitle       bool
	HasSubTitle    bool
}

// ResolveResult merges props > theme seed.
func ResolveResult(seed theme.Tokens, p ResultProps) ResolvedResult {
	r := ResolvedResult{
		Status:     p.Status,
		Kind:       "icon",
		TitleColor: seed.ColorTextHeading,
		BodyBg:     seed.ColorFillAlter,

		TitleFontSize:    seed.FontSizeHeading3,
		TitleLineHeight:  seed.LineHeightHeading3,
		SubTitleFontSize: seed.FontSize,
		IconFontSize:     seed.FontSizeHeading3 * 3,

		RootPadV:         seed.PaddingLG * 2,
		RootPadH:         seed.PaddingXL,
		IconMarginBottom: seed.PaddingLG,
		TitleMarginBlock: seed.MarginXS,
		BodyMarginTop:    seed.PaddingLG,
		BodyPadV:         seed.PaddingLG,
		BodyPadH:         seed.Padding * 2.5,
		ExtraMarginTop:   seed.PaddingLG,
		ExtraItemGap:     seed.PaddingXS,
	}
	switch p.Status {
	case ResultStatusSuccess:
		r.IconName, r.IconColor = "check-circle", seed.ColorSuccess
	case ResultStatusError:
		r.IconName, r.IconColor = "close-circle", seed.ColorError
	case ResultStatusInfo:
		r.IconName, r.IconColor = "exclamation-circle", seed.ColorInfo
	case ResultStatusWarning:
		r.IconName, r.IconColor = "exclamation-circle", seed.ColorWarning
	case ResultStatus404:
		r.Kind = "image"
		r.ImageW, r.ImageH = resultImageFit(seed, resultNoFoundW, resultNoFoundH)
	case ResultStatus500:
		r.Kind = "image"
		r.ImageW, r.ImageH = resultImageFit(seed, resultServerErrorW, resultServerErrorH)
	case ResultStatus403:
		r.Kind = "image"
		r.ImageW, r.ImageH = resultImageFit(seed, resultUnauthorizedW, resultUnauthorizedH)
	default:
		r.Status, r.IconName, r.IconColor = ResultStatusInfo, "exclamation-circle", seed.ColorInfo
	}
	if p.Icon != "" {
		r.IconName = p.Icon
		r.Kind = "icon"
	}
	if p.Styles.IconColor != nil {
		r.IconColor = *p.Styles.IconColor
	}
	if p.Styles.TitleFontSize != nil {
		r.TitleFontSize = *p.Styles.TitleFontSize
	}
	if p.Styles.SubTitleFontSize != nil {
		r.SubTitleFontSize = *p.Styles.SubTitleFontSize
	}
	if p.Styles.IconFontSize != nil {
		r.IconFontSize = *p.Styles.IconFontSize
	}
	if p.Styles.ExtraMarginTop != nil {
		r.ExtraMarginTop = *p.Styles.ExtraMarginTop
	}
	r.HasTitle = p.Title != ""
	r.HasSubTitle = p.SubTitle != ""
	return r
}

// resultImageFit fits one illustration into the official image box（250×295：
// svg maxWidth/height 100% margin auto → 等比内缩）.
func resultImageFit(seed theme.Tokens, srcW, srcH float64) (float64, float64) {
	const boxW, boxH = 250.0, 295.0
	scale := boxW / srcW
	if boxH/srcH < scale {
		scale = boxH / srcH
	}
	return srcW * scale, srcH * scale
}
