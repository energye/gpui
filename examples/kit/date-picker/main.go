//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// DatePicker 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 已实现 date 面板（官方 header/周头/网格几何 + 翻月 + 点选 + 清除 + locale 文案）；
// 挂账 RangePicker(DIFF-001)/其余面板与 web 专属(DIFF-002)/时间(DIFF-003)/动效等。
//
//	go run ./examples/kit/date-picker [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
	"github.com/energye/gpui/uitest/fingerprint"
)

const windowW, windowH = 1200, 800

const (
	dpBasic   = "基本"
	dpFormat  = "日期格式"
	dpDis     = "禁用"
	dpDisDate = "不可选择日期"
	dpSize    = "三种大小"
	dpWeek    = "周选择"
	dpRange   = "区间选择"
	dpMask    = "掩码"
)

var (
	dpWin        *kit.Window
	dpLive0      bool
	dpLive6Open  bool
	dpLive6Sel   kit.DateEngineDate
	dpLive6Clear bool
	dpLive6View  kit.DateEngineDate
	dpLive6Mode  string
	dpLive0Mode  string
	dpLive0View  int
	dpLive0Day   int
	dpLive0Month int
	dpLive13Day  int
	dpLive14Len  int
	dpLive15Day  int
	dpLive15Mon  int
	dpLive7Month int
	dpLive10     kit.DateEngineDate
	dpLive11     kit.DateEngineDate
	rpLiveStart  kit.DateEngineDate
	rpLiveEnd    kit.DateEngineDate
	rpCleared    bool
	rpOpen       bool
)

type dpFixture struct {
	ID    string
	Demo  string
	Props kit.DatePickerProps
}

func dpDisplayFormat(p kit.DatePickerProps) string {
	if p.Format != "" {
		return p.Format
	}
	return kit.BuildDatePicker(kit.DefaultScopeCtx(), p).DisplayFormat()
}

