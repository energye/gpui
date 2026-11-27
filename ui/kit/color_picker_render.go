//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// color_picker_render.go — ColorPicker 实例模式（触发框 + 颜色面板：饱和度-
// 亮度方块 + 色相/透明度滑块 + 预设色块）。颜色计算复用 G5 ColorModelColor。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ColorPickerInstance owns one mounted ColorPicker render tree.
type ColorPickerInstance struct {
	props      ColorPickerProps
	ctx        ScopeCtx
	r          ColorPickerResolved
	value      ColorModelColor
	hasVal     bool
	loc        ColorPickerLocaleText
	activeStop int
	open       bool
	region     *behavior.InteractiveRegion
	trigger    *rendering.RenderBox
	panel      *rendering.RenderBox
	canvas     *rendering.AbsoluteBox
	outer      rendering.RenderObject
	// 渐变 stop 编辑（官方 GradientColorBar 指针语义）：按下落点由
	// OnDragDelta 的相对位移反推，拖出 130px 删除（rc-slider REMOVE_DIST）。
	gradDrag    bool
	gradIdx     int
	gradDownX   float64
	gradDownY   float64
	gradDx      float64
	gradDy      float64
	gradDelete  bool
	valueOwned  bool // 用户编辑过值（渐变 stops / 单选预设）：宿主重建时保留（非受控）
	gradSkipTap bool
	// onChanged rebuilds the owning widget state after open toggle so the
	// declarative host re-renders the new panel size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildColorPicker constructs one ColorPicker render subtree.
func BuildColorPicker(ctx ScopeCtx, p ColorPickerProps) *ColorPickerInstance {
	c := ctx.Normalize()
	in := &ColorPickerInstance{props: p, ctx: c, popupID: "cp-popup-" + p.TrackID}
	in.r = ResolveColorPicker(c.Theme, p)
	in.loc = ResolveColorPickerLocale(in.localeName(c.Locale))
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	if len(p.GradientStops) > 0 {
		in.value, in.hasVal = p.GradientStops[0].Color, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// Value reports the selected color + whether set.
func (in *ColorPickerInstance) Value() (ColorModelColor, bool) { return in.value, in.hasVal }

// isGradient reports whether the trigger shows a gradient value.
func (in *ColorPickerInstance) isGradient() bool {
	return in.props.Gradient && len(in.props.GradientStops) >= 2
}

// GradientText reports the css copy for a gradient value.
func (in *ColorPickerInstance) GradientText() string {
	if !in.isGradient() {
		return ""
	}
	return GradientColorModelCSS(in.props.GradientStops)
}

// panelSatTop reports the saturation block top: gradient 模式下色条占顶部一行
// （sliderHeight 轨道 + marginXS）。
func (in *ColorPickerInstance) panelSatTop() float64 {
	if in.isGradient() {
		return 8 + in.r.SliderHeight + 8
	}
	return 8
}

// gradTrack returns the gradient stop bar rect inside the panel.
func (in *ColorPickerInstance) gradTrack() (x, y, w, h float64) {
	return 8, 8, in.r.PanelWidth - 16, in.r.SliderHeight
}

// stopX maps a stop percent onto the gradient bar.
func (in *ColorPickerInstance) stopX(pct float64) float64 {
	x, _, w, _ := in.gradTrack()
	return x + clamp01(pct/100)*w
}

// currentStops returns the normalized stop list (gradient editing read model).
func (in *ColorPickerInstance) currentStops() []ColorModelStop {
	return NormalizeColorModelStops(in.props.GradientStops)
}

// gradHandleAt returns the stop handle under the panel-local point (-1 = none).
func (in *ColorPickerInstance) gradHandleAt(x, y float64) int {
	if !in.isGradient() {
		return -1
	}
	_, ty, _, th := in.gradTrack()
	cy := ty + th/2
	grab := in.r.HandlerSizeSM/2 + 3
	if math.Abs(y-cy) > grab {
		return -1
	}
	best, bestD := -1, grab
	for i, s := range in.currentStops() {
		if d := math.Abs(x - in.stopX(s.Percent)); d <= bestD {
			best, bestD = i, d
		}
	}
	return best
}

// gradientColorAt samples the piecewise-linear stop ramp at t (0..1).
func gradientColorAt(stops []ColorModelStop, t float64) ColorModelColor {
	if len(stops) == 0 {
		return ColorModelColor{}
	}
	if t <= stops[0].Percent/100 {
		return stops[0].Color
	}
	last := len(stops) - 1
	if t >= stops[last].Percent/100 {
		return stops[last].Color
	}
	for i := 0; i < last; i++ {
		a, b := stops[i], stops[i+1]
		pa, pb := a.Percent/100, b.Percent/100
		if t < pa || t > pb {
			continue
		}
		if pb <= pa {
			return b.Color
		}
		return lerpColorModelColor(a.Color, b.Color, (t-pa)/(pb-pa))
	}
	return stops[last].Color
}

// stopIndexOf finds the inserted stop by percent + rgb identity.
func stopIndexOf(stops []ColorModelStop, col ColorModelColor, pct float64) int {
	for i := len(stops) - 1; i >= 0; i-- {
		s := stops[i]
		if math.Abs(s.Percent-pct) < 1e-9 && s.Color.R == col.R && s.Color.G == col.G && s.Color.BL == col.BL {
			return i
		}
	}
	return 0
}

// gradApply writes a normalized stop list without rebuilding the widget tree
// (drag 中手势节点必须保持存活，否则后续 move 落不到按下时的区域).
func (in *ColorPickerInstance) gradApply(stops []ColorModelStop) {
	stops = NormalizeColorModelStops(stops)
	if in.activeStop >= len(stops) {
		in.activeStop = len(stops) - 1
	}
	if in.activeStop < 0 {
		in.activeStop = 0
	}
	in.props.Gradient = true
	in.props.GradientStops = stops
	in.valueOwned = true
	if len(stops) > 0 {
		in.value, in.hasVal = stops[in.activeStop].Color, true
	}
}

// gradPublish reports the settled stop list and rebuilds the host (tap /
// drag end 提交时调用).
func (in *ColorPickerInstance) gradPublish() {
	if in.props.OnChangeGradient != nil {
		in.props.OnChangeGradient(append([]ColorModelStop(nil), in.props.GradientStops...))
	}
	in.refresh()
	in.notifyChanged()
}

// gradEmit applies + publishes in one step (新增 stop / 预设 / 色块编辑).
func (in *ColorPickerInstance) gradEmit(stops []ColorModelStop) {
	in.gradApply(stops)
	in.gradPublish()
}

// addStopAt inserts a stop at pct with the ramp color sampled there
// (官方 GradientColorBar 点击轨道新增节点).
func (in *ColorPickerInstance) addStopAt(pct float64) {
	pct = clamp01(pct/100) * 100
	stops := in.currentStops()
	col := gradientColorAt(stops, pct/100)
	next := append(append([]ColorModelStop(nil), stops...), ColorModelStop{Color: col, Percent: pct})
	next = NormalizeColorModelStops(next)
	in.activeStop = stopIndexOf(next, col, pct)
	in.gradEmit(next)
}

// moveStopTo drags stop idx to pct keeping sorted order and active index
// (拖动中只改状态 + 重绘，提交在 gradDragEnd).
func (in *ColorPickerInstance) moveStopTo(idx int, pct float64) {
	stops := in.currentStops()
	if idx < 0 || idx >= len(stops) {
		return
	}
	moved := stops[idx]
	moved.Percent = clamp01(pct/100) * 100
	rest := append(append([]ColorModelStop(nil), stops[:idx]...), stops[idx+1:]...)
	pos := len(rest)
	for i, s := range rest {
		if s.Percent > moved.Percent {
			pos = i
			break
		}
	}
	next := append(append(append([]ColorModelStop(nil), rest[:pos]...), moved), rest[pos:]...)
	in.gradIdx = pos
	in.activeStop = pos
	in.gradApply(next)
	in.repaint()
}

// deleteStop removes stop idx (官方 minCount=2：最少保留两段).
func (in *ColorPickerInstance) deleteStop(idx int) {
	stops := in.currentStops()
	if len(stops) <= 2 || idx < 0 || idx >= len(stops) {
		return
	}
	next := append(append([]ColorModelStop(nil), stops[:idx]...), stops[idx+1:]...)
	if in.activeStop >= len(next) {
		in.activeStop = len(next) - 1
	}
	in.gradApply(next)
	in.repaint()
}

// setActiveStopColor writes the active stop (saturation block / sliders edit it).
func (in *ColorPickerInstance) setActiveStopColor(c ColorModelColor) {
	stops := in.currentStops()
	if in.activeStop < 0 || in.activeStop >= len(stops) {
		in.activeStop = 0
	}
	stops[in.activeStop].Color = c
	in.gradEmit(stops)
}

func (in *ColorPickerInstance) localeName(scope string) string {
	if in.props.Locale != "" {
		return in.props.Locale
	}
	return scope
}

// IsOpen reports the panel state.
func (in *ColorPickerInstance) IsOpen() bool { return in.open }

// triggerText reports the trigger copy (showText 时；渐变走 css).
func (in *ColorPickerInstance) triggerText() string {
	if !in.props.ShowText || !in.hasVal {
		return ""
	}
	if in.isGradient() {
		return in.GradientText()
	}
	return ColorPickerFormatString(in.value, in.props.Format)
}

// width reports the trigger width: props override or content-adaptive
// (官方 `&-trigger` inline-flex：色块 + 文本 + padding，minWidth=controlHeight).
func (in *ColorPickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	pad := in.ctx.Theme.PaddingXXS
	w := in.r.TriggerBlock + 2*pad
	if txt := in.triggerText(); txt != "" {
		w += in.ctx.Theme.MarginXS // 色块 → 文本 8
		w += measureLabel(in.ctx, txt, in.r.FontSize, in.r.TextColor)
		// 文本后 marginInlineEnd = marginXS-(paddingXXS-lineWidth) = 5
		w += in.ctx.Theme.MarginXS - (in.ctx.Theme.PaddingXXS - in.ctx.Theme.LineWidth)
	}
	if w < in.r.Height {
		w = in.r.Height // minWidth=controlHeight（各档 block+2pad 已覆盖）
	}
	return w
}

// refresh rebuilds the render tree.
func (in *ColorPickerInstance) refresh() {
	in.r = ResolveColorPicker(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("colorpicker-trigger-" + in.props.TrackID)

	panelH := ColorPickerPanelHeight(in.r, in.props)
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.open {
		in.panel = prim.NewCustomPaint(in.r.PanelWidth, panelH, in.paintPanel, true, nil)
		in.panel.SetDebugName("colorpicker-panel-" + in.props.TrackID)
	} else {
		in.panel = nil
	}
	// 面板由窗口 PopupHost 出流渲染（不再放进本组件 canvas）。

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.canvas)
		reg.SetDebugName("colorpicker-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger: clear icon (allowClear) 或开合面板。
func (in *ColorPickerInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		if cx, cy, cw, ch := in.clearHitRect(); x >= cx && x <= cx+cw && y >= cy && y <= cy+ch {
			in.clearValue()
			return
		}
	}
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.open = !in.open
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

// clearHitRect returns the clear-icon hit zone in trigger-local coords
// (官方 allowClear：图标在触发框右端，点击清空值而非开面板).
func (in *ColorPickerInstance) clearHitRect() (x, y, w, h float64) {
	w = in.width()
	sz := in.r.FontSize
	x = w - in.r.PadInline - sz*2 - in.r.AffixPadding
	return x, in.r.Height/2 - sz/2, sz * 2, sz
}

// clearValue empties the value (清除 / allowClear).
func (in *ColorPickerInstance) clearValue() {
	in.props.Gradient = false
	in.props.GradientStops = nil
	in.value = ColorModelColor{}
	in.hasVal = false
	in.valueOwned = true
	in.activeStop = 0
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
}

// onPanelTapAt routes a click inside the panel: gradient stop bar (select /
// add), saturation-brightness block, and preset rows (panel renders in the
// window PopupHost; receives local panel coords).
func (in *ColorPickerInstance) onPanelTapAt(x, y float64) {
	satTop := in.panelSatTop()
	blockW := in.r.PanelWidth - 16
	rows := 2.0
	if in.props.DisabledAlpha {
		rows = 1
	}
	baseBottom := satTop + blockW + rows*(in.r.SliderHeight+8) + 8
	// 渐变 stop 色条（顶部一行）：点手柄=选中，点轨道=插入新 stop。
	if in.isGradient() && y >= 0 && y <= satTop {
		if idx := in.gradHandleAt(x, y); idx >= 0 {
			in.activeStop = idx
			in.repaint()
			return
		}
		gx, _, gw, _ := in.gradTrack()
		if x >= gx-in.r.HandlerSizeSM/2 && x <= gx+gw+in.r.HandlerSizeSM/2 {
			in.addStopAt((x - gx) / gw * 100)
		}
		return
	}
	// 预设行点击（单色 / 渐变）。
	if y >= baseBottom {
		if x < 8 {
			return
		}
		row := baseBottom + 8
		if len(in.props.Presets) > 0 {
			if y < row+in.r.PresetColorSize {
				idx := int((x - 8) / (in.r.PresetColorSize + 4))
				if idx >= 0 && idx < len(in.props.Presets) && x < in.r.PanelWidth-8 {
					in.applyPreset(in.props.Presets[idx])
				}
				return
			}
			row += in.r.PresetColorSize + 8
		}
		if len(in.props.GradientPresets) > 0 && y >= row {
			idx := int((x - 8) / ((in.r.PresetColorSize + 4) * 2))
			if idx >= 0 && idx < len(in.props.GradientPresets) {
				stops := append([]ColorModelStop(nil), in.props.GradientPresets[idx]...)
				if len(stops) >= 2 {
					in.activeStop = 0
					in.gradEmit(stops)
				}
			}
		}
		return
	}
	py := y - satTop
	if py < 0 || py > blockW || x < 8 || x > blockW+8 {
		return
	}
	s := (x - 8) / blockW
	b := 1 - py/blockW
	hue, _, _, a := in.value.ToHSB()
	in.value = NewColorModelColor(hue, clamp01(s), clamp01(b), a)
	in.hasVal = true
	if in.isGradient() {
		in.setActiveStopColor(in.value)
		return
	}
	in.valueOwned = true
	if in.props.OnChange != nil {
		in.props.OnChange(in.value)
	}
	in.refresh()
	in.notifyChanged()
}

// gradDelta records the press-relative offset (OnDragDelta) so the next
// OnDragMove can recover the press point and pick the grabbed stop.
func (in *ColorPickerInstance) gradDelta(dx, dy float64) {
	in.gradDx, in.gradDy = dx, dy
}

// gradDragMove drags the pressed stop handle; vertical distance past the
// official REMOVE_DIST (130) marks it for deletion on release.
func (in *ColorPickerInstance) gradDragMove(x, y float64) {
	if !in.isGradient() {
		return
	}
	if !in.gradDrag {
		downX, downY := x-in.gradDx, y-in.gradDy
		idx := in.gradHandleAt(downX, downY)
		if idx < 0 {
			return
		}
		in.gradDrag = true
		in.gradIdx = idx
		in.activeStop = idx
		in.gradDownY = downY
		in.gradDelete = false
	}
	in.gradDelete = math.Abs(y-in.gradDownY) > 130 && len(in.currentStops()) > 2
	gx, _, gw, _ := in.gradTrack()
	in.moveStopTo(in.gradIdx, (x-gx)/gw*100)
}

// gradDragEnd commits a stop drag / applies the drag-out deletion.
func (in *ColorPickerInstance) gradDragEnd() {
	if !in.gradDrag {
		return
	}
	del, idx := in.gradDelete, in.gradIdx
	in.gradDrag = false
	in.gradDelete = false
	if del {
		in.deleteStop(idx)
	}
	in.gradPublish()
}

// paintTrigger draws the trigger box + color swatch + text.
func (in *ColorPickerInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(InputProps{Variant: in.props.Variant, VariantSet: in.props.VariantSet})
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	border := InputBorderColor(r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}
	// 色块（左）；渐变值画横向渐变条。
	sw := r.TriggerBlock
	bx, by := r.PadInline, r.PadBlock
	if in.isGradient() {
		stops := in.currentStops()
		steps := 24
		for i := 0; i < steps; i++ {
			t := float64(i) / float64(steps-1)
			col := gradientColorAt(stops, t)
			rr, gg, bb, _ := col.ToRGB()
			rendering.FillRect(pc, bx+float64(i)*sw/float64(steps), by, sw/float64(steps)+0.6, sw, float64(rr)/255, float64(gg)/255, float64(bb)/255, 1)
		}
	} else {
		rr, gg, bb, aa := in.value.ToRGB()
		rendering.FillRoundRect(pc, bx, by, sw, sw, r.RadiusSM, float64(rr)/255, float64(gg)/255, float64(bb)/255, aa)
	}
	// 文本（showText 时显示格式值；渐变显示 css，起点 = 色块后 marginXS）。
	if txt := in.triggerText(); txt != "" {
		in.paintText(pc, txt, bx+sw+in.ctx.Theme.MarginXS, h/2, r.FontSize, r.TextColor)
	}
	// 清除图标（allowClear + 有值）。
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		rendering.FillRect(pc, w-r.PadInline-r.FontSize*2-r.AffixPadding, h/2-r.FontSize/2, r.FontSize, r.FontSize, r.PlaceholderColor.R, r.PlaceholderColor.G, r.PlaceholderColor.B, r.PlaceholderColor.A*0.7)
	}
}

// paintPanel draws saturation block + hue/alpha sliders + presets.
func (in *ColorPickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)

	blockW := size.Width - 16
	satTop := in.panelSatTop()
	// 渐变 stop 色条（顶部行，官方 GradientColorBar）：分段插值 + 手柄。
	if in.isGradient() {
		gx, gy, gw, gh := in.gradTrack()
		stops := in.currentStops()
		steps := 64
		for i := 0; i < steps; i++ {
			t := float64(i) / float64(steps-1)
			col := gradientColorAt(stops, t)
			rr, gg, bb, aa := col.ToRGB()
			rendering.FillRect(pc, gx+float64(i)*gw/float64(steps), gy, gw/float64(steps)+0.6, gh, float64(rr)/255, float64(gg)/255, float64(bb)/255, aa)
		}
		cy := gy + gh/2
		for i, s := range stops {
			cx := in.stopX(s.Percent)
			rr, gg, bb, aa := s.Color.ToRGB()
			rendering.FillCircle(pc, cx, cy, r.HandlerSizeSM/2, float64(rr)/255, float64(gg)/255, float64(bb)/255, aa)
			rendering.StrokeCircle(pc, cx, cy, r.HandlerSizeSM/2, 2, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, 1)
			if i == in.activeStop {
				pr := in.ctx.Theme.ColorPrimary
				rendering.StrokeCircle(pc, cx, cy, r.HandlerSizeSM/2+2, 1, pr.R, pr.G, pr.B, 1)
			}
		}
	}
	// 饱和度-亮度方块（简化：从左白到右纯色相，纵向亮度渐变近似用底色块）。
	hue, _, _, a := in.value.ToHSB()
	hr, hg, hb := ColorModelHSBToRGB(hue, 1, 1)
	rendering.FillRoundRect(pc, 8, satTop, blockW, blockW, 0, float64(hr)/255, float64(hg)/255, float64(hb)/255, 1)
	// 白色→透明覆盖（饱和度方向）。
	rendering.FillRect(pc, 8, satTop, blockW/2, blockW, 1, 1, 1, 0.5)
	// 选中点（handler）。
	_, s, b, _ := in.value.ToHSB()
	hx := 8 + s*blockW
	hy := satTop + (1-b)*blockW
	rendering.StrokeCircle(pc, hx, hy, r.HandlerSizeSM/2, 2, 1, 1, 1, 1)

	// 色相条（下方）。
	hy0 := satTop + blockW + 8
	steps := 24
	for i := 0; i < steps; i++ {
		hh := float64(i) / float64(steps) * 360
		cr, cg, cb := ColorModelHSBToRGB(hh, 1, 1)
		rendering.FillRect(pc, 8+float64(i)*blockW/float64(steps), hy0, blockW/float64(steps)+1, r.SliderHeight, float64(cr)/255, float64(cg)/255, float64(cb)/255, 1)
	}
	// 透明度条（再下方，disabledAlpha 时跳过）。
	rows := 1.0
	if !in.props.DisabledAlpha {
		rows = 2
		ay0 := hy0 + r.SliderHeight + 8
		cr, cg, cb := ColorModelHSBToRGB(hue, 1, 1)
		rendering.FillRect(pc, 8, ay0, blockW, r.SliderHeight, float64(cr)/255, float64(cg)/255, float64(cb)/255, a)
	}
	baseBottom := satTop + blockW + rows*(r.SliderHeight+8) + 8
	// 渐变预设（单色预设行下方）。
	if len(in.props.GradientPresets) > 0 {
		gy := baseBottom + 8
		if len(in.props.Presets) > 0 {
			gy += r.PresetColorSize + 8
		}
		for gi, stops := range in.props.GradientPresets {
			if len(stops) < 2 {
				continue
			}
			gx := 8 + float64(gi)*(r.PresetColorSize+4)*2
			steps := 12
			for i := 0; i < steps; i++ {
				t := float64(i) / float64(steps-1)
				col := gradientColorAt(stops, t)
				rr2, gg2, bb2, _ := col.ToRGB()
				rendering.FillRect(pc, gx+float64(i)*r.PresetColorSize*2/float64(steps), gy, r.PresetColorSize*2/float64(steps)+0.6, r.PresetColorSize, float64(rr2)/255, float64(gg2)/255, float64(bb2)/255, 1)
			}
		}
	}
	// 预设色块（底部）。
	if len(in.props.Presets) > 0 {
		py0 := baseBottom + 8
		for i, c := range in.props.Presets {
			pr, pg, pb, pa := c.ToRGB()
			px := 8 + float64(i)*(r.PresetColorSize+4)
			if px+r.PresetColorSize > size.Width-8 {
				break
			}
			rendering.FillRoundRect(pc, px, py0, r.PresetColorSize, r.PresetColorSize, r.RadiusSM, float64(pr)/255, float64(pg)/255, float64(pb)/255, pa)
		}
	}
}

// applyPreset applies one single-color preset.
func (in *ColorPickerInstance) applyPreset(c ColorModelColor) {
	in.props.Gradient = false
	in.props.GradientStops = nil
	in.value, in.hasVal = c, true
	in.valueOwned = true
	if in.props.OnChange != nil {
		in.props.OnChange(c)
	}
	in.refresh()
	in.notifyChanged()
}

// PresetsText exposes locale presets copy (tests/facts).
func (in *ColorPickerInstance) PresetsText() string { return in.loc.Presets }

func lerpColorModelColor(a, b ColorModelColor, t float64) ColorModelColor {
	ar, ag, ab, aa := a.ToRGB()
	br, bg, bb, ba := a.ToRGB()
	br, bg, bb, ba = b.ToRGB()
	r := NewColorModelColor(0, 0, 0, 1)
	rr := float64(ar) + (float64(br)-float64(ar))*t
	gg := float64(ag) + (float64(bg)-float64(ag))*t
	blue := float64(ab) + (float64(bb)-float64(ab))*t
	al := aa + (ba-aa)*t
	_ = r
	col, _ := ParseColorModelColor(fmt.Sprintf("rgba(%d,%d,%d,%.3f)", int(rr+0.5), int(gg+0.5), int(blue+0.5), al))
	return col
}

func (in *ColorPickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func (in *ColorPickerInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.panel != nil {
		in.panel.MarkNeedsPaint()
	}
}

func (in *ColorPickerInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow color panel.
func (in *ColorPickerInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.r.PanelWidth, Height: ColorPickerPanelHeight(in.r, in.props),
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *ColorPickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{
			Label:       in.popupID,
			OnTapAt:     in.onPanelTapAt,
			OnDragDelta: in.gradDelta,
			OnDragMove:  in.gradDragMove,
			OnDragEnd:   in.gradDragEnd,
		})
}

// dismiss closes the panel on outside-click.
func (in *ColorPickerInstance) dismiss() {
	if !in.open {
		return
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// Outer returns the render root.
func (in *ColorPickerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (panel is out-of-flow via PopupHost).
func (in *ColorPickerInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *ColorPickerInstance) updateProps(p ColorPickerProps) {
	prev := in.props
	in.props = p
	switch {
	case p.ValueSet || p.GradientStopsSet:
		// 受控：以 props 为准。
		in.valueOwned = false
		if p.ValueSet {
			in.value, in.hasVal = p.Value, true
		}
		if p.GradientStopsSet {
			in.props.GradientStops = p.GradientStops
			in.activeStop = 0
		}
	case in.valueOwned:
		// 非受控：保留内部编辑结果（渐变 stops / 单选预设切换）。
		in.props.Gradient = prev.Gradient
		in.props.GradientStops = prev.GradientStops
	}
	if len(in.props.GradientStops) > 0 {
		if in.activeStop < 0 || in.activeStop >= len(in.props.GradientStops) {
			in.activeStop = 0
		}
		in.value, in.hasVal = in.props.GradientStops[in.activeStop].Color, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveColorPicker(in.ctx.Theme, p)
	in.loc = ResolveColorPickerLocale(in.localeName(p.Locale))
	in.refresh()
}
