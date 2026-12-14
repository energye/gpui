//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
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

// RenderCompactBox is a horizontal compact container (antd Space.Compact /
// Input.Group border-collapse): children sit edge to edge (gap 0) at a common
// height (the tallest member), wrapped by ONE rounded outer frame with 1px
// dividers between members so adjacent borders do NOT double. Bg is painted
// under the children; the frame + dividers are an OverlayPaint so they draw on
// top of the children AND enter the retained packet (same hook as BorderBeam).
type RenderCompactBox struct {
	Base
	Radius   float64
	BorderW  float64
	Border   Color
	Divider  Color
	Bg       Color
	Vertical bool
	RTL      bool
	// FillWidth stretches the outer box to the incoming max width (official
	// Space.Compact block).
	FillWidth bool
}

// NewRenderCompactBox creates an empty compact container.
func NewRenderCompactBox() *RenderCompactBox {
	b := &RenderCompactBox{BorderW: 1}
	b.Init(b)
	return b
}

// boundaries returns the internal divider x positions (member right edges,
// excluding the last member).
func (c *RenderCompactBox) boundaries() []float64 {
	kids := c.children
	if len(kids) < 2 {
		return nil
	}
	out := make([]float64, 0, len(kids)-1)
	for i := 0; i < len(kids)-1; i++ {
		sz := kids[i].Size()
		if c.Vertical {
			out = append(out, kids[i].Offset().Y+sz.Height)
		} else {
			out = append(out, kids[i].Offset().X+sz.Width)
		}
	}
	return out
}

// Layout places children left-to-right at gap 0, sized to the sum of widths and
// the tallest member height.
func (c *RenderCompactBox) Layout(cs Constraints) Size {
	if sz, ok := c.LayoutSkipIfClean(cs); ok {
		return sz
	}
	inner := Constraints{MinWidth: 0, MaxWidth: cs.MaxWidth, MinHeight: 0, MaxHeight: cs.MaxHeight}
	if c.Vertical {
		total, maxW := 0.0, 0.0
		sizes := make([]Size, len(c.children))
		for i, ch := range c.children {
			s := ch.Layout(inner)
			sizes[i] = s
			total += s.Height
			if s.Width > maxW {
				maxW = s.Width
			}
		}
		outW := maxW
		if c.FillWidth && !math.IsInf(cs.MaxWidth, 1) {
			outW = cs.MaxWidth
		}
		y := 0.0
		for i, ch := range c.children {
			x := 0.0
			if c.RTL && !c.FillWidth {
				x = outW - sizes[i].Width
			}
			ch.SetOffset(Point{X: x, Y: y})
			y += sizes[i].Height
		}
		out := cs.Tighten(Size{Width: outW, Height: total})
		c.setSize(out)
		c.RememberConstraints(cs)
		c.clearLayoutDirty()
		return out
	}
	total, maxH := 0.0, 0.0
	widths := make([]float64, len(c.children))
	for i, ch := range c.children {
		s := ch.Layout(inner)
		widths[i] = s.Width
		total += s.Width
		if s.Height > maxH {
			maxH = s.Height
		}
	}
	x := 0.0
	if c.RTL && !c.FillWidth {
		x = total
	}
	for i, ch := range c.children {
		if c.RTL && !c.FillWidth {
			x -= widths[i]
		}
		ch.SetOffset(Point{X: x, Y: 0})
		if !c.RTL || c.FillWidth {
			x += widths[i]
		}
	}
	outW := total
	if c.FillWidth && !math.IsInf(cs.MaxWidth, 1) {
		outW = cs.MaxWidth
	}
	out := cs.Tighten(Size{Width: outW, Height: maxH})
	c.setSize(out)
	c.RememberConstraints(cs)
	c.clearLayoutDirty()
	return out
}

// Paint draws bg, children, then the merged frame + dividers on top.
func (c *RenderCompactBox) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !c.NeedsPaint() && !SubtreeNeedsPaint(c) {
		return
	}
	pc.NotePaintVisit()
	sz := c.size
	if c.Bg.A > 0 {
		FillRoundRect(pc, 0, 0, sz.Width, sz.Height, c.Radius, c.Bg.R, c.Bg.G, c.Bg.B, c.Bg.A)
	}
	for _, ch := range c.children {
		off := ch.Offset()
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
	ax, ay := pc.Abs(0, 0)
	paintCompactFrame(pc.DC, ax, ay, sz.Width, sz.Height, c.Radius, c.BorderW, c.Border, c.Divider, c.boundaries(), c.Vertical)
	c.clearPaintDirty()
}

// HitTest delegates to children (last on top), else the box itself.
func (c *RenderCompactBox) HitTest(p Point) RenderObject {
	kids := c.children
	for i := len(kids) - 1; i >= 0; i-- {
		ch := kids[i]
		off := ch.Offset()
		if hit := ch.HitTest(Point{X: p.X - off.X, Y: p.Y - off.Y}); hit != nil {
			return hit
		}
	}
	sz := c.size
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return c
	}
	return nil
}

// Record bakes bg + children + frame (equivalent to Paint) for boundary bakes.
func (c *RenderCompactBox) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil {
		return
	}
	sz := c.size
	if c.Bg.A > 0 {
		fillRectOn(rec, ox, oy, sz.Width, sz.Height, c.Bg.R, c.Bg.G, c.Bg.B, c.Bg.A)
	}
	recordChildrenInto(rec, c, ox, oy, scale)
	paintCompactFrame(rec, ox, oy, sz.Width, sz.Height, c.Radius, c.BorderW, c.Border, c.Divider, c.boundaries(), c.Vertical)
}

// OwnPaint: the background, recorded UNDER the children (layer build).
func (c *RenderCompactBox) OwnPaint() func(*PaintContext, Size) {
	if c.Bg.A <= 0 {
		return nil
	}
	return func(pc *PaintContext, sz Size) {
		FillRoundRect(pc, 0, 0, sz.Width, sz.Height, c.Radius, c.Bg.R, c.Bg.G, c.Bg.B, c.Bg.A)
	}
}

// OverlayPaint: the merged frame + dividers, drawn OVER the children and into
// the retained packet (OverlayPainter hook).
func (c *RenderCompactBox) OverlayPaint() func(*PaintContext, Size) {
	return func(pc *PaintContext, sz Size) {
		ax, ay := pc.Abs(0, 0)
		paintCompactFrame(pc.DC, ax, ay, sz.Width, sz.Height, c.Radius, c.BorderW, c.Border, c.Divider, c.boundaries(), c.Vertical)
	}
}

// paintCompactFrame strokes the rounded outer frame and 1px internal dividers.
func paintCompactFrame(dc render.Canvas, ax, ay, w, h, radius, bw float64, border, divider Color, bounds []float64, vertical bool) {
	if dc == nil {
		return
	}
	if border.A > 0 && bw > 0 {
		dc.SetRGBA(border.R, border.G, border.B, border.A)
		dc.SetLineWidth(bw)
		if radius > 0 {
			dc.DrawRoundedRectangle(ax, ay, w, h, radius)
		} else {
			dc.DrawRectangle(ax, ay, w, h)
		}
		_ = dc.Stroke()
	}
	if divider.A > 0 {
		dc.SetRGBA(divider.R, divider.G, divider.B, divider.A)
		for _, b := range bounds {
			if vertical {
				dc.DrawRectangle(ax, ay+b-0.5, w, 1)
			} else {
				dc.DrawRectangle(ax+b-0.5, ay, 1, h)
			}
		}
		_ = dc.Fill()
	}
}
