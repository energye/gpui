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

// 实现模式：INSTANCE（State 持 *TimePickerRangeInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// time_picker_range_render.go — TimePicker.RangePicker：双触发 + 双时间块 +
// 「确定」页脚；列语义复用 timeColumnsModel，键入复用 typedInput。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// TimePickerRange builds one time range picker widget.
func TimePickerRange(props TimePickerRangeProps) Widget { return timePickerRangeWidget{props: props} }

type timePickerRangeWidget struct{ props TimePickerRangeProps }

func (w timePickerRangeWidget) CreateState() State { return &timePickerRangeState{props: w.props} }

type timePickerRangeState struct {
	StateBase
	props TimePickerRangeProps
	inst  *TimePickerRangeInstance
	win   *Window
}

func (s *timePickerRangeState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(timePickerRangeWidget); ok {
		s.props = w.props
	}
}

func (s *timePickerRangeState) Build(ctx BuildContext) Widget {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	if s.inst == nil {
		s.inst = BuildTimePickerRange(ctx.ScopeCtx(), p)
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
		w.SetOverlayCount("time-picker-range", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *timePickerRangeState) Dispose() {
	if s.win != nil && s.inst != nil {
		l, r := s.inst.InputFocusNodes()
		unregisterFocusNodeOn(s.win, l)
		unregisterFocusNodeOn(s.win, r)
	}
	s.inst = nil
}

// TimePickerRangeInstance owns one mounted range picker.
type TimePickerRangeInstance struct {
	props      TimePickerRangeProps
	ctx        ScopeCtx
	r          DatePickerResolved
	loc        DateEngineLocaleText
	tm         timeColumnsModel
	value      [2]*DateEngineDate
	committed  [2]*DateEngineDate
	tScroll    [2][4]float64
	open       bool
	tinL, tinR *typedInput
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

// BuildTimePickerRange constructs one instance.
func BuildTimePickerRange(ctx ScopeCtx, p TimePickerRangeProps) *TimePickerRangeInstance {
	in := &TimePickerRangeInstance{props: p, ctx: ctx, popupID: "tpr-popup-" + p.TrackID}
	in.init()
	if p.ValueSet {
		in.setValue(p.Value)
	} else if p.DefaultSet {
		in.setValue(p.DefaultValue)
	}
	in.committed = in.cloneValue()
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	in.centerScroll()
	return in
}

func (in *TimePickerRangeInstance) init() {
	in.loc = ResolveDateEngineLocale(in.localeName(in.ctx.Locale))
	sec := containsFold(in.displayFormat(), "ss")
	in.tm = newTimeColumnsModel(sec, in.props.Use12Hours, in.props.HourStep, in.props.MinuteStep, in.props.SecondStep, in.loc)
}

func (in *TimePickerRangeInstance) localeName(scope string) string {
	if in.props.Locale != "" {
		return in.props.Locale
	}
	return scope
}

func (in *TimePickerRangeInstance) setValue(v [2]DateEngineDate) {
	for i := 0; i < 2; i++ {
		d := v[i]
		if !d.IsValid() {
			if d.Hour == 0 && d.Minute == 0 && d.Second == 0 {
				in.value[i] = nil
				continue
			}
			// 时间端点允许只给时间（无日期）：补中性日期。
			d.Year, d.Month, d.Day = 1970, 1, 1
		}
		in.value[i] = &d
	}
}

func (in *TimePickerRangeInstance) cloneValue() [2]*DateEngineDate {
	var out [2]*DateEngineDate
	for i := 0; i < 2; i++ {
		if in.value[i] != nil {
			d := *in.value[i]
			out[i] = &d
		}
	}
	return out
}

// Value reports both ends.
func (in *TimePickerRangeInstance) Value() [2]*DateEngineDate { return in.value }

// IsOpen reports panel state.
func (in *TimePickerRangeInstance) IsOpen() bool { return in.open }

func (in *TimePickerRangeInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 306
}

// blockWidth is one side's time block width.
func (in *TimePickerRangeInstance) blockWidth() float64 {
	return in.r.TimeColumnWidth * float64(in.tm.count())
}

func (in *TimePickerRangeInstance) extraFooterHeight() float64 {
	if in.props.RenderExtraFooter == nil {
		return 0
	}
	return in.r.TimeCellHeight
}

func (in *TimePickerRangeInstance) panelHeight() float64 {
	h := in.r.TimeCellHeight * timePanelRows
	if TimePickerRangeNeedConfirm(in.props) {
		h += in.r.TimeCellHeight
	}
	return h
}

func (in *TimePickerRangeInstance) displayFormat() string {
	if in.props.Format != "" {
		return in.props.Format
	}
	if in.props.Use12Hours {
		return "h:mm:ss a"
	}
	return "HH:mm:ss"
}

func (in *TimePickerRangeInstance) displaySide(side int) string {
	if in.value[side] == nil {
		return ""
	}
	return FormatDateEngineDate(*in.value[side], in.displayFormat(), false, in.loc, 0)
}

func (in *TimePickerRangeInstance) setInputTexts() {
	in.tinL.SetText(in.displaySide(0))
	in.tinR.SetText(in.displaySide(1))
}

func (in *TimePickerRangeInstance) centerScroll() {
	for side := 0; side < 2; side++ {
		var d DateEngineDate
		if in.value[side] != nil {
			d = *in.value[side]
		}
		for c := 0; c < in.tm.count(); c++ {
			in.tScroll[side][c] = float64(in.tm.indexOf(c, d)) * in.r.TimeCellHeight
		}
	}
}

func (in *TimePickerRangeInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled,
	})
	in.init()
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
	in.trigger.SetDebugName("timepickerrange-trigger-" + in.props.TrackID)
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
				func(on bool) { in.onInputFocus(on) })
		} else {
			in.tinL.Resize(lw, ih)
		}
		if in.tinR == nil {
			in.tinR = newTypedInput(in.ctx, rw, ih, in.r.FontSize, in.r.TextColor, false,
				func(ev input.KeyEvent) bool { return in.onInputKey(1, ev) },
				func(on bool) { in.onInputFocus(on) })
		} else {
			in.tinR.Resize(rw, ih)
		}
		in.setInputTexts()
		in.tinL.Place(in.canvas, in.r.PadInline, in.r.PadBlock)
		in.tinR.Place(in.canvas, half+in.r.PadInline, in.r.PadBlock)
	}
	if in.open {
		in.panel = prim.NewCustomPaint(in.blockWidth()*2, in.panelHeight(), in.paintPanel, true, nil)
		in.panel.SetDebugName("timepickerrange-panel-" + in.props.TrackID)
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

// InputFocusNodes / InputTexts expose the typed editors.
func (in *TimePickerRangeInstance) InputFocusNodes() (*focus.FocusNode, *focus.FocusNode) {
	return in.tinL.FocusNode(), in.tinR.FocusNode()
}

func (in *TimePickerRangeInstance) InputTexts() (string, string) {
	return in.tinL.Text(), in.tinR.Text()
}

func (in *TimePickerRangeInstance) onInputFocus(on bool) {
	if on {
		if !in.open {
			in.open = true
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(true)
			}
			in.centerScroll()
			in.refresh()
			in.notifyChanged()
		}
		return
	}
	in.setInputTexts()
}

