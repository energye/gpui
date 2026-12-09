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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// ResolvedSwitch is the theme-resolved Switch face（官方
// switch/style/index.ts prepareComponentToken + genSwitchStyle verbatim）.
type ResolvedSwitch struct {
	// TrackHeight=fontSize*lineHeight；TrackHeightSM=controlHeight/2.
	TrackHeight   float64
	TrackHeightSM float64
	// TrackMinWidth=handleSize*2+padding*4；SM=handleSizeSM*2+padding*2.
	TrackMinWidth   float64
	TrackMinWidthSM float64
	// TrackPadding 固定 2（官方 Fixed value）.
	TrackPadding float64
	// HandleSize=height-padding*2；SM 同式.
	HandleSize   float64
	HandleSizeSM float64
	// InnerMinMargin=handleSize/2（把手侧）；InnerMaxMargin=handleSize+
	// padding*3（对侧）——checked/unchecked 两态互换起止.
	InnerMinMargin   float64
	InnerMaxMargin   float64
	InnerMinMarginSM float64
	InnerMaxMarginSM float64
	// 活动档几何（small 时取 SM 值，render/facts 直接消费）.
	Height    float64
	MinWidth  float64
	Handle    float64
	MinMargin float64
	MaxMargin float64
	Small     bool
	// PressShift is the official :active inner micro-shift: default
	// trackPadding*2 (4), small marginXXS/2 (2).
	PressShift float64
	// 五态底色：未选 quaternary/悬停 tertiary；已选 primary/悬停 primaryHover.
	TrackBg             theme.Color
	TrackBgHover        theme.Color
	TrackBgChecked      theme.Color
	TrackBgCheckedHover theme.Color
	// 文字：colorTextLightSolid 白字，fontSizeSM；行盒=trackHeight（官方根
	// lineHeight: unit(trackHeight) 继承，墨迹骑线居中）.
	TextColor    theme.Color
	TextFontSize float64
	// 把手：colorWhite 圆 + handleShadow 0 2px 4px rgba(0,35,11,.2).
	HandleBg     theme.Color
	HandleShadow theme.Color
	// loading 面：图标 medium=根字号继承（官方 .anticon 无 fontSize 覆盖，
	// DOM 读数 14px 实证）/small=switchLoadingIconSize=fontSizeIcon*0.75=9；
	// 色 rgba(0,0,0,opacityLoading)，checked 转色 colorPrimary.
	LoadingIconSize         float64
	LoadingIconColor        theme.Color
	LoadingIconColorChecked theme.Color
	// 整体 muted 不透明度（官方 opacity: switchDisabledOpacity=opacityLoading）.
	DisabledOpacity float64
}

// ResolveSwitch merges props > theme seed（官方 prepareComponentToken 派生
// verbatim：height=fontSize*lineHeight、padding=2 固定）.
func ResolveSwitch(seed theme.Tokens, p SwitchProps) ResolvedSwitch {
	r := ResolvedSwitch{
		TrackHeight:             seed.FontSize * seed.LineHeight,
		TrackHeightSM:           seed.ControlHeight / 2,
		TrackPadding:            2,
		TrackBg:                 seed.ColorTextQuaternary,
		TrackBgHover:            seed.ColorTextTertiary,
		TrackBgChecked:          seed.ColorPrimary,
		TrackBgCheckedHover:     seed.ColorPrimaryHover,
		TextColor:               seed.ColorTextLightSolid,
		TextFontSize:            seed.FontSizeSM,
		HandleBg:                seed.ColorWhite,
		HandleShadow:            theme.Color{R: 0, G: 0x23 / 255.0, B: 0x0b / 255.0, A: 0.2},
		LoadingIconSize:         seed.FontSize,
		LoadingIconColor:        theme.Color{R: 0, G: 0, B: 0, A: seed.OpacityLoading},
		LoadingIconColorChecked: seed.ColorPrimary,
		DisabledOpacity:         seed.OpacityLoading,
	}
	r.HandleSize = r.TrackHeight - r.TrackPadding*2
	r.HandleSizeSM = r.TrackHeightSM - r.TrackPadding*2
	r.TrackMinWidth = r.HandleSize*2 + r.TrackPadding*4
	r.TrackMinWidthSM = r.HandleSizeSM*2 + r.TrackPadding*2
	r.InnerMinMargin = r.HandleSize / 2
	r.InnerMaxMargin = r.HandleSize + r.TrackPadding*3
	r.InnerMinMarginSM = r.HandleSizeSM / 2
	r.InnerMaxMarginSM = r.HandleSizeSM + r.TrackPadding*3
	if p.Styles.TrackBg != nil {
		r.TrackBg = *p.Styles.TrackBg
	}
	r.Small = p.Size == SwitchSizeSmall
	if r.Small {
		r.Height, r.MinWidth, r.Handle = r.TrackHeightSM, r.TrackMinWidthSM, r.HandleSizeSM
		r.MinMargin, r.MaxMargin = r.InnerMinMarginSM, r.InnerMaxMarginSM
		r.LoadingIconSize = seed.FontSizeIcon * 0.75
		r.PressShift = seed.MarginXXS / 2
	} else {
		r.Height, r.MinWidth, r.Handle = r.TrackHeight, r.TrackMinWidth, r.HandleSize
		r.MinMargin, r.MaxMargin = r.InnerMinMargin, r.InnerMaxMargin
		r.PressShift = r.TrackPadding * 2
	}
	return r
}

// MeasureSwitchTrackWidth computes the track width for one face（窗/facts 与
// 实例 switchWidth 单一来源：max(minWidth, 文本行+min/max margin 收缩宽）.
func MeasureSwitchTrackWidth(seed theme.Tokens, face Face, p SwitchProps) float64 {
	r := ResolveSwitch(seed, p)
	w := r.MinWidth
	for _, row := range []struct {
		s    string
		icon string
	}{
		{p.CheckedChildren, p.CheckedIcon},
		{p.UncheckedChildren, p.UncheckedIcon},
	} {
		if row.s == "" && row.icon == "" {
			continue
		}
		tw := 0.0
		if row.s != "" {
			tw = prim.NewLabel(prim.LabelProps{
				Text:  row.s,
				Style: prim.TextStyle{FontSize: r.TextFontSize, Weight: 400, LineMult: r.Height / r.TextFontSize},
				Seed:  seed,
				Face:  face,
			}).MeasureWidth(row.s)
		}
		iw := 0.0
		if row.icon != "" {
			iw = r.TextFontSize
			if tw > 0 {
				iw += switchIconGap
			}
		}
		if need := iw + tw + r.MinMargin + r.MaxMargin; need > w {
			w = need
		}
	}
	return w
}

// switchAlpha returns the paint alpha multiplier（loading/disabled 整体
// switchDisabledOpacity；官方根 opacity 语义）.
func (r ResolvedSwitch) switchAlpha(disabled, loading bool) float64 {
	if disabled || loading {
		return r.DisabledOpacity
	}
	return 1
}

// switchTrackColor picks the live track face（hover 面仅在 enabled 生效——
// 官方 :hover:not(-disabled)；loading 走 mergedDisabled 同 muted）.
func (r ResolvedSwitch) switchTrackColor(checked, hover, disabled, loading bool) theme.Color {
	muted := disabled || loading
	if checked {
		if hover && !muted {
			return r.TrackBgCheckedHover
		}
		return r.TrackBgChecked
	}
	if hover && !muted {
		return r.TrackBgHover
	}
	return r.TrackBg
}
