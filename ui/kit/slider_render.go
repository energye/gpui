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
// OnDragEnd 三通道 + 状态解析油漆——rail/track/handle/dots/marks 全 paint 面
// 读活态，拖动吸附零重建；range 双 handle；tooltip 值气泡走 F4 PopupHost）。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// SliderInstance owns one mounted Slider render tree.
type SliderInstance struct {
	props   SliderProps
	ctx     ScopeCtx
	r       ResolvedSlider
	minN    float64 // 归一化 min/max（官方默认 0/100——零值 Max 归一）
	maxN    float64
	values  []float64 // 活值（单值 len=1；range len=2 升序；受控读 props）
	track   *rendering.RenderBox
	region  *behavior.InteractiveRegion
	outer   rendering.RenderObject
	dragged bool // 本次 press 已拖动（up 时 onAfterChange 语义）
	// range：活动 handle（0/1；键盘与拖拽作用对象）。
	activeHandle int
	// marks 排序键（渲染与吸附共用）。
	markKeys []float64
	// tooltip 状态。
	tipHover bool
	tipFocus bool
	tipFace     *rendering.RenderBox
	tipText     string
	tipW        float64
	tipH        float64
	tipAnchored bool // 已用非零锚登记过（避免首帧重试无限循环）
	// popup 注册（F4，与 Tooltip 同机制）。
	popups               *PopupRegistry
	viewportW, viewportH float64
	scroll               float64
	popupID              string
	onChanged            func()
}

// BuildSlider constructs one slider render subtree.
func BuildSlider(ctx ScopeCtx, p SliderProps) *SliderInstance {
	c := ctx.Normalize()
	in := &SliderInstance{props: p, ctx: c, r: ResolveSlider(c.Theme, p)}
	in.popupID = p.TrackID + ".slider-tip"
	if p.TrackID == "" {
		in.popupID = fmt.Sprintf("slider-tip-%p", in)
	}
	in.minN, in.maxN = SliderRange(p)
	in.markKeys = SliderMarkValues(p.Marks)
	in.values = in.initialValues()
	in.refresh()
	return in
}

// initialValues derives the live value slice from props（受控读 props；非受控
// 读 default；range 排序 + 钳制）。
func (in *SliderInstance) initialValues() []float64 {
	if in.props.Range {
		var raw []float64
		if in.props.RangeValueSet {
			raw = in.props.RangeValue
		} else {
			raw = in.props.DefaultRangeValue
		}
		return in.normalizeRange(raw)
	}
	if in.props.ValueSet {
		return []float64{in.clampValue(in.props.Value)}
	}
	return []float64{in.clampValue(in.props.DefaultValue)}
}

// normalizeRange 归一化范围值到 [min,max] 升序二元组（缺省 [min,max]）。
func (in *SliderInstance) normalizeRange(raw []float64) []float64 {
	a, b := in.minN, in.maxN
	if len(raw) >= 2 {
		a, b = raw[0], raw[1]
	} else if len(raw) == 1 {
		a = raw[0]
	}
	a, b = in.clampValue(a), in.clampValue(b)
	if a > b {
		a, b = b, a
	}
	return []float64{a, b}
}

// clampValue clamps one value into [min,max] and snaps to the step/marks.
func (in *SliderInstance) clampValue(v float64) float64 {
	if v < in.minN {
		v = in.minN
	}
	if v > in.maxN {
		v = in.maxN
	}
	if in.props.Step > 0 {
		v = in.minN + math.Round((v-in.minN)/in.props.Step)*in.props.Step
		if v < in.minN {
			v = in.minN
		}
		if v > in.maxN {
			v = in.maxN
		}
	} else if len(in.markKeys) > 0 {
		v = SliderSnapToMarks(v, in.markKeys, in.minN, in.maxN)
	}
	return v
}

// Value reports the live value face（单值模式；range 返回低位 handle）。
func (in *SliderInstance) Value() float64 {
	if in.props.ValueSet && !in.props.Range {
		return in.props.Value
	}
	return in.values[0]
}

