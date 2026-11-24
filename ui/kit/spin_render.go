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

// spin_render.go — Spin 实例（旋转环 + 描述 + percent）。转圈动画属动态效果
// （DIFF 挂账），静态窗画一个圆弧环 + 缺口表示 spinner。

import (
	"time"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SpinInstance owns one mounted Spin render tree.
type SpinInstance struct {
	props   SpinProps
	ctx     ScopeCtx
	r       SpinResolved
	face    *rendering.RenderBox
	outer   rendering.RenderObject
	w, h    float64
	shownAt time.Time // delay 计时起点
}

// BuildSpin constructs one Spin render subtree.
func BuildSpin(ctx ScopeCtx, p SpinProps) *SpinInstance {
	c := ctx.Normalize()
	in := &SpinInstance{props: p, ctx: c, r: ResolveSpin(c.Theme)}
	in.refresh()
	return in
}

// IsSpinning reports the live spinning state (facts).
func (in *SpinInstance) IsSpinning() bool { return SpinIsSpinning(in.props) }

// Size reports the spin edges.
func (in *SpinInstance) Size() (float64, float64) { return in.w, in.h }

// refresh rebuilds the paint face + size.
func (in *SpinInstance) refresh() {
	in.r = ResolveSpin(in.ctx.Theme)
	dot := SpinDotSize(in.props, in.r.DotSize, in.r.DotSizeSM, in.r.DotSizeLG)
	in.w, in.h = dot, dot
	desc := SpinDescription(in.props)
	if desc != "" {
		in.h = dot + 8 + in.r.FontSize*in.ctx.Theme.LineHeight
		probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		dw := probe.MeasureWidth(desc)
		if dw > in.w {
			in.w = dw
		}
	}
	// fullscreen：铺满宿主（宽高按视口，遮罩底）。
	if in.props.Fullscreen {
		in.w = 400
		in.h = 300
	}
	// delay：首次渲染时刻记录（spinning 延迟显示，防止闪烁；静态窗按首帧即显）。
	if in.props.Delay > 0 && in.shownAt.IsZero() && SpinIsSpinning(in.props) {
		in.shownAt = time.Now().Add(time.Duration(in.props.Delay) * time.Millisecond)
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("spin-" + in.props.TrackID)
	in.outer = in.face
}

// delayElapsed reports whether the delay window has passed (delay).
func (in *SpinInstance) delayElapsed() bool {
	if in.props.Delay <= 0 || in.shownAt.IsZero() {
		return true
	}
	return !time.Now().Before(in.shownAt)
}

// paint draws the spinner ring (+ description + percent).
func (in *SpinInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil || !SpinIsSpinning(in.props) {
		return
	}
	// delay：延迟窗口内不画（防闪烁）。
	if !in.delayElapsed() {
		return
	}
	r := in.r
	// fullscreen：铺满遮罩底。
	if in.props.Fullscreen {
		m := in.ctx.Theme.ColorBgMask
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, m.R, m.G, m.B, m.A)
	}
	dot := SpinDotSize(in.props, r.DotSize, r.DotSizeSM, r.DotSizeLG)
	stroke := dot / 8
	if stroke < 2 {
		stroke = 2
	}
	radius := dot/2 - stroke/2
	cx := size.Width / 2
	cy := dot/2 + (size.Height-dot)/2
	if !in.props.Fullscreen {
		cy = dot / 2
	}
	// 轨道环（淡）。
	railCol := theme.RGBA(0, 0, 0, 0)
	_ = railCol
	rendering.StrokeArc(pc, cx, cy, radius, 0, 360, stroke, r.DotColor.R, r.DotColor.G, r.DotColor.B, r.DotColor.A*0.2)
	// 旋转弧（约 90°，静态表示 spinner 一帧）。
	rendering.StrokeArc(pc, cx, cy, radius, -90, 0, stroke, r.DotColor.R, r.DotColor.G, r.DotColor.B, r.DotColor.A)
	// 描述。
	desc := SpinDescription(in.props)
	if desc != "" {
		tw := in.measure(desc)
		in.paintText(pc, desc, (size.Width-tw)/2, dot+8, r.FontSize, r.DescColor)
	}
	// percent。
	if in.props.PercentSet {
		txt := itoaInt(int(in.props.Percent+0.5)) + "%"
		tw := in.measure(txt)
		in.paintText(pc, txt, (size.Width-tw)/2, cy-r.FontSize/2, r.FontSize, r.DescColor)
	}
}

func (in *SpinInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *SpinInstance) measure(text string) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

// Outer returns the render root.
func (in *SpinInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *SpinInstance) updateProps(p SpinProps) {
	in.props = p
	in.refresh()
}