func (in *TimePickerRangeInstance) parseSide(side int, text string) bool {
	cands := []string{in.displayFormat(), "HH:mm:ss", "HH:mm"}
	if in.props.Use12Hours {
		cands = append(cands, "h:mm:ss a", "h:mm a")
	}
	d, ok := ParseDateEngineDate(text, cands, false, in.loc)
	if !ok {
		in.setInputTexts()
		return false
	}
	if in.value[side] == nil {
		v := DateEngineDate{Year: 1970, Month: 1, Day: 1}
		in.value[side] = &v
	}
	v := *in.value[side]
	v.Hour, v.Minute, v.Second = d.Hour, d.Minute, d.Second
	in.value[side] = &v
	if in.value[0] != nil && in.value[1] != nil {
		in.commitRange()
	} else {
		in.refresh()
		in.notifyChanged()
	}
	in.setInputTexts()
	return true
}

func (in *TimePickerRangeInstance) onInputKey(side int, ev input.KeyEvent) bool {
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

func (in *TimePickerRangeInstance) onTapAt(x, y float64) {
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
			if side == 0 {
				in.tinL.FocusNode().RequestFocus()
				in.tinL.SelectAll()
			} else {
				in.tinR.FocusNode().RequestFocus()
				in.tinR.SelectAll()
			}
			if !in.open {
				in.open = true
				if in.props.OnOpenChange != nil {
					in.props.OnOpenChange(true)
				}
				in.centerScroll()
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
		in.centerScroll()
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *TimePickerRangeInstance) onPanelTapAt(x, y float64) {
	blockW := in.blockWidth()
	side := 0
	if x >= blockW {
		side = 1
		x -= blockW
	}
	baseH := in.r.TimeCellHeight * timePanelRows
	if TimePickerRangeNeedConfirm(in.props) && y >= baseH {
		in.commitRange()
		return
	}
	col := int(x / in.r.TimeColumnWidth)
	if col < 0 || col >= in.tm.count() {
		return
	}
	idx := int((y + in.tScroll[side][col]) / in.r.TimeCellHeight)
	vals := in.tm.values(col)
	if idx < 0 || idx >= len(vals) {
		return
	}
	in.pickTime(side, col, vals[idx])
}

func (in *TimePickerRangeInstance) pickTime(side, col, v int) {
	dis := DateEngineDisabledTime{}
	cur := DateEngineDate{}
	if in.value[side] != nil {
		cur = *in.value[side]
	}
	if in.tm.disabled(dis, col, v, cur) {
		return
	}
	if in.value[side] == nil {
		d := DateEngineDate{Year: 1970, Month: 1, Day: 1}
		in.value[side] = &d
	}
	d := in.tm.apply(col, v, *in.value[side])
	in.value[side] = &d
	if in.props.OnCalendarChange != nil {
		var draft [2]DateEngineDate
		for i := 0; i < 2; i++ {
			if in.value[i] != nil {
				draft[i] = *in.value[i]
			}
		}
		in.props.OnCalendarChange(draft)
	}
	in.centerScroll()
	in.refresh()
	in.notifyChanged()
}

func (in *TimePickerRangeInstance) commitRange() {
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
	if TimePickerRangeOrder(in.props) {
		key := func(d DateEngineDate) int { return d.Hour*3600 + d.Minute*60 + d.Second }
		if key(*in.value[0]) > key(*in.value[1]) {
			in.value[0], in.value[1] = in.value[1], in.value[0]
		}
	}
	if in.props.OnChangeRange != nil {
		in.props.OnChangeRange(*in.value[0], *in.value[1])
	}
	in.committed = in.cloneValue()
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
	in.setInputTexts()
}

func (in *TimePickerRangeInstance) clear() {
	in.value[0], in.value[1] = nil, nil
	in.committed = [2]*DateEngineDate{}
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
	in.setInputTexts()
}

func (in *TimePickerRangeInstance) dismiss() {
	if !in.open {
		return
	}
	if TimePickerRangeNeedConfirm(in.props) {
		in.value = in.committed
	}
	dismissPopupState(&in.open, in.props.OnOpenChange, in.refresh, in.notifyChanged)
	in.setInputTexts()
}

func (in *TimePickerRangeInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *TimePickerRangeInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.blockWidth() * 2, Height: in.panelHeight() + in.extraFooterHeight(),
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TimePickerRangeInstance) popupContent() Widget {
	inner := Widget(renderObjectWidget{ro: in.panel})
	if in.props.RenderExtraFooter != nil {
		inner = Column(inner, in.props.RenderExtraFooter)
	}
	return GestureBox(inner, GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

func (in *TimePickerRangeInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, in.ctx.Theme.LineWidth, border.R, border.G, border.B, border.A)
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
		if in.tinL == nil {
			startTxt = FormatDateEngineDate(*in.value[0], in.displayFormat(), false, in.loc, 0)
		}
		startCol = r.TextColor
	}
	if in.value[1] != nil {
		if in.tinR == nil {
			endTxt = FormatDateEngineDate(*in.value[1], in.displayFormat(), false, in.loc, 0)
		}
		endCol = r.TextColor
	}
	if in.tinL == nil {
		paintLabelAt(pc, in.ctx, startTxt, r.PadInline, h/2, r.FontSize, startCol)
	}
	if in.tinR == nil {
		paintLabelAt(pc, in.ctx, endTxt, half+r.PadInline, h/2, r.FontSize, endCol)
	}
	paintIconAt(pc, "SwapRightOutlined", half-8, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	if in.props.AllowClear && (in.value[0] != nil || in.value[1] != nil) && !in.props.Disabled {
		paintIconAt(pc, "CloseCircleFilled", w-r.PadInline-r.FontSize*2-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	paintIconAt(pc, "ClockCircleOutlined", w-r.PadInline-r.FontSize, h/2, r.FontSize, r.PlaceholderColor)
}

func (in *TimePickerRangeInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.PanelRadius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
	blockW := in.blockWidth()
	for side := 0; side < 2; side++ {
		var cur DateEngineDate
		if in.value[side] != nil {
			cur = *in.value[side]
		}
		for col := 0; col < in.tm.count(); col++ {
			cx := float64(side)*blockW + float64(col)*r.TimeColumnWidth
			vals := in.tm.values(col)
			sel := in.tm.indexOf(col, cur)
			for i, v := range vals {
				cy := float64(i)*r.TimeCellHeight - in.tScroll[side][col]
				if cy+r.TimeCellHeight <= 0 || cy >= r.TimeCellHeight*timePanelRows {
					continue
				}
				if i == sel {
					rendering.FillRect(pc, cx, cy, r.TimeColumnWidth, r.TimeCellHeight, r.CellHoverBg.R, r.CellHoverBg.G, r.CellHoverBg.B, r.CellHoverBg.A)
				}
				col2 := r.CellInViewColor
				if i == sel {
					col2 = r.CellSelectedBg
				}
				label := in.tm.label(col, v)
				tw := measureLabel(in.ctx, label, r.FontSize, col2)
				paintLabelAt(pc, in.ctx, label, cx+(r.TimeColumnWidth-tw)/2, cy+r.TimeCellHeight/2, r.FontSize, col2)
			}
		}
	}
	if TimePickerRangeNeedConfirm(in.props) {
		fy := r.TimeCellHeight*timePanelRows + r.TimeCellHeight/2
		ok := in.loc.Ok
		ow := measureLabel(in.ctx, ok, r.FontSize, r.CellSelectedBg)
		paintLabelAt(pc, in.ctx, ok, size.Width-r.PadInline-ow, fy, r.FontSize, r.CellSelectedBg)
	}
}

func (in *TimePickerRangeInstance) Outer() rendering.RenderObject { return in.outer }

func (in *TimePickerRangeInstance) Size() (float64, float64) { return in.width(), in.r.Height }

// PanelSize reports the out-of-flow panel size.
func (in *TimePickerRangeInstance) PanelSize() (float64, float64) {
	return in.blockWidth() * 2, in.panelHeight() + in.extraFooterHeight()
}

func (in *TimePickerRangeInstance) updateProps(p TimePickerRangeProps) {
	in.props = p
	if p.ValueSet {
		in.setValue(p.Value)
		in.committed = in.cloneValue()
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	in.setInputTexts()
}
