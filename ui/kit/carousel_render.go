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
	dotRects   []rendering.Rect
	prevRect   rendering.Rect
	nextRect   rendering.Rect
	w, h       float64
}

// BuildCarousel constructs one Carousel render subtree.
func BuildCarousel(ctx ScopeCtx, p CarouselProps) *CarouselInstance {
	c := ctx.Normalize()
	in := &CarouselInstance{props: p, ctx: c, r: ResolveCarousel(c.Theme)}
	in.cur = CarouselCurrent(p)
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
	if in.props.Height > 0 {
		return in.props.Height
	}
	return 200
}

// refresh rebuilds the paint face + hit rects.
func (in *CarouselInstance) refresh() {
	in.r = ResolveCarousel(in.ctx.Theme)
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
	if in.props.BeforeChange != nil {
		in.props.BeforeChange(in.cur, idx)
	}
	if !in.props.CurrentSet {
		in.cur = idx
	}
	if in.props.OnChange != nil {
		in.props.OnChange(idx)
	}
	in.refresh()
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
	// 当前面板内容（居中标题+正文）。
	if in.cur >= 0 && in.cur < len(in.props.Panels) {
		p := in.props.Panels[in.cur]
		white := theme.Hex("#ffffff")
		if p.Title != "" {
			tw := in.measure(p.Title, in.ctx.Theme.FontSizeLG)
			in.paintText(pc, p.Title, (size.Width-tw)/2, size.Height/2-in.ctx.Theme.FontSizeLG, in.ctx.Theme.FontSizeLG, white)
		}
		if p.Body != "" {
			tw := in.measure(p.Body, r.ArrowSize/2)
			_ = tw
			bw := in.measure(p.Body, in.ctx.Theme.FontSize)
			in.paintText(pc, p.Body, (size.Width-bw)/2, size.Height/2+4, in.ctx.Theme.FontSize, white)
		}
	}
	// 指示点。
	for i, rc := range in.dotRects {
		c := r.DotColor
		if i == in.cur {
			c = r.DotActiveColor
		}
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, rc.Max.X-rc.Min.X, rc.Max.Y-rc.Min.Y, in.r.DotHeight/2, c.R, c.G, c.B, c.A)
	}
	// 箭头。
	if in.props.Arrows {
		in.paintArrow(pc, in.prevRect, true)
		in.paintArrow(pc, in.nextRect, false)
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
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *CarouselInstance) measure(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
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
	in.props = p
	if p.CurrentSet {
		in.cur = p.Current
	}
	in.refresh()
}