// ValueAt reports the live value of handle i（range 0/1；单值恒 i=0）。
func (in *SliderInstance) ValueAt(i int) float64 {
	if i < 0 || i >= len(in.values) {
		return 0
	}
	if in.props.ValueSet && !in.props.Range {
		return in.props.Value
	}
	if in.props.Range && in.props.RangeValueSet {
		vs := in.normalizeRange(in.props.RangeValue)
		if i < len(vs) {
			return vs[i]
		}
	}
	return in.values[i]
}

// RangeValues reports the sorted [v1,v2] in range mode（单值返回 [v]）.
func (in *SliderInstance) RangeValues() []float64 {
	out := make([]float64, len(in.values))
	for i := range in.values {
		out[i] = in.ValueAt(i)
	}
	return out
}

// IsRange reports range mode.
func (in *SliderInstance) IsRange() bool { return in.props.Range }

// markLabelH 返回 marks 标签预留高度（官方 with-marks 轨道下方标签区：
// marginBottom = controlHeightLG-controlSize，标签行盒在内）。
func (in *SliderInstance) markLabelH() float64 {
	if len(in.props.Marks) == 0 {
		return 0
	}
	return in.r.MarkFontSize*in.ctx.Theme.LineHeight + in.r.MarkGap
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
	pw, ph := in.boxSize()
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
		in.region.OnStateChange = in.onRegionState
		outer = in.region
		if node := in.FocusNode(); node != nil {
			node.TabIndex = 0
			node.OnKey = in.keyDown
			node.OnActivate = nil
			node.OnFocusChange = func(focused bool) {
				in.tipFocus = focused
				in.syncTooltipNow()
			}
		}
	}
	in.outer = outer
	in.buildTipFace()
	// 首帧 build 时 track 尚未布局（AbsRenderRect=0），不在此登记气泡；
	// lockOpen/defaultOpen 由 sliderState 在首帧后 Post 一次登记。
}

// boxSize returns the full paint box: marks 标签区在轨道下方（horizontal）/
// 右侧（vertical）。
func (in *SliderInstance) boxSize() (float64, float64) {
	r := in.r
	if in.props.IsVertical() {
		w := r.RootH
		if len(in.props.Marks) > 0 {
			w += in.markLabelW()
		}
		return w, r.Width
	}
	h := r.RootH
	if len(in.props.Marks) > 0 {
		h += in.markLabelH()
	}
	return r.Width, h
}

// markLabelW 返回纵向 marks 标签预留宽度（标签在轨道右侧）。
func (in *SliderInstance) markLabelW() float64 {
	maxW := 0.0
	for _, s := range in.props.Marks {
		w := in.measureText(s, in.r.MarkFontSize)
		if w > maxW {
			maxW = w
		}
	}
	return maxW + in.r.MarkGap
}

// coreOrigin 返回轨道核心区（rail 所在 RootH 区）相对 paint box 的偏移：
// horizontal 在标签区下方（y），vertical 在左（x）。
func (in *SliderInstance) coreOrigin() (float64, float64) {
	if in.props.IsVertical() {
		return 0, 0
	}
	if len(in.props.Marks) > 0 {
		return 0, in.markLabelH()
	}
	return 0, 0
}

