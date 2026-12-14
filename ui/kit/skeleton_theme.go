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

// ResolvedSkeleton is the theme-resolved Skeleton face（官方
// skeleton/style/index.ts prepareComponentToken + genBaseStyle verbatim）.
type ResolvedSkeleton struct {
	GradientFrom    theme.Color // colorFillContent
	GradientTo      theme.Color // colorFill
	TitleHeight     float64     // controlHeight/2=16
	BlockRadius     float64     // borderRadiusSM（round→borderRadius）
	ParaMarginTop   float64     // marginLG+marginXXS=28（avatar 面）
	TitleGapSM      float64     // controlHeightSM=24（title+paragraph 非 avatar）
	ParaLiHeight    float64     // controlHeight/2=16
	ParaRowGap      float64     // controlHeightXS=16
	AvatarSize      float64     // controlHeightLG=40（官方 avatar 默认 size=large）
	AvatarSquare    bool        // 官方 getAvatarBasicProps：hasTitle&&!hasParagraph → square
	TitleWidthPct   float64     // 官方 defaults：avatar+para=50 / para only=38 / 0=auto(100%)
	ParaRows        int         // 官方 defaults：no avatar+title=3 / else=2
	ParaLastPct     float64     // 末行 61%（rows≥3 或 !avatar||!title）/ 0=100%
	ParaWidths      []string    // 官方 paragraph.width 数组（逐行覆盖）
	HasAvatar       bool
	HasTitle        bool
	HasParagraph    bool
	TitleWidthFixed float64 // >0 = 官方 title width 显式 px
}

// ResolveSkeleton merges props > theme seed（官方 Skeleton.tsx
// getAvatarBasicProps/getTitleBasicProps/getParagraphBasicProps verbatim）.
func ResolveSkeleton(seed theme.Tokens, p SkeletonProps) ResolvedSkeleton {
	r := ResolvedSkeleton{
		GradientFrom:  seed.ColorFillContent,
		GradientTo:    seed.ColorFill,
		TitleHeight:   seed.ControlHeight / 2,
		BlockRadius:   seed.RadiusSM,
		ParaMarginTop: seed.MarginLG + seed.MarginXXS,
		TitleGapSM:    seed.ControlHeightSM,
		ParaLiHeight:  seed.ControlHeight / 2,
		ParaRowGap:    seed.ControlHeightXS,
		AvatarSize:    seed.ControlHeightLG,
		HasAvatar:     p.Avatar,
	}
	hasTitle := true
	if p.TitleSet {
		hasTitle = p.Title
	}
	hasPara := true
	if p.ParagraphSet {
		hasPara = p.Paragraph
	}
	r.HasTitle, r.HasParagraph = hasTitle, hasPara
	r.ParaWidths = append([]string{}, p.ParagraphWidths...)
	// 官方 defaults。
	if p.Avatar {
		if hasTitle && !hasPara {
			r.TitleWidthPct = 0 // square avatar 无 title 宽
		} else if hasPara {
			r.TitleWidthPct = 50
		}
	} else if hasPara {
		r.TitleWidthPct = 38
	}
	// 官方 avatar 形状：hasTitle && !hasParagraph → square，否则 circle。
	r.AvatarSquare = hasTitle && !hasPara
	// 官方 rows：no avatar+title=3 / else=2。
	if !p.Avatar && hasTitle {
		r.ParaRows = skeletonRowsWithoutAvatar
	} else {
		r.ParaRows = skeletonRowsWithAvatar
	}
	if p.ParagraphRowsSet && p.ParagraphRows > 0 {
		r.ParaRows = p.ParagraphRows
	}
	// 官方末行 61%：CSS li:last-child:not(:first):not(:nth-child(2))（rows≥3）
	// 或 inline width=61%（!avatar || !title）。
	if !p.Avatar || !hasTitle || r.ParaRows >= 3 {
		r.ParaLastPct = 61
	}
	if p.TitleWidthPct > 0 {
		r.TitleWidthPct = p.TitleWidthPct
	}
	if p.Round {
		r.BlockRadius = seed.Radius // 官方 &-round → borderRadius(6)，非 borderRadiusLG
	}
	if p.Styles.Bg != nil {
		r.GradientFrom = *p.Styles.Bg
	}
	r.GradientFrom = theme.ComponentTokenColor(seed, "Skeleton", "gradientFromColor", r.GradientFrom)
	r.GradientTo = theme.ComponentTokenColor(seed, "Skeleton", "gradientToColor", r.GradientTo)
	r.TitleHeight = theme.ComponentTokenNumber(seed, "Skeleton", "titleHeight", r.TitleHeight)
	r.BlockRadius = theme.ComponentTokenNumber(seed, "Skeleton", "blockRadius", r.BlockRadius)
	r.ParaMarginTop = theme.ComponentTokenNumber(seed, "Skeleton", "paragraphMarginTop", r.ParaMarginTop)
	r.ParaLiHeight = theme.ComponentTokenNumber(seed, "Skeleton", "paragraphLiHeight", r.ParaLiHeight)
	return r
}
