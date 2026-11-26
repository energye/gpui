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

// date_picker_render.go — DatePicker 实例模式（触发框 + 日历面板 6×7 网格）。
// 日历网格由 G4 日期引擎生成；点击日期选择；面板 header 显示年月。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DatePickerInstance owns one mounted DatePicker render tree.
type DatePickerInstance struct {
	props  DatePickerProps
	ctx    ScopeCtx
	r      DatePickerResolved
	value  DateEngineDate
	hasVal bool
	open   bool
	view   DateEngineDate // 当前面板显示的年月
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	panel   *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after runtime interaction
	// (open/select) so the declarative host re-renders the new panel size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildDatePicker constructs one DatePicker render subtree.
func BuildDatePicker(ctx ScopeCtx, p DatePickerProps) *DatePickerInstance {
	c := ctx.Normalize()
	in := &DatePickerInstance{props: p, ctx: c, r: ResolveDatePicker(c.Theme, p), popupID: "dp-popup-" + p.TrackID}
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	gen := DefaultDateEngineGenerateConfig()
	if in.hasVal {
		in.view = gen.StartOfMonth(in.value)
	} else {
		today := DateEngineDate{Year: 2024, Month: 1, Day: 1}
		in.view = gen.StartOfMonth(today)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// Value reports the selected date + whether set.
func (in *DatePickerInstance) Value() (DateEngineDate, bool) { return in.value, in.hasVal }

// IsOpen reports the panel state.
func (in *DatePickerInstance) IsOpen() bool { return in.open }

func (in *DatePickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// cellAt returns the date for grid cell (row, col) in the current view month.
func (in *DatePickerInstance) cellAt(row, col int) DateEngineDate {
	gen := DefaultDateEngineGenerateConfig()
	// 网格首日 = view 月首日回退到所在周的周首（周日起）。
	first := in.view
	dow := gen.DayOfWeek(first) // 0=周日
	start := gen.AddDays(first, -dow)
	return gen.AddDays(start, row*7+col)
}

// refresh rebuilds the render tree.
func (in *DatePickerInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("datepicker-trigger-" + in.props.TrackID)

	panelH := DatePickerPanelHeight(in.r)
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.open {
		in.panel = prim.NewCustomPaint(in.r.PanelWidth, panelH, in.paintPanel, true, nil)
		in.panel.SetDebugName("datepicker-panel-" + in.props.TrackID)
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
		reg.SetDebugName("datepicker-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger toggle (panel clicks come via PopupHost content).
func (in *DatePickerInstance) onTapAt(x, y float64) {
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

// onPanelTapAt routes a click inside the calendar grid (panel rendered by the
// window PopupHost; receives local panel coords).
func (in *DatePickerInstance) onPanelTapAt(x, y float64) {
	py := y - in.r.TextHeight - 8
	if py < 0 {
		return
	}
	row := int(py / in.r.CellHeight)
	col := int(x / in.r.CellWidth)
	if row < 0 || row > 5 || col < 0 || col > 6 {
		return
	}
	d := in.cellAt(row, col)
	if DatePickerIsDateDisabled(in.props, d) {
		return
	}
	in.selectDate(d)
}

// selectDate picks a date and closes the panel.
func (in *DatePickerInstance) selectDate(d DateEngineDate) {
	in.value, in.hasVal = d, true
	if in.props.OnChange != nil {
		in.props.OnChange(d)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow calendar panel.
func (in *DatePickerInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.r.PanelWidth, Height: DatePickerPanelHeight(in.r),
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *DatePickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

// dismiss closes the panel on outside-click.
func (in *DatePickerInstance) dismiss() {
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

// paintTrigger draws the input box + selected date text.
func (in *DatePickerInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	// 文本：选中日期或占位。
	txt := in.props.Placeholder
	col := r.PlaceholderColor
	if in.hasVal {
		format := in.props.Format
		if format == "" {
			format = "YYYY-MM-DD"
		}
		txt = FormatDateEngineDate(in.value, format, false, DateEngineLocaleText{}, 0)
		col = r.TextColor
	}
	in.paintText(pc, txt, r.PadInline, h/2, r.FontSize, col)
	// 清除图标（allowClear + 有值）。
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		in.paintGlyph(pc, w-r.PadInline-r.FontSize*2-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	// 日历图标（右缘占位）。
	in.paintGlyph(pc, w-r.PadInline-r.FontSize, h/2, r.FontSize, r.PlaceholderColor)
}

// paintPanel draws the calendar header + 6×7 grid.
func (in *DatePickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	// 面板底 + 边框。
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
	// header 年月。
	hdr := FormatDateEngineDate(in.view, "YYYY-MM", false, DateEngineLocaleText{}, 0)
	in.paintText(pc, hdr, r.PadInline, r.TextHeight/2+4, r.FontSize, r.TextColor)

	// 网格。
	gen := DefaultDateEngineGenerateConfig()
	gridTop := r.TextHeight + 8
	for row := 0; row < 6; row++ {
		for col := 0; col < 7; col++ {
			d := in.cellAt(row, col)
			cx := float64(col) * r.CellWidth
			cy := gridTop + float64(row)*r.CellHeight
			selected := in.hasVal && gen.Compare(d, in.value) == 0
			disabled := DatePickerIsDateDisabled(in.props, d)
			inView := d.Month == in.view.Month && d.Year == in.view.Year

			if selected {
				rendering.FillRoundRect(pc, cx+2, cy, r.CellWidth-4, r.CellHeight, r.RadiusSM, r.CellSelectedBg.R, r.CellSelectedBg.G, r.CellSelectedBg.B, r.CellSelectedBg.A)
			}
			col2 := r.CellInViewColor
			if !inView {
				col2 = r.CellOutViewColor
			}
			if disabled {
				col2 = r.CellOutViewColor
			}
			if selected {
				col2 = r.CellSelectedColor
			}
			dayTxt := itoaInt(d.Day)
			in.paintText(pc, dayTxt, cx+r.CellWidth/2-4, cy+r.CellHeight/2, r.FontSize-1, col2)
		}
	}
}

func (in *DatePickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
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

func (in *DatePickerInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

// Outer returns the render root.
func (in *DatePickerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (panel is out-of-flow via PopupHost).
func (in *DatePickerInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *DatePickerInstance) updateProps(p DatePickerProps) {
	in.props = p
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
		in.view = DefaultDateEngineGenerateConfig().StartOfMonth(p.Value)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveDatePicker(in.ctx.Theme, p)
	in.refresh()
}
