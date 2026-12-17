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

// 实现模式：INSTANCE（State 持 *DatePickerRangeInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// date_picker_range.go — DatePicker.RangePicker（双面板区间选择）。
// 复用日期网格共享绘制（paintDateGrid）与 token；两屏各自表头翻月，
// 点两次完成区间（倒序自动交换），allowClear 清空。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"strconv"
)

// DatePickerRangeProps configures one RangePicker.
// DatePickerRangeActiveBar reports whether the active bar shows (default true).
func DatePickerRangeActiveBar(p DatePickerRangeProps) bool {
	if p.ActiveBarSet {
		return p.ActiveBar
	}
	return true
}

// DatePickerRangeOrder reports whether endpoints auto-sort ascending (default true).
func DatePickerRangeOrder(p DatePickerRangeProps) bool {
	if p.OrderSet {
		return p.Order
	}
	return true
}

// DatePickerRange builds one RangePicker widget.
func DatePickerRange(props DatePickerRangeProps) Widget { return datePickerRangeWidget{props: props} }

type datePickerRangeWidget struct{ props DatePickerRangeProps }

func (w datePickerRangeWidget) CreateState() State {
	return &datePickerRangeState{props: w.props}
}

type datePickerRangeState struct {
	StateBase
	props DatePickerRangeProps
	inst  *DatePickerRangeInstance
	win   *Window
}

func (s *datePickerRangeState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(datePickerRangeWidget); ok {
		s.props = w.props
	}
}

