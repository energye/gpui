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

// ResolvedSlider is the theme-resolved Slider face（官方
// slider/style/index.ts prepareComponentToken verbatim）.
type ResolvedSlider struct {
	// HandleSize=controlHeightLG/4=10；hover 16（handleSizeHover=
	// controlHeightSM/2）；RailSize=4（官方 Fixed）；DotSize=8.
	HandleSize      float64
	HandleSizeHover float64
	RailSize        float64
	DotSize         float64
	// RootH=12（官方 horizontal slider root：rail 4+上下各 4）.
	RootH float64
	// HandleLineWidth=2（lineWidth+1）；hover 2.5（+1.5）.
	HandleLineWidth      float64
	HandleLineWidthHover float64
	// railBg=colorFillTertiary/hover colorFillSecondary；
	// trackBg=colorPrimaryBorder/hover colorPrimaryBorderHover；
	// handle 边框=trackBg（active colorPrimary）；
	// disabled：handle=colorTextDisabled onBackground container 实色化、
	// track=containerDisabled；dots 边框 colorBorderSecondary/active
	// colorPrimaryBorder.
	RailBg          theme.Color
	RailBgHover     theme.Color
	TrackBg         theme.Color
	TrackBgHover    theme.Color
	HandleColor     theme.Color
	HandleActiveCol theme.Color
	HandleDisabledC theme.Color
	TrackBgDisabled theme.Color
	DotBorderColor  theme.Color
	DotActiveBorder theme.Color
	Width           float64
}

// ResolveSlider merges props > theme seed（官方值源；FastColor onBackground
// 实色化 disabled handle）.
func ResolveSlider(seed theme.Tokens, p SliderProps) ResolvedSlider {
	r := ResolvedSlider{
		HandleSize:           seed.ControlHeightLG / 4,
		HandleSizeHover:      seed.ControlHeightSM / 2,
		RailSize:             4,
		DotSize:              8,
		RootH:                12,
		HandleLineWidth:      seed.LineWidth + 1,
		HandleLineWidthHover: seed.LineWidth + 1.5,
		RailBg:               seed.ColorFillTertiary,
		RailBgHover:          seed.ColorFillSecondary,
		TrackBg:              seed.ColorPrimaryBorder,
		TrackBgHover:         seed.ColorPrimaryBorderHover,
		HandleColor:          seed.ColorPrimaryBorder,
		HandleActiveCol:      seed.ColorPrimary,
		HandleDisabledC:      colorTextDisabledOnBackground(seed),
		TrackBgDisabled:      seed.ColorBgContainerDisabled,
		DotBorderColor:       seed.ColorBorderSecondary,
		DotActiveBorder:      seed.ColorPrimaryBorder,
		Width:                p.Width,
	}
	// 官方默认 min 0/max 100（props 零值 Max 归一化——字面量构造时未设
	// Max 的窗口/facts 与 DefaultSliderProps 同语义）。
	if p.Max == 0 {
		p.Max = 100
	}
	if p.Styles.TrackColor != nil {
		r.TrackBg = *p.Styles.TrackColor
	}
	if p.Styles.HandleColor != nil {
		r.HandleColor = *p.Styles.HandleColor
	}
	return r
}

// SliderRange 归一化 min/max（官方默认 min 0/max 100——props 零值 Max 与
// DefaultSliderProps 同语义；instance/facts 调用点统一走此处）.
func SliderRange(p SliderProps) (float64, float64) {
	max := p.Max
	if max == 0 {
		max = 100
	}
	return p.Min, max
}

// colorTextDisabledOnBackground 实色化（官方 FastColor onBackground：
// disabled handle 灰字实色化到 container 底上）.
func colorTextDisabledOnBackground(seed theme.Tokens) theme.Color {
	bg := seed.ColorBgContainer
	fg := seed.ColorTextDisabled
	a := fg.A
	return theme.Color{
		R: fg.R*a + bg.R*(1-a),
		G: fg.G*a + bg.G*(1-a),
		B: fg.B*a + bg.B*(1-a),
		A: 1,
	}
}

// SliderSnap 把轨道局部 x 吸附到 step 值（官方 rc-slider 语义：handle 中心
// 对位——x 相对 [handle/2, w-handle/2] 映射 [min,max] 再 step 取整）.
func (r ResolvedSlider) SliderSnap(x float64, min, max, step float64) float64 {
	w := r.Width - r.HandleSize
	usable := x - r.HandleSize/2
	if usable < 0 {
		usable = 0
	}
	if usable > w {
		usable = w
	}
	if w <= 0 {
		return min
	}
	frac := usable / w
	v := min + frac*(max-min)
	if step > 0 {
		steps := (v - min) / step
		v = min + float64(int(steps+0.5))*step
	}
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v
}

// SliderHandleX 反算 handle 中心 x（paint 摆位）.
func (r ResolvedSlider) SliderHandleX(v, min, max float64) float64 {
	if max <= min {
		return 0
	}
	frac := (v - min) / (max - min)
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	return frac * (r.Width - r.HandleSize)
}
