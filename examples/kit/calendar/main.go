//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Calendar 示例窗：doc 标准窗 + 8 官方展示卡 + 审计接线。
// lunar 由业务 cellRender 注入（kit 不内置农历）；component-token/style-class/_semantic 归 P1/工具（不入窗）。
//
//	go run ./examples/kit/calendar [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	calBasic    = "基本"
	calNotice   = "通知事项日历"
	calEvent    = "跨日期事件"
	calCard     = "卡片模式"
	calSelect   = "选择功能"
	calLunar    = "农历日历"
	calWeek     = "周数"
	calCustomHd = "自定义头部"
	calDisabled = "禁用"
	calKeyboard = "键盘导航"
)

var calCtl = map[string]*kit.CalendarController{}

func calDate(y, m, d int) kit.DateEngineDate {
	return kit.DateEngineDate{Year: y, Month: m, Day: d}
}

// calProps returns base Calendar props for one demo id.
func calProps(id string) kit.CalendarProps {
	p := kit.DefaultCalendarProps()
	p.TrackID = "cal-" + id
	p.LocaleName = "zh_CN"
	c := &kit.CalendarController{}
	calCtl[id] = c
	p.Controller = c
	return p
}

// calBase returns a fullscreen calendar defaulting to 2019-11（避开 real today，指纹确定性）.
func calBase(id string, width float64) kit.CalendarProps {
	p := calProps(id)
	p.Width = width
	p.DefaultValue = calDate(2019, 11, 4)
	p.DefaultSet = true
	return p
}

type calDemoDef struct {
	ID, Title, Note string
	Build           func(ctx kit.BuildContext) kit.Widget
}

