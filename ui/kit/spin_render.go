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
	"math"
	"strconv"
	"time"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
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
	// 官方旋转：45° 起始的 dot 容器 1.2s/圈线性；四点 opacity 1s alternate。
	phase float64
	// fullscreen PopupHost overlay.
	popups    *PopupRegistry
	popupID   string
	viewportW float64
	viewportH float64
	scroll    float64
	outerRO   rendering.RenderObject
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
		in.h = dot + in.r.DescGap + in.r.FontSize*in.ctx.Theme.LineHeight
		probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		dw := probe.MeasureWidth(desc)
		if dw > in.w {
			in.w = dw
		}
	}
	// fullscreen：铺满宿主（宽高按视口，遮罩底）。
	if in.props.Fullscreen {
		in.w, in.h = 400, 300
		if in.viewportW > 0 && in.viewportH > 0 {
			in.w, in.h = in.viewportW, in.viewportH
		}
	}
	// delay：首次渲染时刻记录（spinning 延迟显示，防止闪烁；静态窗按首帧即显）。
	if in.props.Delay > 0 && in.shownAt.IsZero() && SpinIsSpinning(in.props) {
		in.shownAt = time.Now().Add(time.Duration(in.props.Delay) * time.Millisecond)
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("spin-" + in.props.TrackID)
	in.outer = in.face
	in.outerRO = in.face
}

// SetWindow wires the PopupHost overlay for fullscreen mode.
func (in *SpinInstance) SetWindow(w *Window) {
	if w == nil {
		return
	}
	in.popups = w.Popups()
	if a, b := w.Size(); a > 0 && b > 0 {
		in.viewportW, in.viewportH = float64(a), float64(b)
	}
	in.scroll = w.PageScrollY()
	if in.props.Fullscreen {
		in.refresh()
	}
}

// SyncPopup registers/clears the fullscreen overlay.
func (in *SpinInstance) SyncPopup() {
	if in.popups == nil {
		return
	}
	if !in.props.Fullscreen || !SpinIsSpinning(in.props) {
		in.popups.Clear(in.popupID)
		return
	}
	vw, vh := in.viewportW, in.viewportH
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	in.popupID = "spin-fullscreen-" + in.props.TrackID
	anchor := rendering.NewRect(0, in.scroll, vw, in.scroll+vh)
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: vw, Height: vh, Placement: overlay.TopLeft,
		Content: renderObjectWidget{ro: in.outer},
	})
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
	cx := size.Width / 2
	cy := dot/2 + (size.Height-dot)/2
	if !in.props.Fullscreen {
		cy = dot / 2
	}
	// 官方：非 percent=四点旋转符（colorPrimary）；percent=环进度。
	if in.props.PercentSet {
		in.paintProgress(pc, cx, cy, dot, r.DotColor, in.props.Percent)
	} else {
		in.paintDots(pc, cx, cy, dot, r.DotColor)
	}
	// 描述（gap=paddingSM）。
	desc := SpinDescription(in.props)
	if desc != "" {
		tw := in.measure(desc)
		in.paintText(pc, desc, (size.Width-tw)/2, dot+r.DescGap, r.FontSize, r.DescColor)
	}
}

// paintDots draws the official 4-dot spinner（四点围成方、整体旋转 45°→菱形；静止帧）。
func (in *SpinInstance) paintDots(pc *rendering.PaintContext, cx, cy, dot float64, col theme.Color) {
	item := (dot - in.ctx.Theme.MarginXXS/2) / 2 // 官方 dot-item-size=(dotSize−marginXXS/2)/2
	if item <= 0 {
		item = dot / 4
	}
	rr := item / 2 * 0.75 // 官方 dot-item transform scale(0.75)
	d := (dot/2 - item/2) * math.Sqrt2
	pts := [4][2]float64{{cx, cy - d}, {cx + d, cy}, {cx, cy + d}, {cx - d, cy}}
	ops := [4]float64{1.0, 0.7, 0.4, 0.3} // 静止帧：官方动画的一瞬（首点峰值=实色主色）
	delays := [4]float64{0, 0.4, 0.8, 1.2}
	if in.motionOn() {
		ops = [4]float64{}
		for i := range ops {
			ops[i] = spinDotAlpha(in.phase, delays[i])
		}
		pc.Save()
		pc.RotateAbout(2*math.Pi*in.phase/1.2, cx, cy)
	}
	for i := 0; i < 4; i++ {
		rendering.FillRoundRect(pc, pts[i][0]-rr, pts[i][1]-rr, 2*rr, 2*rr, rr, col.R, col.G, col.B, col.A*ops[i])
	}
	if in.motionOn() {
		pc.RestoreCanvas()
	}
}

// spinDotAlpha mirrors the official 1s alternate 0.3↔1 opacity keyframes
// with per-dot delays（0/0.4/0.8/1.2s）.
func spinDotAlpha(t, delay float64) float64 {
	local := t - delay
	if local < 0 {
		return 0.3
	}
	cyc := math.Mod(local, 2)
	if cyc <= 1 {
		return 0.3 + 0.7*cyc
	}
	return 0.3 + 0.7*(2-cyc)
}

// motionOn reports the spin animation gate（percent/disabled/reduced = static）.
func (in *SpinInstance) motionOn() bool {
	return SpinIsSpinning(in.props) && !in.props.PercentSet && in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// motionRunning reports whether the rotation ticker must stay active.
func (in *SpinInstance) motionRunning() bool { return in.motionOn() }

// advanceMotion advances the 1.2s rotation; delay keeps phase at 0 until shown.
func (in *SpinInstance) advanceMotion(dt float64) bool {
	if !in.motionRunning() {
		in.phase = 0
		return false
	}
	if in.delayElapsed() {
		in.phase = math.Mod(in.phase+dt, 1.2)
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return true
}

// paintProgress draws the circular percent progress ring（官方 percent 环形进度）。
func (in *SpinInstance) paintProgress(pc *rendering.PaintContext, cx, cy, dot float64, col theme.Color, percent float64) {
	stroke := dot / 8
	if stroke < 2 {
		stroke = 2
	}
	radius := dot/2 - stroke/2
	rendering.StrokeArc(pc, cx, cy, radius, 0, 2*math.Pi, stroke, col.R, col.G, col.B, col.A*0.2)
	frac := percent / 100
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	if frac > 0 {
		rendering.StrokeArc(pc, cx, cy, radius, -math.Pi/2, -math.Pi/2+2*math.Pi*frac, stroke, col.R, col.G, col.B, col.A)
	}
	txt := strconv.Itoa(int(percent+0.5)) + "%"
	tw := in.measure(txt)
	in.paintText(pc, txt, cx-tw/2, cy-in.r.FontSize/2, in.r.FontSize, in.r.DescColor)
}

func (in *SpinInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

func (in *SpinInstance) measure(text string) float64 {
	return measureKitText(in.ctx, text, in.r.FontSize, 400)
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
