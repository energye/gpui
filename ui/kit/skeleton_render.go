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
	"strconv"
	"strings"

	"math"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SkeletonInstance owns one mounted Skeleton render tree.
type SkeletonInstance struct {
	props SkeletonProps
	ctx   ScopeCtx
	r     ResolvedSkeleton
	face  *rendering.RenderBox
	outer rendering.RenderObject
	// 官方 active 脉冲：background-position 100%→0，400% 背景宽，1.4s eae。
	phase float64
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
	box := prim.NewCustomPaint(in.props.elementW, in.skeletonHeight(), in.paint, true, nil)
	box.FillParent = true // 官方 .ant-skeleton width:100%（填满父宽）
	box.SetDebugName("skeleton-" + in.props.TrackID)
	in.face = box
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
	mirror := func(x, w float64) float64 {
		if in.ctx.Dir == ScopeDirRTL {
			return W - x - w
		}
		return x
	}
	if in.props.elementH > 0 {
		in.paintShape(pc, mirror(0, W), 0, W, in.props.elementH, in.props.elementRadius, in.props.elementCircle)
		return
	}
	descX := 0.0
	if r.HasAvatar {
		if r.AvatarSquare {
			in.paintShape(pc, mirror(0, r.AvatarSize), 0, r.AvatarSize, r.AvatarSize, r.BlockRadius, false)
		} else {
			in.paintShape(pc, mirror(0, r.AvatarSize), 0, r.AvatarSize, r.AvatarSize, r.AvatarSize/2, true)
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
		in.paintShape(pc, mirror(descX, tw), y, tw, r.TitleHeight, r.BlockRadius, false)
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
			if i < len(r.ParaWidths) && r.ParaWidths[i] != "" {
				w = skeletonRowWidth(r.ParaWidths[i], contentW)
			} else if i == r.ParaRows-1 && r.ParaLastPct > 0 {
				w = contentW * r.ParaLastPct / 100
			}
			in.paintShape(pc, mirror(descX, w), y, w, r.ParaLiHeight, r.BlockRadius, false)
			y += r.ParaLiHeight + r.ParaRowGap
		}
	}
}

// paintShape fills one skeleton block; active pulse draws the official
// 400% background gradient sweeping 100%→0 over 1.4s with CSS ease.
func (in *SkeletonInstance) paintShape(pc *rendering.PaintContext, x, y, w, h, radius float64, circle bool) {
	if w <= 0 || h <= 0 {
		return
	}
	from, to := in.r.GradientFrom, in.r.GradientTo
	if !in.pulseOn() {
		if circle {
			rendering.FillCircle(pc, x+w/2, y+h/2, w/2, from.R, from.G, from.B, from.A)
		} else {
			rendering.FillRoundRect(pc, x, y, w, h, radius, from.R, from.G, from.B, from.A)
		}
		return
	}
	clipR := radius
	if circle {
		clipR = w / 2
	}
	pc.PushClipRRect(x, y, w, h, clipR)
	defer pc.PopClip()
	if circle {
		rendering.FillCircle(pc, x+w/2, y+h/2, w/2, from.R, from.G, from.B, from.A)
	} else {
		rendering.FillRoundRect(pc, x, y, w, h, radius, from.R, from.G, from.B, from.A)
	}
	// 官方 background-size:400% 100%；bright stop 37%（=1.48w），两侧 25%/63%。
	bgLeft := -3 * w * (1 - motionEase(in.phase))
	xL, xM, xR := bgLeft+w, bgLeft+1.48*w, bgLeft+2.52*w
	paintSeg := func(x0, x1 float64, c0, c1 theme.Color) {
		s0, s1 := x0, x1
		if s0 < x {
			s0 = x
		}
		if s1 > x+w {
			s1 = x + w
		}
		if s1 <= s0 {
			return
		}
		rendering.FillLinearGradient(pc, s0, y, s1-s0, h, x0, y, x1, y,
			c0.R, c0.G, c0.B, c0.A, c1.R, c1.G, c1.B, c1.A)
	}
	paintSeg(xL, xM, from, to)
	paintSeg(xM, xR, to, from)
}

// pulseOn reports the active infinite pulse gate（reduced-motion = static）.
func (in *SkeletonInstance) pulseOn() bool {
	return in.props.Active && in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// motionRunning reports whether the active pulse needs the frame ticker.
func (in *SkeletonInstance) motionRunning() bool { return in.pulseOn() }

// advanceMotion advances the 1.4s background-position cycle.
func (in *SkeletonInstance) advanceMotion(dt float64) bool {
	if !in.pulseOn() {
		in.phase = 0
		if in.face != nil {
			in.face.MarkNeedsPaint()
		}
		return false
	}
	in.phase = math.Mod(in.phase+dt/1.4, 1)
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return true
}

// skeletonRowWidth parses one official paragraph width spec.
func skeletonRowWidth(spec string, contentW float64) float64 {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return contentW
	}
	pct := strings.HasSuffix(spec, "%")
	spec = strings.TrimSuffix(spec, "%")
	spec = strings.TrimSuffix(spec, "px")
	v, err := strconv.ParseFloat(strings.TrimSpace(spec), 64)
	if err != nil || v <= 0 {
		return contentW
	}
	if pct {
		return contentW * v / 100
	}
	if v > contentW {
		return contentW
	}
	return v
}

// skeletonHeight computes the painted content extent (matches paint()).
func (in *SkeletonInstance) skeletonHeight() float64 {
	if in.props.elementH > 0 {
		return in.props.elementH
	}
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