// measureText measures one label width with the slider face.
func (in *SliderInstance) measureText(s string, fontSize float64) float64 {
	if s == "" {
		return 0
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  s,
		Style: prim.TextStyle{FontSize: fontSize, Weight: 400, LineMult: in.ctx.Theme.LineHeight},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	return lbl.MeasureWidth(s)
}

// paintTrack draws rail+track+handles+dots+marks per live state.
func (in *SliderInstance) paintTrack(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	if in.props.IsVertical() {
		in.paintTrackVertical(pc, size)
		return
	}
	r := in.r
	hover := in.hoverActive()
	pressed := in.pressedActive()
	ox, oy := in.coreOrigin()
	railY := oy + (r.RootH-r.RailSize)/2
	coreMidY := oy + r.RootH/2

	// rail（hover colorFillSecondary）。
	railBg := r.RailBg
	if hover && !in.props.Disabled {
		railBg = r.RailBgHover
	}
	rendering.FillRoundRect(pc, ox, railY, r.Width, r.RailSize, r.RailSize/2,
		railBg.R, railBg.G, railBg.B, railBg.A)

	// track 填充段：单值 0..v；range [v1,v2]（included=false + marks 不画）。
	if in.trackFillVisible() {
		trackBg := r.TrackBg
		if hover && !in.props.Disabled {
			trackBg = r.TrackBgHover
		}
		if in.props.Disabled {
			trackBg = r.TrackBgDisabled
		}
		fx0, fx1 := in.fillSpan()
		if fx1 > fx0+1e-9 {
			rendering.FillRoundRect(pc, ox+fx0, railY, fx1-fx0, r.RailSize, r.RailSize/2,
				trackBg.R, trackBg.G, trackBg.B, trackBg.A)
		}
	}

	// dots（step 刻度）。
	if in.props.Dots && in.props.Step > 0 {
		for sv := in.minN; sv <= in.maxN+1e-9; sv += in.props.Step {
			dx := ox + r.SliderHandleX(sv, in.minN, in.maxN) + r.HandleSize/2
			in.paintDot(pc, dx, coreMidY, in.dotActive(sv))
		}
	}

	// marks（轨道下方标签，无 tick——官方 mark 仅文本）。
	in.paintMarksHorizontal(pc, ox, oy, size)

	// handles。
	for i := 0; i < len(in.values); i++ {
		hx := ox + r.SliderHandleX(in.ValueAt(i), in.minN, in.maxN)
		in.paintHandle(pc, hx, oy+r.RootH/2, i, hover, pressed)
	}
}

// trackFillVisible reports whether the active track fill is drawn（官方
// included：仅 marks 场景 included=false 时隐藏）。
func (in *SliderInstance) trackFillVisible() bool {
	if len(in.props.Marks) > 0 && !in.props.IncludedEnabled() {
		return false
	}
	return true
}

// fillSpan returns the active fill span [x0,x1] in track-local axis coords.
func (in *SliderInstance) fillSpan() (float64, float64) {
	r := in.r
	if !in.props.Range {
		return 0, r.SliderHandleX(in.ValueAt(0), in.minN, in.maxN) + r.HandleSize/2
	}
	x0 := r.SliderHandleX(in.ValueAt(0), in.minN, in.maxN) + r.HandleSize/2
	x1 := r.SliderHandleX(in.ValueAt(1), in.minN, in.maxN) + r.HandleSize/2
	return x0, x1
}

// dotActive reports whether a dot value is inside the active span.
func (in *SliderInstance) dotActive(v float64) bool {
	if !in.props.Range {
		return v <= in.ValueAt(0)+1e-9
	}
	return v >= in.ValueAt(0)-1e-9 && v <= in.ValueAt(1)+1e-9
}

// paintDot draws one step dot.
func (in *SliderInstance) paintDot(pc *rendering.PaintContext, x, y float64, active bool) {
	r := in.r
	border := r.DotBorderColor
	if active {
		border = r.DotActiveBorder
	}
	rendering.FillCircle(pc, x, y, r.DotSize/2, 1, 1, 1, 1)
	rendering.StrokeCircle(pc, x, y, r.DotSize/2, 1, border.R, border.G, border.B, border.A)
}

// paintHandle draws handle i（白底圆+边框；hover 放大；拖动/active colorPrimary）。
func (in *SliderInstance) paintHandle(pc *rendering.PaintContext, hx, cy float64, i int, hover, pressed bool) {
	r := in.r
	hsize := r.HandleSize
	lw := r.HandleLineWidth
	handleCol := r.HandleColor
	active := pressed || in.dragged
	if in.props.Range {
		active = active && i == in.activeHandle
	}
	if in.props.Disabled {
		handleCol = r.HandleDisabledC
	} else if active {
		handleCol = r.HandleActiveCol
	} else if hover {
		handleCol = r.TrackBgHover
		lw = r.HandleLineWidthHover
	}
	if hover && !in.props.Disabled {
		hsize = r.HandleSizeHover
	}
	cx := hx + r.HandleSize/2
	rendering.FillCircle(pc, cx, cy, hsize/2, 1, 1, 1, 1)
	rendering.StrokeCircle(pc, cx, cy, hsize/2-lw/2, lw,
		handleCol.R, handleCol.G, handleCol.B, handleCol.A)
}

// paintMarksHorizontal draws mark labels below the track（官方 mark-text：
// 居中于 mark 位置，colorTextDescription / active colorText）。
func (in *SliderInstance) paintMarksHorizontal(pc *rendering.PaintContext, ox, oy float64, size rendering.Size) {
	if len(in.markKeys) == 0 {
		return
	}
	r := in.r
	labelY := oy + r.RootH + r.MarkGap
	for _, mv := range in.markKeys {
		label := in.props.Marks[mv]
		if label == "" {
			continue
		}
		mx := ox + r.SliderHandleX(mv, in.minN, in.maxN) + r.HandleSize/2
		col := r.MarkTextColor
		if in.dotActive(mv) {
			col = r.MarkTextActiveColor
		}
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  label,
			Style: prim.TextStyle{FontSize: r.MarkFontSize, Color: col, HasColor: true, Weight: 400, LineMult: in.ctx.Theme.LineHeight},
			Seed:  in.ctx.Theme,
			Face:  in.ctx.Face,
		})
		w := lbl.MeasureWidth(label)
		pc.PaintChildAt(lbl, mx-w/2, labelY)
	}
}

