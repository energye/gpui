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

// border_beam_theme.go — BorderBeam 几何/渐变（官方 util.ts getBorderBeamGradient
// + style/index.ts 默认渐变 verbatim：percent 由 0~100 映射到 0~70 可见段，
// 尾部保留透明过渡；默认 colorPrimary → colorPrimaryHover 70% → transparent）。

import (
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// MAX_BEAM_COLOR_STOP_PERCENT（官方 util.ts）.
const borderBeamMaxStopPercent = 70

const (
	borderBeamDefaultDuration = 6
	borderBeamDefaultSize     = 100
	borderBeamDefaultLineW    = 1
)

// BorderBeamResolved carries geometry + gradient for one BorderBeam.
type BorderBeamResolved struct {
	Duration  float64
	LineWidth float64
	Outset    float64
	Size      float64
	Radius    float64
	Stops     []rendering.BeamStop
}

// ResolveBorderBeam resolves geometry + gradient from seed + props.
func ResolveBorderBeam(seed theme.Tokens, p BorderBeamProps) BorderBeamResolved {
	r := BorderBeamResolved{
		Duration:  p.Duration,
		LineWidth: p.LineWidth,
		Outset:    borderBeamOutset(p),
		Size:      p.Size,
		Radius:    p.Radius,
	}
	if r.Duration <= 0 {
		r.Duration = borderBeamDefaultDuration
	}
	if r.LineWidth <= 0 {
		r.LineWidth = borderBeamDefaultLineW
	}
	if r.Size <= 0 {
		r.Size = borderBeamDefaultSize
	}
	r.Stops = resolveBorderBeamStops(seed, p)
	return r
}

// borderBeamOutset resolves number|string outset (px strings; negative =
// outward expansion).
func borderBeamOutset(p BorderBeamProps) float64 {
	if p.OutsetText != "" {
		if v, ok := parseBorderBeamPx(p.OutsetText); ok {
			return v
		}
	}
	return p.Outset
}

func parseBorderBeamPx(s string) (float64, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "px"))
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func mapBorderBeamPercent(pct float64) float64 {
	// percent(0~100) → 可见段 0~0.70（float 分数，供 BeamStop.Pos 使用）。
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct / 100 * (borderBeamMaxStopPercent / 100.0)
}

// resolveBorderBeamStops mirrors util.getBorderBeamGradient：
// 输入停靠点 percent(0~100) → 映射到 0~0.70 分数，补末端同色到 0.70，再接 transparent(1.0)。
func resolveBorderBeamStops(seed theme.Tokens, p BorderBeamProps) []rendering.BeamStop {
	type item struct {
		c   theme.Color
		pos float64
	}
	endPos := mapBorderBeamPercent(100) // 0.70
	var items []item
	switch {
	case len(p.Gradient) > 0:
		for _, g := range p.Gradient {
			items = append(items, item{c: theme.Hex(g.Color), pos: mapBorderBeamPercent(g.Percent)})
		}
	case p.Color != "":
		c := theme.Hex(p.Color)
		items = []item{{c, 0}, {c, endPos}}
	default:
		items = []item{
			{seed.ColorPrimary, 0},
			{seed.ColorPrimaryHover, endPos},
		}
	}
	// fillGradientEnd：末点未到 0.70 时补同色到 0.70。
	if last := items[len(items)-1]; last.pos < endPos-1e-9 {
		items = append(items, item{c: last.c, pos: endPos})
	}
	out := make([]rendering.BeamStop, 0, len(items)+1)
	for _, it := range items {
		out = append(out, rendering.BeamStop{Pos: it.pos, R: it.c.R, G: it.c.G, B: it.c.B, A: it.c.A})
	}
	// 尾部透明过渡（getLinearGradient 末尾 `, transparent` → 100%）。
	out = append(out, rendering.BeamStop{Pos: 1, A: 0})
	return out
}