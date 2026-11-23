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

// affix_render.go — Affix 实例（固定定位包裹）。固定态时元素钉在 offsetTop/offsetBottom；
// 否则随内容流动。滚动联动（实时监听 scroll）挂 DIFF，静态窗按给定 ScrollY 判定。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// AffixInstance owns one mounted Affix render tree.
type AffixInstance struct {
	props  AffixProps
	ctx    ScopeCtx
	r      AffixResolved
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	w, h   float64
	affixed bool
}

// BuildAffix constructs one Affix render subtree.
func BuildAffix(ctx ScopeCtx, p AffixProps) *AffixInstance {
	c := ctx.Normalize()
	in := &AffixInstance{props: p, ctx: c, r: ResolveAffix(c.Theme)}
	in.refresh()
	return in
}

// Affixed reports the live affixed state (facts).
func (in *AffixInstance) Affixed() bool { return in.affixed }

// Size reports the affix edges.
func (in *AffixInstance) Size() (float64, float64) { return in.w, in.h }

// refresh rebuilds the paint face + affixed state.
func (in *AffixInstance) refresh() {
	in.r = ResolveAffix(in.ctx.Theme)
	in.affixed = AffixAffixed(in.props)
	if in.props.OnChange != nil {
		in.props.OnChange(in.affixed)
	}
	// 尺寸：固定态元素钉在视口顶部/底部，尺寸取内容。
	w := 120.0
	if in.props.ChildHeight > 0 {
		in.w, in.h = 120, in.props.ChildHeight
	} else {
		in.w, in.h = w, 32
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("affix-" + in.props.TrackID)
	in.outer = in.face
}

// paint draws the affixed element (placeholder box; content is host's).
func (in *AffixInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	// 固定态：主色底 + 边框表示 affixed；否则普通底。
	if in.affixed {
		bg := in.ctx.Theme.ColorPrimaryBg
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, bg.R, bg.G, bg.B, bg.A)
		border := in.ctx.Theme.ColorPrimary
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, 0, 1, border.R, border.G, border.B, border.A)
	} else {
		bg := in.r.Bg
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, bg.R, bg.G, bg.B, bg.A)
		border := in.ctx.Theme.ColorBorder
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, 0, 1, border.R, border.G, border.B, border.A)
	}
}

// Outer returns the render root.
func (in *AffixInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *AffixInstance) updateProps(p AffixProps) {
	in.props = p
	in.refresh()
}