// FocusNode exposes the keyboard focus node（窗口焦点注册用）.
func (in *SliderInstance) FocusNode() *focus.FocusNode {
	if in == nil || in.region == nil {
		return nil
	}
	return in.region.Ctl().FocusNode()
}

// keyDown implements official keyboard stepping: arrows ±step, PageUp/Down
// ±10·step, Home/End to bounds（keyboard=false 时不消费；range 作用活动
// handle，且不越过另一 handle）.
func (in *SliderInstance) keyDown(e focus.KeyEvent) bool {
	if in == nil || !e.Pressed || in.props.Disabled || !in.props.KeyboardEnabled() {
		return false
	}
	step := in.props.Step
	if step <= 0 {
		step = 1
	}
	i := in.activeHandle
	if !in.props.Range {
		i = 0
	}
	cur := in.ValueAt(i)
	var next float64
	switch e.KeyCode {
	case 0xFF51, 0xFF54: // Left / Down
		next = cur - step
	case 0xFF53, 0xFF52: // Right / Up
		next = cur + step
	case 0xFF55: // PageUp
		next = cur + step*10
	case 0xFF56: // PageDown
		next = cur - step*10
	case 0xFF50: // Home
		next = in.minN
	case 0xFF57: // End
		next = in.maxN
	default:
		return false
	}
	next = in.minN + math.Round((next-in.minN)/step)*step
	// range 不交叉：handle0 上界 handle1，handle1 下界 handle0。
	if in.props.Range {
		if i == 0 && next > in.ValueAt(1) {
			next = in.ValueAt(1)
		}
		if i == 1 && next < in.ValueAt(0) {
			next = in.ValueAt(0)
		}
	}
	if next < in.minN {
		next = in.minN
	}
	if next > in.maxN {
		next = in.maxN
	}
	in.setValueAt(i, next)
	in.afterKeyboard()
	in.syncTooltipNow()
	return true
}

// afterKeyboard fires onChangeComplete for one keyboard step.
func (in *SliderInstance) afterKeyboard() {
	if in.props.Range {
		if in.props.OnRangeAfterChange != nil {
			in.props.OnRangeAfterChange(in.RangeValues())
		}
		return
	}
	if in.props.OnAfterChange != nil {
		in.props.OnAfterChange(in.Value())
	}
}

