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

// calendar_props.go — Calendar 配置面（官方 CalendarProps + SelectInfo +
// HeaderConfig 的类型化面 + 控制器事实面）。

// CalendarMode selects the visible panel (官方 CalendarMode).
type CalendarMode string

const (
	CalendarModeMonth CalendarMode = "month"
	CalendarModeYear  CalendarMode = "year"
)

// CalendarCellInfo is the render info passed to cellRender/fullCellRender
// （官方 CellRenderInfo：type + 视图态）.
type CalendarCellInfo struct {
	Type     string // "date" | "month"
	InView   bool
	IsToday  bool
	Selected bool
	// Focused reports whether this cell holds the keyboard focus ring.
	Focused bool
}

// CalendarSelectInfo carries the selection source（官方 SelectInfo）.
type CalendarSelectInfo struct {
	Source string // year | month | date | customize
}

// CalendarHeaderConfig is handed to headerRender（官方 HeaderRender 入参）.
type CalendarHeaderConfig struct {
	Value        DateEngineDate
	Type         CalendarMode
	OnChange     func(DateEngineDate)
	OnTypeChange func(CalendarMode)
}

// CalendarLocale carries the two header toggle labels（官方 locale.lang）.
type CalendarLocale struct {
	Month string
	Year  string
}

// CalendarProps configures one antd Calendar.
type CalendarProps struct {
	// Value 受控展示/选中日期（Set=true 时受控）.
	Value    DateEngineDate
	ValueSet bool
	// DefaultValue 非受控默认（缺省=今天）.
	DefaultValue DateEngineDate
	DefaultSet   bool
	// Mode 面板模式（month 日面板 / year 月面板）.
	Mode    CalendarMode
	ModeSet bool
	// Fullscreen 全屏 vs 卡片（默认 true）.
	Fullscreen    bool
	FullscreenSet bool
	// ShowWeek 日期面板左侧周数列（ISO 周）.
	ShowWeek bool
	// DisabledDate 禁选日.
	DisabledDate func(current DateEngineDate) bool
	// ValidRange 可显示闭区间（含两端）.
	ValidRange    [2]DateEngineDate
	ValidRangeSet bool
	// CellRender 单元格附加内容（info.Type：date|month）.
	CellRender func(current DateEngineDate, info CalendarCellInfo) Widget
	// FullCellRender 整格覆盖渲染.
	FullCellRender func(current DateEngineDate, info CalendarCellInfo) Widget
	// HeaderRender 自定义头部（替换默认年/月选择 + 模式切换）.
	HeaderRender func(cfg CalendarHeaderConfig) Widget
	// Locale 头部模式标签覆盖.
	Locale CalendarLocale
	// LocaleName 周起始/文案语言（默认 zh_CN；en_US 周日始）.
	LocaleName string
	// Disabled 整表禁用（吞选择）.
	Disabled bool
	// Loading 加载态（吞选择）.
	Loading bool
	// Width 整表宽度（full 默认 700；mini 默认 320）.
	Width float64
	// OnChange 值变化（与旧值不同日）.
	OnChange func(date DateEngineDate)
	// OnSelect 选中（含 source）.
	OnSelect func(date DateEngineDate, info CalendarSelectInfo)
	// OnPanelChange 面板年月或 mode 变化.
	OnPanelChange func(date DateEngineDate, mode CalendarMode)
	// Controller 事实面（window/demos 读值）.
	Controller *CalendarController
	TrackID    string
}

// DefaultCalendarProps returns antd 6.5.1 aligned defaults.
func DefaultCalendarProps() CalendarProps {
	return CalendarProps{Fullscreen: true, FullscreenSet: true, Mode: CalendarModeMonth}
}

// CalendarFullscreen resolves fullscreen（default true）.
func CalendarFullscreen(p CalendarProps) bool {
	if p.FullscreenSet {
		return p.Fullscreen
	}
	return true
}

// CalendarLocaleResolved merges locale defaults（zh_CN）.
func CalendarLocaleResolved(p CalendarProps) CalendarLocale {
	l := p.Locale
	if l.Month == "" {
		l.Month = "月"
	}
	if l.Year == "" {
		l.Year = "年"
	}
	return l
}

// CalendarWeekStart resolves the week start (zh* Monday=1, else Sunday=0).
func CalendarWeekStart(p CalendarProps) int {
	return ResolveDateEngineWeekStart(DefaultDateEngineProps(), p.LocaleName)
}

