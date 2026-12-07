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

// progress_gradient.go — Progress strokeColor 渐变（官方 gradient-line 语义）与
// status=active 扫光相位（官方 antProgressLTRActive keyframes）。

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

type progressGradientStop struct {
	Pos float64
	Col theme.Color
}

// progressGradientStops normalizes the official gradient object into sorted stops.
// StringGradients: percentage keys sorted numerically; first/last colors extend to 0/100.
// From/To form: default from/to is preset blue (#1677ff), direction defaults to right.
func progressGradientStops(g *ProgressGradient) []progressGradientStop {
	if g == nil {
		return nil
	}
	if len(g.Stops) > 0 {
		stops := make([]progressGradientStop, 0, len(g.Stops)+2)
		for key, val := range g.Stops {
			pos, ok := progressPercentKey(key)
			if !ok {
				continue
			}
			stops = append(stops, progressGradientStop{Pos: pos, Col: theme.ParseCSSColor(val)})
		}
		if len(stops) == 0 {
			return nil
		}
		sort.SliceStable(stops, func(i, j int) bool { return stops[i].Pos < stops[j].Pos })
		for i := range stops {
			if stops[i].Pos < 0 {
				stops[i].Pos = 0
			} else if stops[i].Pos > 100 {
				stops[i].Pos = 100
			}
		}
		if stops[0].Pos > 0 {
			stops = append([]progressGradientStop{{Pos: 0, Col: stops[0].Col}}, stops...)
		}
		if last := stops[len(stops)-1]; last.Pos < 100 {
			stops = append(stops, progressGradientStop{Pos: 100, Col: last.Col})
		}
		return stops
	}
	from, to := g.From, g.To
	if from == "" && to == "" {
		return nil
	}
	if from == "" {
		from = "#1677ff" // presetPrimaryColors.blue
	}
	if to == "" {
		to = "#1677ff"
	}
	return []progressGradientStop{
		{Pos: 0, Col: theme.ParseCSSColor(from)},
		{Pos: 100, Col: theme.ParseCSSColor(to)},
	}
}

