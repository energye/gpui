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

import (
	"math"

	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// cardShadowLayers 是官方 boxShadowCard 三层（offsetY/blur/spread/alpha）.
var cardShadowLayers = [3]struct {
	offsetY, blur, spread, alpha float64
}{
	{1, 2, -2, 0.16},
	{3, 6, 0, 0.12},
	{5, 12, 4, 0.09},
}

// borderlessShadowElevation 是 borderless 静置影的近似（DIFF-008：官方
// boxShadowTertiary 0 1px 2px 0 rgba(0,0,0,0.03)，黑 0.12 → 有效 0.03）。
const borderlessShadowElevation = 1.0

// CardInstance owns one mounted Card render tree（Tag/IconCard 实例模式：
// 根链 canvas→clip→shadow→region 一次构建身份稳定；props/hover 变化只走
// 油漆面与内容重建，根身份永不变换）。
//
// 摆位全部走 AbsoluteBox 显式坐标：decor FixedW/SizedBox 只钉自身尺寸不产生
// tight child 约束，widget 组合的 flex head 行按上级 max（页宽）拉伸溢出卡宽
// （extra region x=1117 vs 卡 x=24 实证 2026-11-22）。几何全部对齐官方
// components/card/style/index.ts（6.5.1）：head minHeight+paddingLG+底部
// 1px 分隔、body paddingLG、inner body 竖 padding 横 bodyPadding、meta
// margin -2px 0 + 8px 段距、actions borderTop + li margin 8px 0 + 均分格 +
// 竖分隔线、hoverable hover 描边消隐 + cardShadow、borderless 静置
// boxShadowTertiary。
type CardInstance struct {
	props CardProps
	ctx   scope.Ctx
	face  Face
	res   ResolvedCard
	w, h  float64

	canvas       *rendering.AbsoluteBox      // 内容根（身份稳定）
	clip         *rendering.RenderClipRRect  // 圆角裁剪（裁 border AA，同 decor 语义）
	shadow       *rendering.RenderBox        // 阴影层（clip 外：圆角裁剪会截掉卡外阴影）
	region       *behavior.InteractiveRegion // hoverable 五态机
	outer        rendering.RenderObject
	bg           *rendering.RenderBox // 状态解析背景油漆（fill+border）
	bodyRect     rendering.Rect
	headTabsRect rendering.Rect

	kids []rendering.RenderObject // canvas 内容孩子（重建可摘除）
}

// BuildCard constructs one card render subtree. face 来自 BuildContext.Face()
// （nil 走默认字回退，同 Tag）。
func BuildCard(ctx scope.Ctx, p CardProps, face Face) *CardInstance {
	c := ctx.Normalize()
	in := &CardInstance{props: p, ctx: c, face: face, res: ResolveCard(c.Theme, p)}
	in.w, in.h = p.W, p.H
	in.intrinsicSize()
	in.canvas = rendering.NewAbsoluteBox(in.w, in.h)
	in.clip = rendering.NewRenderClipRRect(in.canvas)
	in.clip.FixedWidth, in.clip.FixedHeight = in.w, in.h
	in.clip.Radius = in.res.Radius
	in.refreshContent()
	in.shadow = prim.NewCustomPaint(in.w, in.h, in.paintShadow, true, in.clip)
	in.shadow.SetDebugName("card-shadow")
	if in.res.Hoverable {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: p.TrackID}, in.shadow)
		in.region.SetDebugName("interactive-" + p.TrackID)
		in.region.OnStateChange = in.repaintState
		in.outer = in.region
	} else {
		in.outer = in.shadow
	}
	return in
}

