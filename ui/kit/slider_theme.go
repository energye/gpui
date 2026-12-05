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
	"sort"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedSlider is the theme-resolved Slider face（官方
// slider/style/index.ts prepareComponentToken verbatim）.
type ResolvedSlider struct {
	// HandleSize=controlHeightLG/4=10；hover 16（handleSizeHover=
	// controlHeightSM/2）；RailSize=4（官方 Fixed）；DotSize=8.
	HandleSize      float64
	HandleSizeHover float64
	// HandleLineWidth / HandleLineWidthHover 官方 hover/focus 边框 2→2.5。
	HandleLineWidth      float64
	HandleLineWidthHover float64
	// HandleOutlineHover 官方 hover/focus outline 6px solid handleActiveOutlineColor
	// （colorPrimary alpha .2）。
	HandleOutlineHover theme.Color
	RailSize            float64
	DotSize         float64
	// RootH=12（官方 horizontal slider root：rail 4+上下各 4）.
	RootH float64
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
	Reverse         bool
	// marks：标签 colorTextDescription/active colorText，fontSize 14；
	// 标签与轨道间距 4（官方 mark 定位 + 读数近似）。
	MarkTextColor       theme.Color
	MarkTextActiveColor theme.Color
	MarkFontSize        float64
	MarkGap             float64
	// tooltip 气泡（复用官方 Tooltip 面：colorBgSpotlight 底 / colorTextLightSolid
	// 字 / 圆角 6 / 内距 8·4 / 字号 14）.
	TipBg     theme.Color
	TipFg     theme.Color
	TipRadius float64
	TipPadH   float64
	TipPadV   float64
	TipFont   float64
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
		HandleOutlineHover:  withAlpha(seed.ColorPrimary, 0.2),
		RailBg:              seed.ColorFillTertiary,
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
		Reverse:              p.Reverse,
		MarkTextColor:        seed.ColorTextDescription,
		MarkTextActiveColor:  seed.ColorText,
		MarkFontSize:         seed.FontSize,
		MarkGap:              4,
	}
	// tooltip 气泡复用官方 Tooltip 面（同一 token 解析，避免第二份配色）。
	tt := ResolveTooltip(seed, TooltipProps{})
	r.TipBg, r.TipFg = tt.Bg, tt.Fg
	r.TipRadius, r.TipPadH, r.TipPadV, r.TipFont = tt.Radius, tt.PadH, tt.PadV, tt.FontSize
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

// withAlpha returns a color with a multiplied alpha channel.
func withAlpha(c theme.Color, alpha float64) theme.Color {
	c.A *= alpha
	return c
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

// SliderRangeValues resolves the initial range values from props（受控读
// RangeValue；非受控读 DefaultRangeValue；缺省 [min,max]；N 元升序钳制——
// editable 可多于两个 handle）。
func SliderRangeValues(p SliderProps) []float64 {
	min, max := SliderRange(p)
	var raw []float64
	if p.RangeValueSet {
		raw = p.RangeValue
	} else {
		raw = p.DefaultRangeValue
	}
	clamp := func(v float64) float64 {
		if v < min {
			return min
		}
		if v > max {
			return max
		}
		return v
	}
	if len(raw) == 0 {
		return []float64{min, max}
	}
	out := make([]float64, len(raw))
	for i, v := range raw {
		out[i] = clamp(v)
	}
	sort.Float64s(out)
	return out
}

// SliderMarkValues returns the mark keys in ascending order（官方 marks
// 键顺序渲染）。
func SliderMarkValues(marks map[float64]string) []float64 {
	if len(marks) == 0 {
		return nil
	}
	out := make([]float64, 0, len(marks))
	for k := range marks {
		out = append(out, k)
	}
	sort.Float64s(out)
	return out
}

// SliderSnapToMarks 吸附到最近的 mark 键（官方 step=null + marks：可选值仅
// marks/min/max）。
func SliderSnapToMarks(v float64, marks []float64, min, max float64) float64 {
	if len(marks) == 0 {
		if v < min {
			return min
		}
		if v > max {
			return max
		}
		return v
	}
	best, bestD := marks[0], math.Abs(v-marks[0])
	for _, m := range marks[1:] {
		if d := math.Abs(v - m); d < bestD {
			best, bestD = m, d
		}
	}
	if math.Abs(v-min) < bestD {
		best = min
	}
	if math.Abs(v-max) < math.Abs(v-best) {
		best = max
	}
	return best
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
