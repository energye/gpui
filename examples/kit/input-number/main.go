//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// InputNumber 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// Form.Item(DIFF-001)/addon(DIFF-002)/classNames(DIFF-003)/changeOnBlur(DIFF-004)/
// 键盘滚轮(DIFF-005)/formatter 函数(DIFF-006)/stringMode(DIFF-007)/spinner(DIFF-008) 挂账。
//
//	go run ./examples/kit/input-number [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	inmBasic = "基本"
	inmCtrl  = "步进器"
	inmSize  = "三种大小"
	inmPrec  = "精度"
	inmRange = "范围"
	inmDis   = "禁用"
)

var (
	inmWin     *kit.Window
	inmChangeN int
	inmLive1   float64 = 10 // inm#1 活值（步进器点击改写）
)

type inmFixture struct {
	ID    string
	Demo  string
	Props kit.InputNumberProps
}

func inmFixtures() []inmFixture {
	def := kit.DefaultInputNumberProps()

	f0 := def
	f0.TrackID = "inm#0"
	f0.OnChange = func(float64) { inmChangeN++ }

	f1 := def
	f1.TrackID = "inm#1"
	f1.DefaultValue = 10
	f1.OnChange = func(v float64) { inmChangeN++; inmLive1 = v }

	f2 := def
	f2.TrackID = "inm#2"
	f2.Size = kit.InputSizeSmall

	f3 := def
	f3.TrackID = "inm#3"
	f3.Size = kit.InputSizeLarge

	f4 := def
	f4.TrackID = "inm#4"
	f4.Precision = 2
	f4.PrecisionSet = true

	f5 := def
	f5.TrackID = "inm#5"
	f5.Min = 0
	f5.MinSet = true
	f5.Max = 100
	f5.MaxSet = true

	f6 := def
	f6.TrackID = "inm#6"
	f6.Disabled = true

	return []inmFixture{
		{ID: "inm#0", Demo: inmBasic, Props: f0},
		{ID: "inm#1", Demo: inmCtrl, Props: f1},
		{ID: "inm#2", Demo: inmSize, Props: f2},
		{ID: "inm#3", Demo: inmSize, Props: f3},
		{ID: "inm#4", Demo: inmPrec, Props: f4},
		{ID: "inm#5", Demo: inmRange, Props: f5},
		{ID: "inm#6", Demo: inmDis, Props: f6},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range inmFixtures() {
		id := fmt.Sprintf("inm#%d.", i)
		r := kit.ResolveInputNumber(tokens, f.Props)
		out[id+"control_width"] = r.ControlWidth
		out[id+"handle_width"] = r.HandleWidth
		out[id+"handle_font"] = r.HandleFont
		out[id+"height"] = r.Height
		out[id+"handle_bg"] = kit.ColorRGBA(r.HandleBg)
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"precision"] = float64(f.Props.Precision)
		out[id+"min"] = f.Props.Min
		out[id+"max"] = f.Props.Max
		// 活值（步进器点击改写）。
		if inst := kit.BuildInputNumber(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"value"] = inst.Value()
		}
	}
	out["inm#1.value"] = inmLive1
	out["inm.change_count"] = float64(inmChangeN)
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type inmPage struct{}

func (inmPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(inmPageMeta()) }

func inmPageMeta() doc.Meta {
	return doc.Meta{
		ID: "input-number", Title: "InputNumber 数字输入框",
		What: []string{
			"数字输入框（对齐 antd InputNumber 6.5.1：step/min/max/precision/controls/formatter）",
			"几何官方 prepareComponentToken verbatim：controlWidth=90、handleWidth=controlHeightSM-lineWidth×2=22、handleFontSize=fontSize/2=7、handleBg=colorBgContainer、handleHoverColor=colorPrimary",
			"实例模式：外壳 paint 面 + 内嵌编辑内核 + 右侧上下步进器（点击 stepBy 钳制 [min,max]+precision）",
			"未实现：Form.Item(F5)/addon(deprecated)/changeOnBlur/键盘滚轮/formatter 函数/stringMode/spinner",
		},
		Demos: []doc.Demo{
			{Title: inmBasic, Note: "官方 basic：默认数字框。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmBasic) }},
			{Title: inmCtrl, Note: "官方 controls：步进器加减。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmCtrl) }},
			{Title: inmSize, Note: "官方 size：small/large。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmSize) }},
			{Title: inmPrec, Note: "官方 precision：精度 2。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmPrec) }},
			{Title: inmRange, Note: "官方 out-of-range：min 0/max 100。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmRange) }},
			{Title: inmDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmDis) }},
		},
		API: inputNumberAPITable(),
	}
}

func inmRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inmFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.InputNumber(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func inmCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inmFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.InputNumber(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "input-number", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/input-number/testdata/spec_golden/input_number_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/input-number/testdata/spec_golden/input_number_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunInputNumber(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(inmPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-input-number", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input-number — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, inmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input-number: window:", err)
		os.Exit(1)
	}
	inmWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-inm-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "input-number: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-input-number", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunInputNumber(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-input-number-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input-number — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, inmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input-number fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "input-number fp: run:", err)
		os.Exit(1)
	}
}