// paintTrackVertical draws the vertical rail/track/handles/dots/marks (官方
// orientation vertical：min 在底端；marks 标签在轨道右侧).
func (in *SliderInstance) paintTrackVertical(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	hover := in.hoverActive()
	pressed := in.pressedActive()
	length := size.Height

	railBg := r.RailBg
	if hover && !in.props.Disabled {
		railBg = r.RailBgHover
	}
	railX := (r.RootH - r.RailSize) / 2
	rendering.FillRoundRect(pc, railX, 0, r.RailSize, length, r.RailSize/2,
		railBg.R, railBg.G, railBg.B, railBg.A)

	if in.trackFillVisible() {
		trackBg := r.TrackBg
		if hover && !in.props.Disabled {
			trackBg = r.TrackBgHover
		}
		if in.props.Disabled {
			trackBg = r.TrackBgDisabled
		}
		fx0, fx1 := in.fillSpan()
		// 纵向：值越大越靠上，故填充段 y = [length-fx1, length-fx0]。
		y0, y1 := length-fx1, length-fx0
		if y1 > y0+1e-9 {
			rendering.FillRoundRect(pc, railX, y0, r.RailSize, y1-y0, r.RailSize/2,
				trackBg.R, trackBg.G, trackBg.B, trackBg.A)
		}
	}

	if in.props.Dots && in.props.Step > 0 {
		for sv := in.minN; sv <= in.maxN+1e-9; sv += in.props.Step {
			dy := length - (r.SliderHandleX(sv, in.minN, in.maxN) + r.HandleSize/2)
			in.paintDot(pc, r.RootH/2, dy, in.dotActive(sv))
		}
	}

	in.paintMarksVertical(pc, length)

	for i := 0; i < len(in.values); i++ {
		off := r.SliderHandleX(in.ValueAt(i), in.minN, in.maxN)
		cy := length - (off + r.HandleSize/2)
		in.paintHandle(pc, r.RootH/2-r.HandleSize/2, cy, i, hover, pressed)
	}
}

// paintMarksVertical draws mark labels to the right of the rail（官方 mark-text）。
func (in *SliderInstance) paintMarksVertical(pc *rendering.PaintContext, length float64) {
	if len(in.markKeys) == 0 {
		return
	}
	r := in.r
	labelX := r.RootH + r.MarkGap
	for _, mv := range in.markKeys {
		label := in.props.Marks[mv]
		if label == "" {
			continue
		}
		my := length - (r.SliderHandleX(mv, in.minN, in.maxN) + r.HandleSize/2)
		col := r.MarkTextColor
		if in.dotActive(mv) {
			col = r.MarkTextActiveColor
		}
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  label,
			Style: prim.TextStyle{FontSize: r.MarkFontSize, Color: col, HasColor: true, Weight: 400, LineMult: in.ctx.Theme.LineHeight},
			Seed:  in.ctx.Theme,
			Face:  in.ctx.Face,
		})
		h := r.MarkFontSize * in.ctx.Theme.LineHeight
		pc.PaintChildAt(lbl, labelX, my-h/2)
	}
}

// axisPos maps a hit point into the inline axis（vertical 从底端起算；扣掉
// 标签区偏移）。
func (in *SliderInstance) axisPos(x, y float64) float64 {
	if in.props.IsVertical() {
		return in.r.Width - y
	}
	return x
}

// snapAxis snaps one raw axis coordinate to a value（step 或 marks 吸附）。
func (in *SliderInstance) snapAxis(axis float64) float64 {
	if in.props.Step > 0 {
		return in.r.SliderSnap(axis, in.minN, in.maxN, in.props.Step)
	}
	if len(in.markKeys) > 0 {
		raw := in.r.SliderSnap(axis, in.minN, in.maxN, 0)
		return SliderSnapToMarks(raw, in.markKeys, in.minN, in.maxN)
	}
	return in.r.SliderSnap(axis, in.minN, in.maxN, 0)
}

// nearestHandle returns the handle index nearest to value v（range 点击/拖拽
// 目标判定；单值恒 0）。
func (in *SliderInstance) nearestHandle(v float64) int {
	if !in.props.Range {
		return 0
	}
	if math.Abs(v-in.ValueAt(0)) <= math.Abs(v-in.ValueAt(1)) {
		return 0
	}
	return 1
}

// onTapAt 点击：range 移动最近 handle，单值移动唯一 handle。
func (in *SliderInstance) onTapAt(x, y float64) {
	if n := in.FocusNode(); n != nil {
		n.RequestFocus()
	}
	next := in.snapAxis(in.axisPos(x, y))
	in.dragged = false
	if in.props.Range {
		in.activeHandle = in.nearestHandle(next)
		in.setValueAt(in.activeHandle, next)
	} else {
		in.setValueAt(0, next)
	}
	in.tipHover = true
	in.syncTooltipNow()
}

// onDragMove 拖动：range 锁定活动 handle（首帧按最近判定）后连续吸附。
func (in *SliderInstance) onDragMove(x, y float64) {
	next := in.snapAxis(in.axisPos(x, y))
	if in.props.Range && !in.dragged {
		in.activeHandle = in.nearestHandle(next)
	}
	in.dragged = true
	in.setValueAt(in.activeHandle, next)
	in.tipHover = true
	in.syncTooltipNow()
}

