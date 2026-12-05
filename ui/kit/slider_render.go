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

// slider_render.go — Slider 实例模式（region 五态机 + OnTapAt/OnDragMove/
// OnDragEnd 三通道 + 状态解析油漆——rail/track/handle/dots 全 paint 面读
// 活态，拖动吸附零重建；tooltip 浮层挂账 F4）。

import (
	"math"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// SliderInstance owns one mounted Slider render tree.
type SliderInstance struct {
	props   SliderProps
	ctx     ScopeCtx
	r       ResolvedSlider
	minN    float64 // 归一化 min/max（官方默认 0/100——零值 Max 归一）
	maxN    float64
	value   float64 // 非受控活值（受控时读 props.Value）
	track   *rendering.RenderBox
	region  *behavior.InteractiveRegion
	outer   rendering.RenderObject
	dragged bool // 本次 press 已拖动（up 时 onAfterChange 语义）
}

// BuildSlider constructs one slider render subtree.
func BuildSlider(ctx ScopeCtx, p SliderProps) *SliderInstance {
	c := ctx.Normalize()
	in := &SliderInstance{props: p, ctx: c, r: ResolveSlider(c.Theme, p)}
	in.minN, in.maxN = SliderRange(p)
	in.value = p.DefaultValue
	in.refresh()
	return in
}

// Value reports the live value face.
func (in *SliderInstance) Value() float64 {
	if in.props.ValueSet {
		return in.props.Value
	}
	return in.value
}

// hoverActive reports the live region hover state.
func (in *SliderInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

// pressedActive reports the live pressed state.
func (in *SliderInstance) pressedActive() bool {
	return in.region != nil && in.region.States().Has(scope.StatePressed)
}

// refresh rebuilds all paint surfaces（根链身份稳定；paint 闭包读活值）.
func (in *SliderInstance) refresh() {
	p := in.props
	r := in.r
	pw, ph := r.Width, r.RootH
	if p.IsVertical() {
		pw, ph = r.RootH, r.Width
	}
	in.track = prim.NewCustomPaint(pw, ph, in.paintTrack, true, nil)
	in.track.SetDebugName("slider-track-" + p.TrackID)

	outer := rendering.RenderObject(in.track)
	if !p.Disabled {
		in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: p.TrackID, Disabled: false, Focusable: true,
		}, in.track)
		in.region.SetDebugName("slider-" + p.TrackID)
		in.region.OnTapAt = in.onTapAt
		in.region.OnDragMove = in.onDragMove
		in.region.OnDragEnd = in.onDragEnd
		outer = in.region
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			node.OnKey = in.keyDown
			node.OnActivate = nil
		}
	}
	in.outer = outer
}