func dpFixtures() []dpFixture {
	def := kit.DefaultDatePickerProps()

	f0 := def
	f0.TrackID = "dp#0"
	f0.Placeholder = "Select date"
	f0.OnOpenChange = func(o bool) { dpLive0 = o }
	f0.OnPanelChange = func(v kit.DateEngineDate, m kit.DatePickerPicker) {
		dpLive0Mode = string(m)
		dpLive0View = v.Year*100 + v.Month
	}
	f0.OnChange = func(d kit.DateEngineDate) { dpLive0Day, dpLive0Month = d.Day, d.Month }

	f1 := def
	f1.TrackID = "dp#1"
	f1.Format = "YYYY/MM/DD"

	f2 := def
	f2.TrackID = "dp#2"
	f2.Disabled = true

	f3 := def
	f3.TrackID = "dp#3"
	f3.DisabledDate = func(d kit.DateEngineDate) bool { return d.Day%2 == 0 }

	f4 := def
	f4.TrackID = "dp#4"
	f4.Size = kit.InputSizeSmall

	f5 := def
	f5.TrackID = "dp#5"
	f5.Size = kit.InputSizeLarge

	// 打开的面板（默认值 2026-09-10；今天由 G4 引擎固定 2026-09-21）：
	// 真窗开合/点选/清除，验证面板 header/周头/网格与回调。
	f6 := def
	f6.TrackID = "dp#6"
	f6.DefaultSet = true
	f6.DefaultValue = kit.DateEngineDateOf(2026, 9, 10)
	f6.AllowClear = true
	f6.OnOpenChange = func(o bool) { dpLive6Open = o }
	f6.OnChange = func(d kit.DateEngineDate) { dpLive6Sel = d }
	f6.OnClear = func() { dpLive6Clear = true }
	f6.OnPanelChange = func(v kit.DateEngineDate, m kit.DatePickerPicker) {
		dpLive6View, dpLive6Mode = v, string(m)
	}

	// 面板族（官方 picker=month/year/quarter）：默认值定 2026，方便真窗点选。
	f7 := def
	f7.TrackID = "dp#7"
	f7.Picker, f7.PickerSet = kit.DatePickerPickerMonth, true
	f7.DefaultSet = true
	f7.DefaultValue = kit.DateEngineDateOf(2026, 5, 10)
	f7.OnChange = func(d kit.DateEngineDate) { dpLive7Month = d.Month }

	f8 := def
	f8.TrackID = "dp#8"
	f8.Picker, f8.PickerSet = kit.DatePickerPickerYear, true
	f8.DefaultSet = true
	f8.DefaultValue = kit.DateEngineDateOf(2026, 5, 10)

	f9 := def
	f9.TrackID = "dp#9"
	f9.Picker, f9.PickerSet = kit.DatePickerPickerQuarter, true
	f9.DefaultSet = true
	f9.DefaultValue = kit.DateEngineDateOf(2026, 8, 1)

	// 周选择（picker=week）：点任一日提交该周周首（zh 周一起）。
	f10 := def
	f10.TrackID = "dp#10"
	f10.Picker, f10.PickerSet = kit.DatePickerPickerWeek, true
	f10.DefaultSet = true
	f10.DefaultValue = kit.DateEngineDateOf(2026, 9, 16)
	f10.OnChange = func(d kit.DateEngineDate) { dpLive10 = d }

	// showTime：日期+时间联合面板（首屏段），OK 提交。
	f11 := def
	f11.TrackID = "dp#11"
	f11.ShowTime = true
	f11.DefaultSet = true
	f11.DefaultValue = kit.DateEngineDate{Year: 2026, Month: 9, Day: 10, Hour: 8, Minute: 30, Second: 15}
	f11.OnChange = func(d kit.DateEngineDate) { dpLive11 = d }

	// 受控 mode=month（官方 switchable 初始视图）。
	f12 := def
	f12.TrackID = "dp#12"
	f12.Mode, f12.ModeSet = kit.DatePickerPickerMonth, true
	f12.DefaultSet = true
	f12.DefaultValue = kit.DateEngineDateOf(2026, 9, 10)

	// presets：左列快捷项（官方 presets）。
	f13 := def
	f13.TrackID = "dp#13"
	f13.Presets = []kit.DatePickerPreset{
		{Label: "今天", Value: []kit.DateEngineDate{kit.DateEngineDateOf(2026, 9, 21)}},
		{Label: "明天", Value: []kit.DateEngineDate{kit.DateEngineDateOf(2026, 9, 22)}},
	}
	f13.OnChange = func(d kit.DateEngineDate) { dpLive13Day = d.Day }

	// multiple：多日期（tags + 勾选切换，面板保持）。
	f14 := def
	f14.TrackID = "dp#14"
	f14.Multiple = true
	f14.MaxTagCount = 1
	f14.DefaultMultiple = []kit.DateEngineDate{
		kit.DateEngineDateOf(2026, 9, 10),
		kit.DateEngineDateOf(2026, 9, 12),
	}
	f14.OnChangeMultiple = func(ds []kit.DateEngineDate) { dpLive14Len = len(ds) }

	// mask：键入掩码（9=数字，其余字面量）。
	f15 := def
	f15.TrackID = "dp#15"
	f15.Mask = "9999-99-99"
	f15.OnChange = func(d kit.DateEngineDate) { dpLive15Day, dpLive15Mon = d.Day, d.Month }

	return []dpFixture{
		{ID: "dp#0", Demo: dpBasic, Props: f0},
		{ID: "dp#1", Demo: dpFormat, Props: f1},
		{ID: "dp#2", Demo: dpDis, Props: f2},
		{ID: "dp#3", Demo: dpDisDate, Props: f3},
		{ID: "dp#4", Demo: dpSize, Props: f4},
		{ID: "dp#5", Demo: dpSize, Props: f5},
		{ID: "dp#6", Demo: dpBasic, Props: f6},
		{ID: "dp#7", Demo: dpBasic, Props: f7},
		{ID: "dp#8", Demo: dpBasic, Props: f8},
		{ID: "dp#9", Demo: dpBasic, Props: f9},
		{ID: "dp#10", Demo: dpWeek, Props: f10},
		{ID: "dp#11", Demo: dpWeek, Props: f11},
		{ID: "dp#12", Demo: dpWeek, Props: f12},
		{ID: "dp#13", Demo: dpWeek, Props: f13},
		{ID: "dp#14", Demo: dpWeek, Props: f14},
		{ID: "dp#15", Demo: dpMask, Props: f15},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range dpFixtures() {
		id := fmt.Sprintf("dp#%d.", i)
		r := kit.ResolveDatePicker(tokens, f.Props)
		out[id+"cell_width"] = r.CellWidth
		out[id+"cell_height"] = r.CellHeight
		out[id+"panel_width"] = r.PanelWidth
		out[id+"text_height"] = r.TextHeight
		out[id+"time_cell_height"] = r.TimeCellHeight
		out[id+"height"] = r.Height
		out[id+"panel_height"] = r.PanelHeight
		out[id+"weekday_h"] = r.WeekdayHeight
		out[id+"picker"] = string(kit.DatePickerPickerKind(f.Props))
		out[id+"format"] = dpDisplayFormat(f.Props)
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"has_disabled_date"] = f.Props.DisabledDate != nil
		if inst := kit.BuildDatePicker(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			y, m := inst.ViewMonth()
			out[id+"view"] = fmt.Sprintf("%d-%02d", y, m)
			out[id+"week_start"] = inst.WeekStart()
			out[id+"kind"] = string(inst.PanelKind())
			out[id+"mode"] = string(inst.PanelMode())
			pw, ph := inst.PanelSize()
			out[id+"panel_w"] = pw
			out[id+"panel_h"] = ph
			if v, has := inst.Value(); has {
				loc := kit.ResolveDateEngineLocale(kit.DefaultScopeCtx().Locale)
				out[id+"text"] = kit.FormatDateEngineDate(v, inst.DisplayFormat(), false, loc, 0)
			}
		}
	}
	out["dp#0.is_open"] = dpLive0
	out["dp#6.is_open"] = dpLive6Open
	out["dp.live6_sel_day"] = dpLive6Sel.Day
	out["dp.live6_sel_month"] = dpLive6Sel.Month
	out["dp.live6_cleared"] = dpLive6Clear
	out["dp.live6_view"] = fmt.Sprintf("%04d-%02d", dpLive6View.Year, dpLive6View.Month)
	out["dp.live6_mode"] = dpLive6Mode
	out["dp.live0_mode"] = dpLive0Mode
	out["dp.live0_view"] = dpLive0View
	out["dp.live0_day"] = dpLive0Day
	out["dp.live0_month"] = dpLive0Month
	out["dp.live13_day"] = dpLive13Day
	out["dp.live14_len"] = dpLive14Len
	out["dp.live15_day"] = dpLive15Day
	out["dp.live15_month"] = dpLive15Mon
	if rp := kit.BuildDatePickerRange(kit.DefaultScopeCtx().WithTheme(tokens), func() kit.DatePickerRangeProps {
		r := kit.DefaultDatePickerRangeProps()
		r.ShowTime = true
		return r
	}()); rp != nil {
		_, h := rp.PanelSize()
		out["rp.time_panel_h"] = h
	}
	{
		en := kit.DefaultDatePickerProps()
		en.Locale = "en-US"
		en.DefaultSet = true
		en.DefaultValue = kit.DateEngineDateOf(2026, 9, 10)
		enI := kit.BuildDatePicker(kit.DefaultScopeCtx().WithTheme(tokens), en)
		zhI := kit.BuildDatePicker(kit.DefaultScopeCtx().WithTheme(tokens), kit.DatePickerProps{
			DefaultSet: true, DefaultValue: kit.DateEngineDateOf(2026, 9, 10),
		})
		out["dp.locale_en_header"] = enI.HeaderText()
		out["dp.locale_en_week_start"] = enI.WeekStart()
		out["dp.locale_zh_header"] = zhI.HeaderText()
	}
	if rp := kit.BuildDatePickerRange(kit.DefaultScopeCtx().WithTheme(tokens), func() kit.DatePickerRangeProps {
		r := kit.DefaultDatePickerRangeProps()
		r.Presets = []kit.DatePickerPreset{{Label: "一周", Value: []kit.DateEngineDate{
			kit.DateEngineDateOf(2026, 9, 14), kit.DateEngineDateOf(2026, 9, 20)}}}
		return r
	}()); rp != nil {
		w, _ := rp.PanelSize()
		out["rp.presets_panel_w"] = w
	}
	out["dp.live7_month"] = dpLive7Month
	out["dp.live10_day"] = dpLive10.Day
	out["dp.live10_month"] = dpLive10.Month
	out["dp.live11_day"] = dpLive11.Day
	out["dp.live11_hour"] = dpLive11.Hour
	if in := kit.BuildDatePickerRange(kit.DefaultScopeCtx().WithTheme(tokens), rpProps()); in != nil {
		l, r := in.ViewMonths()
		v := in.Value()
		out["rp.view_l"] = l
		out["rp.view_r"] = r
		out["rp.start_day"] = v[0].Day
		out["rp.end_day"] = v[1].Day
	}
	out["rp.live_start_day"] = rpLiveStart.Day
	out["rp.live_end_day"] = rpLiveEnd.Day
	out["rp.live_end_month"] = rpLiveEnd.Month
	out["rp.live_cleared"] = rpCleared
	out["rp.live_open"] = rpOpen
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["dp.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["dp.popup.h"] = es[0].Height
			}
		}
	}
	return out
}

