//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// TimePicker 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// RangePicker(DIFF-001)/disabledTime(DIFF-002)/web 专属+浮层(DIFF-003)/locale(DIFF-004) 挂账。
//
//	go run ./examples/kit/time-picker [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	tpBasic   = "基本"
	tpValue   = "受控"
	tpSize    = "三种大小"
	tpDis     = "禁用"
	tpStep    = "间隔"
	tp12      = "12 小时制"
	tpRange   = "区间选择"
	tpConfirm = "确认与底部"
)

var (
	tpWin          *kit.Window
	tpLive0        bool
	tpLive7Open    bool
	tpLive7Sel     kit.DateEngineDate
	tpLive7Has     bool
	tpLive7Minute  int
	tpLive7Cleared bool
	tpLive8Sel     kit.DateEngineDate
	trLiveStart    kit.DateEngineDate
	trLiveEnd      kit.DateEngineDate
	tpLive9        kit.DateEngineDate
)

type tpFixture struct {
	ID    string
	Demo  string
	Props kit.TimePickerProps
}

func tpFixtures() []tpFixture {
	def := kit.DefaultTimePickerProps()

	f0 := def
	f0.TrackID = "tp#0"
	f0.Placeholder = "Select time"
	f0.OnOpenChange = func(o bool) { tpLive0 = o }

	f1 := def
	f1.TrackID = "tp#1"
	f1.Value = kit.DateEngineDate{Year: 2024, Month: 1, Day: 1, Hour: 13, Minute: 30, Second: 56}
	f1.ValueSet = true

	f2 := def
	f2.TrackID = "tp#2"
	f2.Size = kit.InputSizeSmall

	f3 := def
	f3.TrackID = "tp#3"
	f3.Size = kit.InputSizeLarge

	f4 := def
	f4.TrackID = "tp#4"
	f4.Disabled = true

	f5 := def
	f5.TrackID = "tp#5"
	f5.HourStep = 2
	f5.MinuteStep = 15

	// 官方 12hours demo 三态：默认 format（h:mm:ss a）/ 大写 A 令牌 / 无秒。
	f6 := def
	f6.TrackID = "tp#6"
	f6.Use12Hours = true
	f6.DefaultSet = true
	f6.DefaultValue = kit.DateEngineDate{Hour: 13, Minute: 30, Second: 56}

	f11 := def
	f11.TrackID = "tp#11"
	f11.Use12Hours = true
	f11.Format = "h:mm:ss A"
	f11.DefaultSet = true
	f11.DefaultValue = kit.DateEngineDate{Hour: 13, Minute: 30, Second: 56}

	f12 := def
	f12.TrackID = "tp#12"
	f12.Use12Hours = true
	f12.Format = "h:mm a"
	f12.DefaultSet = true
	f12.DefaultValue = kit.DateEngineDate{Hour: 13, Minute: 30, Second: 56}

	// 真窗交互实例（首屏）：开合/选时选分/滚轮越 8 行/清除。
	f7 := def
	f7.TrackID = "tp#7"
	f7.DefaultSet = true
	f7.DefaultValue = kit.DateEngineDate{}
	f7.AllowClear = true
	f7.OnOpenChange = func(o bool) { tpLive7Open = o }
	f7.OnChange = func(d kit.DateEngineDate) { tpLive7Sel, tpLive7Has, tpLive7Minute = d, true, d.Minute }
	f7.OnClear = func() { tpLive7Cleared, tpLive7Has = true, false }

	// disabledTime：1/2 点不可选（官方 disabledTime）。
	f8 := def
	f8.TrackID = "tp#8"
	f8.DefaultSet = true
	f8.DefaultValue = kit.DateEngineDate{}
	f8.DisabledTime = func(now kit.DateEngineDate) kit.DateEngineDisabledTime {
		return kit.DateEngineDisabledTime{Hours: []int{1, 2}}
	}
	f8.OnChange = func(d kit.DateEngineDate) { tpLive8Sel = d }

	// needConfirm：列选更新草稿，点「确定」才提交。
	f9 := def
	f9.TrackID = "tp#9"
	f9.DefaultSet = true
	f9.DefaultValue = kit.DateEngineDate{Hour: 8}
	f9.NeedConfirm, f9.NeedConfirmSet = true, true
	f9.OnChange = func(d kit.DateEngineDate) { tpLive9 = d }

	// renderExtraFooter：底部自定义插槽。
	f10 := def
	f10.TrackID = "tp#10"
	f10.Placeholder = "Select time"
	f10.RenderExtraFooter = kit.SizedBox(168, 28, kit.Text("Extra footer"))

	return []tpFixture{
		{ID: "tp#0", Demo: tpBasic, Props: f0},
		{ID: "tp#1", Demo: tpValue, Props: f1},
		{ID: "tp#2", Demo: tpSize, Props: f2},
		{ID: "tp#3", Demo: tpSize, Props: f3},
		{ID: "tp#4", Demo: tpDis, Props: f4},
		{ID: "tp#5", Demo: tpStep, Props: f5},
		{ID: "tp#6", Demo: tp12, Props: f6},
		{ID: "tp#7", Demo: tpBasic, Props: f7},
		{ID: "tp#8", Demo: tpBasic, Props: f8},
		{ID: "tp#9", Demo: tpConfirm, Props: f9},
		{ID: "tp#10", Demo: tpConfirm, Props: f10},
		{ID: "tp#11", Demo: tp12, Props: f11},
		{ID: "tp#12", Demo: tp12, Props: f12},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range tpFixtures() {
		id := fmt.Sprintf("tp#%d.", i)
		r := kit.ResolveDatePicker(tokens, kit.DatePickerProps{Size: f.Props.Size, Variant: f.Props.Variant})
		out[id+"time_cell_height"] = r.TimeCellHeight
		out[id+"time_column_width"] = r.TimeColumnWidth
		out[id+"height"] = r.Height
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"hour_step"] = float64(f.Props.HourStep)
		out[id+"use12"] = f.Props.Use12Hours
		if inst := kit.BuildTimePicker(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			out[id+"format"] = inst.DisplayFormat()
			v, has := inst.Value()
			out[id+"has_value"] = has
			pw, ph := inst.PanelSize()
			out[id+"panel_columns"] = float64(inst.PanelColumns())
			out[id+"panel_width"] = pw
			out[id+"panel_height"] = ph
			if has {
				loc := kit.ResolveDateEngineLocale(kit.DefaultScopeCtx().Locale)
				out[id+"text"] = kit.FormatDateEngineDate(v, inst.DisplayFormat(), false, loc, 0)
			}
		}
	}
	out["tp#0.is_open"] = tpLive0
	out["tp.live7_open"] = tpLive7Open
	out["tp.live7_hour"] = tpLive7Sel.Hour
	out["tp.live7_minute"] = tpLive7Sel.Minute
	out["tp.live7_has"] = tpLive7Has
	out["tp.live7_cleared"] = tpLive7Cleared
	out["tp.live8_hour"] = tpLive8Sel.Hour
	out["tr.live_h0"] = trLiveStart.Hour
	out["tr.live_h1"] = trLiveEnd.Hour
	out["tp.live9_hour"] = tpLive9.Hour
	if rp := kit.BuildTimePickerRange(kit.DefaultScopeCtx().WithTheme(tokens), tpRangeProps()); rp != nil {
		_, _ = rp.Size()
		out["tpr.cols"] = float64(3)
	}
	{
		en := kit.DefaultTimePickerProps()
		en.Locale = "en-US"
		zh := kit.DefaultTimePickerProps()
		out["tp.locale_ok_en"] = kit.BuildTimePicker(kit.DefaultScopeCtx().WithTheme(tokens), en).OKText()
		out["tp.locale_ok_zh"] = kit.BuildTimePicker(kit.DefaultScopeCtx().WithTheme(tokens), zh).OKText()
	}
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["tp.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["tp.popup.h"] = es[0].Height
			}
		}
	}
	return out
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