// onDragEnd 收尾（官方 onChangeComplete）。
func (in *SliderInstance) onDragEnd() {
	if in.props.Range {
		if in.props.OnRangeAfterChange != nil {
			in.props.OnRangeAfterChange(in.RangeValues())
		}
	} else if in.props.OnAfterChange != nil {
		in.props.OnAfterChange(in.Value())
	}
	in.dragged = false
	in.repaintState()
	in.syncTooltipNow()
}

// onRegionState reacts to hover flips（tooltip 悬停显示/隐藏）。
func (in *SliderInstance) onRegionState() {
	in.tipHover = in.hoverActive()
	in.syncTooltipNow()
	in.repaintState()
}

// setValueAt commits one handle value（range 保持升序、钳制交叉）。
func (in *SliderInstance) setValueAt(i int, next float64) {
	if in.props.Range {
		if i < 0 || i > 1 {
			i = 0
		}
		vals := []float64{in.ValueAt(0), in.ValueAt(1)}
		vals[i] = next
		if vals[0] > vals[1] {
			vals[0], vals[1] = vals[1], vals[0]
			// 交叉后活动 handle 跟随被拖值。
			if i == 0 {
				in.activeHandle = 1
			} else {
				in.activeHandle = 0
			}
		}
		if !in.props.RangeValueSet {
			in.values = vals
		}
		if in.props.OnRangeChange != nil {
			in.props.OnRangeChange([]float64{vals[0], vals[1]})
		}
		in.repaintState()
		return
	}
	if !in.props.ValueSet {
		in.values = []float64{next}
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

// Size reports the full paint box（含 marks 标签区）。
func (in *SliderInstance) Size() (float64, float64) { return in.boxSize() }

// buildTipFace builds the value-bubble face（tooltip 内容：圆角底+文字）。
// 文案未变时复用既有 face（拖动每帧不重建）。
func (in *SliderInstance) buildTipFace() {
	if !in.tooltipEnabled() {
		in.tipFace = nil
		return
	}
	r := in.r
	text := SliderTooltipFormatter(in.props.Tooltip, in.ValueAt(in.activeHandle))
	if in.tipFace != nil && text == in.tipText {
		return
	}
	in.tipText = text
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: r.TipFont, Color: r.TipFg, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	in.tipW = lbl.MeasureWidth(text) + r.TipPadH*2
	in.tipH = r.TipFont*in.ctx.Theme.LineHeight + r.TipPadV*2
	in.tipFace = prim.NewCustomPaint(in.tipW, in.tipH, in.paintTip, true, nil)
	in.tipFace.SetDebugName("slider-tip-" + in.props.TrackID)
}

// paintTip draws the bubble face.
func (in *SliderInstance) paintTip(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.TipBg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.TipRadius,
			r.TipBg.R, r.TipBg.G, r.TipBg.B, r.TipBg.A)
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  in.tipText,
		Style: prim.TextStyle{FontSize: r.TipFont, Color: r.TipFg, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	pc.PaintChildAt(lbl, r.TipPadH, r.TipPadV)
}

// tooltipEnabled reports whether the value bubble is shown（官方默认开启；
// tooltip.formatter=null 显式关闭；disabled 关闭）。
func (in *SliderInstance) tooltipEnabled() bool {
	if in.props.Disabled {
		return false
	}
	if in.props.Tooltip.FormatterSet && in.props.Tooltip.Formatter == nil {
		return false
	}
	return true
}

// tipShouldShow reports the bubble visibility（lockOpen 或 hover/focus/drag）。
func (in *SliderInstance) tipShouldShow() bool {
	t := in.props.Tooltip
	if t.OpenSet {
		return t.Open
	}
	if t.DefaultOpen {
		return true
	}
	return in.tipHover || in.tipFocus || in.dragged
}

// SetWindow wires the owning window（popup registry / viewport / scroll）。
func (in *SliderInstance) SetWindow(w *Window) {
	if w == nil {
		return
	}
	in.popups = w.Popups()
	if a, b := w.Size(); a > 0 && b > 0 {
		in.viewportW, in.viewportH = float64(a), float64(b)
	}
	in.scroll = w.PageScrollY()
}

// syncTooltip registers/clears the value bubble in the window PopupRegistry.
func (in *SliderInstance) syncTooltipNow() {
	if in.popups == nil || in.tipFace == nil || !in.tooltipEnabled() {
		return
	}
	if !in.tipShouldShow() || in.track == nil {
		in.popups.Clear(in.popupID)
		return
	}
	// 重算气泡文案/尺寸（值随拖动变化）。
	in.buildTipFace()
	anchor := in.handleAbsRect(in.activeHandle)
	if anchor.Max.X-anchor.Min.X <= 0 && anchor.Max.Y-anchor.Min.Y <= 0 {
		return // 未布局：等下一帧
	}
	vw, vh := in.viewportW, in.viewportH
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	place := in.tipPlacement()
	in.tipAnchored = true
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: in.tipW, Height: in.tipH,
		Placement: place, Content: renderObjectWidget{ro: in.tipFace},
		OnDismiss: in.dismissTip,
	})
}