func rpProps() kit.DatePickerRangeProps {
	p := kit.DefaultDatePickerRangeProps()
	p.TrackID = "rp#0"
	p.DefaultSet = true
	p.DefaultValue = [2]kit.DateEngineDate{
		kit.DateEngineDateOf(2026, 9, 10),
		kit.DateEngineDateOf(2026, 9, 20),
	}
	p.AllowClear = true
	p.OnChangeRange = func(a, b kit.DateEngineDate) { rpLiveStart, rpLiveEnd = a, b }
	p.OnClear = func() { rpCleared = true }
	p.OnOpenChange = func(o bool) { rpOpen = o }
	return p
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens, nil) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens, c.win) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type dpPage struct{}

func (dpPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(dpPageMeta()), kit.PopupHost{})
}

func dpPageMeta() doc.Meta {
	return doc.Meta{
		ID: "date-picker", Title: "DatePicker 日期选择器",
		What: []string{
			"日期选择器（对齐 antd DatePicker 6.5.1：date 单面板 + 日历网格 + 格式化 + disabled-date）",
			"几何官方 prepareComponentToken verbatim：cellWidth=36、cellHeight=24、textHeight=40、面板宽 288=252+2×18、面板高 308=header40+body 上下 8+周头 36+6×36",
			"实例模式：触发框 paint 面 + 日历面板（G4 日期引擎矩阵/今天/周起）；header ‹ › 翻月、周头（locale 缩写）、点选关闭、allowClear 清除",
			"locale：面板文案/月份缩写/周头/占位符走 DateEngineLocaleText（zh-CN/en_US）",
			"面板族：picker=date/month/year/quarter（date header 下钻 date→month→year）；week 面板待回填",
			"未实现：RangePicker(DIFF-001)/week 面板·mode·presets·multiple(DIFF-002)/时间选择(DIFF-003)/动效",
		},
		Demos: []doc.Demo{
			{Title: dpRange, Note: "官方 range：双面板区间选择。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRangeCard() }},
			{Title: dpWeek, Note: "官方 week：点任一日提交该周周首。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpWeek) }},
			{Title: dpMask, Note: "官方 mask：键入掩码 9999-99-99。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpMask) }},
			{Title: dpBasic, Note: "官方 basic：默认日期选择。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpBasic) }},
			{Title: dpFormat, Note: "官方 format：YYYY/MM/DD。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpFormat) }},
			{Title: dpDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpDis) }},
			{Title: dpDisDate, Note: "官方 disabled-date：偶数日禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return dpRow(dpDisDate) }},
			{Title: dpSize, Note: "官方 size：small/large。", Build: func(ctx kit.BuildContext) kit.Widget { return dpCol(dpSize) }},
		},
		API: datePickerAPITable(),
	}
}

func dpRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range dpFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.DatePicker(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func dpRangeCard() kit.Widget {
	return kit.TrackedRect("rp#0", kit.DatePickerRange(rpProps()))
}

func dpCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range dpFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.DatePicker(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	dirName := flag.String("dir", "ltr", "layout direction: ltr|rtl")
	rtlCheck := flag.Bool("rtl-check", false, "real-window RTL lane self-check")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "date-picker", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/date-picker/testdata/spec_golden/date_picker_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/date-picker/testdata/spec_golden/date_picker_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunDatePicker(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(dpPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-date-picker", Theme: uitest.ThemeTokens(*themeName)}
	if *dirName == "rtl" || *rtlCheck {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit date-picker — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, dpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "date-picker: window:", err)
		os.Exit(1)
	}
	dpWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-dp-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
		go func() {
			for i := 0; i < 100; i++ {
				if win.RootNode() != nil && win.FrameStats().Frames >= 1 {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			rep, err := uitest.RunReal(win, realController{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
			if err != nil {
				fmt.Fprintln(os.Stderr, "audit:", err)
				os.Exit(2)
			}
			fmt.Printf("real-window audit: pass=%v failed=%d skipped=%d warn=%d report=%s\n",
				rep.Pass, rep.Failed, rep.Skipped, rep.Warn, reportPath)
			app.Quit()
		}()
	}

	if *rtlCheck {
		go runRTLDateLane(win, app)
	}

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "date-picker: run:", err)
		os.Exit(1)
	}

	if *auditReal {
		raw, err := os.ReadFile(reportPath)
		if err != nil {
			os.Exit(2)
		}
		fmt.Println(string(raw))
		var rep struct {
			Pass   bool `json:"pass"`
			Failed int  `json:"failed"`
		}
		if json.Unmarshal(raw, &rep) != nil || !rep.Pass {
			os.Exit(1)
		}
		return
	}
	raw, _ := json.Marshal(map[string]any{"ability": "F3-date-picker", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

// runRTLDateLane：真窗 RTL 自检——点开 dp#0 面板，点左侧箭头，
// RTL 语义应为"下一月"（2026-09 → 2026-10）。
func runRTLDateLane(win *kit.Window, app *kit.App) {
	wait := func(n int) {
		start := win.FrameStats().Presents
		for i := 0; i < 200; i++ {
			if win.FrameStats().Presents-start >= int64(n) {
				return
			}
			win.Invalidate()
			time.Sleep(16 * time.Millisecond)
		}
	}
	wait(2)
	r := kit.TrackedRects(win.RootNode())["dp#0"]
	cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
	win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: cx, Y: cy})
	win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: cx, Y: cy})
	wait(4)
	pr, ok := kit.TrackedRects(win.RootNode())["dp-popup-dp#0"]
	if !ok {
		fmt.Println(`{"lane":"rtl-date","ok":false,"why":"popup not found"}`)
		app.Quit()
		os.Exit(1)
	}
	win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: pr.Min.X + 10, Y: pr.Min.Y + 15})
	win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: pr.Min.X + 10, Y: pr.Min.Y + 15})
	wait(4)
	want := 202610
	dateOK := dpLive0View == want
	// Range RTL 段：开 rp#0，RTL 右半=起始屏、左半=终止屏；两次点击应提交。
	win.DismissAllPopups()
	wait(2)
	rp, ok := kit.TrackedRects(win.RootNode())["rp#0"]
	rangeOK := false
	if ok {
		win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: (rp.Min.X + rp.Max.X) / 2, Y: (rp.Min.Y + rp.Max.Y) / 2})
		win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: (rp.Min.X + rp.Max.X) / 2, Y: (rp.Min.Y + rp.Max.Y) / 2})
		wait(4)
		if pr2, ok2 := kit.TrackedRects(win.RootNode())["rp-popup-rp#0"]; ok2 {
			w2, h2 := pr2.Max.X-pr2.Min.X, pr2.Max.Y-pr2.Min.Y
			// 起点：右半（RTL）；终点：左半。
			win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: pr2.Min.X + w2*0.75, Y: pr2.Min.Y + h2*0.565})
			win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: pr2.Min.X + w2*0.75, Y: pr2.Min.Y + h2*0.565})
			wait(3)
			win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: pr2.Min.X + w2*0.25, Y: pr2.Min.Y + h2*0.565})
			win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: pr2.Min.X + w2*0.25, Y: pr2.Min.Y + h2*0.565})
			wait(4)
			rangeOK = rpLiveStart.Day != 0 && rpLiveEnd.Day != 0
		}
	}
	raw, _ := json.Marshal(map[string]any{"lane": "rtl-date", "ok": dateOK && rangeOK,
		"view": dpLive0View, "want": want, "range_ok": rangeOK, "start": rpLiveStart.Day, "end": rpLiveEnd.Day})
	fmt.Println(string(raw))
	app.Quit()
	if !(dateOK && rangeOK) {
		os.Exit(1)
	}
}

func fpRunDatePicker(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-date-picker-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit date-picker — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, dpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "date-picker fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "date-picker fp: run:", err)
		os.Exit(1)
	}
}
