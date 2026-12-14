//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import (
	"math"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/theme"
)

// Geometry / Paint draw helpers on PaintContext (Flutter Canvas draw* subset).
// Coordinates are logical, origin-relative (Y-down). render executes; this package only orients.

// --- Rect / RRect ---

// FillRect fills an axis-aligned rectangle (FC-DRAW-RECT fill).
func FillRect(pc *PaintContext, x, y, w, h, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	ax, ay := pc.Abs(x, y)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawRectangle(ax, ay, w, h)
	_ = pc.DC.Fill()
}

// StrokeRect strokes an axis-aligned rectangle (FC-DRAW-RECT stroke / FP-STYLE).
func StrokeRect(pc *PaintContext, x, y, w, h, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	ax, ay := pc.Abs(x, y)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawRectangle(ax, ay, w, h)
	_ = pc.DC.Stroke()
}

// FillRoundRect fills a rounded rect with uniform corner radius (FC-DRAW-RRECT fill).
func FillRoundRect(pc *PaintContext, x, y, w, h, radius, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	if radius < 0 {
		radius = 0
	}
	ax, ay := pc.Abs(x, y)
	pc.DC.SetRGBA(r, g, b, a)
	if radius <= 0 {
		pc.DC.DrawRectangle(ax, ay, w, h)
	} else {
		pc.DC.DrawRoundedRectangle(ax, ay, w, h, radius)
	}
	_ = pc.DC.Fill()
}

// StrokeRoundRect strokes a rounded rect with uniform corner radius (FC-DRAW-RRECT stroke).
func StrokeRoundRect(pc *PaintContext, x, y, w, h, radius, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	if radius < 0 {
		radius = 0
	}
	ax, ay := pc.Abs(x, y)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	if radius <= 0 {
		pc.DC.DrawRectangle(ax, ay, w, h)
	} else {
		pc.DC.DrawRoundedRectangle(ax, ay, w, h, radius)
	}
	_ = pc.DC.Stroke()
}

// FillBorderBands fills per-side border bands (top/right/bottom/left) with
// device-pixel snapped edges. skip[t/r/b/l] omits that side — the table
// border-collapse pattern: adjacent cells share one boundary line (each cell
// paints top+left; last row adds bottom; last column adds right).
func FillBorderBands(pc *PaintContext, x, y, w, h, lw float64, c theme.Color, skip [4]bool) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 || lw <= 0 {
		return
	}
	s := pc.Scale
	if s <= 0 {
		s = 1
	}
	bw := math.Max(1, math.Round(lw*s))
	ax, ay := pc.Abs(x, y)
	ax2, ay2 := pc.Abs(x+w, y+h)
	devL := math.Floor(ax*s + 0.5)
	devT := math.Floor(ay*s + 0.5)
	devR := math.Floor(ax2*s + 0.5)
	devB := math.Floor(ay2*s + 0.5)
	// 设备带 → 逻辑矩形（FillRect 内部再做 Abs，转回局部）
	toLocalX := func(dev float64) float64 { return dev/s - pc.OriginX }
	toLocalY := func(dev float64) float64 { return dev/s - pc.OriginY }
	set := func() { pc.DC.SetRGBA(c.R, c.G, c.B, c.A) }
	if !skip[0] { // top: [devT, devT+bw)
		pc.DC.DrawRectangle(toLocalX(devL), toLocalY(devT), (devR-devL)/s, bw/s)
		set()
		_ = pc.DC.Fill()
	}
	if !skip[2] { // bottom: [devB-bw, devB)
		pc.DC.DrawRectangle(toLocalX(devL), toLocalY(devB-bw), (devR-devL)/s, bw/s)
		set()
		_ = pc.DC.Fill()
	}
	if !skip[3] { // left: [devL, devL+bw)
		pc.DC.DrawRectangle(toLocalX(devL), toLocalY(devT), bw/s, (devB-devT)/s)
		set()
		_ = pc.DC.Fill()
	}
	if !skip[1] { // right: [devR-bw, devR)
		pc.DC.DrawRectangle(toLocalX(devR-bw), toLocalY(devT), bw/s, (devB-devT)/s)
		set()
		_ = pc.DC.Fill()
	}
}