// paintTrack draws rail+track+handle+dots per live state（官方 genBaseStyle）.
func (in *SliderInstance) paintTrack(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	hover := in.hoverActive()
	pressed := in.pressedActive()
	v := in.Value()

	if in.props.IsVertical() {
		in.paintTrackVertical(pc, size)
		return
	}
	// rail（hover colorFillSecondary）。
	railBg := r.RailBg
	if hover && !in.props.Disabled {
		railBg = r.RailBgHover
	}
	railY := (r.RootH - r.RailSize) / 2
	rendering.FillRoundRect(pc, 0, railY, size.Width, r.RailSize, r.RailSize/2,
		railBg.R, railBg.G, railBg.B, railBg.A)

	// track（active 段；hover trackHoverBg；disabled containerDisabled）。
	trackBg := r.TrackBg
	if hover && !in.props.Disabled {
		trackBg = r.TrackBgHover
	}
	if in.props.Disabled {
		trackBg = r.TrackBgDisabled
	}
	hx := r.SliderHandleX(v, in.minN, in.maxN)
	if hx > 0 {
		rendering.FillRoundRect(pc, 0, railY, hx+r.HandleSize/2, r.RailSize, r.RailSize/2,
			trackBg.R, trackBg.G, trackBg.B, trackBg.A)
	}

	// dots（step 刻度：dots=true 时逐 step 画 8px 圆，命中段用 active 边）。
	if in.props.Dots && in.props.Step > 0 {
		for sv := in.minN; sv <= in.maxN+1e-9; sv += in.props.Step {
			dx := r.SliderHandleX(sv, in.minN, in.maxN) + r.HandleSize/2
			dy := r.RootH / 2
			active := sv <= v+1e-9
			border := r.DotBorderColor
			if active {
				border = r.DotActiveBorder
			}
			rendering.FillCircle(pc, dx, dy, r.DotSize/2, 1, 1, 1, 1)
			rendering.StrokeCircle(pc, dx, dy, r.DotSize/2, 1, border.R, border.G, border.B, border.A)
		}
	}

	// handle（白底圆+边框；hover 放大 16px+2.5 边；拖动/active colorPrimary；
	// disabled 灰实色）。handle 收尾颜色。
	hsize := r.HandleSize
	lw := r.HandleLineWidth
	handleCol := r.HandleColor
	if in.props.Disabled {
		handleCol = r.HandleDisabledC
	} else if pressed || in.dragged {
		handleCol = r.HandleActiveCol
	} else if hover {
		handleCol = r.TrackBgHover
		lw = r.HandleLineWidthHover
	}
	if hover && !in.props.Disabled {
		hsize = r.HandleSizeHover
	}
	rendering.FillCircle(pc, hx+r.HandleSize/2, r.RootH/2, hsize/2, 1, 1, 1, 1)
	rendering.StrokeCircle(pc, hx+r.HandleSize/2, r.RootH/2, hsize/2-lw/2, lw,
		handleCol.R, handleCol.G, handleCol.B, handleCol.A)
}

