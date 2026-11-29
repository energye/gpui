//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// affix_render.go — Affix 几何计算（固定态/Z 序/尺寸）。渲染由 state 的
// AbsoluteBox 承载子内容（固定时钉在视口 offsetTop/offsetBottom）。

// AffixInstance owns one Affix geometry snapshot (facts/tests).
type AffixInstance struct {
	props   AffixProps
	r       AffixResolved
	affixed bool
	w, h    float64
}

// BuildAffix constructs one Affix geometry snapshot.
func BuildAffix(ctx ScopeCtx, p AffixProps) *AffixInstance {
	c := ctx.Normalize()
	in := &AffixInstance{props: p}
	in.refresh(c)
	return in
}

// Affixed reports whether the wrapper is pinned.
func (in *AffixInstance) Affixed() bool { return in.affixed }

// Size reports the wrapper edges.
func (in *AffixInstance) Size() (float64, float64) { return in.w, in.h }

// ZIndex reports the fixed-layer z-index (zIndexBase + 10).
func (in *AffixInstance) ZIndex() float64 { return in.r.ZIndex }

// FixedTop reports the viewport top when pinned (top mode).
func (in *AffixInstance) FixedTop() float64 { return AffixFixedTop(in.props) }

// FixedBottom reports the viewport bottom inset when pinned (bottom mode).
func (in *AffixInstance) FixedBottom() float64 { return AffixFixedBottom(in.props) }

func (in *AffixInstance) refresh(c ScopeCtx) {
	in.r = ResolveAffix(c.Theme)
	in.affixed = AffixAffixed(in.props)
	in.w = in.props.Width
	if in.w <= 0 {
		in.w = 160
	}
	in.h = affixChildHeight(in.props)
}
