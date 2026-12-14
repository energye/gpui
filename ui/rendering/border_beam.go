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

// border_beam.go — RenderBorderBeam: an animated decorative beam traveling
// around a rounded-rect border ring (antd BorderBeam 官方语义). It wraps one
// child (sized to it), paints the child, then overlays the moving gradient
// beam inside the lineWidth ring. Phase is advanced by a component ticker;
// Volatile() = true (every frame animates, honest direct paint, never a stale
// bake — same contract as RenderSpinner).

import (
	"math"
	"sort"
)

// BeamStop is one gradient stop of the beam (position 0..1, color, alpha 0..1).
type BeamStop struct {
	Pos float64
	R   float64
	G   float64
	B   float64
	A   float64
}

// RenderBorderBeam is the animated beam overlay node.
type RenderBorderBeam struct {
	Base

	Child RenderObject

	// LineWidth: ring thickness; BeamLen: visible beam length along perimeter.
	LineWidth float64
	BeamLen   float64
	// Outset: inset from the box edge; negative values expand the ring
	// outside the box (official number|string outset).
	Outset float64
	// Radius: outer corner radius.
	Radius float64
	// Stops: beam gradient, ascending Pos, with a transparent tail near 1.
	Stops []BeamStop
	// Visible: false under reduced-motion (beam hidden, child still drawn).
	Visible bool
	// Phase in [0,1): how far the beam head has traveled around the perimeter.
	Phase float64
}

// NewRenderBorderBeam builds the node (repaint boundary, live paint).
func NewRenderBorderBeam() *RenderBorderBeam {
	b := &RenderBorderBeam{LineWidth: 1, BeamLen: 100, Radius: 0, Visible: true}
	b.Init(b)
	b.SetRepaintBoundary(true)
	return b
}

// SetChild installs the decorated content into the render tree.
func (b *RenderBorderBeam) SetChild(child RenderObject) {
	if b == nil || child == nil {
		return
	}
	if b.Child != child {
		b.Child = child
		b.AddChild(child)
	}
	b.MarkNeedsLayout()
}

// SetPhase advances the beam and marks paint only.
func (b *RenderBorderBeam) SetPhase(p float64) {
	if b == nil {
		return
	}
	if b.BeamLen <= 0 {
		return
	}
	p = p - math.Floor(p)
	if p == b.Phase {
		return
	}
	b.Phase = p
	b.MarkNeedsPaint()
}

// SetVisible toggles the beam (reduced-motion → hidden).
func (b *RenderBorderBeam) SetVisible(v bool) {
	if b == nil || b.Visible == v {
		return
	}
	b.Visible = v
	b.MarkNeedsPaint()
}

// Volatile: the beam animates every frame; a baked recording would freeze it.
func (b *RenderBorderBeam) Volatile() bool { return true }

// OverlayPaint exposes the beam as a post-child overlay for the retained layer
// build (the beam draws ON TOP of the wrapped child, which the "own content
// under children" decomposition cannot express). The build appends it as a
// picture layer after the child layers so present + retained snapshot capture
// it. nil under reduced-motion (beam hidden).
func (b *RenderBorderBeam) OverlayPaint() func(pc *PaintContext, sz Size) {
	if b == nil || !b.Visible {
		return nil
	}
	return func(pc *PaintContext, sz Size) {
		b.paintBeamSized(pc, sz.Width, sz.Height)
	}
}

// Layout sizes to the child (proxy semantics).
func (b *RenderBorderBeam) Layout(c Constraints) Size {
	if sz, ok := b.LayoutSkipIfClean(c); ok {
		return sz
	}
	inner := Constraints{MinWidth: 0, MaxWidth: c.MaxWidth, MinHeight: 0, MaxHeight: c.MaxHeight}
	var cs Size
	if b.Child != nil {
		cs = b.Child.Layout(inner)
		b.Child.SetOffset(Point{})
	}
	out := c.Tighten(Size{Width: cs.Width, Height: cs.Height})
	b.setSize(out)
	b.RememberConstraints(c)
	b.clearLayoutDirty()
	return out
}

// Paint draws the child, then the animated beam ring on top.
func (b *RenderBorderBeam) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !b.NeedsPaint() && !SubtreeNeedsPaint(b) {
		return
	}
	pc.NotePaintVisit()
	if b.Child != nil {
		off := b.Child.Offset()
		b.Child.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
	if b.Visible {
		b.paintBeam(pc)
	}
	b.clearPaintDirty()
}

// HitTest delegates to the child (the beam is decorative, never eats hits).
func (b *RenderBorderBeam) HitTest(pt Point) RenderObject {
	if b.Child != nil {
		off := b.Child.Offset()
		if hit := b.Child.HitTest(Point{X: pt.X - off.X, Y: pt.Y - off.Y}); hit != nil {
			return hit
		}
	}
	return nil
}

// perimeterPoint is one sample on the ring centerline.
type perimeterPoint struct {
	x, y, d float64 // d = cumulative distance from start
}

