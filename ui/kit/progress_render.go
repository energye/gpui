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

// progress_render.go — Progress 实例（line/circle/dashboard 进度条）。
// line：轨道 + 填充条（可选 steps 分段）+ 右侧信息文本；circle/dashboard：
// 圆弧轨道 + 圆弧进度 + 中心信息文本。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ProgressInstance owns one mounted Progress render tree.
type ProgressInstance struct {
	props ProgressProps
	ctx   ScopeCtx
	r     ProgressResolved
	face  *rendering.RenderBox
	outer rendering.RenderObject
	w, h  float64
}

// BuildProgress constructs one Progress render subtree.
func BuildProgress(ctx ScopeCtx, p ProgressProps) *ProgressInstance {
	c := ctx.Normalize()
	in := &ProgressInstance{props: p, ctx: c, r: ResolveProgress(c.Theme)}
	in.refresh()
	return in
}

// Percent reports the live percent (facts).
func (in *ProgressInstance) Percent() float64 { return in.props.Percent }

// Size reports the progress edges.
func (in *ProgressInstance) Size() (float64, float64) { return in.w, in.h }

// refresh rebuilds the paint face + size.
func (in *ProgressInstance) refresh() {
	in.r = ResolveProgress(in.ctx.Theme)
	switch in.props.Type {
	case "circle", "dashboard":
		d := ProgressCircleDiameter(in.props)
		in.w, in.h = d, d
	default:
		lh := ProgressLineHeight(in.props, in.r.LineHeightMedium, in.r.LineHeightSmall)
		in.w = 400
		in.h = lh
		if ProgressShowInfo(in.props) {
			in.h = in.r.FontSize // 官方 indicator line-height:1 → 文本高=fontSize
			if in.h < lh {
				in.h = lh
			}
		}
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("progress-" + in.props.TrackID)
	in.outer = in.face
}

// paint draws the progress.
func (in *ProgressInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	switch in.props.Type {
	case "circle", "dashboard":
		in.paintCircle(pc, size)
	default:
		in.paintLine(pc, size)
	}
}

func (in *ProgressInstance) paintLine(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	lh := ProgressLineHeight(in.props, r.LineHeightMedium, r.LineHeightSmall)
	showInfo := ProgressShowInfo(in.props)
	infoW := 0.0
	if showInfo {
		infoW = in.measure(ProgressText(in.props)) + 8
	}
	barW := size.Width - infoW
	by := (size.Height - lh) / 2
	// 轨道。
	railCol := r.RemainingColor
	if in.props.RailColor != "" {
		railCol = theme.ParseCSSColor(in.props.RailColor)
	} else if in.props.TrailColor != "" {
		railCol = theme.ParseCSSColor(in.props.TrailColor)
	}
	radius := lh / 2
	if in.props.StrokeLinecap == "butt" || in.props.StrokeLinecap == "square" {
		radius = 0
	}
	rendering.FillRoundRect(pc, 0, by, barW, lh, radius, railCol.R, railCol.G, railCol.B, railCol.A)
	// 填充条。
	fillCol := progressBarColor(r, in.props)
	pct := in.props.Percent
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	// rounding：steps 分段时对每段进度取整。
	roundStep := func(v float64) float64 {
		if in.props.Rounding != nil {
			return float64(in.props.Rounding(int(v + 0.5)))
		}
		return v
	}
	if in.props.Steps > 0 {
		// steps 分段：每段独立填充。
		n := in.props.Steps
		gap := 2.0
		segW := (barW - gap*float64(n-1)) / float64(n)
		filled := roundStep(pct / 100 * float64(n))
		for i := 0; i < n; i++ {
			sx := float64(i) * (segW + gap)
			segCol := railCol
			if float64(i) < filled {
				segCol = fillCol
			} else if float64(i) == filled {
				frac := filled - float64(i)
				rendering.FillRoundRect(pc, sx, by, segW, lh, radius, railCol.R, railCol.G, railCol.B, railCol.A)
				rendering.FillRoundRect(pc, sx, by, segW*frac, lh, radius, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
				continue
			}
			rendering.FillRoundRect(pc, sx, by, segW, lh, radius, segCol.R, segCol.G, segCol.B, segCol.A)
		}
	} else {
		fw := barW * pct / 100
		if fw > 0 {
			rendering.FillRoundRect(pc, 0, by, fw, lh, radius, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
		}
	}
	// success 段：在填充条内叠加成功色段（从 success.Percent 起点）。
	if in.props.Success != nil {
		sc := r.SuccessColor
		if in.props.Success.StrokeColor != "" {
			sc = theme.ParseCSSColor(in.props.Success.StrokeColor)
		}
		sw := barW * in.props.Success.Percent / 100
		if sw > barW*pct/100 {
			sw = barW * pct / 100
		}
		if sw > 0 {
			rendering.FillRoundRect(pc, 0, by, sw, lh, radius, sc.R, sc.G, sc.B, sc.A)
		}
	}
	// 信息文本（右侧，行高 1 → 文本高=fontSize）。
	if showInfo {
		in.paintText(pc, ProgressText(in.props), barW+8, (size.Height-r.FontSize)/2, r.FontSize, r.CircleTextColor)
	}
}

func (in *ProgressInstance) paintCircle(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	d := size.Width
	stroke := ProgressStrokeWidth(in.props) / 100 * d
	radius := d/2 - stroke/2
	cx, cy := d/2, d/2
	// 起始角：dashboard 顶部缺口，circle 从顶部（-90°）。
	startAngle := -90.0
	sweep := 360.0
	if in.props.Type == "dashboard" {
		gap := ProgressGapDegree(in.props)
		// gapPosition：缺口方向（默认 top）。
		base := -90.0
		switch in.props.GapPosition {
		case "bottom":
			base = 90.0
		case "left":
			base = 180.0
		case "right":
			base = 0.0
		}
		startAngle = base + gap/2
		sweep = 360 - gap
	}
	// 轨道圆弧（灰色）。
	railCol := r.RemainingColor
	rendering.StrokeArc(pc, cx, cy, radius, startAngle, startAngle+sweep, stroke, railCol.R, railCol.G, railCol.B, railCol.A)
	// 进度圆弧。
	fillCol := progressBarColor(r, in.props)
	pct := in.props.Percent
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	if in.props.Steps > 0 {
		n := in.props.Steps
		segSweep := sweep / float64(n)
		gapSweep := 2.0
		filled := pct / 100 * float64(n)
		for i := 0; i < n; i++ {
			if float64(i) >= filled {
				break
			}
			a1 := startAngle + float64(i)*segSweep
			a2 := a1 + segSweep - gapSweep
			rendering.StrokeArc(pc, cx, cy, radius, a1, a2, stroke, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
		}
	} else if pct > 0 {
		rendering.StrokeArc(pc, cx, cy, radius, startAngle, startAngle+sweep*pct/100, stroke, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
	}
	// 中心信息文本。
	if ProgressShowInfo(in.props) {
		fs := d*0.15 + 6 // 官方 Circle.tsx: fontSize = width*0.15+6（120→24；80→18；20→9）
		txt := ProgressText(in.props)
		tw := in.measureAt(txt, fs)
		in.paintText(pc, txt, cx-tw/2, cy-fs/2, fs, r.CircleTextColor)
	}
}

func (in *ProgressInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	// 官方 progress indicator line-height:1（文本高=fontSize）。
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400, LineMult: 1}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *ProgressInstance) measureAt(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *ProgressInstance) measure(text string) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

// Outer returns the render root.
func (in *ProgressInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *ProgressInstance) updateProps(p ProgressProps) {
	in.props = p
	in.refresh()
}