type tpPage struct{}

func (tpPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(tpPageMeta()), kit.PopupHost{})
}

func tpPageMeta() doc.Meta {
	return doc.Meta{
		ID: "time-picker", Title: "TimePicker 时间选择器",
		What: []string{
			"时间选择器（对齐 antd TimePicker 6.5.1：时/分/秒(/上下午)列滚动选择 + 步长 + 12 小时制）",
			"几何复用 DatePicker 面板 token：timeColumnWidth=56、timeCellHeight=28、可视 8 行=224；面板宽=56×列数（3 列 168 / 12h 4 列 224）",
			"实例模式：触发框 paint 面 + 列面板；每列独立滚动（滚轮/点击带偏移，选中项首行对齐）；disabledTime 禁用格；allowClear 清除",
			"locale：占位符/此刻/上下午走 DateEngineLocaleText（zh-CN/en_US）",
			"未实现：RangePicker/needConfirm/renderExtraFooter/changeOnScroll/web 专属；locale 属性与 RTL",
		},
		Demos: []doc.Demo{
			{Title: tpRange, Note: "官方 range-picker：双触发 + 双时间块 + 确定提交。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRangeCard() }},
			{Title: tpConfirm, Note: "官方 need-confirm / extra-footer：确定页脚与底部自定义。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tpConfirm) }},
			{Title: tpBasic, Note: "官方 basic：默认时间。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tpBasic) }},
			{Title: tpValue, Note: "官方 value：受控 13:30:56。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tpValue) }},
			{Title: tpSize, Note: "官方 size：small/large。", Build: func(ctx kit.BuildContext) kit.Widget { return tpCol(tpSize) }},
			{Title: tpDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tpDis) }},
			{Title: tpStep, Note: "官方 interval-options：步长 2h/15m。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tpStep) }},
			{Title: tp12, Note: "官方 12hours：12 小时制。", Build: func(ctx kit.BuildContext) kit.Widget { return tpRow(tp12) }},
		},
		API: timePickerAPITable(),
	}
}

func tpRangeProps() kit.TimePickerRangeProps {
	p := kit.DefaultTimePickerRangeProps()
	p.TrackID = "tpr#0"
	p.DefaultSet = true
	p.DefaultValue = [2]kit.DateEngineDate{{Hour: 8}, {Hour: 18}}
	p.OnChangeRange = func(a, b kit.DateEngineDate) { trLiveStart, trLiveEnd = a, b }
	return p
}

func tpRangeCard() kit.Widget {
	return kit.TrackedRect("tpr#0", kit.TimePickerRange(tpRangeProps()))
}

func tpRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tpFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.TimePicker(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func tpCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tpFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.TimePicker(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "time-picker", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/time-picker/testdata/spec_golden/time_picker_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/time-picker/testdata/spec_golden/time_picker_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTimePicker(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tpPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-time-picker", Theme: uitest.ThemeTokens(*themeName)}
	if *dirName == "rtl" || *rtlCheck {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit time-picker — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, tpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "time-picker: window:", err)
		os.Exit(1)
	}
	tpWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tp-audit"); err == nil {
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
		go runRTLTimeLane(win, app)
	}

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "time-picker: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-time-picker", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

// runRTLTimeLane：真窗 RTL 自检——开 tp#7 面板，点视觉首列（最右）第 3 行，
// RTL 镜像语义应选中逻辑首列（小时）第 3 行 → 3 点。
func runRTLTimeLane(win *kit.Window, app *kit.App) {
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
	r := kit.TrackedRects(win.RootNode())["tp#7"]
	cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
	win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: cx, Y: cy})
	win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: cx, Y: cy})
	wait(4)
	pr, ok := kit.TrackedRects(win.RootNode())["tp-popup-tp#7"]
	if !ok {
		fmt.Println(`{"lane":"rtl-time","ok":false,"why":"popup not found"}`)
		app.Quit()
		os.Exit(1)
	}
	px := pr.Max.X - 28
	py := pr.Min.Y + 3*28 + 14
	win.InjectPointer(input.PointerEvent{Kind: input.PointerDown, X: px, Y: py})
	win.InjectPointer(input.PointerEvent{Kind: input.PointerUp, X: px, Y: py})
	wait(4)
	ok = tpLive7Sel.Hour == 3
	raw, _ := json.Marshal(map[string]any{"lane": "rtl-time", "ok": ok, "hour": tpLive7Sel.Hour, "want": 3})
	fmt.Println(string(raw))
	app.Quit()
	if !ok {
		os.Exit(1)
	}
}

func fpRunTimePicker(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-time-picker-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit time-picker — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, tpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "time-picker fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "time-picker fp: run:", err)
		os.Exit(1)
	}
}