// StrokeRectBorder strokes a CSS border-box border for an element at
// (x, y, w, h) — the L3 crisp-border primitive (2026-11-21):
//
//  1. the stroke path is inset by half the line width, so the full border
//     paints INSIDE the element bounds (CSS border-box semantics; the old
//     bounds-centered StrokeRoundRect path put half the stroke outside the
//     node, which DPR scaling + GPU texture blits then washed out — the
//     divider API 表 "色块无线条" hole);
//  2. the four stroke-band edges are snapped to the device-pixel grid, so a
//     1px border covers exactly lineWidth device pixels per side and stays
//     crisp across fractional scales (1.25/1.5) instead of smearing across
//     two physical pixel rows.
func StrokeRectBorder(pc *PaintContext, x, y, w, h, radius, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	s := pc.Scale
	if s <= 0 {
		s = 1
	}
	// 物理像素对齐（Skia/Flutter crisp-border 语义）：以**绝对逻辑坐标**（Origin+
	// local，节点原点常为分数）换算设备像素——每条描边带在设备像素上起始于整数
	// 格、宽度取整到 ≥1 物理像素，描边路径（带中心）落在「整数+半线宽」处，
	// 1px 线恰好填满一个物理像素行/列（#d9d9d9=217 满覆盖）。局部坐标 snap 对
	// 分数原点无效（节点原点分数 → 带整体错位 → 50% 覆盖 234，肉眼不可见
	// ——divider API 表 "无线条" 的最终根因，2026-11-21）。
	bwDev := math.Max(1, math.Round(lineWidth*s)) // 描边带设备宽度
	ax, ay := pc.Abs(x, y)
	ax2, ay2 := pc.Abs(x+w, y+h)
	devL := math.Floor(ax*s + 0.5)        // 左带起始（设备 px）
	devT := math.Floor(ay*s + 0.5)        // 顶带起始
	devR := math.Floor(ax2*s+0.5) - bwDev // 右带起始（带在右缘内侧）
	devB := math.Floor(ay2*s+0.5) - bwDev // 底带起始
	if devR < devL || devB < devT {
		return
	}
	// 设备带 → 逻辑路径矩形（描边中心 = 带中心），线宽 = 带设备宽/s；
	// 转回局部坐标交给 StrokeRoundRect（其内部再做 Abs）。
	pathL := (devL+bwDev/2)/s - pc.OriginX
	pathT := (devT+bwDev/2)/s - pc.OriginY
	pathW := (devR - devL) / s
	pathH := (devB - devT) / s
	pathLW := bwDev / s
	rad := radius - lineWidth/2
	if rad < 0 {
		rad = 0
	}
	StrokeRoundRect(pc, pathL, pathT, pathW, pathH, rad, pathLW, r, g, b, a)
}

// DrawRoundRectShadow paints a Flutter-standard (Impeller directional spot
// model) drop shadow for a rounded-rect occluder; the occluder itself is not
// drawn. elevation is in logical pixels (lift + light-radius blur are derived
// by render, matching Flutter's kShadowAlpha tonal contract — pass the CSS
// shadow color premultiplied for the 0.25 spot factor). Paint it before the
// occluder's own background so the fill covers the overlap.
func DrawRoundRectShadow(pc *PaintContext, x, y, w, h, radius, elevation float64, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 || elevation <= 0 || a <= 0 {
		return
	}
	ax, ay := pc.Abs(x, y)
	p := render.NewPath()
	PathAddRRect(p, ax, ay, w, h, radius)
	pc.DC.DrawShadow(p, render.RGBA{R: r, G: g, B: b, A: a}, elevation, false)
}

// DrawBoxShadow paints one CSS box-shadow layer (offset/blur/spread, shape
// only, no occluder). blurRadius follows CSS (sigma = blurRadius/2); spread
// expands（正值）or shrinks（负值）the rounded-rect silhouette.
func DrawBoxShadow(pc *PaintContext, x, y, w, h, radius, offsetX, offsetY, blurRadius, spread float64, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || a <= 0 {
		return
	}
	sx, sy := x-spread, y-spread
	sw, sh := w+2*spread, h+2*spread
	if sw <= 0 || sh <= 0 {
		return
	}
	rr := radius + spread
	if rr < 0 {
		rr = 0
	}
	if maxR := math.Min(sw, sh) / 2; rr > maxR {
		rr = maxR
	}
	ax, ay := pc.Abs(sx, sy)
	pc.DC.PushLayerIsolated(1)
	pc.DC.Push()
	pc.DC.Translate(offsetX, offsetY)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawRoundedRectangle(ax, ay, sw, sh, rr)
	_ = pc.DC.Fill()
	pc.DC.Pop()
	if sigma := blurRadius / 2; sigma > 0 {
		pc.DC.ApplyBlur(sigma)
	}
	pc.DC.PopLayer()
}

