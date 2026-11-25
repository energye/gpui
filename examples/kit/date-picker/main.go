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
// RangePicker(DIFF-001)/多面板 web 专属(DIFF-002)/时间(DIFF-003)/浮层定位(DIFF-004)/locale(DIFF-005) 挂账。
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
)

var (
	dpWin   *kit.Window
	dpLive0 bool
)

type dpFixture struct {
	ID    string
	Demo  string
	Props kit.DatePickerProps
}

func dpFixtures() []dpFixture {
	def := kit.DefaultDatePickerProps()

	f0 := def
	f0.TrackID = "dp#0"
	f0.Placeholder = "Select date"
	f0.OnOpenChange = func(o bool) { dpLive0 = o }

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

	return []dpFixture{
		{ID: "dp#0", Demo: dpBasic, Props: f0},
		{ID: "dp#1", Demo: dpFormat, Props: f1},
		{ID: "dp#2", Demo: dpDis, Props: f2},
		{ID: "dp#3", Demo: dpDisDate, Props: f3},
		{ID: "dp#4", Demo: dpSize, Props: f4},
		{ID: "dp#5", Demo: dpSize, Props: f5},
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
		out[id+"picker"] = string(kit.DatePickerPickerKind(f.Props))
		out[id+"format"] = f.Props.Format
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"has_disabled_date"] = f.Props.DisabledDate != nil
		if inst := kit.BuildDatePicker(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["dp#0.is_open"] = dpLive0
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
			"几何官方 prepareComponentToken verbatim：cellWidth=controlHeightSM×1.5=36、cellHeight=24、textHeight=40、timeCellHeight=28、panelWidth=252",
			"实例模式：触发框 paint 面 + 日历面板 6×7 网格（G4 日期引擎生成）；点击选日期",
			"未实现：RangePicker/多 picker 面板/时间选择/浮层定位(F4)/locale",
		},
		Demos: []doc.Demo{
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
