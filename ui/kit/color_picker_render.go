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

func (in *ColorPickerInstance) localeName(scope string) string {
	if in.props.Locale != "" {
		return in.props.Locale
	}
	return scope
}

// IsOpen reports the panel state.
func (in *ColorPickerInstance) IsOpen() bool { return in.open }

func (in *ColorPickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 234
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

// onTapAt routes trigger toggle (panel picks come via PopupHost content).
func (in *ColorPickerInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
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

// onPanelTapAt routes a click inside the saturation-brightness block (panel is
// rendered by the window PopupHost; receives local panel coords).
func (in *ColorPickerInstance) onPanelTapAt(x, y float64) {
	blockW := in.r.PanelWidth - 16
	baseBottom := blockW + (in.r.SliderHeight+8)*2 + 8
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
					in.props.Gradient, in.props.GradientStops = true, stops
					in.value, in.hasVal = stops[0].Color, true
					if in.props.OnChangeGradient != nil {
						in.props.OnChangeGradient(append([]ColorModelStop(nil), stops...))
					}
					in.refresh()
					in.notifyChanged()
				}
			}
		}
		return
	}
	py := y - 8
	if py < 0 || py > blockW || x < 8 || x > blockW+8 {
		return
	}
	s := (x - 8) / blockW
	b := 1 - py/blockW
	hue, _, _, a := in.value.ToHSB()
	in.value = NewColorModelColor(hue, clamp01(s), clamp01(b), a)
	in.hasVal = true
	if in.isGradient() {
		stops := append([]ColorModelStop(nil), in.props.GradientStops...)
		if in.activeStop >= len(stops) {
			in.activeStop = 0
		}
		stops[in.activeStop].Color = in.value
		in.props.GradientStops = stops
		if in.props.OnChangeGradient != nil {
			in.props.OnChangeGradient(append([]ColorModelStop(nil), stops...))
		}
	} else if in.props.OnChange != nil {
		in.props.OnChange(in.value)
	}
	in.refresh()
	in.notifyChanged()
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
	sw := h - r.PadBlock*2
	if in.isGradient() {
		stops := in.props.GradientStops
		steps := 24
		for i := 0; i < steps; i++ {
			t := float64(i) / float64(steps-1)
			col := lerpColorModelColor(stops[0].Color, stops[len(stops)-1].Color, t)
			rr, gg, bb, _ := col.ToRGB()
			rendering.FillRect(pc, r.PadInline+float64(i)*sw/float64(steps), r.PadBlock, sw/float64(steps)+0.6, sw, float64(rr)/255, float64(gg)/255, float64(bb)/255, 1)
		}
	} else {
		rr, gg, bb, aa := in.value.ToRGB()
		rendering.FillRoundRect(pc, r.PadInline, r.PadBlock, sw, sw, r.RadiusSM, float64(rr)/255, float64(gg)/255, float64(bb)/255, aa)
	}
	// 文本（showText 时显示格式值；渐变显示 css）。
	if in.props.ShowText && in.hasVal {
		txt := ColorPickerFormatString(in.value, in.props.Format)
		if in.isGradient() {
			txt = in.GradientText()
		}
		in.paintText(pc, txt, r.PadInline+sw+r.AffixPadding, h/2, r.FontSize, r.TextColor)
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
	// 饱和度-亮度方块（简化：从左白到右纯色相，纵向亮度渐变近似用底色块）。
	hue, _, _, a := in.value.ToHSB()
	hr, hg, hb := ColorModelHSBToRGB(hue, 1, 1)
	rendering.FillRoundRect(pc, 8, 8, blockW, blockW, 0, float64(hr)/255, float64(hg)/255, float64(hb)/255, 1)
	// 白色→透明覆盖（饱和度方向）。
	rendering.FillRect(pc, 8, 8, blockW/2, blockW, 1, 1, 1, 0.5)
	// 选中点（handler）。
	_, s, b, _ := in.value.ToHSB()
	hx := 8 + s*blockW
	hy := 8 + (1-b)*blockW
	rendering.StrokeCircle(pc, hx, hy, r.HandlerSizeSM/2, 2, 1, 1, 1, 1)

	// 色相条（下方）。
	hy0 := 8 + blockW + 8
	steps := 24
	for i := 0; i < steps; i++ {
		hh := float64(i) / float64(steps) * 360
		cr, cg, cb := ColorModelHSBToRGB(hh, 1, 1)
		rendering.FillRect(pc, 8+float64(i)*blockW/float64(steps), hy0, blockW/float64(steps)+1, r.SliderHeight, float64(cr)/255, float64(cg)/255, float64(cb)/255, 1)
	}
	// 透明度条（再下方，disabledAlpha 时跳过）。
	if !in.props.DisabledAlpha {
		ay0 := hy0 + r.SliderHeight + 8
		cr, cg, cb := ColorModelHSBToRGB(hue, 1, 1)
		rendering.FillRect(pc, 8, ay0, blockW, r.SliderHeight, float64(cr)/255, float64(cg)/255, float64(cb)/255, a)
	}
	baseBottom := (r.PanelWidth - 16) + (r.SliderHeight+8)*2 + 8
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
				col := lerpColorModelColor(stops[0].Color, stops[len(stops)-1].Color, t)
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
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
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
	in.props = p
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	}
	if len(p.GradientStops) > 0 {
		in.value, in.hasVal = p.GradientStops[0].Color, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveColorPicker(in.ctx.Theme, p)
	in.loc = ResolveColorPickerLocale(in.localeName(p.Locale))
	in.refresh()
}
