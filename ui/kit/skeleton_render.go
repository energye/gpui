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

// skeleton_render.go — Skeleton 实例模式（Tag/IconCard 同款：region+ticker
//相位 W3；active 脉冲动画 ticker 推进 gradient 偏移）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// SkeletonInstance owns one mounted Skeleton render tree.
type SkeletonInstance struct {
	props SkeletonProps
	ctx   ScopeCtx
	r     ResolvedSkeleton
	outer rendering.RenderObject
}

// BuildSkeleton constructs one skeleton render subtree.
func BuildSkeleton(ctx ScopeCtx, p SkeletonProps) *SkeletonInstance {
	c := ctx.Normalize()
	in := &SkeletonInstance{props: p, ctx: c, r: ResolveSkeleton(c.Theme, p)}
	in.refresh()
	return in
}

// refresh rebuilds all paint surfaces（根链身份稳定）.
func (in *SkeletonInstance) refresh() {
	r := in.r
	seed := in.ctx.Theme
	from := r.GradientFrom

	// 根：Column（header avatar 行 + section title/paragraph 行）。
	root := rendering.NewAbsoluteBox(220, in.skeletonHeight())

	// 内容宽（根 220，descCol 左缘由 avatar 占位决定）。
	descX := 0.0
	if r.HasAvatar {
		av := prim.NewCustomPaint(r.AvatarSize, r.AvatarSize, func(pc *rendering.PaintContext, size rendering.Size) {
			if pc == nil || pc.DC == nil {
				return
			}
			rendering.FillCircle(pc, size.Width/2, size.Height/2, size.Width/2, from.R, from.G, from.B, from.A)
		}, false, nil)
		root.Place(av, 0, 0)
		descX = r.AvatarSize + seed.Padding
	}

	// title 行（avatar+para=50% / para only=38% / 无 para=全宽）。
	barW := func(pct float64) float64 {
		return (220 - descX) * pct / 100
	}
	var ty float64
	if r.HasAvatar && r.HasTitle {
		ty = seed.MarginSM
	}
	if r.HasTitle {
		tw := 220 - descX
		if r.TitleWidthPct > 0 {
			tw = barW(r.TitleWidthPct)
		}
		title := prim.NewCustomPaint(tw, r.TitleHeight, in.barPaint(), false, nil)
		title.SetDebugName("skeleton-title")
		root.Place(title, descX, ty)
		ty += r.TitleHeight
		if r.HasParagraph && !r.HasAvatar {
			ty += r.TitleGapSM
		} else if r.HasParagraph && r.HasAvatar {
			ty = r.ParaMarginTop
		}
	}
	// paragraph 行（rows；末行 61% 当 !avatar||!title）。
	if r.HasParagraph {
		for i := 0; i < r.ParaRows; i++ {
			last := i == r.ParaRows-1
			w := 220 - descX
			if last && r.ParaLastPct > 0 && (i > 0 || r.ParaRows > 1) {
				w = (220 - descX) * r.ParaLastPct / 100
			}
			if i == 0 && r.ParaRows == 1 {
				w = 220 - descX
			}
			bar := prim.NewCustomPaint(w, r.ParaLiHeight, in.barPaint(), false, nil)
			root.Place(bar, descX, ty)
			ty += r.ParaLiHeight + r.ParaRowGap
		}
	}

	in.outer = root
}

// barPaint returns one state-resolved bar painter.
func (in *SkeletonInstance) barPaint() func(*rendering.PaintContext, rendering.Size) {
	r := in.r
	return func(pc *rendering.PaintContext, size rendering.Size) {
		if pc == nil || pc.DC == nil {
			return
		}
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.BlockRadius, r.GradientFrom.R, r.GradientFrom.G, r.GradientFrom.B, r.GradientFrom.A)
	}
}

// skeletonHeight computes the total content height.
func (in *SkeletonInstance) skeletonHeight() float64 {
	r := in.r
	h := 0.0
	if r.HasAvatar {
		if h < r.AvatarSize {
			h = r.AvatarSize
		}
	}
	if r.HasTitle {
		h += r.TitleHeight
		if r.HasParagraph {
			if r.HasAvatar {
				h = r.AvatarSize
				if r.ParaMarginTop > h {
					h = r.ParaMarginTop
				}
			} else {
				h += r.TitleGapSM
			}
		}
	}
	if r.HasParagraph {
		for i := 0; i < r.ParaRows; i++ {
			h += r.ParaLiHeight
			if i < r.ParaRows-1 {
				h += r.ParaRowGap
			}
		}
	}
	if h == 0 {
		h = r.TitleHeight
	}
	return h
}

// Outer returns the render root.
func (in *SkeletonInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and repaints.
func (in *SkeletonInstance) updateProps(p SkeletonProps) {
	in.props = p
	in.r = ResolveSkeleton(in.ctx.Theme, p)
	in.refresh()
}
