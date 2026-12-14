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

// carousel_render.go — Carousel 实例（走马灯：当前面板 + 指示点 + 箭头）。
// 面板切换：指示点点击 / 箭头点击 / (autoplay 属动态效果挂 DIFF)；当前面板
// 居中绘制，其余隐藏。fade/scrollx 动效挂 DIFF，静态画当前面板。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// CarouselInstance owns one mounted Carousel render tree.
type CarouselInstance struct {
	props  CarouselProps
	ctx    ScopeCtx
	r      CarouselResolved
	cur    int
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// 命中区。
	dotRects []rendering.Rect
	prevRect rendering.Rect
	nextRect rendering.Rect
	w, h     float64
	// 官方 scrollx/fade 过渡 + autoplay 定时（同一 ticker）。
	prevIdx       int
	phaze         float64
	transitionDir float64
	animating     bool
	autoElapsed   float64
	autoplayDone  bool
	motionOn      bool
	motionDur     float64
	onMotionStart func()
}

// BuildCarousel constructs one Carousel render subtree.
func BuildCarousel(ctx ScopeCtx, p CarouselProps) *CarouselInstance {
	c := ctx.Normalize()
	in := &CarouselInstance{props: p, ctx: c, r: ResolveCarousel(c.Theme)}
	in.cur = CarouselCurrent(p)
	in.prevIdx = in.cur
	in.phaze = 1
	in.refresh()
	return in
}

// Current reports the live slide index (facts).
func (in *CarouselInstance) Current() int { return in.cur }

// PanelCount reports the panel count (facts).
func (in *CarouselInstance) PanelCount() int { return len(in.props.Panels) }

// Size reports the carousel edges.
func (in *CarouselInstance) Size() (float64, float64) { return in.w, in.h }

func (in *CarouselInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 480
}

func (in *CarouselInstance) height() float64 {
	if in.props.AdaptiveHeight && len(in.props.Panels) > 0 {
		cur := in.cur
		if cur < 0 {
			cur = 0
		}
		if cur >= len(in.props.Panels) {
			cur = len(in.props.Panels) - 1
		}
		return carouselPanelHeight(in.ctx.Theme, in.props.Panels[cur])
	}
	if in.props.Height > 0 {
		return in.props.Height
	}
	return 200
}

// carouselPanelHeight estimates the current slide block height for the
// official adaptiveHeight lane（title/body 行盒 + 上下留白）.
func carouselPanelHeight(seed theme.Tokens, panel CarouselPanel) float64 {
	h := 48.0
	if panel.Title != "" {
		h += seed.FontSizeLG * seed.LineHeightLG
	}
	if panel.Body != "" {
		h += seed.FontSize * seed.LineHeight
	}
	return h
}

