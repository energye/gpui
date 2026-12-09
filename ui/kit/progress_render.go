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
	"math"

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
	// status=active 扫光相位（秒，2.4s 循环）。
	phase float64
	// percent 过渡（官方 track transition: all motionDurationSlow motionEaseInOutCirc）。
	percentFrom float64
	percentTo   float64
	percentT    float64 // 0..1，1=已到目标
}

// BuildProgress constructs one Progress render subtree.
func BuildProgress(ctx ScopeCtx, p ProgressProps) *ProgressInstance {
	c := ctx.Normalize()
	in := &ProgressInstance{props: p, ctx: c, r: ResolveProgress(c.Theme)}
	in.percentFrom, in.percentTo, in.percentT = p.Percent, p.Percent, 1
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
			if a, t := ProgressPercentPositionResolved(in.props); t == "outer" && a == "center" {
				in.h = lh + 8 + in.r.FontSize // body column：bar + marginXXS + info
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
	align, infoType := ProgressPercentPositionResolved(in.props)
	infoW := 0.0
	if showInfo && infoType == "outer" && align != "center" {
		infoW = in.measure(ProgressText(in.props)) + 8
	}
	barX := 0.0
	if showInfo && infoType == "outer" && align == "start" {
		barX = infoW
	}
	barW := size.Width - infoW
	by := (size.Height - lh) / 2
	if infoType == "outer" && align == "center" {
		by = 0
	}
	pc.Save()
	pc.Translate(barX, 0)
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
	gradStops := progressGradientStops(in.props.StrokeGradient)
	pct := in.currentPercent()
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
			if gradStops != nil {
				paintLineGradient(pc, 0, by, fw, lh, radius, gradStops, in.props.StrokeGradient.Direction)
			} else {
				rendering.FillRoundRect(pc, 0, by, fw, lh, radius, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
			}
		}
		// status=active：官方 track:after 扫光（colorBgContainer，2.4s 无限循环）。
		if in.props.Status == "active" {
			if ox, ow, alpha := progressActiveOverlay(in.phase, fw); ow > 0 && alpha > 0 {
				c := r.BgContainer
				pc.PushClipRRect(0, by, fw, lh, radius)
				rendering.FillRoundRect(pc, ox, by, ow, lh, radius, c.R, c.G, c.B, c.A*alpha)
				pc.PopClip()
			}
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
	pc.RestoreCanvas()
	// 信息文本（percentPosition：outer start/center/end，inner 轨道内）。
	if showInfo {
		txt := ProgressText(in.props)
		tw := in.measure(txt)
		if infoType == "inner" {
			tx := barX + 4
			if align == "center" {
				tx = barX + (barW-tw)/2
			} else if align == "end" {
				tx = barX + barW - tw - 4
			}
			in.paintText(pc, txt, tx, by+(lh-r.FontSize)/2, r.FontSize, r.BgContainer)
		} else {
			tx := barX + barW + 8
			ty := (size.Height - r.FontSize) / 2
			if align == "start" {
				tx = 0
			} else if align == "center" {
				tx = (size.Width - tw) / 2
				ty = lh + 8
			}
			in.paintText(pc, txt, tx, ty, r.FontSize, r.CircleTextColor)
		}
	}
}

func (in *ProgressInstance) paintCircle(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	d := size.Width
	stroke := ProgressStrokeWidth(in.props) / 100 * d
	radius := d/2 - stroke/2
	cx, cy := d/2, d/2
	// 起始角：dashboard 顶部缺口，circle 从顶部（-90°）。StrokeArc 吃弧度。
	startAngle := -math.Pi / 2
	sweep := 2 * math.Pi
	if in.props.Type == "dashboard" {
		gap := ProgressGapDegree(in.props) * math.Pi / 180
		// gapPlacement：缺口方向（新版优先；旧 gapPosition 兼容；默认 bottom）。
		base := math.Pi / 2
		switch ProgressGapPlacement(in.props) {
		case "top":
			base = -math.Pi / 2
		case "left", "start":
			base = math.Pi
		case "right", "end":
			base = 0
		}
		startAngle = base + gap/2
		sweep = 2*math.Pi - gap
	}
	// 轨道圆弧（灰色）。
	railCol := r.RemainingColor
	rendering.StrokeArc(pc, cx, cy, radius, startAngle, startAngle+sweep, stroke, railCol.R, railCol.G, railCol.B, railCol.A)
	// 进度圆弧。
	fillCol := progressBarColor(r, in.props)
	gradStops := progressGradientStops(in.props.StrokeGradient)
	pct := in.currentPercent()
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	if in.props.Steps > 0 {
		n := in.props.Steps
		segSweep := sweep / float64(n)
		gapSweep := 2.0 * math.Pi / 180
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
		if gradStops != nil {
			paintCircleGradient(pc, cx, cy, radius, d, startAngle, sweep, stroke, pct, gradStops)
		} else {
			rendering.StrokeArc(pc, cx, cy, radius, startAngle, startAngle+sweep*pct/100, stroke, fillCol.R, fillCol.G, fillCol.B, fillCol.A)
		}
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
	return measureKitText(in.ctx, text, fontSize, 400)
}

func (in *ProgressInstance) measure(text string) float64 {
	return measureKitText(in.ctx, text, in.r.FontSize, 400)
}

// Outer returns the render root.
func (in *ProgressInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// motionOn reports whether Progress animations may run (active / percent transition).
func (in *ProgressInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// activeOn reports status=active shimmer (official: line only).
func (in *ProgressInstance) activeOn() bool {
	return in.motionOn() && in.props.Status == "active" && in.props.Type != "circle" && in.props.Type != "dashboard"
}

// motionRunning reports whether the ticker must stay active.
func (in *ProgressInstance) motionRunning() bool {
	return in.activeOn() || (in.motionOn() && in.percentT < 1)
}

// advanceMotion advances the 2.4s active shimmer and the 0.3s percent transition.
func (in *ProgressInstance) advanceMotion(dt float64) bool {
	if in.activeOn() {
		in.phase = math.Mod(in.phase+dt, 2.4)
	}
	if in.percentT < 1 {
		if in.motionOn() {
			in.percentT += dt / 0.3
			if in.percentT >= 1 {
				in.percentT = 1
				in.percentFrom = in.percentTo
			}
		} else {
			in.percentT = 1
			in.percentFrom = in.percentTo
		}
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.motionRunning()
}

// currentPercent returns the animated track percent (info text stays on target).
func (in *ProgressInstance) currentPercent() float64 {
	if in.percentT >= 1 || !in.motionOn() {
		return in.percentTo
	}
	e := progressEaseInOutCirc(in.percentT)
	return in.percentFrom + (in.percentTo-in.percentFrom)*e
}

// updateProps swaps props and refreshes.
func (in *ProgressInstance) updateProps(p ProgressProps) {
	if p.Percent != in.percentTo {
		if in.motionOn() {
			in.percentFrom = in.currentPercent()
			in.percentT = 0
		} else {
			in.percentFrom = p.Percent
			in.percentT = 1
		}
		in.percentTo = p.Percent
	}
	in.props = p
	in.refresh()
}
