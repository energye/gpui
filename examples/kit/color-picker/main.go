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
	cpBasic   = "基本使用"
	cpPreset  = "预设颜色"
	cpDis     = "禁用"
	cpNoAlpha = "禁用透明度"
	cpText    = "显示文本"
	cpFormat  = "色值格式"
	cpGrad    = "渐变"
	cpClear   = "清除颜色"
)

var (
	cpWin   *kit.Window
	cpLive0 bool
	// 渐变编辑 live 面：OnChangeGradient / OnOpenChange 回写（audit facts 读）。
	cpLive6Open      bool
	cpLive0Hex       string
	cpLive0RGB       string
	cpLive6Cleared   bool
	cpLive6Complete  int
	cpLive11Complete int
	cpLive0Format    string
	cpLive6Stops     = gradStopsAB()
	cpLive7Stops     = gradStopsAB()
	cpLive8Stops     = gradStopsABC()
	cpLive9Stops     = gradStopsAB()
	cpLive10Cleared  bool
)

func gradStopsAB() []kit.ColorModelStop {
	a, _ := kit.ParseColorModelColor("rgb(16, 142, 233)")
	b, _ := kit.ParseColorModelColor("rgb(135, 208, 104)")
	return []kit.ColorModelStop{{Color: a, Percent: 0}, {Color: b, Percent: 100}}
}

func gradStopsABC() []kit.ColorModelStop {
	s := gradStopsAB()
	mid, _ := kit.ParseColorModelColor("rgb(128, 128, 128)")
	return []kit.ColorModelStop{s[0], {Color: mid, Percent: 50}, s[1]}
}