// refresh rebuilds the paint face + hit rects.
func (in *CarouselInstance) refresh() {
	in.r = ResolveCarousel(in.ctx.Theme)
	in.motionOn = in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
	in.motionDur = float64(in.props.Speed) / 1000
	if in.motionDur <= 0 {
		in.motionDur = 0.5
	}
	in.w, in.h = in.width(), in.height()
	// 指示点位置。
	in.dotRects = in.dotRects[:0]
	n := len(in.props.Panels)
	if n > 0 && CarouselDots(in.props) {
		dotY := in.h - in.r.DotOffset - in.r.DotHeight
		if in.props.DotPlacement == "top" {
			dotY = in.r.DotOffset
		}
		sp := 2 * in.r.DotGap // 官方 li marginInline=dotGap（两侧）→ 相邻间隔 2×dotGap
		totalW := 0.0
		for i := 0; i < n; i++ {
			dw := in.r.DotWidth
			if i == in.cur {
				dw = in.r.DotActiveWidth
			}
			totalW += dw + sp
		}
		x := (in.w-totalW)/2 + in.r.DotGap
		for i := 0; i < n; i++ {
			dw := in.r.DotWidth
			if i == in.cur {
				dw = in.r.DotActiveWidth
			}
			in.dotRects = append(in.dotRects, rendering.Rect{
				Min: rendering.Point{X: x, Y: dotY},
				Max: rendering.Point{X: x + dw, Y: dotY + in.r.DotHeight},
			})
			x += dw + sp
		}
	}
	// 箭头位置。
	if in.props.Arrows {
		cy := in.h / 2
		in.prevRect = rendering.Rect{Min: rendering.Point{X: in.r.ArrowOffset, Y: cy - in.r.ArrowSize/2}, Max: rendering.Point{X: in.r.ArrowOffset + in.r.ArrowSize, Y: cy + in.r.ArrowSize/2}}
		in.nextRect = rendering.Rect{Min: rendering.Point{X: in.w - in.r.ArrowOffset - in.r.ArrowSize, Y: cy - in.r.ArrowSize/2}, Max: rendering.Point{X: in.w - in.r.ArrowOffset, Y: cy + in.r.ArrowSize/2}}
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("carousel-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// onTapAt routes dot / arrow clicks to slide changes.
func (in *CarouselInstance) onTapAt(x, y float64) {
	for i, rc := range in.dotRects {
		if rectContains(rc, x, y) {
			in.gotoSlide(i)
			return
		}
	}
	if in.props.Arrows {
		if rectContains(in.prevRect, x, y) {
			in.gotoSlide(in.cur - 1)
			return
		}
		if rectContains(in.nextRect, x, y) {
			in.gotoSlide(in.cur + 1)
			return
		}
	}
}

func (in *CarouselInstance) gotoSlide(idx int) {
	n := len(in.props.Panels)
	if n == 0 {
		return
	}
	if in.props.WaitForAnimate && in.animating {
		return
	}
	if CarouselInfinite(in.props) {
		idx = (idx%n + n) % n
	} else {
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
	}
	if idx == in.cur {
		return
	}
	old := in.cur
	if in.props.BeforeChange != nil {
		in.props.BeforeChange(old, idx)
	}
	if !in.props.CurrentSet {
		in.cur = idx
	}
	if in.props.OnChange != nil {
		in.props.OnChange(idx)
	}
	in.prevIdx = old
	in.autoElapsed = 0
	in.autoplayDone = false
	dir := 1.0
	if idx < old {
		dir = -1
	}
	if !in.props.CurrentSet {
		in.startTransition(old, idx, dir)
	}
	in.refresh()
}

// carouselFade reports fade effect (effect=fade or legacy fade=true).
func (in *CarouselInstance) carouselFade() bool {
	return in.props.Fade || in.props.Effect == "fade"
}

// startTransition starts scrollx/fade from old to next（controlled target may lag）.
func (in *CarouselInstance) startTransition(old, next int, dir float64) {
	if !in.motionOn || old == next || len(in.props.Panels) == 0 {
		in.phaze = 1
		in.animating = false
		return
	}
	in.phaze = 0
	in.transitionDir = dir
	in.animating = true
	if in.onMotionStart != nil {
		in.onMotionStart()
	}
}

// carouselEase consumes official easing string（linear/ease/ease-in/out/in-out）.
func carouselEase(name string, p float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	switch name {
	case "ease":
		return motionEase(p)
	case "ease-in":
		return cubicBezierY(p, 0.42, 0, 1, 1)
	case "ease-out":
		return cubicBezierY(p, 0, 0, 0.58, 1)
	case "ease-in-out":
		return cubicBezierY(p, 0.42, 0, 0.58, 1)
	default: // linear / 未支持值
		return p
	}
}

// dotDurationOn reports the official autoplay.dotDuration progress fill lane.
func (in *CarouselInstance) dotDurationOn() bool {
	return in.props.Autoplay && in.props.DotDuration && CarouselDots(in.props) && in.motionOn && !in.autoplayDone
}

// dotProgress returns the active dot fill fraction (0..1) over autoplaySpeed.
func (in *CarouselInstance) dotProgress() float64 {
	if !in.dotDurationOn() {
		return 0
	}
	spd := float64(in.props.AutoplaySpeed) / 1000
	if spd <= 0 {
		spd = 3
	}
	p := in.autoElapsed / spd
	if p < 0 {
		p = 0
	} else if p > 1 {
		p = 1
	}
	return p
}

// needsTicker reports transition or autoplay activity.
func (in *CarouselInstance) needsTicker() bool {
	if in.animating {
		return true
	}
	if !in.props.Autoplay || len(in.props.Panels) < 2 || in.autoplayDone {
		return false
	}
	return in.motionOn
}

// advanceMotion steps transition and autoplay（autoplaySpeed 默认 3000ms）.
func (in *CarouselInstance) advanceMotion(dt float64) bool {
	if in.animating {
		in.phaze += dt / in.motionDur
		if in.phaze >= 1 {
			in.phaze = 1
			in.animating = false
		}
	}
	if in.props.Autoplay && len(in.props.Panels) > 1 && !in.autoplayDone && in.motionOn {
		spd := float64(in.props.AutoplaySpeed) / 1000
		if spd <= 0 {
			spd = 3
		}
		in.autoElapsed += dt
		if in.autoElapsed >= spd && !in.animating {
			in.autoElapsed = 0
			n := len(in.props.Panels)
			next := in.cur + 1
			if next >= n {
				if CarouselInfinite(in.props) {
					next = 0
				} else {
					in.autoplayDone = true
					return in.needsTicker()
				}
			}
			old := in.cur
			if in.props.BeforeChange != nil {
				in.props.BeforeChange(old, next)
			}
			in.cur = next
			in.prevIdx = old
			if in.props.OnChange != nil {
				in.props.OnChange(next)
			}
			in.startTransition(old, next, 1)
			in.refresh()
		}
	}
	if (in.animating || in.dotDurationOn()) && in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.needsTicker()
}

// paint draws the current panel + dots + arrows.
func (in *CarouselInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	// 面板底（当前面板）。
	bg := in.ctx.Theme.ColorBgSpotlight
	rendering.FillRect(pc, 0, 0, size.Width, size.Height, bg.R, bg.G, bg.B, bg.A)
	// 面板内容：静态只画当前；过渡时按 effect 交叉/平移。
	if in.animating && in.prevIdx >= 0 && in.prevIdx < len(in.props.Panels) && in.cur >= 0 && in.cur < len(in.props.Panels) {
		e := carouselEase(in.props.Easing, in.phaze)
		pc.PushClipRect(0, 0, size.Width, size.Height)
		if in.carouselFade() {
			in.paintPanel(pc, in.props.Panels[in.prevIdx], 0, size, 1-e)
			in.paintPanel(pc, in.props.Panels[in.cur], 0, size, e)
		} else {
			dir := in.transitionDir
			if dir == 0 {
				dir = 1
			}
			in.paintPanel(pc, in.props.Panels[in.prevIdx], -dir*e*size.Width, size, 1)
			in.paintPanel(pc, in.props.Panels[in.cur], dir*(1-e)*size.Width, size, 1)
		}
		pc.PopClip()
	} else if in.cur >= 0 && in.cur < len(in.props.Panels) {
		in.paintPanel(pc, in.props.Panels[in.cur], 0, size, 1)
	}
	// 指示点。
	for i, rc := range in.dotRects {
		dw := rc.Max.X - rc.Min.X
		dh := rc.Max.Y - rc.Min.Y
		if i == in.cur && in.dotDurationOn() {
			// 官方 li::after：width 0→dotActiveWidth、ease-out、duration=autoplaySpeed；
			// 底为 20% 透明点色，已走完的部分画全亮点色。
			base := r.DotActiveColor
			base.A *= 0.2
			rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, dw, dh, in.r.DotHeight/2, base.R, base.G, base.B, base.A)
			if p := in.dotProgress(); p > 0 {
				c := r.DotActiveColor
				rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, dw*p, dh, in.r.DotHeight/2, c.R, c.G, c.B, c.A)
			}
			continue
		}
		c := r.DotColor
		if i == in.cur {
			c = r.DotActiveColor
		}
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, dw, dh, in.r.DotHeight/2, c.R, c.G, c.B, c.A)
	}
	// 箭头。
	if in.props.Arrows {
		in.paintArrow(pc, in.prevRect, true)
		in.paintArrow(pc, in.nextRect, false)
	}
}

