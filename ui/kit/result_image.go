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

// result_image.go — Result 404/500/403 内置插画 painter（数据 verbatim 见
// result_illustrations.go；实色 hex 产品插画；path-d 走 Empty 同款包级缓存）。

import (
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// resultGlyph is one verbatim SVG element（官方插画单层 g：path/circle，实色
// fill/stroke；Opacity 0 = 1）.
type resultGlyph struct {
	D           string
	Circle      bool
	CX, CY, R   float64
	Fill        string
	Stroke      string
	StrokeW     float64
	Opacity     float64
}

// paintResultIllustration draws one glyph set scaled to size（官方外层 g
// fillRule=evenodd；SVG 默认 stroke-width 1）.
func paintResultIllustration(pc *rendering.PaintContext, size rendering.Size, glyphs []resultGlyph, srcW, srcH float64) {
	if pc == nil || pc.DC == nil || size.Width <= 0 || srcW <= 0 {
		return
	}
	s := size.Width / srcW
	pc.DC.Push()
	pc.DC.Scale(s, s)
	for _, g := range glyphs {
		op := g.Opacity
		if op <= 0 {
			op = 1
		}
		var p *render.Path
		if g.Circle {
			p = rendering.NewPath()
			p.Circle(g.CX, g.CY, g.R)
		} else {
			p = emptyPath(g.D)
			if p == nil {
				continue
			}
		}
		if g.Fill != "" {
			c := theme.Hex(g.Fill)
			pc.DC.SetFillRule(render.FillRuleEvenOdd)
			pc.DC.SetRGBA(c.R, c.G, c.B, c.A*op)
			pc.DC.DrawPath(p)
			_ = pc.DC.Fill()
		}
		if g.Stroke != "" {
			c := theme.Hex(g.Stroke)
			lw := g.StrokeW
			if lw <= 0 {
				lw = 1
			}
			pc.DC.SetRGBA(c.R, c.G, c.B, c.A*op)
			pc.DC.SetLineWidth(lw)
			pc.DC.DrawPath(p)
			_ = pc.DC.Stroke()
		}
	}
	pc.DC.Pop()
}