// ParseSVGPath parses one SVG path-data string ("d" attribute subset:
// M/L/H/V/Q/q/C/c/S/A/a/Z) into a render.Path — thin forward to
// render.ParseSVGPath so components embed official vector art verbatim
// without a bitmap round-trip (真矢量直绘).
func ParseSVGPath(d string) (*render.Path, error) {
	return render.ParseSVGPath(d)
}

// --- Line / Circle / Oval / Arc ---

// StrokeLine draws a segment (FC-DRAW-LINE).
func StrokeLine(pc *PaintContext, x1, y1, x2, y2, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	ax1, ay1 := pc.Abs(x1, y1)
	ax2, ay2 := pc.Abs(x2, y2)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawLine(ax1, ay1, ax2, ay2)
	_ = pc.DC.Stroke()
}

// FillRRectRadii fills a rounded rect with per-corner radii (UL/UR/LR/LL,
// 逻辑 px)——组内首尾圆角语义（官方 border-start/End-radius 面）。
func FillRRectRadii(pc *PaintContext, x, y, w, h float64, radii [4]float64, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || (w <= 0 || h <= 0) {
		return
	}
	rr := render.NewRRectRadii(render.Rect{Min: render.Pt(x, y), Max: render.Pt(x+w, y+h)},
		[4]render.Point{
			{X: radii[0], Y: radii[0]}, {X: radii[1], Y: radii[1]},
			{X: radii[2], Y: radii[2]}, {X: radii[3], Y: radii[3]},
		})
	p := render.NewPath()
	p.RRect(rr)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawPath(p)
	_ = pc.DC.Fill()
}