// CalendarIsDisabled resolves a date as unselectable: validRange union
// disabledDate（官方 mergedDisabledDate）.
func CalendarIsDisabled(p CalendarProps, d DateEngineDate) bool {
	gen := DefaultDateEngineGenerateConfig()
	if p.ValidRangeSet {
		if gen.Compare(d, p.ValidRange[0]) < 0 || gen.Compare(p.ValidRange[1], d) < 0 {
			return true
		}
	}
	if p.DisabledDate != nil && p.DisabledDate(d) {
		return true
	}
	return false
}

// CalendarController exposes read state + control verbs for facts/demos.
type CalendarController struct{ state *calendarState }

// Value reports the selected date + whether set.
func (c *CalendarController) Value() (DateEngineDate, bool) {
	if c == nil || c.state == nil {
		return DateEngineDate{}, false
	}
	return c.state.displayValue(), c.state.hasVal
}

// Mode reports the current panel mode.
func (c *CalendarController) Mode() CalendarMode {
	if c == nil || c.state == nil {
		return CalendarModeMonth
	}
	return c.state.mode
}

// PanelYear / PanelMonth report the visible panel month.
func (c *CalendarController) PanelYear() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.panel.Year
}

func (c *CalendarController) PanelMonth() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.panel.Month
}

// SelectCount / ChangeCount / PanelChangeCount count fired callbacks.
func (c *CalendarController) SelectCount() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.selectCount
}

func (c *CalendarController) ChangeCount() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.changeCount
}

func (c *CalendarController) PanelChangeCount() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.panelChangeCount
}

// LastSource reports the last selection source.
func (c *CalendarController) LastSource() string {
	if c == nil || c.state == nil {
		return ""
	}
	return c.state.lastSource
}

// FocusedDay reports the keyboard-focused date as YYYYMMDD.
func (c *CalendarController) FocusedDay() int {
	if c == nil || c.state == nil {
		return 0
	}
	d := c.state.focused
	if d.Year == 0 {
		return 0
	}
	return d.Year*10000 + d.Month*100 + d.Day
}

// SelectedDay reports the selected date as a flat integer YYYYMMDD.
func (c *CalendarController) SelectedDay() int {
	if c == nil || c.state == nil {
		return 0
	}
	d := c.state.displayValue()
	return d.Year*10000 + d.Month*100 + d.Day
}

// WeekStart reports the resolved week start（zh=1 周一 / en=0 周日）.
func (c *CalendarController) WeekStart() int {
	if c == nil || c.state == nil {
		return 0
	}
	return CalendarWeekStart(c.state.props)
}

// Fullscreen reports full vs mini（1/0）.
func (c *CalendarController) Fullscreen() bool {
	if c == nil || c.state == nil {
		return true
	}
	return CalendarFullscreen(c.state.props)
}

// ShowWeekArg reports showWeek.
func (c *CalendarController) ShowWeekArg() bool {
	if c == nil || c.state == nil {
		return false
	}
	return c.state.props.ShowWeek
}

// DaysInView reports the day count of the visible panel month.
func (c *CalendarController) DaysInView() int {
	if c == nil || c.state == nil {
		return 0
	}
	return DefaultDateEngineGenerateConfig().DaysInMonth(c.state.panel.Year, c.state.panel.Month)
}

// DayDisabled reports whether a specific civil date is unselectable.
func (c *CalendarController) DayDisabled(y, m, d int) bool {
	if c == nil || c.state == nil {
		return false
	}
	return CalendarIsDisabled(c.state.props, DateEngineDate{Year: y, Month: m, Day: d})
}

// Geo reports resolved geometry（seed 派生，随主题 token 变化）.
func (c *CalendarController) Geo() map[string]float64 {
	if c == nil || c.state == nil {
		return nil
	}
	r := c.state.res
	return map[string]float64{
		"yearw":      r.YearSelectW,
		"monthw":     r.MonthSelectW,
		"datevalueh": r.DateValueHeight,
		"weekh":      r.WeekHeight,
		"contenth":   r.DateContentH,
		"cellh":      CalendarCellHeight(r),
		"weekcolw":   r.WeekColW,
		"controlh":   r.ControlH,
		"headerh":    r.ControlH + 2*r.HeaderPadV,
		"weekrowh":   r.WeekRowH,
		"cellpad":    r.CellPadInline,
		"borderw":    r.LineWidthBold,
	}
}