// refreshContent rebuilds all canvas children from live props/res（背景/文字/
// 分隔/操作区全量重建；根链身份不变）。背景油漆读活态，hover 切换不进这里。
func (in *CardInstance) refreshContent() {
	for _, k := range in.kids {
		in.canvas.RemoveChild(k)
	}
	in.kids = in.kids[:0]
	p, r, seed := in.props, in.res, in.ctx.Theme
	W, H := in.w, in.h
	rtl := in.ctx.Dir == scope.DirRTL

	in.bg = prim.NewCustomPaint(W, H, in.paintBg, false, nil)
	in.bg.SetDebugName("card-bg")
	in.place(in.bg, 0, 0)

	y := 0.0
	// Card tabs header（Tabs thin adapter，state 层叠加 bar）。
	if p.headTabsH > 0 {
		in.headTabsRect = rendering.Rect{Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: p.headTabsW, Y: p.headTabsH}}
		y = p.headTabsH
	} else if p.Title != "" || p.Extra != "" || p.Type == "inner" {
		// head 背景：官方 headerBg 组件 token 默认 transparent；inner 覆盖
		// colorFillAlter；Styles.HeaderBg 类型化覆盖（C11）。
		headBg := theme.Color{}
		if p.Type == "inner" || p.Styles.HeaderBg != nil {
			headBg = r.InnerHeadBg
		}
		if headBg.A > 0 {
			hb := prim.NewDecoratedBox(W, r.HeaderHeight, PrimDecorSpec{Bg: headBg}, nil)
			hb.SetDebugName("card-head-bg")
			in.place(hb, 0, 0)
		}
		// head 底分隔线（官方 head borderBottom lineWidth colorBorderSecondary）
		sep := prim.NewDecoratedBox(W, r.BorderWidth, PrimDecorSpec{Bg: r.BorderColor}, nil)
		sep.SetDebugName("card-head-sep")
		in.place(sep, 0, r.HeaderHeight-r.BorderWidth)

		exw := 0.0
		if p.Extra != "" {
			extra := in.newLabel(p.Extra, seed.FontSize, 0, r.ExtraColor, 0, false)
			exw = extra.MeasureWidth(p.Extra)
			ey := (r.HeaderHeight - seed.FontHeight) / 2
			ex := cardExtraX(rtl, W, r.HeaderPadding, exw)
			if p.ExtraHref != "" {
				er := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: p.TrackID + "-extra"}, extra)
				er.SetDebugName("interactive-" + p.TrackID + "-extra")
				er.OnTap = func() {
					if in.props.OnExtraClick != nil {
						in.props.OnExtraClick()
					}
				}
				in.place(er, ex, ey)
			} else {
				in.place(extra, ex, ey)
			}
		}
		if p.Title != "" {
			// 官方 title flex:1 + textEllipsis：可用宽 = head 内宽 - extra
			tw := W - 2*r.HeaderPadding - exw
			title := in.newLabel(p.Title, r.HeaderFontSize, text.FontWeight(seed.FontWeightStrong),
				seed.ColorTextHeading, tw, true)
			in.place(title, cardTextX(rtl, W, r.HeaderPadding, tw, title.MeasureWidth(p.Title)),
				(r.HeaderHeight-r.HeaderFontSize*seed.LineHeightLG)/2)
		}
		y = r.HeaderHeight
	}

	// body（官方 body padding bodyPadding；inner 竖 padding 横 bodyPadding）
	bodyPadX, bodyPadY := r.BodyPadding, r.BodyPadding
	if p.Type == "inner" && r.Size != "small" {
		bodyPadY = seed.Padding
	}
	bodyY := y + bodyPadY
	if p.bodyW > 0 || p.bodyH > 0 {
		in.bodyRect = rendering.Rect{Min: rendering.Point{X: bodyPadX, Y: bodyY}, Max: rendering.Point{X: bodyPadX + p.bodyW, Y: bodyY + p.bodyH}}
	} else if r.Loading {
		// 兼容：无 Skeleton 注入时保持空 body（C12 结构保留）。
	} else if p.Meta != nil {
		// 官方 meta margin -2px 0；section 段距 marginXS；title 单行省略。
		my := bodyY - 2
		if p.Meta.Title != "" {
			mt := in.newLabel(p.Meta.Title, r.MetaTitleSize, text.FontWeight(r.MetaTitleWeight),
				r.MetaTitleColor, W-2*bodyPadX, true)
			in.place(mt, cardTextX(rtl, W, bodyPadX, W-2*bodyPadX, mt.MeasureWidth(p.Meta.Title)), my)
			my += r.MetaTitleSize*seed.LineHeightLG + seed.MarginXS
		}
		if p.Meta.Description != "" {
			md := in.newLabel(p.Meta.Description, seed.FontSize, 0, r.MetaDescColor, W-2*bodyPadX, false)
			in.place(md, cardTextX(rtl, W, bodyPadX, W-2*bodyPadX, md.MeasureWidth(p.Meta.Description)), my)
		}
	} else if p.Children != "" {
		body := in.newLabel(p.Children, seed.FontSize, 0, seed.ColorText, W-2*bodyPadX, false)
		in.place(body, cardTextX(rtl, W, bodyPadX, W-2*bodyPadX, body.MeasureWidth(p.Children)), bodyY)
	}

	// actions（官方：borderTop + li margin 8px 0 + 均分格 + 竖分隔线 + 图标
	// colorIcon；strip 高 = 1 + paddingSM + fontHeight + paddingSM）
	if n := len(p.Actions); n > 0 {
		lineH, liM := seed.FontHeight, seed.PaddingSM
		stripH := r.BorderWidth + liM + lineH + liM
		y0 := H - stripH
		tb := prim.NewDecoratedBox(W, r.BorderWidth, PrimDecorSpec{Bg: r.BorderColor}, nil)
		tb.SetDebugName("card-actions-sep")
		in.place(tb, 0, y0)
		stBg := prim.NewDecoratedBox(W, stripH-r.BorderWidth, PrimDecorSpec{Bg: seed.ColorBgContainer}, nil)
		stBg.SetDebugName("card-actions-bg")
		in.place(stBg, 0, y0+r.BorderWidth)
		cell := W / float64(n)
		icY := y0 + r.BorderWidth + liM + (lineH-seed.FontSize)/2
		for i, a := range p.Actions {
			ip := DefaultIconProps(a)
			ip.Variant = "outlined"
			ip.Size, ip.SizeSet = seed.FontSize, true
			ip.Color, ip.ColorSet = colorString(seed.ColorTextTertiary), true
			box := BuildIconBox(in.ctx, ip, seed.FontSize, "")
			in.place(box.Outer, cardActionX(rtl, W, cell, seed.FontSize, i), icY)
			if i < n-1 {
				vs := prim.NewDecoratedBox(r.BorderWidth, stripH-r.BorderWidth, PrimDecorSpec{Bg: r.BorderColor}, nil)
				vs.SetDebugName("card-actions-vsep")
				in.place(vs, float64(i+1)*cell, y0+r.BorderWidth)
			}
		}
	}
}