// StrokeRRectRadii strokes a per-corner rounded rect (UL/UR/LR/LL, 逻辑 px).
func StrokeRRectRadii(pc *PaintContext, x, y, w, h float64, radii [4]float64, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || (w <= 0 || h <= 0) {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	rr := render.NewRRectRadii(render.Rect{Min: render.Pt(x, y), Max: render.Pt(x+w, y+h)},
		[4]render.Point{
			{X: radii[0], Y: radii[0]}, {X: radii[1], Y: radii[1]},
			{X: radii[2], Y: radii[2]}, {X: radii[3], Y: radii[3]},
		})
	p := render.NewPath()
	p.RRect(rr)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawPath(p)
	_ = pc.DC.Stroke()
}

// FillCircle fills a circle centered at (cx,cy) (FC-DRAW-CIRCLE).
func FillCircle(pc *PaintContext, cx, cy, radius, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || radius <= 0 {
		return
	}
	ax, ay := pc.Abs(cx, cy)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawCircle(ax, ay, radius)
	_ = pc.DC.Fill()
}

// StrokeCircle strokes a circle (FC-DRAW-CIRCLE stroke).
func StrokeCircle(pc *PaintContext, cx, cy, radius, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || radius <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	ax, ay := pc.Abs(cx, cy)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawCircle(ax, ay, radius)
	_ = pc.DC.Stroke()
}

// FillOval fills an ellipse in the bounding box (x,y,w,h) (FC-DRAW-OVAL).
func FillOval(pc *PaintContext, x, y, w, h, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	ax, ay := pc.Abs(x+w/2, y+h/2)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawEllipse(ax, ay, w/2, h/2)
	_ = pc.DC.Fill()
}

// StrokeOval strokes an ellipse in the bounding box (FC-DRAW-OVAL stroke).
func StrokeOval(pc *PaintContext, x, y, w, h, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	ax, ay := pc.Abs(x+w/2, y+h/2)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawEllipse(ax, ay, w/2, h/2)
	_ = pc.DC.Stroke()
}

// FillArc fills a circular arc sector from angle1 to angle2 (radians, FC-DRAW-ARC).
func FillArc(pc *PaintContext, cx, cy, radius, angle1, angle2, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || radius <= 0 {
		return
	}
	ax, ay := pc.Abs(cx, cy)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.DrawArc(ax, ay, radius, angle1, angle2)
	_ = pc.DC.Fill()
}

// StrokeArc strokes a circular arc (FC-DRAW-ARC).
func StrokeArc(pc *PaintContext, cx, cy, radius, angle1, angle2, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || radius <= 0 {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	ax, ay := pc.Abs(cx, cy)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	pc.DC.DrawArc(ax, ay, radius, angle1, angle2)
	_ = pc.DC.Stroke()
}

// --- Path ---

// NewPath creates a render.Path for UI CustomPaint-style drawing (FC-DRAW-PATH).
func NewPath() *render.Path { return render.NewPath() }

// PathAddRect appends an axis-aligned rect to p in local coordinates (Path.addRect).
func PathAddRect(p *render.Path, x, y, w, h float64) {
	if p == nil || w <= 0 || h <= 0 {
		return
	}
	p.Rectangle(x, y, w, h)
}

// PathAddRRect appends a uniform rounded rect to p (Path.addRRect subset).
func PathAddRRect(p *render.Path, x, y, w, h, radius float64) {
	if p == nil || w <= 0 || h <= 0 {
		return
	}
	if radius <= 0 {
		p.Rectangle(x, y, w, h)
		return
	}
	p.RoundedRectangle(x, y, w, h, radius)
}

// PathAddOval appends an ellipse in bounding box (x,y,w,h) (Path.addOval).
func PathAddOval(p *render.Path, x, y, w, h float64) {
	if p == nil || w <= 0 || h <= 0 {
		return
	}
	p.Ellipse(x+w/2, y+h/2, w/2, h/2)
}

// SetFillRule sets non-zero / even-odd fill for subsequent FillPath (Path.fillType UI).
func SetFillRule(pc *PaintContext, rule render.FillRule) {
	if pc == nil || pc.DC == nil {
		return
	}
	pc.DC.SetFillRule(rule)
}

// FillPath fills a path in local coordinates (origin applied via CTM translate).
func FillPath(pc *PaintContext, p *render.Path, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || p == nil {
		return
	}
	pc.DC.Push()
	pc.DC.Translate(pc.OriginX, pc.OriginY)
	pc.DC.SetRGBA(r, g, b, a)
	_ = pc.DC.FillPath(p)
	pc.DC.Pop()
}

// StrokePath strokes a path in local coordinates.
func StrokePath(pc *PaintContext, p *render.Path, lineWidth, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || p == nil {
		return
	}
	if lineWidth <= 0 {
		lineWidth = 1
	}
	pc.DC.Push()
	pc.DC.Translate(pc.OriginX, pc.OriginY)
	pc.DC.SetRGBA(r, g, b, a)
	pc.DC.SetLineWidth(lineWidth)
	_ = pc.DC.StrokePath(p)
	pc.DC.Pop()
}

// --- Points / Vertices / DRRect ---

// DrawPoints draws filled circular points at local (x,y) pairs (FC-DRAW-POINTS).
// pts is [x0,y0, x1,y1, ...]; odd trailing coordinate is ignored. radius is logical px.
func DrawPoints(pc *PaintContext, pts []float64, radius, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || len(pts) < 2 || radius <= 0 {
		return
	}
	pc.DC.SetRGBA(r, g, b, a)
	for i := 0; i+1 < len(pts); i += 2 {
		ax, ay := pc.Abs(pts[i], pts[i+1])
		pc.DC.DrawPoint(ax, ay, radius)
		_ = pc.DC.Fill()
	}
}

// VertexMode re-exports render triangle modes for DrawVertices.
type VertexMode = render.VertexMode

const (
	VertexModeTriangles   = render.VertexModeTriangles
	VertexModeTriangleFan = render.VertexModeTriangleFan
)

// ColorRGBA is a 0..1 float color (alias of render.RGBA) for per-vertex colors.
type ColorRGBA = render.RGBA

// DrawVertices draws a triangle mesh in local coordinates (FC-DRAW-VERTICES).
// positions use package Point (logical); when len(colors)==len(positions), per-vertex
// colors are used (CPU averages triangle color). mode is Triangles or TriangleFan.
func DrawVertices(pc *PaintContext, positions []Point, colors []ColorRGBA, mode VertexMode) {
	if pc == nil || pc.DC == nil || len(positions) < 3 {
		return
	}
	ox, oy := pc.OriginX, pc.OriginY
	pos := make([]render.Point, len(positions))
	for i, p := range positions {
		pos[i] = render.Point{X: p.X + ox, Y: p.Y + oy}
	}
	pc.DC.DrawVertices(pos, colors, mode)
}

// FillDRRect fills the ring between an outer and inner rounded rect (FC-DRAW-DRRECT).
// Uses even-odd fill on outer∪inner paths. Inner must lie inside outer; degenerate
// sizes are no-ops. Uniform corner radii only (not per-corner).
func FillDRRect(pc *PaintContext, ox, oy, ow, oh, oRad, ix, iy, iw, ih, iRad, r, g, b, a float64) {
	if pc == nil || pc.DC == nil || ow <= 0 || oh <= 0 || iw <= 0 || ih <= 0 {
		return
	}
	p := NewPath()
	PathAddRRect(p, ox, oy, ow, oh, oRad)
	PathAddRRect(p, ix, iy, iw, ih, iRad)
	pc.DC.Push()
	pc.DC.Translate(pc.OriginX, pc.OriginY)
	// Even-odd so the inner RRect punches a hole; restore non-zero after.
	pc.DC.SetFillRule(render.FillRuleEvenOdd)
	pc.DC.SetRGBA(r, g, b, a)
	_ = pc.DC.FillPath(p)
	pc.DC.SetFillRule(render.FillRuleNonZero)
	pc.DC.Pop()
}

// --- Stroke style (FP-STROKE-*) ---

// SetStrokeStyle sets line width, cap, and join on the current DC (FP-STROKE-W/CAP/JOIN).
// Pass negative cap/join sentinels to leave unchanged: use render.LineCap / LineJoin constants.
func SetStrokeStyle(pc *PaintContext, lineWidth float64, cap render.LineCap, join render.LineJoin) {
	if pc == nil || pc.DC == nil {
		return
	}
	if lineWidth > 0 {
		pc.DC.SetLineWidth(lineWidth)
	}
	pc.DC.SetLineCap(cap)
	pc.DC.SetLineJoin(join)
}

// --- Gradients (FS-*) ---

// FillLinearGradient fills a rect with a two-stop linear gradient (FS-LINEAR).
// (x0,y0)→(x1,y1) are gradient endpoints in local coordinates.
func FillLinearGradient(pc *PaintContext, x, y, w, h, x0, y0, x1, y1, r0, g0, b0, a0, r1, g1, b1, a1 float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	ax, ay := pc.Abs(x, y)
	ax0, ay0 := pc.Abs(x0, y0)
	ax1, ay1 := pc.Abs(x1, y1)
	br := render.NewLinearGradientBrush(ax0, ay0, ax1, ay1).
		AddColorStop(0, render.RGBA{R: r0, G: g0, B: b0, A: a0}).
		AddColorStop(1, render.RGBA{R: r1, G: g1, B: b1, A: a1})
	pc.DC.SetFillBrush(br)
	pc.DC.DrawRectangle(ax, ay, w, h)
	_ = pc.DC.Fill()
}

// FillRadialGradient fills a rect with a two-stop radial gradient (FS-RADIAL).
// (cx,cy) is center in local coordinates; rad0/rad1 are start/end radii.
func FillRadialGradient(pc *PaintContext, x, y, w, h, cx, cy, rad0, rad1, r0, g0, b0, a0, r1, g1, b1, a1 float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	ax, ay := pc.Abs(x, y)
	acx, acy := pc.Abs(cx, cy)
	br := render.NewRadialGradientBrush(acx, acy, rad0, rad1).
		AddColorStop(0, render.RGBA{R: r0, G: g0, B: b0, A: a0}).
		AddColorStop(1, render.RGBA{R: r1, G: g1, B: b1, A: a1})
	pc.DC.SetFillBrush(br)
	pc.DC.DrawRectangle(ax, ay, w, h)
	_ = pc.DC.Fill()
}

// FillSweepGradient fills a rect with a two-stop sweep (conic) gradient (FS-SWEEP).
// startAngle is radians; center (cx,cy) is local.
func FillSweepGradient(pc *PaintContext, x, y, w, h, cx, cy, startAngle, r0, g0, b0, a0, r1, g1, b1, a1 float64) {
	if pc == nil || pc.DC == nil || w <= 0 || h <= 0 {
		return
	}
	ax, ay := pc.Abs(x, y)
	acx, acy := pc.Abs(cx, cy)
	br := render.NewSweepGradientBrush(acx, acy, startAngle).
		AddColorStop(0, render.RGBA{R: r0, G: g0, B: b0, A: a0}).
		AddColorStop(1, render.RGBA{R: r1, G: g1, B: b1, A: a1})
	pc.DC.SetFillBrush(br)
	pc.DC.DrawRectangle(ax, ay, w, h)
	_ = pc.DC.Fill()
}