// paintPanel draws one centered title/body with horizontal offset + opacity.
func (in *CarouselInstance) paintPanel(pc *rendering.PaintContext, p CarouselPanel, offset float64, size rendering.Size, alpha float64) {
	if alpha <= 0 {
		return
	}
	white := theme.Hex("#ffffff")
	white.A *= alpha
	if p.Title != "" {
		tw := in.measure(p.Title, in.ctx.Theme.FontSizeLG)
		in.paintText(pc, p.Title, (size.Width-tw)/2+offset, size.Height/2-in.ctx.Theme.FontSizeLG, in.ctx.Theme.FontSizeLG, white)
	}
	if p.Body != "" {
		bw := in.measure(p.Body, in.ctx.Theme.FontSize)
		in.paintText(pc, p.Body, (size.Width-bw)/2+offset, size.Height/2+4, in.ctx.Theme.FontSize, white)
	}
}

func (in *CarouselInstance) paintArrow(pc *rendering.PaintContext, rc rendering.Rect, left bool) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	cx := rc.Min.X + w/2
	cy := rc.Min.Y + h/2
	name := "right"
	if left {
		name = "left"
	}
	sz := in.r.ArrowSize
	c := in.r.ArrowColor
	pc.Save()
	pc.Translate(cx-sz/2, cy-sz/2)
	if !prim.PaintAntdIcon(pc, sz, name, "outlined", c, c, false) {
		path := rendering.NewPath()
		const s = 4.0
		if left {
			path.MoveTo(cx+s/2, cy-s)
			path.LineTo(cx+s/2, cy+s)
			path.LineTo(cx-s, cy)
		} else {
			path.MoveTo(cx-s/2, cy-s)
			path.LineTo(cx-s/2, cy+s)
			path.LineTo(cx+s, cy)
		}
		path.Close()
		rendering.FillPath(pc, path, c.R, c.G, c.B, c.A)
	}
	pc.RestoreCanvas()
}

func (in *CarouselInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

func (in *CarouselInstance) measure(text string, fontSize float64) float64 {
	return measureKitText(in.ctx, text, fontSize, 400)
}

// Outer returns the render root.
func (in *CarouselInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *CarouselInstance) updateProps(p CarouselProps) {
	old := in.cur
	in.props = p
	if p.CurrentSet {
		in.cur = p.Current
	}
	if in.cur != old {
		in.prevIdx = old
		in.autoElapsed = 0
		in.autoplayDone = false
		in.startTransition(old, in.cur, func() float64 {
			if in.cur < old {
				return -1
			}
			return 1
		}())
	}
	in.refresh()
}