func (s *datePickerRangeState) Build(ctx BuildContext) Widget {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	if s.inst == nil {
		s.inst = BuildDatePickerRange(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
		l, r := s.inst.InputFocusNodes()
		if l != nil {
			w.FocusManager().Register(l)
		}
		if r != nil {
			w.FocusManager().Register(r)
		}
	}
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("range-picker", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *datePickerRangeState) Dispose() {
	if s.win != nil && s.inst != nil {
		l, r := s.inst.InputFocusNodes()
		unregisterFocusNodeOn(s.win, l)
		unregisterFocusNodeOn(s.win, r)
	}
	s.inst = nil
}

// DatePickerRangeInstance owns one mounted RangePicker render tree.
type DatePickerRangeInstance struct {
	props      DatePickerRangeProps
	ctx        ScopeCtx
	r          DatePickerResolved
	loc        DateEngineLocaleText
	weekStart  int
	value      [2]*DateEngineDate
	pickStart  bool // 下一次点击落 end
	open       bool
	viewL      DateEngineDate // 左屏年月
	viewR      DateEngineDate // 右屏年月
	tm         timeColumnsModel
	tinL, tinR *typedInput
	tScroll    [2][4]float64
	hover      *DateEngineDate // 区间预览终点（hover 通道）
	region     *behavior.InteractiveRegion
	trigger    *rendering.RenderBox
	panel      *rendering.RenderBox
	canvas     *rendering.AbsoluteBox
	outer      rendering.RenderObject
	onChanged  func()
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

func BuildDatePickerRange(ctx ScopeCtx, p DatePickerRangeProps) *DatePickerRangeInstance {
	in := &DatePickerRangeInstance{props: p, ctx: ctx, popupID: "rp-popup-" + p.TrackID}
	in.loc = ResolveDateEngineLocale(ctx.Locale)
	in.weekStart = ResolveDateEngineWeekStart(DateEngineProps{}, ctx.Locale)
	in.initTimeModel()
	gen := DefaultDateEngineGenerateConfig()
	if p.ValueSet {
		in.setValue(p.Value)
	} else if p.DefaultSet {
		in.setValue(p.DefaultValue)
	}
	// 下一次点击的语义：无起点或两端都已选定 → 开始新一次选择（set start）；
	// 仅有起点 → 选终点。
	in.pickStart = in.value[0] == nil || in.value[1] != nil
	base := DateEngineToday(gen)
	if in.value[0] != nil {
		base = *in.value[0]
	}
	in.viewL = gen.StartOfMonth(base)
	in.viewR = gen.AddMonths(in.viewL, 1)
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

func (in *DatePickerRangeInstance) setValue(v [2]DateEngineDate) {
	for i := 0; i < 2; i++ {
		if v[i].IsValid() {
			d := v[i]
			in.value[i] = &d
		} else {
			in.value[i] = nil
		}
	}
}

// Value reports the current endpoints.
func (in *DatePickerRangeInstance) Value() [2]*DateEngineDate { return in.value }

// IsOpen reports panel state.
func (in *DatePickerRangeInstance) IsOpen() bool { return in.open }

// PreviewRange reports the preview band ([start, hover] while picking end).
func (in *DatePickerRangeInstance) PreviewRange() [2]*DateEngineDate {
	if in.hover == nil || in.pickStart || in.value[0] == nil || in.value[1] != nil {
		return [2]*DateEngineDate{}
	}
	return [2]*DateEngineDate{in.value[0], in.hover}
}

// onPanelHover tracks the hovered date for the range preview.
func (in *DatePickerRangeInstance) onPanelHover(x, y float64) {
	if !in.open || in.pickStart || in.value[0] == nil || in.value[1] != nil {
		in.hover = nil
		return
	}
	side := 0
	if x >= in.r.PanelWidth {
		side = 1
		x -= in.r.PanelWidth
	}
	if y < in.r.TextHeight {
		return
	}
	gy := y - (in.r.TextHeight + in.r.BodyPadV + in.r.WeekdayHeight)
	if gy < 0 {
		return
	}
	row := int(gy / in.r.RowHeight)
	col := int((x - in.r.DatePanelPadH) / in.r.CellWidth)
	if row < 0 || row > 5 || col < 0 || col > 6 {
		return
	}
	view := in.viewL
	if side == 1 {
		view = in.viewR
	}
	d := MonthDateEngineMatrix(in.gen(), view.Year, view.Month, in.weekStart)[row][col]
	if in.hover != nil && in.gen().Compare(*in.hover, d) == 0 {
		return
	}
	dd := d
	in.hover = &dd
	in.repaint()
}

func (in *DatePickerRangeInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.panel != nil {
		in.panel.MarkNeedsPaint()
	}
}

// InputTexts / InputFocusNodes expose both typed editors.
func (in *DatePickerRangeInstance) InputTexts() (string, string) {
	return in.tinL.Text(), in.tinR.Text()
}

func (in *DatePickerRangeInstance) InputFocusNodes() (*focus.FocusNode, *focus.FocusNode) {
	return in.tinL.FocusNode(), in.tinR.FocusNode()
}

func (in *DatePickerRangeInstance) displaySide(side int) string {
	if in.value[side] == nil {
		return ""
	}
	return FormatDateEngineDate(*in.value[side], in.displayFormat(), false, in.loc, in.weekStart)
}

func (in *DatePickerRangeInstance) setInputTexts() {
	in.tinL.SetText(in.displaySide(0))
	in.tinR.SetText(in.displaySide(1))
}

func (in *DatePickerRangeInstance) onInputFocus(side int, on bool) {
	if on {
		if !in.open {
			in.open = true
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(true)
			}
			in.refresh()
			in.notifyChanged()
		}
		return
	}
	in.setInputTexts()
}

func (in *DatePickerRangeInstance) onInputKey(side int, ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEscape:
		in.setInputTexts()
		if in.open {
			in.dismiss()
		}
		return true
	case input.KeyEnter:
		var t string
		if side == 0 {
			t = in.tinL.Text()
		} else {
			t = in.tinR.Text()
		}
		in.parseSide(side, t)
		return true
	}
	return false
}

// parseSide parses one side's typed text; commits when both ends exist.
func (in *DatePickerRangeInstance) parseSide(side int, text string) bool {
	cands := []string{in.displayFormat(), "YYYY-MM-DD", "YYYY/MM/DD", "YYYY-MM-DD HH:mm:ss"}
	d, ok := ParseDateEngineDate(text, cands, false, in.loc)
	if !ok || !d.IsValid() {
		in.setInputTexts()
		return false
	}
	dd := d
	in.value[side] = &dd
	if in.value[0] != nil && in.value[1] != nil {
		in.pickStart = true
		if in.props.OnChangeRange != nil {
			in.props.OnChangeRange(*in.value[0], *in.value[1])
		}
		in.open = false
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(false)
		}
	} else {
		in.pickStart = in.value[1] == nil
	}
	in.refresh()
	in.notifyChanged()
	in.setInputTexts()
	return true
}

// ActiveBarSide reports the active trigger side (0=start, 1=end, -1=closed).
func (in *DatePickerRangeInstance) ActiveBarSide() int {
	if !in.open || in.props.Disabled || !DatePickerRangeActiveBar(in.props) {
		return -1
	}
	if in.pickStart {
		return 0
	}
	return 1
}

// ViewMonths reports both panel months ("YYYY-MM").
func (in *DatePickerRangeInstance) ViewMonths() (string, string) {
	return strconv.Itoa(in.viewL.Year) + "-" + pad2(in.viewL.Month), strconv.Itoa(in.viewR.Year) + "-" + pad2(in.viewR.Month)
}

func (in *DatePickerRangeInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 306
}

func (in *DatePickerRangeInstance) gen() DateEngineGenerateConfig {
	return DefaultDateEngineGenerateConfig()
}

func (in *DatePickerRangeInstance) displayFormat() string {
	if in.props.Format != "" {
		return in.props.Format
	}
	if in.showTime() {
		tf := in.props.TimeFormat
		if tf == "" {
			tf = "HH:mm:ss"
		}
		return "YYYY-MM-DD " + tf
	}
	return "YYYY-MM-DD"
}

func (in *DatePickerRangeInstance) panelHeight() float64 {
	h := in.r.PanelHeight
	if in.showTime() {
		h += in.r.TimeCellHeight*8 + in.r.TimeCellHeight
	}
	return h
}

func (in *DatePickerRangeInstance) showTime() bool { return in.props.ShowTime }

func (in *DatePickerRangeInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

func (in *DatePickerRangeInstance) initTimeModel() {
	sec := true
	if in.props.TimeFormat != "" {
		sec = containsFold(in.props.TimeFormat, "ss")
	}
	in.tm = newTimeColumnsModel(sec, false, 1, 1, 1, in.loc)
}

// timeBase is the y where the time columns start.
func (in *DatePickerRangeInstance) timeBase() float64 { return in.r.PanelHeight }

// timeColsWidth is one side's time columns width.
func (in *DatePickerRangeInstance) timeColsWidth() float64 {
	return in.r.TimeColumnWidth * float64(in.tm.count())
}

// centerTime aligns the side's columns to its pending value.
func (in *DatePickerRangeInstance) centerTime(side int) {
	var d DateEngineDate
	if in.value[side] != nil {
		d = *in.value[side]
	}
	for c := 0; c < in.tm.count(); c++ {
		in.tScroll[side][c] = float64(in.tm.indexOf(c, d)) * in.r.TimeCellHeight
	}
}

func (in *DatePickerRangeInstance) pendingSide() int {
	if in.pickStart {
		return 0
	}
	return 1
}

func (in *DatePickerRangeInstance) presetsPad() float64 {
	if len(in.props.Presets) == 0 {
		return 0
	}
	return in.r.PresetsWidth
}

func (in *DatePickerRangeInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled,
	})
	in.loc = ResolveDateEngineLocale(in.ctx.Locale)
	w := in.width()
	h := in.r.Height
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			if rect, ok := AbsRenderRectMounted(in.trigger); ok {
				in.triggerAbs = rect
			}
		}
	}
	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("rangepicker-trigger-" + in.props.TrackID)
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if !in.props.Disabled {
		half := w / 2
		ih := h - in.r.PadBlock*2
		lw := half - 2*in.r.PadInline
		rw := half - in.r.PadInline - (in.r.FontSize + in.r.PadInline)
		if lw < 0 {
			lw = 0
		}
		if rw < 0 {
			rw = 0
		}
		if in.tinL == nil {
			in.tinL = newTypedInput(in.ctx, lw, ih, in.r.FontSize, in.r.TextColor, false,
				func(ev input.KeyEvent) bool { return in.onInputKey(0, ev) },
				func(on bool) { in.onInputFocus(0, on) })
		} else {
			in.tinL.Resize(lw, ih)
		}
		if in.tinR == nil {
			in.tinR = newTypedInput(in.ctx, rw, ih, in.r.FontSize, in.r.TextColor, false,
				func(ev input.KeyEvent) bool { return in.onInputKey(1, ev) },
				func(on bool) { in.onInputFocus(1, on) })
		} else {
			in.tinR.Resize(rw, ih)
		}
		in.setInputTexts()
		in.tinL.Place(in.canvas, in.r.PadInline, in.r.PadBlock)
		in.tinR.Place(in.canvas, half+in.r.PadInline, in.r.PadBlock)
	}
	if in.open {
		in.panel = prim.NewCustomPaint(in.r.PanelWidth*2+in.presetsPad(), in.panelHeight(), in.paintPanel, true, nil)
		in.panel.SetDebugName("rangepicker-panel-" + in.props.TrackID)
	} else {
		in.panel = nil
	}
	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