func calDemos() []calDemoDef {
	return []calDemoDef{
		{ID: "basic", Title: calBasic, Note: "官方 basic：全屏月视图，选中 2019-11-04。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("basic", 620)
			return kit.TrackedRect("cal-basic", kit.Calendar(p))
		}},
		{ID: "keyboard", Title: calKeyboard, Note: "键盘导航：方向键移动焦点格，Enter/Space 选中。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("keyboard", 620)
			p.DefaultValue = calDate(2019, 11, 15)
			return kit.TrackedRect("cal-keyboard", kit.Calendar(p))
		}},
		{ID: "notice-calendar", Title: calNotice, Note: "官方 notice-calendar：cellRender 在指定日追加事项。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("notice-calendar", 620)
			seed := ctx.Theme()
			events := map[int][]string{
				4:  {"Meeting"},
				6:  {"Review"},
				8:  {"Release"},
				11: {"Demo"},
				15: {"Party"},
			}
			p.CellRender = func(d kit.DateEngineDate, info kit.CalendarCellInfo) kit.Widget {
				if d.Year != 2019 || d.Month != 11 {
					return nil
				}
				var lines []kit.Widget
				for _, t := range events[d.Day] {
					lines = append(lines, kit.Text("· "+t, kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorPrimary)))
				}
				return kit.ColumnMin(lines...)
			}
			return kit.TrackedRect("cal-notice-calendar", kit.Calendar(p))
		}},
		{ID: "event-range", Title: calEvent, Note: "官方 event-range：连续事件跨 11-04..11-08。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("event-range", 620)
			seed := ctx.Theme()
			p.CellRender = func(d kit.DateEngineDate, info kit.CalendarCellInfo) kit.Widget {
				if d.Year == 2019 && d.Month == 11 && d.Day >= 4 && d.Day <= 8 {
					return kit.Text("活动", kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorWarning))
				}
				return nil
			}
			return kit.TrackedRect("cal-event-range", kit.Calendar(p))
		}},
		{ID: "card", Title: calCard, Note: "官方 card：fullscreen=false 卡片几何（圆角 LG/迷你格）；闰年 2020-02。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calProps("card")
			p.Width = 300
			p.Fullscreen = false
			p.FullscreenSet = true
			p.DefaultValue = calDate(2020, 2, 15)
			p.DefaultSet = true
			return kit.TrackedRect("cal-card", kit.Calendar(p))
		}},
		{ID: "select", Title: calSelect, Note: "官方 select：onSelect 反馈选择来源。", Build: func(ctx kit.BuildContext) kit.Widget {
			return kit.TrackedRect("cal-select", calSelectDemo{})
		}},
		{ID: "lunar", Title: calLunar, Note: "官方 lunar：农历由业务 cellRender 注入（kit 不内置）。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("lunar", 620)
			seed := ctx.Theme()
			p.CellRender = func(d kit.DateEngineDate, info kit.CalendarCellInfo) kit.Widget {
				if d.Year != 2019 || d.Month != 11 {
					return nil
				}
				// 演示钩子：农历文案由业务算法注入，此处用占位副文。
				return kit.Text("农历"+calLunarTag(d.Day), kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorTextSecondary))
			}
			return kit.TrackedRect("cal-lunar", kit.Calendar(p))
		}},
		{ID: "week", Title: calWeek, Note: "官方 week：showWeek=true 左侧 ISO 周数列。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("week", 620)
			p.ShowWeek = true
			return kit.TrackedRect("cal-week", kit.Calendar(p))
		}},
		{ID: "customize-header", Title: calCustomHd, Note: "官方 customize-header：headerRender 用自定义静态头部替换默认年/月选择。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := calBase("customize-header", 620)
			p.HeaderRender = func(cfg kit.CalendarHeaderConfig) kit.Widget {
				seed := ctx.Theme()
				mode := "月"
				if cfg.Type == kit.CalendarModeYear {
					mode = "年"
				}
				return kit.Padding(kit.EdgeInsetsSymmetric(12, 10), kit.RowSpacing(12,
					kit.Text(fmt.Sprintf("自定义头部 · %d 年 %d 月", cfg.Value.Year, cfg.Value.Month),
						kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorText), kit.TextWeight(600)),
					kit.Text("模式："+mode, kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorTextSecondary)),
				))
			}
			return kit.TrackedRect("cal-customize-header", kit.Calendar(p))
		}},
		{ID: "disabled", Title: calDisabled, Note: "禁用：disabledDate 禁选 11-15 + 整表 Disabled（无 hover/选中反馈）。", Build: func(ctx kit.BuildContext) kit.Widget {
			pd := calProps("disabled")
			pd.Width = 520
			pd.DefaultValue = calDate(2019, 11, 4)
			pd.DefaultSet = true
			pd.DisabledDate = func(d kit.DateEngineDate) bool {
				return d.Year == 2019 && d.Month == 11 && d.Day == 15
			}
			pa := calProps("disabled-all")
			pa.Width = 520
			pa.DefaultValue = calDate(2019, 11, 4)
			pa.DefaultSet = true
			pa.Disabled = true
			return kit.TrackedRect("cal-disabled-card", kit.ColumnSpacing(16, kit.Calendar(pd), kit.Calendar(pa)))
		}},
	}
}

// calLunarTag 生成演示用副文（非真实农历；真实算法由业务注入）。
func calLunarTag(day int) string {
	tags := []string{"初一", "初二", "初三", "初四", "初五", "初六", "初七", "初八", "初九", "初十"}
	return tags[(day-1)%len(tags)]
}

// select Demo：把 onSelect 结果展示出来（示例层状态，不实现组件行为）。
type calSelectDemo struct{}

func (calSelectDemo) CreateState() kit.State { return &calSelectDemoState{} }

type calSelectDemoState struct {
	kit.StateBase
	last, source string
}