// cardTextX right-aligns a measured label under RTL（LTR keeps left edge）.
func cardTextX(rtl bool, containerW, padding, maxW, textW float64) float64 {
	if textW > maxW {
		textW = maxW
	}
	if rtl {
		return containerW - padding - textW
	}
	return padding
}

// cardExtraX anchors the header extra at the inline-end edge.
func cardExtraX(rtl bool, w, padding, extraW float64) float64 {
	if rtl {
		return padding
	}
	return w - padding - extraW
}

// cardActionX mirrors the action cells（首个 action 在 RTL 最右）.
func cardActionX(rtl bool, w, cell, icon float64, i int) float64 {
	if rtl {
		return w - float64(i+1)*cell + (cell-icon)/2
	}
	return float64(i)*cell + (cell-icon)/2
}

// place adds child on the canvas at (x, y) and tracks it for rebuild.
func (in *CardInstance) place(child rendering.RenderObject, x, y float64) {
	in.canvas.Place(child, x, y)
	in.kids = append(in.kids, child)
}

// newLabel builds one seed-styled label（真字：face 来自窗口，nil 走默认回退）.
func (in *CardInstance) newLabel(s string, size float64, weight text.FontWeight, color theme.Color, maxWidth float64, ellipsis bool) *rendering.RenderText {
	st := prim.TextStyle{FontSize: size, Color: color, HasColor: true, Weight: weight}
	lp := prim.LabelProps{Text: s, Style: st, Seed: in.ctx.Theme, Face: in.face, MaxWidth: maxWidth}
	if ellipsis {
		lp.MaxLines = 1
		lp.Ellipsis = true
	}
	return prim.NewLabel(lp)
}

// hoverActive reports the live region hover state（油漆时读，不触发重建）.
func (in *CardInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// paintBg draws fill + border；hoverable hover 时描边消隐（官方
// hoverable:hover borderColor transparent）。
func (in *CardInstance) paintBg(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil {
		return
	}
	r := in.res
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	if r.ShowBorder && !in.hoverActive() {
		bd := r.BorderColor
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, r.Radius, r.BorderWidth, bd.R, bd.G, bd.B, bd.A)
	}
}

// paintShadow draws the drop shadow layer（clip 外，卡外阴影不被裁）.
func (in *CardInstance) paintShadow(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil {
		return
	}
	r := in.res
	switch {
	case r.Hoverable && in.hoverActive():
		for _, l := range cardShadowLayers {
			rendering.DrawBoxShadow(pc, 0, 0, size.Width, size.Height, r.Radius,
				0, l.offsetY, l.blur, l.spread, 0, 0, 0, l.alpha)
		}
	case !r.ShowBorder:
		rendering.DrawRoundRectShadow(pc, 0, 0, size.Width, size.Height, r.Radius,
			borderlessShadowElevation, 0, 0, 0, 0.12)
	}
}

// repaintState repaints the two state-resolved paints on hover flip.
func (in *CardInstance) repaintState() {
	if in.shadow != nil {
		in.shadow.MarkNeedsPaint()
	}
	if in.bg != nil {
		in.bg.MarkNeedsPaint()
	}
}