func (in *DatePickerRangeInstance) onTapAt(x, y float64) {
	if y >= in.r.Height {
		return
	}
	w := in.width()
	if in.props.AllowClear && (in.value[0] != nil || in.value[1] != nil) && !in.props.Disabled &&
		x >= w-in.r.PadInline-in.r.FontSize {
		in.clear()
		return
	}
	if in.tinL != nil && !in.props.Disabled {
		side := 0
		if x >= w/2 {
			side = 1
		}
		if x < w-in.r.PadInline-in.r.FontSize {
			var fn *focus.FocusNode
			if side == 0 {
				fn = in.tinL.FocusNode()
			} else {
				fn = in.tinR.FocusNode()
			}
			if fn != nil {
				fn.RequestFocus()
			}
			if side == 0 {
				in.tinL.SelectAll()
			} else {
				in.tinR.SelectAll()
			}
			if !in.open {
				in.open = true
				if in.props.OnOpenChange != nil {
					in.props.OnOpenChange(true)
				}
				in.refresh()
				in.notifyChanged()
			}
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
	if in.open {
		gen := in.gen()
		if in.value[0] != nil {
			in.viewL = gen.StartOfMonth(*in.value[0])
		}
		in.viewR = gen.AddMonths(in.viewL, 1)
		in.centerTime(0)
		in.centerTime(1)
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerRangeInstance) onPanelTapAt(x, y float64) {
	if in.showTime() && y >= in.timeBase() {
		// OK 页脚。
		if y >= in.timeBase()+in.r.TimeCellHeight*8 {
			in.commitRange()
			return
		}
		side := 0
		if x >= in.r.PanelWidth {
			side = 1
		}
		x0 := float64(side)*in.r.PanelWidth + (in.r.PanelWidth-in.timeColsWidth())/2
		col := int((x - x0) / in.r.TimeColumnWidth)
		if col < 0 || col >= in.tm.count() {
			return
		}
		idx := int((y - in.timeBase() + in.tScroll[side][col]) / in.r.TimeCellHeight)
		vals := in.tm.values(col)
		if idx < 0 || idx >= len(vals) {
			return
		}
		in.pickTime(side, col, vals[idx])
		return
	}
	pad := in.presetsPad()
	if pad > 0 && x < pad {
		idx := int((y - in.r.TextHeight - 8) / 28)
		if idx >= 0 && idx < len(in.props.Presets) {
			in.applyPreset(idx)
		}
		return
	}
	x -= pad
	half := in.r.PanelWidth
	side := 0
	if x >= half {
		side = 1
	}
	if in.rtl() {
		side = 1 - side
	}
	if x >= half {
		x -= half
	}
	view := in.viewL
	if side == 1 {
		view = in.viewR
	}
	if y < in.r.TextHeight {
		const nav = 32.0
		switch {
		case x < nav:
			in.shift(side, -1)
		case x > in.r.PanelWidth-nav:
			in.shift(side, 1)
		}
		return
	}
	gy := y - (in.r.TextHeight + in.r.BodyPadV + in.r.WeekdayHeight)
	if gy < 0 {
		return
	}
	row := int(gy / in.r.RowHeight)
	col := int((x - in.r.DatePanelPadH) / in.r.CellWidth)
	if row < 0 || row > 5 || col < 0 || col > 6 {
		return
	}
	d := MonthDateEngineMatrix(in.gen(), view.Year, view.Month, in.weekStart)[row][col]
	if DatePickerIsDateDisabled(in.props.toDateProps(), d) {
		return
	}
	in.pick(d)
}

func (in *DatePickerRangeInstance) shift(side, delta int) {
	gen := in.gen()
	if side == 0 {
		in.viewL = gen.AddMonths(in.viewL, delta)
	} else {
		in.viewR = gen.AddMonths(in.viewR, delta)
	}
	in.refresh()
	in.notifyChanged()
}

// pick implements the two-click range selection (auto-swap).
func (in *DatePickerRangeInstance) pick(d DateEngineDate) {
	in.hover = nil
	if in.value[0] == nil || in.pickStart {
		v := d
		in.value[0], in.value[1] = &v, nil
		in.pickStart = false
		in.refresh()
		in.notifyChanged()
		return
	}
	v := d
	in.value[1] = &v
	if DatePickerRangeOrder(in.props) && in.gen().Compare(*in.value[0], *in.value[1]) > 0 {
		in.value[0], in.value[1] = in.value[1], in.value[0]
	}
	if in.showTime() {
		in.centerTime(0)
		in.centerTime(1)
		in.pickStart = true
		in.refresh()
		in.notifyChanged()
		return
	}
	in.pickStart = true
	if in.props.OnChangeRange != nil && in.value[0] != nil && in.value[1] != nil {
		in.props.OnChangeRange(*in.value[0], *in.value[1])
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// pickTime applies one time-column pick to the given end.
func (in *DatePickerRangeInstance) pickTime(side, col, v int) {
	cur := DateEngineDate{}
	if in.value[side] != nil {
		cur = *in.value[side]
	}
	dis := DateEngineDisabledTime{}
	if in.props.DisabledTime != nil {
		dis = in.props.DisabledTime(cur)
	}
	if in.tm.disabled(dis, col, v, cur) {
		return
	}
	if in.value[side] == nil {
		d := DateEngineToday(in.gen())
		in.value[side] = &d
	}
	d := in.tm.apply(col, v, *in.value[side])
	in.value[side] = &d
	in.centerTime(side)
	in.refresh()
	in.notifyChanged()
}

// commitRange commits both ends (OK footer) and closes.
func (in *DatePickerRangeInstance) commitRange() {
	if in.value[0] == nil && in.value[1] == nil {
		in.open = false
		in.refresh()
		in.notifyChanged()
		return
	}
	if in.value[0] == nil {
		v := *in.value[1]
		in.value[0] = &v
	}
	if in.value[1] == nil {
		v := *in.value[0]
		in.value[1] = &v
	}
	if in.props.OnChangeRange != nil {
		in.props.OnChangeRange(*in.value[0], *in.value[1])
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// paintTimePanels draws both time column blocks + OK footer.
func (in *DatePickerRangeInstance) paintTimePanels(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	split := in.ctx.Theme.ColorSplit
	base := in.timeBase()
	rendering.FillRect(pc, 0, base, size.Width, in.ctx.Theme.LineWidth, split.R, split.G, split.B, split.A)
	for side := 0; side < 2; side++ {
		x0 := float64(side)*r.PanelWidth + (r.PanelWidth-in.timeColsWidth())/2
		var cur DateEngineDate
		if in.value[side] != nil {
			cur = *in.value[side]
		}
		dis := DateEngineDisabledTime{}
		if in.props.DisabledTime != nil {
			dis = in.props.DisabledTime(cur)
		}
		for col := 0; col < in.tm.count(); col++ {
			cx := x0 + float64(col)*r.TimeColumnWidth
			vals := in.tm.values(col)
			sel := in.tm.indexOf(col, cur)
			for i, v := range vals {
				cy := base + float64(i)*r.TimeCellHeight - in.tScroll[side][col]
				if cy+r.TimeCellHeight <= base || cy >= base+r.TimeCellHeight*8 {
					continue
				}
				if i == sel {
					rendering.FillRect(pc, cx, cy, r.TimeColumnWidth, r.TimeCellHeight, r.CellHoverBg.R, r.CellHoverBg.G, r.CellHoverBg.B, r.CellHoverBg.A)
				}
				col2 := r.CellInViewColor
				if in.tm.disabled(dis, col, v, cur) {
					col2 = r.CellOutViewColor
				}
				if i == sel {
					col2 = r.CellSelectedBg
				}
				label := in.tm.label(col, v)
				paintLabelAt(pc, in.ctx, label, cx+(r.TimeColumnWidth-measureLabel(in.ctx, label, r.FontSize, col2))/2, cy+r.TimeCellHeight/2, r.FontSize, col2)
			}
		}
	}
	// OK 页脚。
	fy := base + r.TimeCellHeight*8 + r.TimeCellHeight/2
	ok := in.loc.Ok
	ow := measureLabel(in.ctx, ok, r.FontSize, r.CellSelectedBg)
	paintLabelAt(pc, in.ctx, ok, size.Width-r.PadInline-ow, fy, r.FontSize, r.CellSelectedBg)
}

// applyPreset commits one range preset.
func (in *DatePickerRangeInstance) applyPreset(idx int) {
	vals := in.props.Presets[idx].Resolve()
	if len(vals) < 2 {
		return
	}
	a, b := vals[0], vals[1]
	in.value[0], in.value[1] = &a, &b
	in.pickStart = true
	if in.props.OnChangeRange != nil {
		in.props.OnChangeRange(a, b)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerRangeInstance) clear() {
	in.value[0], in.value[1] = nil, nil
	in.pickStart = true
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerRangeInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *DatePickerRangeInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.r.PanelWidth*2 + in.presetsPad(), Height: in.panelHeight(),
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *DatePickerRangeInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnHoverPoint: in.onPanelHover})
}

func (in *DatePickerRangeInstance) dismiss() {
	in.hover = nil
	dismissPopupState(&in.open, in.props.OnOpenChange, in.refresh, in.notifyChanged)
}

func (in *DatePickerRangeInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	half := w / 2
	startTxt, endTxt := in.props.Placeholder[0], in.props.Placeholder[1]
	if startTxt == "" {
		startTxt = in.loc.RangePlace[0]
	}
	if endTxt == "" {
		endTxt = in.loc.RangePlace[1]
	}
	startCol, endCol := r.PlaceholderColor, r.PlaceholderColor
	if in.value[0] != nil {
		startTxt = FormatDateEngineDate(*in.value[0], in.displayFormat(), false, in.loc, in.weekStart)
		startCol = r.TextColor
	}
	if in.value[1] != nil {
		endTxt = FormatDateEngineDate(*in.value[1], in.displayFormat(), false, in.loc, in.weekStart)
		endCol = r.TextColor
	}
	if in.tinL == nil || in.value[0] == nil {
		paintLabelAt(pc, in.ctx, startTxt, r.PadInline, h/2, r.FontSize, startCol)
	}
	if in.tinR == nil || in.value[1] == nil {
		paintLabelAt(pc, in.ctx, endTxt, half+r.PadInline, h/2, r.FontSize, endCol)
	}
	paintIconAt(pc, "SwapRightOutlined", half-8, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	if in.props.AllowClear && (in.value[0] != nil || in.value[1] != nil) && !in.props.Disabled {
		paintIconAt(pc, "CloseCircleFilled", w-r.PadInline-r.FontSize*2-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	paintIconAt(pc, "CalendarOutlined", w-r.PadInline-r.FontSize, h/2, r.FontSize, r.PlaceholderColor)
	// activeBar：活动输入侧下划线（官方 2px colorPrimary）。
	if side := in.ActiveBarSide(); side >= 0 {
		bx := float64(side)*half + r.PadInline
		bw := half - 2*r.PadInline
		col := r.CellSelectedBg
		rendering.FillRect(pc, bx, h-2, bw, 2, col.R, col.G, col.B, col.A)
	}
}

func (in *DatePickerRangeInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.PanelRadius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
	pad := in.presetsPad()
	if pad > 0 {
		split := in.ctx.Theme.ColorSplit
		rendering.FillRect(pc, pad-in.ctx.Theme.LineWidth, 0, in.ctx.Theme.LineWidth, size.Height, split.R, split.G, split.B, split.A)
		for i, p := range in.props.Presets {
			cy := r.TextHeight + 8 + float64(i)*28 + 14
			paintLabelAt(pc, in.ctx, p.Label, r.PadInline, cy, r.FontSize, r.CellSelectedBg)
		}
		pc.Save()
		pc.Translate(pad, 0)
		defer pc.RestoreCanvas()
	}
	band := [2]*DateEngineDate{}
	if in.value[0] != nil && in.value[1] != nil {
		band = in.value
	}
	if pv := in.PreviewRange(); pv[0] != nil {
		band = pv
	}
	selL, selR := in.value[0], in.value[1]
	lx, rx := 0.0, r.PanelWidth
	if in.rtl() {
		lx, rx = r.PanelWidth, 0
	}
	paintPanelHeaderAt(pc, in.ctx, r, lx, r.PanelWidth, in.headerTitle(in.viewL))
	paintDateGrid(pc, in.ctx, r, in.loc, in.weekStart, in.viewL, selL, band, lx, 0, false, r.PanelWidth, in.props.toDateProps(), nil, in.rtl())
	paintPanelHeaderAt(pc, in.ctx, r, rx, r.PanelWidth, in.headerTitle(in.viewR))
	paintDateGrid(pc, in.ctx, r, in.loc, in.weekStart, in.viewR, selR, band, rx, 0, false, r.PanelWidth, in.props.toDateProps(), nil, in.rtl())
	if in.showTime() {
		in.paintTimePanels(pc, size)
	}
}

func (in *DatePickerRangeInstance) headerTitle(view DateEngineDate) string {
	if in.loc.Locale == "zh_CN" {
		return strconv.Itoa(view.Year) + "年 " + strconv.Itoa(view.Month) + "月"
	}
	return in.loc.ShortMonth(view.Month) + " " + strconv.Itoa(view.Year)
}

func (in *DatePickerRangeInstance) Outer() rendering.RenderObject { return in.outer }

func (in *DatePickerRangeInstance) Size() (float64, float64) { return in.width(), in.r.Height }

// PanelSize reports the live panel size.
func (in *DatePickerRangeInstance) PanelSize() (float64, float64) {
	return in.r.PanelWidth*2 + in.presetsPad(), in.panelHeight()
}

func (in *DatePickerRangeInstance) updateProps(p DatePickerRangeProps) {
	in.props = p
	if p.ValueSet {
		in.setValue(p.Value)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.pickStart = in.value[0] == nil || in.value[1] != nil
	in.refresh()
}

// toDateProps adapts shared-grid props (disabledDate/min/max).
func (p DatePickerRangeProps) toDateProps() DatePickerProps {
	return DatePickerProps{
		Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet,
		Status: p.Status, Disabled: p.Disabled,
		MinDate: p.MinDate, MaxDate: p.MaxDate, DisabledDate: p.DisabledDate,
	}
}