// tipPlacement maps the public placement onto overlay.Placement（缺省
// horizontal=top / vertical=right）。
func (in *SliderInstance) tipPlacement() overlay.Placement {
	switch in.props.Tooltip.Placement {
	case "top":
		return overlay.Top
	case "bottom":
		return overlay.Bottom
	case "left":
		return overlay.Left
	case "right":
		return overlay.Right
	case "topLeft":
		return overlay.TopLeft
	case "topRight":
		return overlay.TopRight
	case "bottomLeft":
		return overlay.BottomLeft
	case "bottomRight":
		return overlay.BottomRight
	}
	if in.props.IsVertical() {
		return overlay.Right
	}
	return overlay.Top
}

// handleAbsRect returns handle i's page-space rect（popup 锚点）。
func (in *SliderInstance) handleAbsRect(i int) rendering.Rect {
	base := AbsRenderRect(in.track)
	if in.props.IsVertical() {
		off := in.r.SliderHandleX(in.ValueAt(i), in.minN, in.maxN)
		cy := in.r.Width - (off + in.r.HandleSize/2)
		return rendering.NewRect(base.Min.X+in.r.RootH/2-in.r.HandleSize/2,
			base.Min.Y+cy-in.r.HandleSize/2, in.r.HandleSize, in.r.HandleSize)
	}
	ox, oy := in.coreOrigin()
	hx := ox + in.r.SliderHandleX(in.ValueAt(i), in.minN, in.maxN)
	return rendering.NewRect(base.Min.X+hx, base.Min.Y+oy+in.r.RootH/2-in.r.HandleSize/2,
		in.r.HandleSize, in.r.HandleSize)
}

// dismissTip closes the bubble on outside click.
func (in *SliderInstance) dismissTip() {
	in.tipHover = false
	in.tipFocus = false
	in.syncTooltipNow()
}

// ClearPopup unregisters the bubble（Dispose 用）。
func (in *SliderInstance) ClearPopup() {
	if in.popups != nil {
		in.popups.Clear(in.popupID)
	}
}

// updateProps swaps props and refreshes（值随受控 props 重算；非受控保留活值
// 并重新钳制）。
func (in *SliderInstance) updateProps(p SliderProps) {
	in.props = p
	in.r = ResolveSlider(in.ctx.Theme, p)
	in.minN, in.maxN = SliderRange(p)
	in.markKeys = SliderMarkValues(p.Marks)
	if p.Range {
		if p.RangeValueSet {
			in.values = in.normalizeRange(p.RangeValue)
		} else if len(in.values) != 2 {
			in.values = in.normalizeRange(in.values)
		} else {
			in.values = in.normalizeRange(in.values)
		}
	} else {
		if p.ValueSet {
			in.values = []float64{in.clampValue(p.Value)}
		} else if len(in.values) != 1 {
			in.values = []float64{in.clampValue(p.DefaultValue)}
		} else {
			in.values = []float64{in.clampValue(in.values[0])}
		}
	}
	if in.activeHandle >= len(in.values) {
		in.activeHandle = 0
	}
	in.refresh()
}