func progressPercentKey(key string) (float64, bool) {
	key = strings.TrimSpace(key)
	key = strings.TrimSuffix(key, "%")
	key = strings.TrimSpace(key)
	v, err := strconv.ParseFloat(key, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// progressGradientColorAt samples the gradient at pos (0..100).
func progressGradientColorAt(stops []progressGradientStop, pos float64) theme.Color {
	if len(stops) == 0 {
		return theme.Color{}
	}
	if pos <= stops[0].Pos {
		return stops[0].Col
	}
	last := stops[len(stops)-1]
	if pos >= last.Pos {
		return last.Col
	}
	for i := 1; i < len(stops); i++ {
		if pos <= stops[i].Pos {
			a, b := stops[i-1], stops[i]
			span := b.Pos - a.Pos
			if span <= 0 {
				return b.Col
			}
			return progressLerpColor(a.Col, b.Col, (pos-a.Pos)/span)
		}
	}
	return last.Col
}

func progressLerpColor(a, b theme.Color, t float64) theme.Color {
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	return theme.Color{
		R: lerp(a.R, b.R),
		G: lerp(a.G, b.G),
		B: lerp(a.B, b.B),
		A: lerp(a.A, b.A),
	}
}

// progressGradientVertical reports a vertical CSS direction ("to top"/"to bottom").
func progressGradientVertical(direction string) bool {
	d := strings.ToLower(strings.TrimSpace(direction))
	return strings.Contains(d, "top") || strings.Contains(d, "bottom") || d == "ttb" || d == "btt"
}

// progressGradientReversed reports a reverse CSS direction ("to left"/"to top").
func progressGradientReversed(direction string) bool {
	d := strings.ToLower(strings.TrimSpace(direction))
	return strings.Contains(d, "left") || d == "to top" || d == "top" || d == "btt"
}

func progressMirrorStops(stops []progressGradientStop) []progressGradientStop {
	out := make([]progressGradientStop, len(stops))
	for i, s := range stops {
		out[len(stops)-1-i] = progressGradientStop{Pos: 100 - s.Pos, Col: s.Col}
	}
	return out
}

// paintLineGradient fills the rounded track with a segmented linear gradient.
func paintLineGradient(pc *rendering.PaintContext, x, y, w, h, radius float64, stops []progressGradientStop, direction string) {
	if pc == nil || len(stops) == 0 || w <= 0 || h <= 0 {
		return
	}
	if progressGradientReversed(direction) {
		stops = progressMirrorStops(stops)
	}
	pc.PushClipRRect(x, y, w, h, radius)
	defer pc.PopClip()
	if progressGradientVertical(direction) {
		for i := 1; i < len(stops); i++ {
			a, b := stops[i-1], stops[i]
			if b.Pos <= a.Pos {
				continue
			}
			y0 := y + h*a.Pos/100
			y1 := y + h*b.Pos/100
			rendering.FillLinearGradient(pc, x, y0, w, y1-y0, x, y0, x, y1,
				a.Col.R, a.Col.G, a.Col.B, a.Col.A, b.Col.R, b.Col.G, b.Col.B, b.Col.A)
		}
		return
	}
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if b.Pos <= a.Pos {
			continue
		}
		x0 := x + w*a.Pos/100
		x1 := x + w*b.Pos/100
		rendering.FillLinearGradient(pc, x0, y, x1-x0, h, x0, y, x1, y,
			a.Col.R, a.Col.G, a.Col.B, a.Col.A, b.Col.R, b.Col.G, b.Col.B, b.Col.A)
	}
}

// paintCircleGradient strokes the filled arc with the official horizontal
// linear gradient (SVG x1=100% → x2=0%: stop 0 at the right edge, stop 100 at
// the left edge), approximated by dense arc segments.
func paintCircleGradient(pc *rendering.PaintContext, cx, cy, radius, diameter, startAngle, sweep, stroke, pct float64, stops []progressGradientStop) {
	if pc == nil || len(stops) == 0 || radius <= 0 {
		return
	}
	total := sweep * pct / 100
	if total <= 0 {
		return
	}
	n := int(math.Ceil(total / (1.5 * math.Pi / 180)))
	if n < 1 {
		n = 1
	}
	for i := 0; i < n; i++ {
		a1 := startAngle + total*float64(i)/float64(n)
		a2 := startAngle + total*float64(i+1)/float64(n)
		mid := (a1 + a2) / 2
		x := cx + radius*math.Cos(mid)
		frac := (diameter - x) / diameter * 100
		if frac < 0 {
			frac = 0
		} else if frac > 100 {
			frac = 100
		}
		col := progressGradientColorAt(stops, frac)
		rendering.StrokeArc(pc, cx, cy, radius, a1, a2+0.005, stroke, col.R, col.G, col.B, col.A)
	}
}

// progressEaseOutQuint = CSS cubic-bezier(0.23, 1, 0.32, 1)（motionEaseOutQuint）.
func progressEaseOutQuint(p float64) float64 {
	return cubicBezierY(p, 0.23, 1, 0.32, 1)
}

// progressEaseInOutCirc = Alert/track transition 同款 cubic-bezier(0.78, 0.14, 0.15, 0.86).
func progressEaseInOutCirc(p float64) float64 {
	return cubicBezierY(p, 0.78, 0.14, 0.15, 0.86)
}

// progressActiveOverlay computes the antProgressLTRActive overlay geometry.
// 0%: translateX(-100%) scaleX(0) opacity .1; 20%: same transform opacity .5;
// to: translateX(0) scaleX(1) opacity 0. Returns x offset, width, alpha.
func progressActiveOverlay(phase, fillW float64) (ox, ow, alpha float64) {
	const duration = 2.4
	if fillW <= 0 {
		return 0, 0, 0
	}
	p := math.Mod(phase, duration)
	if p < 0 {
		p += duration
	}
	t := p / duration
	if t < 0.2 {
		return 0, 0, 0
	}
	u := (t - 0.2) / 0.8
	e := progressEaseOutQuint(u)
	ow = fillW * e
	ox = -0.5 * fillW * (1 - e)
	alpha = 0.5 * (1 - e)
	return ox, ow, alpha
}