func gradientStopsCSS(stops []kit.ColorModelStop) string {
	return kit.GradientColorModelCSS(stops)
}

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
	f0.OnChange = func(c kit.ColorModelColor) {
		cpLive0Hex = kit.ColorPickerFormatString(c, kit.ColorPickerHex)
		cpLive0RGB = c.ToRgbString()
	}
	f0.OnFormatChange = func(f kit.ColorPickerFormat) { cpLive0Format = string(f) }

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

	// 渐变（官方 line-gradient）：showText + allowClear，面板含 stop 编辑条。
	f6 := def
	f6.TrackID = "cp#6"
	f6.Gradient = true
	f6.GradientStops = gradStopsAB()
	f6.ShowText = true
	f6.AllowClear = true
	f6.ModeOptions = []string{kit.ColorPickerModeSingle, kit.ColorPickerModeGradient}
	f6.OnOpenChange = func(o bool) { cpLive6Open = o }
	f6.OnClear = func() { cpLive6Cleared = true }
	f6.OnChangeComplete = func(v kit.ColorModelValue) { cpLive6Complete++ }
	f6.OnChangeGradient = func(s []kit.ColorModelStop) {
		cpLive6Stops = append([]kit.ColorModelStop(nil), s...)
	}

	f7 := def
	f7.TrackID = "cp#7"
	f7.Gradient = true
	f7.GradientStops = gradStopsAB()
	f7.OnChangeGradient = func(s []kit.ColorModelStop) {
		cpLive7Stops = append([]kit.ColorModelStop(nil), s...)
	}

	f8 := def
	f8.TrackID = "cp#8"
	f8.Gradient = true
	f8.GradientStops = gradStopsABC()
	f8.OnChangeGradient = func(s []kit.ColorModelStop) {
		cpLive8Stops = append([]kit.ColorModelStop(nil), s...)
	}

	// 渐变预设（官方 presets-line-gradient）：面板底部一排渐变条。
	f9 := def
	f9.TrackID = "cp#9"
	f9.Gradient = true
	f9.GradientStops = gradStopsAB()
	blue2, _ := kit.ParseColorModelColor("rgb(56, 54, 221)")
	purple, _ := kit.ParseColorModelColor("rgb(34, 73, 254)")
	pink, _ := kit.ParseColorModelColor("rgb(199, 74, 168)")
	f9.GradientPresets = [][]kit.ColorModelStop{
		{{Color: blue2, Percent: 0}, {Color: purple, Percent: 100}},
		{{Color: purple, Percent: 0}, {Color: pink, Percent: 100}},
	}
	f9.OnChangeGradient = func(s []kit.ColorModelStop) {
		cpLive9Stops = append([]kit.ColorModelStop(nil), s...)
	}

	// 清除（官方 allowClear）：固定触发框宽 120，清除图标命中区在各主题一致。
	f10 := def
	f10.TrackID = "cp#10"
	f10.Width = 120
	f10.ShowText = true
	f10.AllowClear = true
	f10.DefaultValue = kit.NewColorModelColorRGB(22, 119, 255)
	f10.DefaultSet = true
	f10.OnClear = func() { cpLive10Cleared = true }

	// onChangeComplete 专用夹具（避免其他用例累计干扰计数）。
	f11 := def
	f11.TrackID = "cp#11"
	f11.Gradient = true
	f11.GradientStops = gradStopsAB()
	f11.OnChangeComplete = func(v kit.ColorModelValue) { cpLive11Complete++ }

	return []cpFixture{
		{ID: "cp#0", Demo: cpBasic, Props: f0},
		{ID: "cp#1", Demo: cpPreset, Props: f1},
		{ID: "cp#2", Demo: cpDis, Props: f2},
		{ID: "cp#3", Demo: cpNoAlpha, Props: f3},
		{ID: "cp#4", Demo: cpText, Props: f4},
		{ID: "cp#5", Demo: cpFormat, Props: f5},
		{ID: "cp#6", Demo: cpGrad, Props: f6},
		{ID: "cp#7", Demo: cpGrad, Props: f7},
		{ID: "cp#8", Demo: cpGrad, Props: f8},
		{ID: "cp#9", Demo: cpGrad, Props: f9},
		{ID: "cp#10", Demo: cpClear, Props: f10},
		{ID: "cp#11", Demo: cpGrad, Props: f11},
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
		out[id+"gradient"] = f.Props.Gradient
		out[id+"gradient_presets"] = float64(len(f.Props.GradientPresets))
		out[id+"stop_count"] = float64(len(f.Props.GradientStops))
		out[id+"stops_css"] = gradientStopsCSS(f.Props.GradientStops)
		if inst := kit.BuildColorPicker(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			_, has := inst.Value()
			out[id+"has_value"] = has
			out[id+"panel_h"] = inst.PanelHeight()
		}
	}
	out["cp#0.is_open"] = cpLive0
	out["cp#6.is_open"] = cpLive6Open
	out["cp#6.live_cleared"] = cpLive6Cleared
	out["cp#6.live_complete_count"] = float64(cpLive6Complete)
	out["cp#11.live_complete_count"] = float64(cpLive11Complete)
	out["cp#10.live_cleared"] = cpLive10Cleared
	out["cp#0.live_hex"] = cpLive0Hex
	out["cp#0.live_rgb"] = cpLive0RGB
	fmtv := cpLive0Format
	if fmtv == "" {
		fmtv = "hex"
	}
	out["cp#0.live_format"] = fmtv
	for i, stops := range [][]kit.ColorModelStop{cpLive6Stops, cpLive7Stops, cpLive8Stops, cpLive9Stops} {
		id := fmt.Sprintf("cp#%d.", i+6)
		out[id+"live_stop_count"] = float64(len(stops))
		out[id+"live_stops_css"] = gradientStopsCSS(stops)
	}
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
			"实例模式：触发框色块 + 颜色面板（饱和度方块 + 色相/透明度滑块 + 颜色文本输入 + 预设）；渐变模式顶部为 stop 编辑条（点条插入/拖手柄改位/拖出删除，官方 REMOVE_DIST=130）",
			"面板操作栏：mode 数组时 Segmented 切换单色/渐变色 + 清除；输入区 HEX/RGB/HSB（点击格式循环）+ alpha，键入 Enter 提交",
			"未实现：取色器（浏览器 EyeDropper）/Color 方法表/web 专属/RTL/onChangeComplete",
		},
		Demos: []doc.Demo{
			{Title: cpBasic, Note: "官方 base：默认颜色。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpBasic) }},
			{Title: cpPreset, Note: "官方 presets：预设色块。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpPreset) }},
			{Title: cpDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpDis) }},
			{Title: cpNoAlpha, Note: "官方 disabled-alpha：无透明度。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpNoAlpha) }},
			{Title: cpText, Note: "官方 text-render：显示文本。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpText) }},
			{Title: cpFormat, Note: "官方 format：rgb 格式。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpFormat) }},
			{Title: cpGrad, Note: "官方 line-gradient/presets-line-gradient：渐变值 + stop 编辑条（点条新增 / 拖动手柄改位 / 拖出 130px 删除）+ 渐变预设。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpGrad) }},
			{Title: cpClear, Note: "官方 allowClear：点触发框右端清除图标清空值（不开面板）。", Build: func(ctx kit.BuildContext) kit.Widget { return cpRow(cpClear) }},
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
	dirName := flag.String("dir", "", "direction lane: rtl")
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
	if *dirName == "rtl" {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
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
