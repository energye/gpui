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
)

// RulePattern selects the stroke pattern of a divider rail.
type RulePattern int

const (
	// RuleSolid is a continuous line.
	RuleSolid RulePattern = iota
	// RuleDashed is a dashed line.
	RuleDashed
	// RuleDotted is a dotted line.
	RuleDotted
)

// RenderRule is a single horizontal/vertical rail with solid/dashed/dotted
// stroke. It has no children and is decorative (HitTest returns nil).
type RenderRule struct {
	Base
	Horizontal bool
	Thickness  float64
	Color      Color
	Pattern    RulePattern
	// FixedLength pins the main-axis length (0 = fill the constraint).
	FixedLength float64
	// OffsetY shifts painting vertically (vertical optical alignment);
	// layout is unchanged.
	OffsetY float64
}

// NewRenderRule builds a rail.
func NewRenderRule(horizontal bool, thickness float64, color Color, pattern RulePattern) *RenderRule {
	if thickness <= 0 {
		thickness = 1
	}
	r := &RenderRule{Horizontal: horizontal, Thickness: thickness, Color: color, Pattern: pattern}
	r.Init(r)
	return r
}

// Layout implements RenderObject.
func (r *RenderRule) Layout(c Constraints) Size {
	if sz, ok := r.LayoutSkipIfClean(c); ok {
		return sz
	}
	var out Size
	if r.Horizontal {
		w := c.MaxWidth
		if w >= Unbounded/2 {
			w = c.MinWidth
		}
		if r.FixedLength > 0 {
			w = r.FixedLength
		}
		out = c.Tighten(Size{Width: w, Height: r.Thickness})
	} else {
		h := c.MaxHeight
		if h >= Unbounded/2 {
			h = c.MinHeight
		}
		if r.FixedLength > 0 {
			h = r.FixedLength
		}
		out = c.Tighten(Size{Width: r.Thickness, Height: h})
	}
	r.setSize(out)
	r.RememberConstraints(c)
	r.clearLayoutDirty()
	return out
}

// Paint implements RenderObject.
func (r *RenderRule) Paint(pc *PaintContext) {
	if pc == nil || r.Thickness <= 0 {
		return
	}
	pc.NotePaintVisit()
	sz := r.Size()
	if r.Horizontal {
		y := r.OffsetY + r.Thickness/2
		x1, y1 := pc.Abs(0, y)
		x2, y2 := pc.Abs(sz.Width, y)
		r.stroke(pc.DC, x1, y1, x2, y2, pc.Scale)
	} else {
		x := r.Thickness / 2
		x1, y1 := pc.Abs(x, r.OffsetY)
		x2, y2 := pc.Abs(x, r.OffsetY+sz.Height)
		r.stroke(pc.DC, x1, y1, x2, y2, pc.Scale)
	}
	r.clearPaintDirty()
}

// Record implements Recordable.
func (r *RenderRule) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || r == nil || r.Thickness <= 0 {
		return
	}
	sz := r.Size()
	if r.Horizontal {
		y := r.OffsetY + r.Thickness/2
		r.strokeAt(rec, ox, oy+y, ox+sz.Width, oy+y)
	} else {
		x := r.Thickness / 2
		r.strokeAt(rec, ox+x, oy+r.OffsetY, ox+x, oy+r.OffsetY+sz.Height)
	}
}

func (r *RenderRule) stroke(dc render.Canvas, x1, y1, x2, y2, scale float64) {
	if dc == nil {
		return
	}
	_ = scale
	r.strokeAt(dc, x1, y1, x2, y2)
}

func (r *RenderRule) strokeAt(dc render.Canvas, x1, y1, x2, y2 float64) {
	if dc == nil {
		return
	}
	c := r.Color
	dc.SetRGBA(c.R, c.G, c.B, c.A)
	dc.SetLineWidth(r.Thickness)
	switch r.Pattern {
	case RuleDashed:
		dc.SetDash(4*maxFloat(r.Thickness, 1), 3*maxFloat(r.Thickness, 1))
		dc.DrawLine(x1, y1, x2, y2)
		_ = dc.Stroke()
		dc.ClearDash()
	case RuleDotted:
		r.dottedDots(dc, x1, y1, x2, y2)
	default:
		dc.ClearDash()
		dc.DrawLine(x1, y1, x2, y2)
		_ = dc.Stroke()
		dc.ClearDash()
	}
}

// dottedDots paints border-style:dotted as ROUND dots: dot diameter equals
// the border width with equal gaps (browser/Chrome visual parity for the
// antd dotted divider; the previous dash-stroke drew square ticks). Dots
// stay fully inside [start, end].
func (r *RenderRule) dottedDots(dc render.Canvas, x1, y1, x2, y2 float64) {
	radius := r.Thickness / 2
	if radius <= 0 {
		radius = 0.5
	}
	step := r.Thickness * 2 // dot diameter + equal gap
	if math.Abs(x2-x1) >= math.Abs(y2-y1) {
		y := (y1 + y2) / 2
		dir := 1.0
		if x2 < x1 {
			dir = -1.0
		}
		for cx := x1 + dir*radius; dir*(cx+radius) <= dir*x2+1e-9; cx += dir*step {
			dc.DrawCircle(cx, y, radius)
			_ = dc.Fill()
		}
		return
	}
	x := (x1 + x2) / 2
	dir := 1.0
	if y2 < y1 {
		dir = -1.0
	}
	for cy := y1 + dir*radius; dir*(cy+radius) <= dir*y2+1e-9; cy += dir*step {
		dc.DrawCircle(x, cy, radius)
		_ = dc.Fill()
	}
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// HitTest implements RenderObject: decorative rails never take hits.
func (r *RenderRule) HitTest(p Point) RenderObject { return nil }