// FocusNode exposes the keyboard focus node（窗口焦点注册用）.
func (in *SliderInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// keyDown implements official keyboard stepping: arrows ±step, PageUp/Down
// ±10·step, Home/End to bounds（keyboard=false 时不消费）.
func (in *SliderInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed || in.props.Disabled || !in.props.KeyboardEnabled() {
		return false
	}
	step := in.props.Step
	if step <= 0 {
		step = 1
	}
	delta := 0.0
	switch e.KeyCode {
	case 0xFF51, 0xFF54: // Left / Down
		delta = -step
	case 0xFF53, 0xFF52: // Right / Up
		delta = step
	case 0xFF55: // PageUp
		delta = step * 10
	case 0xFF56: // PageDown
		delta = -step * 10
	case 0xFF50: // Home
		in.setValue(in.minN)
		in.afterKeyboard()
		return true
	case 0xFF57: // End
		in.setValue(in.maxN)
		in.afterKeyboard()
		return true
	default:
		return false
	}
	next := in.Value() + delta
	next = in.minN + math.Round((next-in.minN)/step)*step
	if next < in.minN {
		next = in.minN
	}
	if next > in.maxN {
		next = in.maxN
	}
	in.setValue(next)
	in.afterKeyboard()
	return true
}

// afterKeyboard fires onChangeComplete for one keyboard step.
func (in *SliderInstance) afterKeyboard() {
	if in.props.OnAfterChange != nil {
		in.props.OnAfterChange(in.Value())
	}
}

// paintTrackVertical draws the vertical rail/track/handle/dots (官方
// orientation vertical：min 在底端).
func (in *SliderInstance) paintTrackVertical(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	hover := in.hoverActive()
	pressed := in.pressedActive()
	v := in.Value()
	length := size.Height

	railBg := r.RailBg
	if hover && !in.props.Disabled {
		railBg = r.RailBgHover
	}
	railX := (size.Width - r.RailSize) / 2
	rendering.FillRoundRect(pc, railX, 0, r.RailSize, length, r.RailSize/2,
		railBg.R, railBg.G, railBg.B, railBg.A)

	trackBg := r.TrackBg
	if hover && !in.props.Disabled {
		trackBg = r.TrackBgHover
	}
	if in.props.Disabled {
		trackBg = r.TrackBgDisabled
	}
	off := r.SliderHandleX(v, in.minN, in.maxN)
	cy := length - (off + r.HandleSize/2)
	if trackH := length - cy; trackH > 0 {
		rendering.FillRoundRect(pc, railX, cy, r.RailSize, trackH, r.RailSize/2,
			trackBg.R, trackBg.G, trackBg.B, trackBg.A)
	}

	if in.props.Dots && in.props.Step > 0 {
		for sv := in.minN; sv <= in.maxN+1e-9; sv += in.props.Step {
			dy := length - (r.SliderHandleX(sv, in.minN, in.maxN) + r.HandleSize/2)
			dx := size.Width / 2
			active := sv <= v+1e-9
			border := r.DotBorderColor
			if active {
				border = r.DotActiveBorder
			}
			rendering.FillCircle(pc, dx, dy, r.DotSize/2, 1, 1, 1, 1)
			rendering.StrokeCircle(pc, dx, dy, r.DotSize/2, 1, border.R, border.G, border.B, border.A)
		}
	}

	hsize := r.HandleSize
	lw := r.HandleLineWidth
	handleCol := r.HandleColor
	if in.props.Disabled {
		handleCol = r.HandleDisabledC
	} else if pressed || in.dragged {
		handleCol = r.HandleActiveCol
	} else if hover {
		handleCol = r.TrackBgHover
		lw = r.HandleLineWidthHover
	}
	if hover && !in.props.Disabled {
		hsize = r.HandleSizeHover
	}
	cx := size.Width / 2
	rendering.FillCircle(pc, cx, cy, hsize/2, 1, 1, 1, 1)
	rendering.StrokeCircle(pc, cx, cy, hsize/2-lw/2, lw,
		handleCol.R, handleCol.G, handleCol.B, handleCol.A)
}

// axisPos maps a hit point into the inline axis（vertical 从底端起算）.
func (in *SliderInstance) axisPos(x, y float64) float64 {
	if in.props.IsVertical() {
		return in.r.Width - y
	}
	return x
}

// onTapAt 跳转吸附（点击轨道 → handle 中心对位 x → snap）.
func (in *SliderInstance) onTapAt(x, y float64) {
	if n := in.FocusNode(); n != nil {
		n.RequestFocus()
	}
	next := in.r.SliderSnap(in.axisPos(x, y), in.minN, in.maxN, in.props.Step)
	in.dragged = false
	in.setValue(next)
}

// onDragMove 拖动吸附（press-drag 期间连续 move → snap）.
func (in *SliderInstance) onDragMove(x, y float64) {
	next := in.r.SliderSnap(in.axisPos(x, y), in.minN, in.maxN, in.props.Step)
	in.dragged = true
	in.setValue(next)
}

// onDragEnd 收尾（官方 onChangeComplete/onAfterChange）.
func (in *SliderInstance) onDragEnd() {
	if in.props.OnAfterChange != nil {
		in.props.OnAfterChange(in.Value())
	}
	in.dragged = false
	in.repaintState()
}

func (in *SliderInstance) setValue(next float64) {
	if !in.props.ValueSet {
		in.value = next
	}
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
	in.repaintState()
}

// repaintState repaints paint-only faces on state flip.
func (in *SliderInstance) repaintState() {
	if in.track != nil {
		in.track.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *SliderInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the track edges.
func (in *SliderInstance) Size() (float64, float64) {
	if in.props.IsVertical() {
		return in.r.RootH, in.r.Width
	}
	return in.r.Width, in.r.RootH
}

// updateProps swaps props and refreshes.
func (in *SliderInstance) updateProps(p SliderProps) {
	in.props = p
	in.r = ResolveSlider(in.ctx.Theme, p)
	in.minN, in.maxN = SliderRange(p)
	in.refresh()
}
