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

// refresh rebuilds the fill-width skeleton paint box.
func (in *SkeletonInstance) refresh() {
	in.r = ResolveSkeleton(in.ctx.Theme, in.props)
	box := prim.NewCustomPaint(0, in.skeletonHeight(), in.paint, true, nil)
	box.FillParent = true // 官方 .ant-skeleton width:100%（填满父宽）
	box.SetDebugName("skeleton-" + in.props.TrackID)
	in.outer = box
}

// paint draws avatar + title + paragraph bars（按容器宽度百分比；官方 width:100%）.
func (in *SkeletonInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	W := size.Width
	if W <= 0 {
		return
	}
	from := r.GradientFrom
	descX := 0.0
	if r.HasAvatar {
		if r.AvatarSquare {
			rendering.FillRoundRect(pc, 0, 0, r.AvatarSize, r.AvatarSize, r.BlockRadius, from.R, from.G, from.B, from.A)
		} else {
			rendering.FillCircle(pc, r.AvatarSize/2, r.AvatarSize/2, r.AvatarSize/2, from.R, from.G, from.B, from.A)
		}
		descX = r.AvatarSize + 16 // 官方 header paddingInlineEnd=padding
	}
	contentW := W - descX
	y := 0.0
	if r.HasTitle {
		if r.HasAvatar {
			y = 12 // 官方 with-avatar title marginBlockStart=marginSM
		}
		tw := contentW
		if r.TitleWidthPct > 0 {
			tw = contentW * r.TitleWidthPct / 100
		}
		rendering.FillRoundRect(pc, descX, y, tw, r.TitleHeight, r.BlockRadius, from.R, from.G, from.B, from.A)
		y += r.TitleHeight
		if r.HasParagraph {
			if r.HasAvatar {
				y += r.ParaMarginTop // 官方 with-avatar title+paragraph marginBlockStart
			} else {
				y += r.TitleGapSM // 官方 title+paragraph marginBlockStart=controlHeightSM
			}
		}
	}
	if r.HasParagraph {
		for i := 0; i < r.ParaRows; i++ {
			w := contentW
			if i == r.ParaRows-1 && r.ParaLastPct > 0 {
				w = contentW * r.ParaLastPct / 100
			}
			rendering.FillRoundRect(pc, descX, y, w, r.ParaLiHeight, r.BlockRadius, from.R, from.G, from.B, from.A)
			y += r.ParaLiHeight + r.ParaRowGap
		}
	}
}

// skeletonHeight computes the painted content extent (matches paint()).
func (in *SkeletonInstance) skeletonHeight() float64 {
	r := in.r
	y := 0.0
	if r.HasTitle {
		if r.HasAvatar {
			y = 12
		}
		y += r.TitleHeight
		if r.HasParagraph {
			if r.HasAvatar {
				y += r.ParaMarginTop
			} else {
				y += r.TitleGapSM
			}
		}
	}
	if r.HasParagraph {
		for i := 0; i < r.ParaRows; i++ {
			y += r.ParaLiHeight
			if i < r.ParaRows-1 {
				y += r.ParaRowGap
			}
		}
	}
	if r.HasAvatar && r.AvatarSize > y {
		y = r.AvatarSize
	}
	if y == 0 {
		y = r.TitleHeight
	}
	return y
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
