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

// date_picker_render.go — DatePicker 实例模式（触发框 + 日历面板）。
// 面板几何按官方 date-picker/style/panel.ts：header=textHeight、body 上下
// paddingXS、weekday 行 = cellHeight+2*pickerCellPaddingVertical、6 行单元格。
// 网格/今天/周起由 G4 日期引擎（MonthDateEngineMatrix/DateEngineToday/
// ResolveDateEngineWeekStart）生成；文案走 DateEngineLocaleText。

import (
	"strconv"
	"time"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// DatePickerInstance owns one mounted DatePicker render tree.
type DatePickerInstance struct {
	props        DatePickerProps
	ctx          ScopeCtx
	r            DatePickerResolved
	loc          DateEngineLocaleText
	weekStart    int
	value        DateEngineDate
	hasVal       bool
	open         bool
	view         DateEngineDate   // 当前面板显示的年月（当月首日）
	kind         DatePickerPicker // 生效 picker（date/week/month/year/quarter）
	mode         DateEngineMode   // 可见面板：date/month/year（quarter 走 month 导航）
	tm           timeColumnsModel // showTime 时间列模型（共享 TimePicker）
	tScroll      [4]float64       // showTime 时间列滚动
	tin          *typedInput      // 触发框键入编辑（共享小件，K11）
	input        *textinput.Box   // 触发框键入编辑（ui/textinput，K11）
	inputSyncing bool
	multi        []DateEngineDate // multiple 活值
	region       *behavior.InteractiveRegion
	trigger      *rendering.RenderBox
	panel        *rendering.RenderBox
	canvas       *rendering.AbsoluteBox
	outer        rendering.RenderObject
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
	in.loc = ResolveDateEngineLocale(in.localeName(c.Locale))
	in.weekStart = ResolveDateEngineWeekStart(DateEngineProps{}, in.localeName(c.Locale))
	if p.Multiple {
		if p.ValueMultipleSet {
			in.multi = append([]DateEngineDate(nil), p.ValueMultiple...)
		} else {
			in.multi = append([]DateEngineDate(nil), p.DefaultMultiple...)
		}
	}
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	gen := DefaultDateEngineGenerateConfig()
	if in.hasVal {
		in.view = gen.StartOfMonth(in.value)
	} else {
		in.view = gen.StartOfMonth(DateEngineToday(gen))
	}
	in.kind = DatePickerPickerKind(p)
	in.mode = dpInitialMode(in.kind)
	if p.ModeSet {
		in.mode = dpModeToEngine(p.Mode)
	}
	in.tm = newTimeColumnsModel(in.showTimeSeconds(), false, 1, 1, 1, in.loc)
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

// HeaderText reports the current panel header copy (tests/facts).
func (in *DatePickerInstance) HeaderText() string { return in.headerTitle() }

// ViewMonth reports the panel year/month (panel header source).
func (in *DatePickerInstance) ViewMonth() (int, int) { return in.view.Year, in.view.Month }

// WeekStart reports the resolved first weekday (locale default).
func (in *DatePickerInstance) WeekStart() int { return in.weekStart }

// WeekHeader returns the visible weekday header labels.
func (in *DatePickerInstance) WeekHeader() [7]string { return in.loc.WeekHeader(in.weekStart) }

// showTimeActive reports whether the time columns are visible.
// MultiValue reports the live multiple selection.
func (in *DatePickerInstance) MultiValue() []DateEngineDate {
	return append([]DateEngineDate(nil), in.multi...)
}

func (in *DatePickerInstance) isMultiSelected(d DateEngineDate) bool {
	gen := in.gen()
	for _, m := range in.multi {
		if gen.Compare(m, d) == 0 {
			return true
		}
	}
	return false
}

// toggleMulti toggles one date and reports it (panel stays open).
func (in *DatePickerInstance) toggleMulti(d DateEngineDate) {
	gen := in.gen()
	for i, m := range in.multi {
		if gen.Compare(m, d) == 0 {
			in.multi = append(in.multi[:i], in.multi[i+1:]...)
			in.afterMulti()
			return
		}
	}
	in.multi = append(in.multi, d)
	in.afterMulti()
}

func (in *DatePickerInstance) afterMulti() {
	if in.props.OnChangeMultiple != nil {
		in.props.OnChangeMultiple(append([]DateEngineDate(nil), in.multi...))
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerInstance) showTimeActive() bool {
	return in.props.ShowTime && (in.kind == DatePickerPickerDate || in.kind == DatePickerPickerWeek) && in.mode == DateEngineModeDate
}

func (in *DatePickerInstance) showTimeSeconds() bool {
	if in.props.TimeFormat == "" {
		return true
	}
	return containsFold(in.props.TimeFormat, "ss")
}

// PanelSize reports the live panel size.
func (in *DatePickerInstance) PanelSize() (float64, float64) { return in.panelSize() }

// panelSize returns the live panel size for the visible mode.
func (in *DatePickerInstance) panelSize() (float64, float64) {
	r := in.r
	if in.showTimeActive() {
		w, h := dpBasePanelSize(r, in.kind, in.mode)
		if in.needConfirm() {
			h += r.TimeCellHeight
		}
		return w + r.TimeColumnWidth*float64(in.tm.count()) + in.presetsPad(), h
	}
	w, h := dpBasePanelSize(r, in.kind, in.mode)
	return w + in.presetsPad(), h
}

// presetsPad reports the left presets column width (0 when inactive).
func (in *DatePickerInstance) presetsPad() float64 {
	if len(in.props.Presets) == 0 || in.mode != DateEngineModeDate || in.kind == DatePickerPickerMonth ||
		in.kind == DatePickerPickerYear || in.kind == DatePickerPickerQuarter {
		return 0
	}
	return in.r.PresetsWidth
}

// dpBasePanelSize is panelSize without the showTime extension.
func dpBasePanelSize(r DatePickerResolved, kind DatePickerPicker, mode DateEngineMode) (float64, float64) {
	switch {
	case kind == DatePickerPickerQuarter:
		return r.PanelWidth, r.TextHeight + r.QuarterContentHeight
	case mode == DateEngineModeMonth || mode == DateEngineModeYear:
		return r.PanelWidth, r.TextHeight + r.YearPanelCellHeight*4
	case kind == DatePickerPickerWeek:
		return r.CellWidth*8 + 2*r.WeekPadH, r.PanelHeight
	default:
		return r.PanelWidth, r.PanelHeight
	}
}

// PanelKind reports the effective picker kind.
func (in *DatePickerInstance) PanelKind() DatePickerPicker { return in.kind }

// PanelMode reports the visible panel (date/month/year).
func (in *DatePickerInstance) PanelMode() DateEngineMode { return in.mode }

func (in *DatePickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// localeName resolves the component locale over the scope locale.
func (in *DatePickerInstance) localeName(scope string) string {
	if in.props.Locale != "" {
		return in.props.Locale
	}
	return scope
}

// gridCX returns the x of a logical column in an N-column grid.
func (in *DatePickerInstance) gridCX(x0, pad, cw float64, cols, logical int) float64 {
	v := logical
	if in.rtl() {
		v = cols - 1 - logical
	}
	return x0 + pad + float64(v)*cw
}

// logicalFromX maps an x to the logical column (RTL mirrored).
func (in *DatePickerInstance) logicalFromX(x, x0, pad, cw float64, cols int) int {
	v := int((x - x0 - pad) / cw)
	if in.rtl() {
		v = cols - 1 - v
	}
	return v
}

// rtl reports right-to-left layout (scope direction).
func (in *DatePickerInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// inputEnabled reports whether the trigger hosts a typed editor (K11: date only this slice).
func (in *DatePickerInstance) inputEnabled() bool {
	return in.kind == DatePickerPickerDate && !in.props.Disabled
}

// InputText exposes the editor text (tests/facts).
func (in *DatePickerInstance) InputText() string { return in.tin.Text() }

// InputFocusNode exposes the editor focus node for window registration.
func (in *DatePickerInstance) InputFocusNode() *focus.FocusNode { return in.tin.FocusNode() }

func (in *DatePickerInstance) displayValue() string {
	if !in.hasVal {
		return ""
	}
	return FormatDateEngineDate(in.value, in.displayFormat(), false, in.loc, in.weekStart)
}

func (in *DatePickerInstance) setInputText(t string) { in.tin.SetText(t) }

// matchMask validates text against a simple mask (9=digit, others literal).
func matchMask(text, mask string) bool {
	tr := []rune(text)
	mr := []rune(mask)
	if len(tr) != len(mr) {
		return false
	}
	for i := range mr {
		if mr[i] == '9' {
			if tr[i] < '0' || tr[i] > '9' {
				return false
			}
			continue
		}
		if tr[i] != mr[i] {
			return false
		}
	}
	return true
}

// onInputKey handles Esc/Enter on the typed trigger.
func (in *DatePickerInstance) onInputKey(ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEscape:
		in.setInputText(in.displayValue())
		if in.open {
			in.closeInput()
		}
		return true
	case input.KeyEnter:
		in.parseCommit(in.InputText())
		return true
	}
	return false
}

func (in *DatePickerInstance) closeInput() {
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// parseCommit parses typed text (official typing) and commits on success.
func (in *DatePickerInstance) parseCommit(text string) bool {
	cands := []string{in.displayFormat(), "YYYY-MM-DD", "YYYY/MM/DD", "YYYY-MM-DD HH:mm:ss"}
	if in.props.Mask != "" && !matchMask(text, in.props.Mask) {
		in.setInputText(in.displayValue())
		return false
	}
	d, ok := ParseDateEngineDate(text, cands, false, in.loc)
	if !ok || !d.IsValid() {
		in.setInputText(in.displayValue())
		return false
	}
	in.commit(d)
	in.setInputText(in.displayValue())
	return true
}

// DisplayFormat exposes the resolved trigger format.
func (in *DatePickerInstance) DisplayFormat() string { return in.displayFormat() }

// displayFormat resolves the trigger format (defaults per picker kind).
func (in *DatePickerInstance) displayFormat() string {
	if in.props.Format != "" {
		return in.props.Format
	}
	if in.props.ShowTime && (in.kind == DatePickerPickerDate || in.kind == DatePickerPickerWeek) {
		tf := in.props.TimeFormat
		if tf == "" {
			tf = "HH:mm:ss"
		}
		if in.kind == DatePickerPickerWeek {
			return "YYYY-wo " + tf
		}
		return "YYYY-MM-DD " + tf
	}
	switch in.kind {
	case DatePickerPickerMonth:
		return "YYYY-MM"
	case DatePickerPickerYear:
		return "YYYY"
	case DatePickerPickerQuarter:
		return "YYYY-[Q]Q"
	case DatePickerPickerWeek:
		return "YYYY-wo"
	}
	return "YYYY-MM-DD"
}

func (in *DatePickerInstance) gen() DateEngineGenerateConfig {
	return DefaultDateEngineGenerateConfig()
}

// grid returns the 6x7 date matrix for the visible month.
func (in *DatePickerInstance) grid() [6][7]DateEngineDate {
	return MonthDateEngineMatrix(in.gen(), in.view.Year, in.view.Month, in.weekStart)
}

// gridTop is the y of the first cell row (after header, body padding, weekday row).
func (in *DatePickerInstance) gridTop() float64 {
	return in.r.TextHeight + in.r.BodyPadV + in.r.WeekdayHeight
}

// refresh rebuilds the render tree.
func (in *DatePickerInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, in.props)
	in.loc = ResolveDateEngineLocale(in.localeName(in.ctx.Locale))
	in.weekStart = ResolveDateEngineWeekStart(DateEngineProps{}, in.localeName(in.ctx.Locale))
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	// 父链必须仍挂在窗口根上：重建期旧触发器可能已被摘除，读它会把纵向
	// 偏移全丢成 0（K28），此时保留上一次挂载读数。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			if rect, ok := AbsRenderRectMounted(in.trigger); ok {
				in.triggerAbs = rect
			}
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("datepicker-trigger-" + in.props.TrackID)

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	// 触发框键入编辑（K11）：共享 typedInput（chrome 仍由 trigger 自绘）。
	if in.inputEnabled() {
		reserve := in.r.PadInline + in.r.FontSize + in.r.AffixPadding
		if in.props.AllowClear && in.hasVal && !in.props.Disabled {
			reserve += in.r.FontSize + in.r.AffixPadding
		}
		iw := w - in.r.PadInline - reserve
		if iw < 0 {
			iw = 0
		}
		ih := h - in.r.PadBlock*2
		if in.tin == nil {
			in.tin = newTypedInput(in.ctx, iw, ih, in.r.FontSize, in.r.TextColor, in.props.Disabled,
				in.onInputKey, func(on bool) {
					if on {
						if !in.open {
							in.toggleOpen()
						}
						return
					}
					in.setInputText(in.displayValue())
				})
		} else {
			in.tin.Resize(iw, ih)
		}
		in.setInputText(in.displayValue())
		in.tin.Place(in.canvas, in.r.PadInline, in.r.PadBlock)
	}
	if in.open {
		pw, ph := in.panelSize()
		in.panel = prim.NewCustomPaint(pw, ph, in.paintPanel, true, nil)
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

// onTapAt routes trigger clear / toggle (panel clicks come via PopupHost).
func (in *DatePickerInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	suffixX := w - in.r.PadInline - in.r.FontSize
	clearX := suffixX - in.r.FontSize - in.r.AffixPadding
	withVal := in.hasVal || len(in.multi) > 0
	if in.props.AllowClear && withVal && !in.props.Disabled &&
		x >= clearX && x < clearX+in.r.FontSize {
		in.clear()
		return
	}
	// 键入区点击：聚焦编辑器（K11；region 接管 tap 后内层 Box 不在路由链上）。
	if in.tin != nil {
		arrowX := w - in.r.PadInline - in.ctx.Theme.FontSizeIcon
		if x < arrowX-in.r.AffixPadding && in.tin.FocusNode() != nil {
			in.tin.FocusNode().RequestFocus()
			in.tin.SelectAll()
			if !in.open {
				in.toggleOpen()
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
	in.toggleOpen()
}

// toggleOpen flips the panel and rebuilds.
func (in *DatePickerInstance) toggleOpen() {
	in.open = !in.open
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	if in.open {
		in.centerTimeScroll()
	}
	in.refresh()
	in.notifyChanged()
}

// shiftPanel moves the visible panel by delta (+1 next).
func (in *DatePickerInstance) shiftPanel(delta int) {
	gen := in.gen()
	switch in.mode {
	case DateEngineModeYear:
		in.view = gen.AddYears(in.viewStart(), delta*10)
	case DateEngineModeMonth:
		in.view = gen.AddYears(in.viewStart(), delta)
	default:
		in.view = gen.AddMonths(in.viewStart(), delta)
	}
	if in.props.OnPanelChange != nil {
		in.props.OnPanelChange(in.view, in.modePicker())
	}
	in.refresh()
	in.notifyChanged()
}

// dpInitialMode maps picker kind to the initial panel.
func dpInitialMode(k DatePickerPicker) DateEngineMode {
	switch k {
	case DatePickerPickerMonth, DatePickerPickerQuarter:
		return DateEngineModeMonth
	case DatePickerPickerYear:
		return DateEngineModeYear
	}
	return DateEngineModeDate
}

// drill moves date panel to month/year panels (official header drill).
func (in *DatePickerInstance) drill() {
	if in.kind != DatePickerPickerDate {
		return
	}
	switch in.mode {
	case DateEngineModeDate:
		in.mode = DateEngineModeMonth
	case DateEngineModeMonth:
		in.mode = DateEngineModeYear
	default:
		return
	}
	if in.props.OnPanelChange != nil {
		in.props.OnPanelChange(in.viewStart(), in.modePicker())
	}
	in.refresh()
	in.notifyChanged()
}

// modePicker maps the engine mode to the public picker enum.
func (in *DatePickerInstance) modePicker() DatePickerPicker {
	switch in.mode {
	case DateEngineModeMonth:
		return DatePickerPickerMonth
	case DateEngineModeYear:
		return DatePickerPickerYear
	}
	return DatePickerPickerDate
}

// dpModeToEngine maps the public mode to the engine panel.
func dpModeToEngine(k DatePickerPicker) DateEngineMode {
	switch k {
	case DatePickerPickerMonth:
		return DateEngineModeMonth
	case DatePickerPickerYear:
		return DateEngineModeYear
	}
	return DateEngineModeDate
}

// needConfirm reports whether the OK footer is required.
func (in *DatePickerInstance) needConfirm() bool {
	return DatePickerNeedConfirm(in.props)
}

// selectMonth handles month-cell clicks (drill vs commit).
func (in *DatePickerInstance) selectMonth(m int) {
	if in.kind == DatePickerPickerMonth {
		in.commit(DateEngineDateOf(in.view.Year, m, 1))
		return
	}
	in.view = DateEngineDateOf(in.view.Year, m, 1)
	in.mode = DateEngineModeDate
	in.refresh()
	in.notifyChanged()
}

// selectYear handles year-cell clicks (drill vs commit).
func (in *DatePickerInstance) selectYear(y int) {
	if in.kind == DatePickerPickerYear {
		in.commit(DateEngineDateOf(y, 1, 1))
		return
	}
	in.view = DateEngineDateOf(y, in.view.Month, 1)
	in.mode = DateEngineModeMonth
	in.refresh()
	in.notifyChanged()
}

// selectQuarter commits the first day of one quarter.
func (in *DatePickerInstance) selectQuarter(q int) {
	in.commit(DateEngineDateOf(in.view.Year, (q-1)*3+1, 1))
}

// commit applies one picked value and closes (single picker).
func (in *DatePickerInstance) commit(d DateEngineDate) {
	if !in.props.ValueSet {
		in.value, in.hasVal = d, true
	}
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

func (in *DatePickerInstance) viewStart() DateEngineDate {
	return DateEngineDateOf(in.view.Year, in.view.Month, 1)
}

// onPanelTapAt routes a click inside the panel (header nav/drill, body cells).
func (in *DatePickerInstance) onPanelTapAt(x, y float64) {
	pad := in.presetsPad()
	if pad > 0 && x < pad {
		idx := int((y - in.r.TextHeight - 8) / 28)
		if idx >= 0 && idx < len(in.props.Presets) {
			in.applyPreset(idx)
		}
		return
	}
	x -= pad
	pw, _ := in.panelSize()
	pw -= pad
	if y < in.r.TextHeight {
		const nav = 32.0
		prev, next := -1, 1
		if in.rtl() {
			prev, next = 1, -1
		}
		switch {
		case x < nav:
			in.shiftPanel(prev)
		case x > pw-nav:
			in.shiftPanel(next)
		default:
			in.drill()
		}
		return
	}
	if in.showTimeActive() {
		baseW, baseH := dpBasePanelSize(in.r, in.kind, in.mode)
		if !in.needConfirm() && y >= baseH {
			return
		}
		// 页脚：左「此刻」右「确定」。
		if y >= baseH {
			if x < baseW/2 {
				in.setNowTime()
			} else {
				in.commitCurrent()
			}
			return
		}
		// 时间列。
		if x >= baseW {
			col := int((x - baseW) / in.r.TimeColumnWidth)
			if in.rtl() {
				col = in.tm.count() - 1 - col
			}
			if col < 0 || col >= in.tm.count() {
				return
			}
			idx := int((y - in.gridTop() + in.tScroll[col]) / in.r.TimeCellHeight)
			vals := in.tm.values(col)
			if idx < 0 || idx >= len(vals) {
				return
			}
			in.pickTime(col, vals[idx])
			return
		}
	}
	if in.kind == DatePickerPickerQuarter {
		pad := in.ctx.Theme.PaddingXS
		cw := (pw - 2*pad) / 4
		col := in.logicalFromX(x, 0, pad, cw, 4)
		if col < 0 || col > 3 {
			return
		}
		in.selectQuarter(col + 1)
		return
	}
	if in.mode == DateEngineModeMonth || in.mode == DateEngineModeYear {
		pad := in.ctx.Theme.PaddingXS
		cw := (pw - 2*pad) / 3
		row := int((y - in.r.TextHeight) / in.r.YearPanelCellHeight)
		col := in.logicalFromX(x, 0, pad, cw, 3)
		if row < 0 || row > 3 || col < 0 || col > 2 {
			return
		}
		idx := row*3 + col
		if in.mode == DateEngineModeMonth {
			in.selectMonth(idx + 1)
		} else {
			start := dpDecadeStart(in.view.Year) - 1
			in.selectYear(start + idx)
		}
		return
	}
	// week 面板：首列周号，日期列 1..7；点任一日 → 提交该周周首。
	if in.kind == DatePickerPickerWeek {
		gy := y - in.gridTop()
		if gy < 0 {
			return
		}
		row := int(gy / in.r.RowHeight)
		col := in.logicalFromX(x, 0, in.r.WeekPadH, in.r.CellWidth, 8)
		if row < 0 || row > 5 || col < 1 || col > 7 {
			return
		}
		d := in.grid()[row][col-1]
		if DatePickerIsDateDisabled(in.props, d) {
			return
		}
		gen := in.gen()
		lead := (gen.DayOfWeek(in.view) - in.weekStart + 7) % 7
		weekStart := gen.AddDays(in.view, -lead)
		in.commit(gen.AddDays(weekStart, row*7))
		return
	}
	// date 面板。
	gy := y - in.gridTop()
	if gy < 0 {
		return // weekday row
	}
	row := int(gy / in.r.RowHeight)
	col := in.logicalFromX(x, 0, in.r.DatePanelPadH, in.r.CellWidth, 7)
	if row < 0 || row > 5 || col < 0 || col > 6 {
		return
	}
	d := in.grid()[row][col]
	if DatePickerIsDateDisabled(in.props, d) {
		return
	}
	if in.props.Multiple {
		in.toggleMulti(d)
		return
	}
	in.selectDate(d)
}

// dpDecadeStart returns the decade start year for a year panel.
func dpDecadeStart(y int) int { return (y / 10) * 10 }

// selectDate picks a date and closes the panel.
func (in *DatePickerInstance) selectDate(d DateEngineDate) {
	if in.showTimeActive() {
		if !in.props.ValueSet {
			in.value.Day = 0 // 保留时间，替换日期
			v := in.value
			v.Year, v.Month, v.Day = d.Year, d.Month, d.Day
			in.value, in.hasVal = v, true
		}
		in.centerTimeScroll()
		if !in.needConfirm() {
			in.commitCurrent()
			return
		}
		in.refresh()
		in.notifyChanged()
		return
	}
	if !in.props.ValueSet {
		in.value, in.hasVal = d, true
	}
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

// clear empties the selection (allowClear).
func (in *DatePickerInstance) clear() {
	if in.props.Multiple {
		in.multi = nil
		if in.props.OnChangeMultiple != nil {
			in.props.OnChangeMultiple(nil)
		}
		if in.props.OnClear != nil {
			in.props.OnClear()
		}
		in.refresh()
		in.notifyChanged()
		return
	}
	if !in.props.ValueSet {
		in.hasVal = false
		in.value = DateEngineDate{}
	}
	if in.props.OnClear != nil {
		in.props.OnClear()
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
		pw, ph := in.panelSize()
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: pw, Height: ph,
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *DatePickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onPanelWheel})
}

// dismiss closes the panel on outside-click.
func (in *DatePickerInstance) dismiss() {
	dismissPopupState(&in.open, in.props.OnOpenChange, in.refresh, in.notifyChanged)
}

// centerTimeScroll aligns showTime columns to the pending value.
func (in *DatePickerInstance) centerTimeScroll() {
	for c := 0; c < in.tm.count(); c++ {
		off := float64(in.tm.indexOf(c, in.value)) * in.r.TimeCellHeight
		if off < 0 {
			off = 0
		}
		in.tScroll[c] = off
	}
}

// pickTime applies one time-column pick (showTime keeps the panel open).
func (in *DatePickerInstance) pickTime(col, v int) {
	dis := DateEngineDisabledTime{}
	if in.props.DisabledTime != nil {
		dis = in.props.DisabledTime(in.value)
	}
	if in.tm.disabled(dis, col, v, in.value) {
		return
	}
	if !in.hasVal {
		in.value, in.hasVal = DateEngineDate{}, true
	}
	in.value = in.tm.apply(col, v, in.value)
	in.centerTimeScroll()
	if !in.needConfirm() && in.props.OnChange != nil {
		in.props.OnChange(in.value)
	}
	in.refresh()
	in.notifyChanged()
}

// setNowTime fills the wall-clock time into the pending value.
func (in *DatePickerInstance) setNowTime() {
	now := time.Now()
	if !in.hasVal {
		in.value = DateEngineDate{}
		in.hasVal = true
	}
	in.value.Hour, in.value.Minute, in.value.Second = now.Hour(), now.Minute(), now.Second()
	in.centerTimeScroll()
	in.refresh()
	in.notifyChanged()
}

// commitCurrent commits the pending value (footer OK) and closes.
func (in *DatePickerInstance) commitCurrent() {
	if in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	if in.props.OnOk != nil && in.hasVal {
		in.props.OnOk(in.value)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.panel != nil {
		in.panel.MarkNeedsPaint()
	}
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
	txt := in.props.Placeholder
	if txt == "" {
		txt = in.loc.Placeholder
	}
	col := r.PlaceholderColor
	if in.hasVal {
		txt = FormatDateEngineDate(in.value, in.displayFormat(), false, in.loc, in.weekStart)
		col = r.TextColor
	}
	// 键入编辑开启时，值文本由 textinput.Box 绘制（避免双画）。
	if !(in.inputEnabled() && in.hasVal) {
		in.paintText(pc, txt, r.PadInline, h/2, r.FontSize, col)
	}
	suffixX := w - r.PadInline - r.FontSize
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		in.paintIcon(pc, "CloseCircleFilled", suffixX-r.FontSize-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	in.paintIcon(pc, "CalendarOutlined", suffixX, h/2, r.FontSize, r.PlaceholderColor)
}

// paintPanel draws the header + the body for the active panel kind/mode.
func (in *DatePickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.PanelRadius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)

	in.paintPanelHeader(pc, w, in.headerTitle())

	pad := in.presetsPad()
	if pad > 0 {
		in.paintPresets(pc, size, pad)
	}
	pc.Save()
	pc.Translate(pad, 0)
	switch {
	case in.kind == DatePickerPickerQuarter:
		in.paintQuarterPanel(pc, size)
	case in.mode == DateEngineModeMonth:
		in.paintMonthPanel(pc, size)
	case in.mode == DateEngineModeYear:
		in.paintYearPanel(pc, size)
	default:
		in.paintDatePanel(pc, size)
	}
	if in.showTimeActive() {
		in.paintTimeColumns(pc, size)
	}
	pc.RestoreCanvas()
}

// paintPresets draws the left shortcut column.
func (in *DatePickerInstance) paintPresets(pc *rendering.PaintContext, size rendering.Size, pad float64) {
	r := in.r
	split := in.ctx.Theme.ColorSplit
	rendering.FillRect(pc, pad-in.ctx.Theme.LineWidth, 0, in.ctx.Theme.LineWidth, size.Height, split.R, split.G, split.B, split.A)
	for i, p := range in.props.Presets {
		cy := r.TextHeight + 8 + float64(i)*28 + 14
		in.paintText(pc, p.Label, r.PadInline, cy, r.FontSize, r.CellSelectedBg)
	}
}

// applyPreset commits one preset (single picker).
func (in *DatePickerInstance) applyPreset(idx int) {
	vals := in.props.Presets[idx].Resolve()
	if len(vals) == 0 {
		return
	}
	in.commit(vals[0])
}

// paintTimeColumns draws the showTime columns + footer (Now / OK).
func (in *DatePickerInstance) paintTimeColumns(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	baseW, baseH := dpBasePanelSize(r, in.kind, in.mode)
	// 分隔线。
	split := in.ctx.Theme.ColorSplit
	rendering.FillRect(pc, baseW, 0, in.ctx.Theme.LineWidth, baseH, split.R, split.G, split.B, split.A)
	dis := DateEngineDisabledTime{}
	if in.props.DisabledTime != nil {
		dis = in.props.DisabledTime(in.value)
	}
	top := in.gridTop()
	for col := 0; col < in.tm.count(); col++ {
		cx := baseW + float64(col)*r.TimeColumnWidth
		vals := in.tm.values(col)
		sel := in.tm.indexOf(col, in.value)
		for i, v := range vals {
			cy := top + float64(i)*r.TimeCellHeight - in.tScroll[col]
			if cy+r.TimeCellHeight <= top || cy >= baseH {
				continue
			}
			if i == sel {
				rendering.FillRect(pc, cx, cy, r.TimeColumnWidth, r.TimeCellHeight, r.CellHoverBg.R, r.CellHoverBg.G, r.CellHoverBg.B, r.CellHoverBg.A)
			}
			col2 := r.CellInViewColor
			if in.tm.disabled(dis, col, v, in.value) {
				col2 = r.CellOutViewColor
			}
			if i == sel {
				col2 = r.CellSelectedBg
			}
			label := in.tm.label(col, v)
			tw := in.measureText(label, r.FontSize)
			in.paintText(pc, label, cx+(r.TimeColumnWidth-tw)/2, cy+r.TimeCellHeight/2, r.FontSize, col2)
		}
	}
	// 页脚：此刻 / 确定。
	fy := baseH + r.TimeCellHeight/2
	in.paintText(pc, in.loc.Now, r.PadInline, fy, r.FontSize, r.CellSelectedBg)
	ok := in.loc.Ok
	ow := in.measureText(ok, r.FontSize)
	in.paintText(pc, ok, size.Width-r.PadInline-ow, fy, r.FontSize, r.CellSelectedBg)
}

// onPanelWheel scrolls a showTime column under the pointer.
func (in *DatePickerInstance) onPanelWheel(ev input.PointerEvent) bool {
	if !in.showTimeActive() || ev.ScrollY == 0 {
		return false
	}
	baseW, _ := dpBasePanelSize(in.r, in.kind, in.mode)
	lx := ev.X
	if n := TrackedNode(in.popupID); n != nil {
		if sz := n.Size(); sz.Width > 0 {
			lx = ev.X - AbsRenderRect(n).Min.X
		}
	}
	if lx < baseW {
		return false
	}
	col := int((lx - baseW) / in.r.TimeColumnWidth)
	if col < 0 || col >= in.tm.count() {
		return false
	}
	max := (float64(len(in.tm.values(col))) - timePanelRows) * in.r.TimeCellHeight
	if max < 0 {
		max = 0
	}
	off := in.tScroll[col] + ev.ScrollY
	if off < 0 {
		off = 0
	}
	if off > max {
		off = max
	}
	in.tScroll[col] = off
	in.repaint()
	return true
}

// paintPanelHeader draws the ‹ title › header row.
func (in *DatePickerInstance) paintPanelHeader(pc *rendering.PaintContext, w float64, title string) {
	paintPanelHeaderAt(pc, in.ctx, in.r, 0, w, title)
}

// paintMultiTags draws multiple-mode tag chips (+N overflow).
func (in *DatePickerInstance) paintMultiTags(pc *rendering.PaintContext, w, h float64) {
	r := in.r
	arrowX := w - r.PadInline - r.FontSize
	cx := r.PadInline
	shown := in.multi
	truncated := false
	if in.props.MaxTagCount > 0 && len(in.multi) > in.props.MaxTagCount {
		shown = in.multi[:in.props.MaxTagCount]
		truncated = true
	}
	th := min(r.Height-in.ctx.Theme.PaddingXXS*2, r.Height-in.ctx.Theme.LineWidth*2)
	bg := in.ctx.Theme.ColorFillSecondary
	for _, d := range shown {
		label := FormatDateEngineDate(d, in.displayFormat(), false, in.loc, in.weekStart)
		tw := float64(len([]rune(label)))*r.FontSize*0.6 + r.AffixPadding*2
		if cx+tw > arrowX-r.AffixPadding {
			truncated = true
			break
		}
		rendering.FillRoundRect(pc, cx, (h-th)/2, tw, th, r.RadiusSM, bg.R, bg.G, bg.B, bg.A)
		in.paintText(pc, label, cx+r.AffixPadding, h/2, r.FontSize, r.TextColor)
		cx += tw + r.AffixPadding
	}
	if truncated {
		in.paintText(pc, "+"+strconv.Itoa(len(in.multi)-len(shown)), cx, h/2, r.FontSize, r.PlaceholderColor)
	}
}

// paintPanelHeaderAt draws one header row at x0 (shared with RangePicker).
func paintPanelHeaderAt(pc *rendering.PaintContext, ctx ScopeCtx, r DatePickerResolved, x0, w float64, title string) {
	arrowCol := ctx.Theme.ColorText
	leftIcon, rightIcon := "LeftOutlined", "RightOutlined"
	if ctx.Dir == ScopeDirRTL {
		leftIcon, rightIcon = "RightOutlined", "LeftOutlined"
	}
	paintIconAt(pc, leftIcon, x0+ctx.Theme.PaddingXS, r.TextHeight/2, ctx.Theme.FontSizeIcon, arrowCol)
	paintIconAt(pc, rightIcon, x0+w-ctx.Theme.PaddingXS-ctx.Theme.FontSizeIcon, r.TextHeight/2, ctx.Theme.FontSizeIcon, arrowCol)
	tw := measureLabel(ctx, title, r.FontSize, ctx.Theme.ColorTextHeading)
	paintLabelAt(pc, ctx, title, x0+(w-tw)/2, r.TextHeight/2, r.FontSize, ctx.Theme.ColorTextHeading)
}

// paintIconAt draws a named icon glyph (shared).
func paintIconAt(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// paintDateGrid draws one 6×7 date grid (shared with RangePicker).
// x0/y0 translate the grid; range optionally paints the in-range band.
func paintDateGrid(pc *rendering.PaintContext, ctx ScopeCtx, r DatePickerResolved, loc DateEngineLocaleText,
	weekStart int, view DateEngineDate, sel *DateEngineDate, inRange [2]*DateEngineDate,
	x0, y0 float64, weekNum bool, vw float64, props DatePickerProps, multi []DateEngineDate, rtl bool) {
	if pc == nil || pc.DC == nil {
		return
	}
	gen := DefaultDateEngineGenerateConfig()
	padH := r.DatePanelPadH
	colOff := 0
	if weekNum {
		padH = r.WeekPadH
		colOff = 1
	}
	wh := loc.WeekHeader(weekStart)
	wy := y0 + r.TextHeight + r.BodyPadV + r.WeekdayHeight/2
	cols := 7 + colOff
	for c := 0; c < 7; c++ {
		v := c + colOff
		if rtl {
			v = cols - 1 - v
		}
		cx := x0 + padH + float64(v)*r.CellWidth
		label := wh[c]
		tw := measureLabel(ctx, label, r.FontSize, r.CellInViewColor)
		paintLabelAt(pc, ctx, label, cx+(r.CellWidth-tw)/2, wy, r.FontSize, r.CellInViewColor)
	}
	matrix := MonthDateEngineMatrix(gen, view.Year, view.Month, weekStart)
	today := DateEngineToday(gen)
	top := y0 + r.TextHeight + r.BodyPadV + r.WeekdayHeight
	for row := 0; row < 6; row++ {
		if weekNum {
			wn := gen.WeekNumber(matrix[row][0], weekStart)
			label := "W" + strconv.Itoa(wn)
			tw := measureLabel(ctx, label, r.FontSize, r.CellOutViewColor)
			wv := 0
			if rtl {
				wv = cols - 1
			}
			paintLabelAt(pc, ctx, label, x0+padH+float64(wv)*r.CellWidth+(r.CellWidth-tw)/2, top+float64(row)*r.RowHeight+r.RowHeight/2, r.FontSize, r.CellOutViewColor)
		}
		for col := 0; col < 7; col++ {
			d := matrix[row][col]
			v := col + colOff
			if rtl {
				v = cols - 1 - v
			}
			cx := x0 + padH + float64(v)*r.CellWidth
			cy := top + float64(row)*r.RowHeight
			innerX := cx + (r.CellWidth-r.CellHeight)/2
			innerY := cy + r.CellPadV
			selected := sel != nil && gen.Compare(d, *sel) == 0
			for _, m := range multi {
				if gen.Compare(m, d) == 0 {
					selected = true
				}
			}
			isToday := d.SameDay(today)
			disabled := DatePickerIsDateDisabled(props, d)
			inView := d.Month == view.Month && d.Year == view.Year

			if inRange[0] != nil && inRange[1] != nil {
				lo, hi := *inRange[0], *inRange[1]
				if gen.Compare(lo, hi) > 0 {
					lo, hi = hi, lo
				}
				if gen.Compare(d, lo) >= 0 && gen.Compare(d, hi) <= 0 && !selected {
					bg := r.CellHoverBg
					rendering.FillRect(pc, cx, cy+r.CellPadV, r.CellWidth, r.CellHeight, bg.R, bg.G, bg.B, bg.A)
				}
			}
			if selected {
				rendering.FillRoundRect(pc, innerX, innerY, r.CellHeight, r.CellHeight, r.RadiusSM, r.CellSelectedBg.R, r.CellSelectedBg.G, r.CellSelectedBg.B, r.CellSelectedBg.A)
			} else if isToday {
				bw := ctx.Theme.LineWidth
				rendering.StrokeRoundRect(pc, innerX, innerY, r.CellHeight, r.CellHeight, r.RadiusSM, bw, r.TodayBorder.R, r.TodayBorder.G, r.TodayBorder.B, r.TodayBorder.A)
			}
			col2 := r.CellInViewColor
			if !inView || disabled {
				col2 = r.CellOutViewColor
			}
			if selected {
				col2 = r.CellSelectedColor
			}
			dayTxt := strconv.Itoa(d.Day)
			tw := measureLabel(ctx, dayTxt, r.FontSize, col2)
			paintLabelAt(pc, ctx, dayTxt, cx+(r.CellWidth-tw)/2, cy+r.RowHeight/2, r.FontSize, col2)
		}
	}
}

// paintDatePanel draws the weekday row and 6×7 date grid for this instance.
func (in *DatePickerInstance) paintDatePanel(pc *rendering.PaintContext, size rendering.Size) {
	var sel *DateEngineDate
	if in.hasVal {
		v := in.value
		sel = &v
	}
	paintDateGrid(pc, in.ctx, in.r, in.loc, in.weekStart, in.view, sel, [2]*DateEngineDate{},
		0, 0, in.kind == DatePickerPickerWeek, size.Width, in.props, in.multi, in.rtl())
}

// measureLabel / paintLabelAt are package helpers shared by grids.
func measureLabel(ctx ScopeCtx, text string, fontSize float64, col theme.Color) float64 {
	if text == "" {
		return 0
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  ctx.Theme,
		Face:  ctx.Face,
	})
	return lbl.MeasureWidth(text)
}

func paintLabelAt(pc *rendering.PaintContext, ctx ScopeCtx, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  ctx.Theme,
		Face:  ctx.Face,
	})
	th := fontSize * ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

// paintMonthPanel draws the 3×4 month grid.
func (in *DatePickerInstance) paintMonthPanel(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	pad := in.ctx.Theme.PaddingXS
	cw := (size.Width - 2*pad) / 3
	for i := 0; i < 12; i++ {
		m := i + 1
		row, col := i/3, i%3
		cx := in.gridCX(0, pad, cw, 3, col)
		cy := r.TextHeight + float64(row)*r.YearPanelCellHeight
		selected := in.hasVal && in.value.Year == in.view.Year && in.value.Month == m
		disabled := dpMonthDisabled(in.props, in.view.Year, m)
		in.paintMonthYearCell(pc, cx, cy, cw, r.YearPanelCellHeight, r.YearMonthCellWidth, in.loc.ShortMonth(m), selected, disabled)
	}
}

// paintYearPanel draws the 3×4 year grid (decadeStart-1 .. +10, official 12 cells).
func (in *DatePickerInstance) paintYearPanel(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	pad := in.ctx.Theme.PaddingXS
	cw := (size.Width - 2*pad) / 3
	start := dpDecadeStart(in.view.Year) - 1
	for i := 0; i < 12; i++ {
		y := start + i
		row, col := i/3, i%3
		cx := in.gridCX(0, pad, cw, 3, col)
		cy := r.TextHeight + float64(row)*r.YearPanelCellHeight
		selected := in.hasVal && in.value.Year == y
		disabled := dpYearDisabled(in.props, y)
		in.paintMonthYearCell(pc, cx, cy, cw, r.YearPanelCellHeight, r.YearMonthCellWidth, strconv.Itoa(y), selected, disabled)
	}
}

// paintQuarterPanel draws the 4-cell quarter row.
func (in *DatePickerInstance) paintQuarterPanel(pc *rendering.PaintContext, size rendering.Size) {
	r := in.r
	pad := in.ctx.Theme.PaddingXS
	cw := (size.Width - 2*pad) / 4
	for i := 0; i < 4; i++ {
		q := i + 1
		cx := in.gridCX(0, pad, cw, 4, i)
		selected := in.hasVal && in.value.Year == in.view.Year && (in.value.Month-1)/3 == i
		disabled := dpQuarterDisabled(in.props, in.view.Year, q)
		in.paintMonthYearCell(pc, cx, r.TextHeight, cw, r.QuarterContentHeight, r.YearMonthCellWidth, "Q"+strconv.Itoa(q), selected, disabled)
	}
}

// paintMonthYearCell paints one month/year/quarter cell (inner pill + centered text).
func (in *DatePickerInstance) paintMonthYearCell(pc *rendering.PaintContext, cx, cy, cw, rh, innerW float64, label string, selected, disabled bool) {
	r := in.r
	ih := rh - 10
	if ih < r.CellHeight {
		ih = r.CellHeight
	}
	ix := cx + (cw-innerW)/2
	iy := cy + (rh-ih)/2
	if selected {
		rendering.FillRoundRect(pc, ix, iy, innerW, ih, r.RadiusSM, r.CellSelectedBg.R, r.CellSelectedBg.G, r.CellSelectedBg.B, r.CellSelectedBg.A)
	}
	col := r.CellInViewColor
	if disabled {
		col = r.CellOutViewColor
	}
	if selected {
		col = r.CellSelectedColor
	}
	tw := in.measureText(label, r.FontSize)
	in.paintText(pc, label, cx+(cw-tw)/2, cy+rh/2, r.FontSize, col)
}

// dpMonthDisabled reports a fully-out-of-range month (min/max only).
func dpMonthDisabled(p DatePickerProps, y, m int) bool {
	first := DateEngineDateOf(y, m, 1)
	last := DateEngineDateOf(y, m, 31)
	if p.MinDate != nil && compareDate(last, *p.MinDate) < 0 {
		return true
	}
	if p.MaxDate != nil && compareDate(first, *p.MaxDate) > 0 {
		return true
	}
	return false
}

func dpYearDisabled(p DatePickerProps, y int) bool {
	if p.MinDate != nil && y < p.MinDate.Year {
		return true
	}
	if p.MaxDate != nil && y > p.MaxDate.Year {
		return true
	}
	return false
}

func dpQuarterDisabled(p DatePickerProps, y, q int) bool {
	first := DateEngineDateOf(y, (q-1)*3+1, 1)
	last := DateEngineDateOf(y, q*3, 30)
	if p.MinDate != nil && compareDate(last, *p.MinDate) < 0 {
		return true
	}
	if p.MaxDate != nil && compareDate(first, *p.MaxDate) > 0 {
		return true
	}
	return false
}

// headerTitle renders the header copy per panel (official locale words).
func (in *DatePickerInstance) headerTitle() string {
	zh := in.loc.Locale == "zh_CN"
	switch {
	case in.kind == DatePickerPickerQuarter:
		if zh {
			return strconv.Itoa(in.view.Year) + "年"
		}
		return strconv.Itoa(in.view.Year)
	case in.mode == DateEngineModeYear:
		start := dpDecadeStart(in.view.Year) - 1
		return strconv.Itoa(start) + "-" + strconv.Itoa(start+11)
	case in.mode == DateEngineModeMonth:
		if zh {
			return strconv.Itoa(in.view.Year) + "年"
		}
		return strconv.Itoa(in.view.Year)
	}
	if zh {
		return strconv.Itoa(in.view.Year) + "年 " + strconv.Itoa(in.view.Month) + "月"
	}
	return in.loc.ShortMonth(in.view.Month) + " " + strconv.Itoa(in.view.Year)
}

func (in *DatePickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := in.label(text, fontSize, col)
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func (in *DatePickerInstance) label(text string, fontSize float64, col theme.Color) *rendering.RenderText {
	return prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
}

func (in *DatePickerInstance) measureText(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	return in.label(text, fontSize, in.ctx.Theme.ColorText).MeasureWidth(text)
}

// paintIcon draws a named icon glyph centered vertically at cy, left at x.
func (in *DatePickerInstance) paintIcon(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	paintIconAt(pc, name, x, cy, edge, col)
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
		in.view = in.gen().StartOfMonth(p.Value)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	if p.ModeSet {
		in.mode = dpModeToEngine(p.Mode)
	}
	if p.Multiple && p.ValueMultipleSet {
		in.multi = append([]DateEngineDate(nil), p.ValueMultiple...)
	}
	in.refresh()
}
