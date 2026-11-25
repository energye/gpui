//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// ColorPicker 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 取色器/渐变(DIFF-001)/Color 方法(DIFF-002)/web 专属+浮层(DIFF-003)/locale(DIFF-004) 挂账。
//
//	go run ./examples/kit/color-picker [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	cpBasic  = "基本使用"
	cpPreset = "预设颜色"
	cpDis    = "禁用"
	cpNoAlpha = "禁用透明度"
	cpText   = "显示文本"
	cpFormat = "色值格式"
)

var (
	cpWin   *kit.Window
	cpLive0 bool
)

type cpFixture struct {
	ID    string
	Demo  string
	Props kit.ColorPickerProps
}

func cpFixtures() []cpFixture {
	def := kit.DefaultColorPickerProps()

	f0 := def
	f0.TrackID = "cp#0"
	f0.DefaultValue = kit.NewColorModelColorRGB(22, 119, 255)
	f0.DefaultSet = true
	f0.OnOpenChange = func(o bool) { cpLive0 = o }

	f1 := def
	f1.TrackID = "cp#1"
	f1.Presets = []kit.ColorModelColor{
		kit.NewColorModelColorRGB(255, 0, 0),
		kit.NewColorModelColorRGB(0, 255, 0),
		kit.NewColorModelColorRGB(0, 0, 255),
	}

	f2 := def
	f2.TrackID = "cp#2"
	f2.Disabled = true

	f3 := def
	f3.TrackID = "cp#3"
	f3.DisabledAlpha = true

	f4 := def
	f4.TrackID = "cp#4"
	f4.ShowText = true

	f5 := def
	f5.TrackID = "cp#5"
	f5.Format = kit.ColorPickerRgb

	return []cpFixture{
		{ID: "cp#0", Demo: cpBasic, Props: f0},
		{ID: "cp#1", Demo: cpPreset, Props: f1},
		{ID: "cp#2", Demo: cpDis, Props: f2},
		{ID: "cp#3", Demo: cpNoAlpha, Props: f3},
		{ID: "cp#4", Demo: cpText, Props: f4},
		{ID: "cp#5", Demo: cpFormat, Props: f5},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range cpFixtures() {
		id := fmt.Sprintf("cp#%d.", i)
		r := kit.ResolveColorPicker(tokens, f.Props)
		out[id+"panel_width"] = r.PanelWidth
		out[id+"handler_size"] = r.HandlerSize
		out[id+"handler_size_sm"] = r.HandlerSizeSM
		out[id+"preset_color_size"] = r.PresetColorSize
		out[id+"slider_height"] = r.SliderHeight
		out[id+"preview_size"] = r.PreviewSize
		out[id+"disabled"] = f.Props.Disabled
		out[id+"disabled_alpha"] = f.Props.DisabledAlpha
		out[id+"show_text"] = f.Props.ShowText
		out[id+"format"] = string(f.Props.Format)
		out[id+"preset_count"] = float64(len(f.Props.Presets))
		if inst := kit.BuildColorPicker(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["cp#0.is_open"] = cpLive0
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["cp.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["cp.popup.h"] = es[0].Height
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

type cpPage struct{}

func (cpPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(cpPageMeta()), kit.PopupHost{})
}

func cpPageMeta() doc.Meta {
	return doc.Meta{
		ID: "color-picker", Title: "ColorPicker 颜色选择器",
		What: []string{
			"颜色选择器（对齐 antd ColorPicker 6.5.1：饱和度-亮度方块 + 色相/透明度滑块 + 预设色块）",
			"几何官方 mergeToken verbatim：colorPickerWidth=234、handlerSize=16、presetColorSize=24、sliderHeight=8、previewSize=28",
			"实例模式：触发框色块 + 颜色面板（饱和度方块点击取色）；颜色计算复用 G5 ColorModelColor",
			"未实现：取色器/渐变/Color 方法/web 专属/locale",
		},
		Demos: []doc.Demo{
			{Title: cpBasic, Note: "官方 base：默认颜色。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpBasic) }},
			{Title: cpPreset, Note: "官方 presets：预设色块。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpPreset) }},
			{Title: cpDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpDis) }},
			{Title: cpNoAlpha, Note: "官方 disabled-alpha：无透明度。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpNoAlpha) }},
			{Title: cpText, Note: "官方 text-render：显示文本。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpText) }},
			{Title: cpFormat, Note: "官方 format：rgb 格式。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpFormat) }},
		},
		API: colorPickerAPITable(),
	}
}

func cpRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range cpFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.ColorPicker(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "color-picker", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/color-picker/testdata/spec_golden/color_picker_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/color-picker/testdata/spec_golden/color_picker_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunColorPicker(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(cpPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-color-picker", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit color-picker — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, cpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "color-picker: window:", err)
		os.Exit(1)
	}
	cpWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cp-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "color-picker: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-color-picker", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunColorPicker(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-color-picker-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit color-picker — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, cpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "color-picker fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "color-picker fp: run:", err)
		os.Exit(1)
	}
}
