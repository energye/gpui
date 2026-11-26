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

// time_picker_render.go — TimePicker 实例模式（触发框 + 时/分/秒三列滚动选择）。
// 列几何复用 DatePicker 面板 token（timeColumnWidth/timeCellHeight）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TimePickerInstance owns one mounted TimePicker render tree.
type TimePickerInstance struct {
	props  TimePickerProps
	ctx    ScopeCtx
	r      DatePickerResolved // 复用 DatePicker time 几何
	value  DateEngineDate
	hasVal bool
	open   bool
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	panel   *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after open toggle so the
	// declarative host re-renders the new panel size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildTimePicker constructs one TimePicker render subtree.
func BuildTimePicker(ctx ScopeCtx, p TimePickerProps) *TimePickerInstance {
	c := ctx.Normalize()
	in := &TimePickerInstance{props: p, ctx: c, popupID: "tp-popup-" + p.TrackID}
	in.r = ResolveDatePicker(c.Theme, DatePickerProps{
		Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet,
		Status: p.Status, Disabled: p.Disabled,
	})
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// Value reports the selected time + whether set.
func (in *TimePickerInstance) Value() (DateEngineDate, bool) { return in.value, in.hasVal }

// IsOpen reports the panel state.
func (in *TimePickerInstance) IsOpen() bool { return in.open }

func (in *TimePickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// panelHeight returns the column panel height (8 cells visible).
func (in *TimePickerInstance) panelHeight() float64 {
	return in.r.TimeCellHeight * 8
}

// refresh rebuilds the render tree.
func (in *TimePickerInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled,
	})
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("timepicker-trigger-" + in.props.TrackID)

	panelH := in.panelHeight()
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.open {
		pw := in.r.TimeColumnWidth * float64(in.columnCount())
		in.panel = prim.NewCustomPaint(pw, panelH, in.paintPanel, true, nil)
		in.panel.SetDebugName("timepicker-panel-" + in.props.TrackID)
	} else {
		in.panel = nil
	}
	// 面板由窗口 PopupHost 出流渲染（不再放进本组件 canvas，避免撑高/裁剪）。

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.canvas)
		reg.SetDebugName("timepicker-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// columnCount returns 2 (HH:mm) or 3 (HH:mm:ss) depending on format.
func (in *TimePickerInstance) columnCount() int {
	if hasSeconds(in.props.Format) {
		return 3
	}
	return 2
}

// onTapAt routes trigger toggle (panel clicks come via PopupHost content).
func (in *TimePickerInstance) onTapAt(x, y float64) {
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

// onPanelTapAt routes a click inside the hour/minute(/second) columns (the panel
// is rendered by the window PopupHost; this receives local panel coords).
func (in *TimePickerInstance) onPanelTapAt(x, y float64) {
	col := int(x / in.r.TimeColumnWidth)
	row := int(y / in.r.TimeCellHeight)
	switch col {
	case 0:
		hv := row * TimePickerStep(in.props.HourStep)
		if hv >= 0 && hv < 24 {
			in.value.Hour = hv
			in.hasVal = true
		}
	case 1:
		mv := row * TimePickerStep(in.props.MinuteStep)
		if mv >= 0 && mv < 60 {
			in.value.Minute = mv
			in.hasVal = true
		}
	case 2:
		sv := row * TimePickerStep(in.props.SecondStep)
		if sv >= 0 && sv < 60 {
			in.value.Second = sv
			in.hasVal = true
		}
	}
	if in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	in.refresh()
	in.notifyChanged()
}

// paintTrigger draws the input box + selected time text.
func (in *TimePickerInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	txt := in.props.Placeholder
	col := r.PlaceholderColor
	if in.hasVal {
		format := in.props.Format
		if format == "" {
			format = "HH:mm:ss"
		}
		txt = FormatDateEngineDate(in.value, format, false, DateEngineLocaleText{}, 0)
		col = r.TextColor
	}
	in.paintText(pc, txt, r.PadInline, h/2, r.FontSize, col)
	// 清除图标（allowClear + 有值）。
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		in.paintGlyph(pc, w-r.PadInline-r.FontSize*2-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	// 时钟图标（右缘占位）。
	in.paintGlyph(pc, w-r.PadInline-r.FontSize, h/2, r.FontSize, r.PlaceholderColor)
}

// paintPanel draws the hour/minute(/second) columns.
func (in *TimePickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	// 面板底。
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
	// 选中行高亮（跨列）。
	selRow := in.value.Hour
	if in.value.Hour >= 0 {
		sy := float64(selRow) * r.TimeCellHeight
		rendering.FillRect(pc, 0, sy, size.Width, r.TimeCellHeight, r.CellHoverBg.R, r.CellHoverBg.G, r.CellHoverBg.B, r.CellHoverBg.A)
	}
	// 三列数字。
	for col := 0; col < in.columnCount(); col++ {
		cx := float64(col) * r.TimeColumnWidth
		n := 24
		step := TimePickerStep(in.props.HourStep)
		if col == 1 {
			n = 60
			step = TimePickerStep(in.props.MinuteStep)
		} else if col == 2 {
			n = 60
			step = TimePickerStep(in.props.SecondStep)
		}
		// use12Hours：小时列 1-12。
		hourBase := 0
		if col == 0 && in.props.Use12Hours {
			n = 12
			hourBase = 1
		}
		for i := 0; i*step < n; i++ {
			v := i*step + hourBase
			cy := float64(i) * r.TimeCellHeight
			if cy > size.Height-r.TimeCellHeight {
				break
			}
			in.paintText(pc, pad2(v), cx+r.TimeColumnWidth/2-6, cy+r.TimeCellHeight/2, r.FontSize, r.TextColor)
		}
	}
	// showNow："此刻"按钮（面板右下角）。
	if in.props.ShowNow {
		nowX := size.Width - r.TimeColumnWidth + r.PadInline
		nowY := size.Height - r.TimeCellHeight/2
		in.paintText(pc, "Now", nowX, nowY, r.FontSize-1, r.CellSelectedBg)
	}
}

func (in *TimePickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face: in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

func (in *TimePickerInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

func (in *TimePickerInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.panel != nil {
		in.panel.MarkNeedsPaint()
	}
}

func (in *TimePickerInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow time column panel.
func (in *TimePickerInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		pw := in.r.TimeColumnWidth * float64(in.columnCount())
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: pw, Height: in.panelHeight(),
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TimePickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

// dismiss closes the panel on outside-click.
func (in *TimePickerInstance) dismiss() {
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
func (in *TimePickerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (panel is out-of-flow via PopupHost).
func (in *TimePickerInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *TimePickerInstance) updateProps(p TimePickerProps) {
	in.props = p
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet, Status: p.Status, Disabled: p.Disabled})
	in.refresh()
}

// hasSeconds reports whether the format includes a seconds token ("ss").
func hasSeconds(format string) bool {
	if format == "" {
		return true // 默认 HH:mm:ss
	}
	return containsFold(format, "ss")
}