// paintBeam draws the gradient comet along the rounded-rect ring centerline.
func (b *RenderBorderBeam) paintBeam(pc *PaintContext) {
	b.paintBeamSized(pc, b.size.Width, b.size.Height)
}

// paintBeamSized draws the beam for an explicit box size (live Paint uses the
// node size; the retained overlay picture passes the layer-local size).
func (b *RenderBorderBeam) paintBeamSized(pc *PaintContext, w, h float64) {
	lw := b.LineWidth
	if lw <= 0 {
		lw = 1
	}
	half := lw / 2
	o := b.Outset
	x0, y0 := o+half, o+half
	x1, y1 := w-o-half, h-o-half
	if x1-x0 <= 0 || y1-y0 <= 0 {
		return
	}
	rc := b.Radius - (o + half)
	if rc < 0 {
		rc = 0
	}
	if maxR := math.Min(x1-x0, y1-y0) / 2; rc > maxR {
		rc = maxR
	}

	pts := roundedRectPerimeter(x0, y0, x1, y1, rc, math.Max(1, lw/2))
	if len(pts) < 2 {
		return
	}
	perim := pts[len(pts)-1].d
	if perim <= 0 {
		return
	}
	beam := b.BeamLen
	if beam <= 0 {
		beam = 1
	}
	head := b.Phase * perim
	stops := b.Stops
	if len(stops) == 0 {
		stops = []BeamStop{{Pos: 0, R: 0.65, G: 0.55, B: 1, A: 1}, {Pos: 1, A: 0}}
	}
	sortBeamStops(stops)

	// Opacity 0.95 (官方 ::before opacity) times stop alpha.
	const opacity = 0.95
	step := math.Max(1, lw/2)
	_ = step
	for _, p := range pts {
		tail := math.Mod(head-p.d+perim*4, perim)
		if tail > beam {
			continue
		}
		u := tail / beam
		r, g, bl, a := sampleBeamStop(stops, u)
		if a <= 0.001 {
			continue
		}
		fillRect(pc, p.x-half, p.y-half, lw, lw, r, g, bl, a*opacity)
	}
}

// roundedRectPerimeter samples an ordered rounded-rect centerline at ~step
// spacing (straight edges at step, arcs at ~step chord), returning points with
// cumulative distance.
func roundedRectPerimeter(x0, y0, x1, y1, r, step float64) []perimeterPoint {
	var pts []perimeterPoint
	add := func(x, y float64) {
		var d float64
		if len(pts) > 0 {
			dx := x - pts[len(pts)-1].x
			dy := y - pts[len(pts)-1].y
			d = pts[len(pts)-1].d + math.Hypot(dx, dy)
		}
		pts = append(pts, perimeterPoint{x: x, y: y, d: d})
	}
	line := func(ax, ay, bx, by float64) {
		n := int(math.Ceil(math.Hypot(bx-ax, by-ay) / step))
		if n < 1 {
			n = 1
		}
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(n)
			add(ax+(bx-ax)*t, ay+(by-ay)*t)
		}
	}
	arc := func(cx, cy, rr, a0, a1 float64) {
		arcLen := math.Abs(a1-a0) * rr
		n := int(math.Ceil(arcLen / step))
		if n < 1 {
			n = 1
		}
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(n)
			a := a0 + (a1-a0)*t
			add(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr)
		}
	}
	// Start at top edge left-corner-end, go clockwise (Y-down).
	line(x0+r, y0, x1-r, y0)
	arc(x1-r, y0+r, r, -math.Pi/2, 0)
	line(x1, y0+r, x1, y1-r)
	arc(x1-r, y1-r, r, 0, math.Pi/2)
	line(x1-r, y1, x0+r, y1)
	arc(x0+r, y1-r, r, math.Pi/2, math.Pi)
	line(x0, y1-r, x0, y0+r)
	arc(x0+r, y0+r, r, math.Pi, 3*math.Pi/2)
	// close: duplicate start so cumulative distance reaches full perimeter
	if len(pts) > 0 {
		add(pts[0].x, pts[0].y)
	}
	return pts
}

func sortBeamStops(s []BeamStop) {
	sort.SliceStable(s, func(i, j int) bool { return s[i].Pos < s[j].Pos })
}

// sampleBeamStop linearly interpolates the gradient at u in [0,1].
func sampleBeamStop(s []BeamStop, u float64) (r, g, b, a float64) {
	if u <= s[0].Pos {
		return s[0].R, s[0].G, s[0].B, s[0].A
	}
	for i := 1; i < len(s); i++ {
		if u <= s[i].Pos {
			p0, p1 := s[i-1], s[i]
			span := p1.Pos - p0.Pos
			t := 1.0
			if span > 1e-6 {
				t = (u - p0.Pos) / span
			}
			return lerp(p0.R, p1.R, t), lerp(p0.G, p1.G, t), lerp(p0.B, p1.B, t), lerp(p0.A, p1.A, t)
		}
	}
	last := s[len(s)-1]
	return last.R, last.G, last.B, last.A
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }