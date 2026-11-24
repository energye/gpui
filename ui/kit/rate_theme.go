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
	"fmt"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedRate is the theme-resolved Rate face（官方
// rate/style/index.ts prepareComponentToken + genRateStyle verbatim）.
type ResolvedRate struct {
	// StarSize=controlHeight×0.625 三档（20/15/25）.
	StarSize float64
	// StarColor=yellow6（preset yellow ladder pal[5]）；StarBg=colorFillContent.
	StarColor theme.Color
	StarBg    theme.Color
	// 星间距 marginXS=8（官方 :not(:last-child) marginInlineEnd）.
	Gap float64
	// Character face（icon 名优先，其次文本；per-index 覆盖）.
	CharacterIcon         string
	CharacterText         string
	CharacterIconsByIndex map[int]string
	CharacterTextsByIndex map[int]string
	// Width/Height of the whole rate row.
	Width  float64
	Height float64
	Count  int
}

// ColorHex renders one Color as #rrggbb（窗/facts 不透明色序列化单一来源——
// preset ladder 色无 token 名，hex 字面量对账）.
func ColorHex(c theme.Color) string { return colorString(c) }

// ColorRGBA renders one Color as rgba(r,g,b,a)（半透明 fill 色序列化——
// hex 丢 alpha，fill 系色用 rgba 串对账）.
func ColorRGBA(c theme.Color) string {
	return fmt.Sprintf("rgba(%d,%d,%d,%g)", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), c.A)
}

// ResolveRate merges props > theme seed（官方 starSize=controlHeight*0.625）.
func ResolveRate(seed theme.Tokens, p RateProps) ResolvedRate {
	r := ResolvedRate{
		StarSize:              seed.ControlHeight * 0.625,
		Gap:                   seed.MarginXS,
		CharacterIcon:         p.CharacterIcon,
		CharacterText:         p.CharacterText,
		CharacterIconsByIndex: p.CharacterIconsByIndex,
		CharacterTextsByIndex: p.CharacterTextsByIndex,
		Count:                 p.Count,
	}
	if p.Size == RateSizeSmall {
		r.StarSize = seed.ControlHeightSM * 0.625
	} else if p.Size == RateSizeLarge {
		r.StarSize = seed.ControlHeightLG * 0.625
	}
	if r.Count <= 0 {
		r.Count = 5
	}
	// 官方默认 character = <StarFilled/>：无自定义图标/文本时用 antd star 图标，
	// 否则每枚星是一段空文本（宽 0，整行星不可见）。
	if r.CharacterIcon == "" && r.CharacterText == "" {
		r.CharacterIcon = "star"
	}
	// starColor=yellow6（preset yellow ladder pal[5]——buttonPreset 同源）。
	base := theme.Hex(theme.PresetBaseColors["yellow"])
	pal := theme.GeneratePalette(base, false)
	r.StarColor = pal[5]
	r.StarBg = seed.ColorFillContent
	if p.Styles.StarColor != nil {
		r.StarColor = *p.Styles.StarColor
	}
	if p.Styles.StarBg != nil {
		r.StarBg = *p.Styles.StarBg
	}
	r.Width = float64(r.Count)*r.StarSize + float64(r.Count-1)*r.Gap
	r.Height = r.StarSize
	return r
}

// RateStarStep returns the value for a click at local x（半区命中：AllowHalf
// 且星内左半 → 0.5 步进；整星 → +1）.
func (r ResolvedRate) RateStarStep(x float64, allowHalf bool) float64 {
	unit := r.StarSize + r.Gap
	idx := int(x / unit)
	if idx >= r.Count {
		idx = r.Count - 1
	}
	if idx < 0 {
		idx = 0
	}
	frac := x - float64(idx)*unit
	if frac > r.StarSize {
		frac = r.StarSize
	}
	if allowHalf && frac < r.StarSize/2 {
		return float64(idx) + 0.5
	}
	return float64(idx) + 1
}