func (s *calSelectDemoState) Build(ctx kit.BuildContext) kit.Widget {
	p := calProps("select")
	p.Width = 620
	p.DefaultValue = calDate(2019, 11, 4)
	p.DefaultSet = true
	p.OnSelect = func(d kit.DateEngineDate, info kit.CalendarSelectInfo) {
		s.last = fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
		s.source = info.Source
		s.SetState(func() {})
	}
	shown := "未选择"
	if s.last != "" {
		shown = s.last + "（source=" + s.source + "）"
	}
	seed := ctx.Theme()
	return kit.ColumnSpacing(8,
		kit.Text("最近选择："+shown, kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorText)),
		kit.Calendar(p))
}

func boolToI(b bool) int {
	if b {
		return 1
	}
	return 0
}

func namespacedFacts() map[string]any {
	out := map[string]any{}
	for id, c := range calCtl {
		out["cal."+id+".selday"] = c.SelectedDay()
		out["cal."+id+".focusedday"] = c.FocusedDay()
		out["cal."+id+".panelyear"] = c.PanelYear()
		out["cal."+id+".panelmonth"] = c.PanelMonth()
		out["cal."+id+".selcount"] = c.SelectCount()
		out["cal."+id+".chgcount"] = c.ChangeCount()
		out["cal."+id+".pchange"] = c.PanelChangeCount()
		mode := 0
		if c.Mode() == kit.CalendarModeYear {
			mode = 1
		}
		out["cal."+id+".mode"] = mode
		out["cal."+id+".weekstart"] = c.WeekStart()
		out["cal."+id+".full"] = boolToI(c.Fullscreen())
		out["cal."+id+".showweek"] = boolToI(c.ShowWeekArg())
		out["cal."+id+".daysinview"] = c.DaysInView()
		out["cal."+id+".disabled15"] = boolToI(c.DayDisabled(2019, 11, 15))
		for k, v := range c.Geo() {
			out["cal."+id+"."+k] = v
		}
	}
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts() }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts() }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type calPage struct{}

func (calPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(calPageMeta(ctx)) }

func calPageMeta(ctx kit.BuildContext) doc.Meta {
	var cards []doc.Demo
	for _, d := range calDemos() {
		dd := d
		cards = append(cards, doc.Demo{Title: dd.Title, Note: dd.Note, Build: func(ctx kit.BuildContext) kit.Widget { return dd.Build(ctx) }})
	}
	return doc.Meta{
		ID: "calendar", Title: "Calendar 日历",
		What: []string{
			"日历（对齐 antd Calendar 6.5.1：全屏月视图 + 月/年面板 + value/defaultValue 受控 + 选择/面板变化回调 + cellRender/headerRender + showWeek 周数列）",
			"几何官方 prepareComponentToken verbatim（yearControlWidth=80/monthControlWidth=70/miniContentHeight=256；dateValueHeight=controlHeightSM、weekHeight=0.75×controlHeightSM、dateContentHeight=(fontHeightSM+marginXS)×3+lineWidth×2）",
			"网格与 ISO 周编号复用 G4 日期引擎（MonthDateEngineMatrix/WeekNumber）；头部 Select/Segmented 近似官方 Select/Radio.Group",
			"农历由业务 cellRender 注入（kit 不内置）；未实现：classNames/styles(C11)/component-token(F6)/style-class(C11)/_semantic(工具)",
		},
		Demos: cards,
		API:   calendarAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "calendar", "spec.json")
	if *fpMode != "" {
		fpPath := "examples/kit/calendar/testdata/spec_golden/calendar_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/calendar/testdata/spec_golden/calendar_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCalendar(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(calPage{}, uitest.ThemeTokens(*themeName), windowW, 16000)
			}, specPath, *themeName, os.Stdout))
	}
	cfg := kit.AppConfig{Name: "kit-calendar", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit calendar — 8 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, calPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "calendar: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cal-audit"); err == nil {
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
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "calendar: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-calendar", "ok": true, "demos": len(calDemos()), "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCalendar(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-calendar-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit calendar — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, calPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "calendar fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "calendar fp: run:", err)
		os.Exit(1)
	}
}