// intrinsicSize fills W/H when unset（官方包裹自动撑满的桌面显式等价：宽 =
// 单行最大内容宽 + 左右 body padding，高 = 各段实测和）。
func (in *CardInstance) intrinsicSize() {
	p, seed, r := in.props, in.ctx.Theme, in.res
	if in.w > 0 && in.h > 0 {
		return
	}
	measure := func(s string, size float64, weight text.FontWeight) float64 {
		if s == "" {
			return 0
		}
		return in.newLabel(s, size, weight, theme.Color{}, 0, false).MeasureWidth(s)
	}
	maxf := func(a, b float64) float64 {
		if b > a {
			return b
		}
		return a
	}
	if in.w <= 0 {
		mw := 0.0
		if p.Title != "" {
			mw = maxf(mw, measure(p.Title, r.HeaderFontSize, text.FontWeight(seed.FontWeightStrong)))
		}
		if p.Extra != "" {
			mw = maxf(mw, measure(p.Extra, seed.FontSize, 0))
		}
		if p.bodyW > 0 {
			mw = maxf(mw, p.bodyW)
		}
		if p.headTabsW > 0 {
			mw = maxf(mw, p.headTabsW)
		}
		if p.Meta != nil {
			mw = maxf(mw, measure(p.Meta.Title, r.MetaTitleSize, text.FontWeight(r.MetaTitleWeight)))
			mw = maxf(mw, measure(p.Meta.Description, seed.FontSize, 0))
		} else if p.Children != "" {
			mw = maxf(mw, measure(p.Children, seed.FontSize, 0))
		}
		if n := len(p.Actions); n > 0 {
			mw = maxf(mw, float64(n)*seed.FontSize*2)
		}
		in.w = mw + 2*r.BodyPadding
	}
	if in.h <= 0 {
		h := 0.0
		if p.headTabsH > 0 {
			h += p.headTabsH
		} else if p.Title != "" || p.Extra != "" || p.Type == "inner" {
			h += r.HeaderHeight
		}
		bodyPadY := r.BodyPadding
		if p.Type == "inner" && r.Size != "small" {
			bodyPadY = seed.Padding
		}
		h += bodyPadY
		if p.bodyH > 0 {
			h += p.bodyH
		} else if p.Meta != nil {
			h += r.MetaTitleSize*seed.LineHeightLG + seed.MarginXS +
				intrinsicLines(p.Meta.Description, seed.FontSize, in.w-2*r.BodyPadding, measure, seed)
		} else if p.Children != "" {
			h += intrinsicLines(p.Children, seed.FontSize, in.w-2*r.BodyPadding, measure, seed)
		}
		h += bodyPadY
		if len(p.Actions) > 0 {
			h += r.BorderWidth + seed.PaddingSM*2 + seed.FontHeight
		}
		in.h = h
	}
}

// intrinsicLines estimates the wrapped line advance of one body text.
func intrinsicLines(s string, size, maxW float64,
	measure func(string, float64, text.FontWeight) float64, seed theme.Tokens) float64 {
	if s == "" {
		return 0
	}
	tw := measure(s, size, 0)
	lines := 1.0
	if maxW > 0 && tw > maxW {
		lines = math.Ceil(tw / maxW)
	}
	return lines * size * seed.LineHeight
}

// BodyRect reports the measured Widget body slot rect (component coords).
func (in *CardInstance) BodyRect() rendering.Rect { return in.bodyRect }

// HeadTabsRect reports the measured Card tabs header rect.
func (in *CardInstance) HeadTabsRect() rendering.Rect { return in.headTabsRect }

// Outer returns the render root（shadow 层或 hover region）.
func (in *CardInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the card box edges.
func (in *CardInstance) Size() (float64, float64) { return in.w, in.h }

// updateProps swaps props and refreshes content（根身份不变；hoverable 开关
// 变化由 state 层重建实例——根 region 存在性不可原地变换）。
func (in *CardInstance) updateProps(p CardProps) {
	in.props = p
	in.w, in.h = p.W, p.H
	in.intrinsicSize()
	in.res = ResolveCard(in.ctx.Theme, p)
	if in.canvas.FixedWidth != in.w || in.canvas.FixedHeight != in.h {
		in.canvas.FixedWidth, in.canvas.FixedHeight = in.w, in.h
		in.clip.FixedWidth, in.clip.FixedHeight = in.w, in.h
		if in.shadow != nil {
			in.shadow.FixedWidth, in.shadow.FixedHeight = in.w, in.h
		}
	}
	in.refreshContent()
}
