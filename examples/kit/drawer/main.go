//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Drawer 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// resizable + 多级 push（DIFF-001 已清）；web 专属(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/drawer [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"math"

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

// contentW is the doc page content width (window − 2×24 padding): the demo
// canvas uses it as the drawer viewport so the right drawer sits flush.
const contentW = windowW - 48

const (
	dwBasic  = "基础抽屉"
	dwSize   = "自定义尺寸"
	dwMulti  = "多级抽屉"
	dwResize = "可调整大小"
)

const dwBody = "Some contents...\nSome contents...\nSome contents..."

var (
	dwCloseCount int
	// resizable / multi-level audit evidence (package vars updated by the
	// mounted instance; facts rebuild fixtures, so live state rides here).
	dwResizeCount      int
	dwResizeStartCount int
	dwResizeEndCount   int
	dwResizeSize       float64
	dwChildCloseCount  int
)

type dwFixture struct {
	ID    string
	Demo  string
	Props kit.DrawerProps
}

func dwFixtures() []dwFixture {
	def := kit.DefaultDrawerProps()
	def.ViewportW = contentW

	f0 := def
	f0.TrackID = "dw#0"
	f0.Open = true
	f0.OpenSet = true
	f0.Title = "Basic Drawer"
	f0.Content = dwBody
	f0.OnClose = func() { dwCloseCount++ }

	f1 := def
	f1.TrackID = "dw#1"
	f1.Open = true
	f1.OpenSet = true
	f1.Title = "Drawer 736px"
	f1.Content = dwBody
	f1.Size = 736
	f1.SizeSet = true
	f1.OnClose = func() { dwCloseCount++ }

	f2 := def
	f2.TrackID = "dw#2"
	f2.Open = true
	f2.OpenSet = true
	f2.Title = "Resizable Drawer"
	f2.Content = "Drag the edge to resize the drawer"
	f2.Resizable = true
	f2.MaxSize = 600
	f2.Keyboard = false
	f2.KeyboardSet = true
	f2.OnResizeStart = func() { dwResizeStartCount++ }
	f2.OnResize = func(size float64) {
		dwResizeCount++
		dwResizeSize = math.Round(size*100) / 100
	}
	f2.OnResizeEnd = func() { dwResizeEndCount++ }

	// 多级：parent 520 被 child 320 推开 180（官方 push 默认距离）。
	f3 := def
	f3.TrackID = "dw#3"
	f3.Open = true
	f3.OpenSet = true
	f3.Title = "Multi-level drawer"
	f3.Content = "Two-level drawer opens above"
	f3.Size = 520
	f3.SizeSet = true
	f3.Closable = false
	f3.Keyboard = false
	f3.KeyboardSet = true
	f3.Push = true

	f4 := def
	f4.TrackID = "dw#4"
	f4.Open = true
	f4.OpenSet = true
	f4.Title = "Two-level Drawer"
	f4.Content = "This is two-level drawer"
	f4.Size = 320
	f4.SizeSet = true
	f4.Closable = false
	f4.Keyboard = false
	f4.KeyboardSet = true
	f4.OnClose = func() { dwChildCloseCount++ }

	return []dwFixture{
		{ID: "dw#0", Demo: dwBasic, Props: f0},
		{ID: "dw#1", Demo: dwSize, Props: f1},
		{ID: "dw#2", Demo: dwResize, Props: f2},
		{ID: "dw#3", Demo: dwMulti, Props: f3},
		{ID: "dw#4", Demo: dwMulti, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ch := kit.ResolveDrawerChrome(tokens)
	for i, f := range dwFixtures() {
		id := fmt.Sprintf("dw#%d.", i)
		inst := kit.BuildDrawer(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		lay := inst.Layout()
		panel := lay.Panel
		size := kit.DrawerSize(f.Props)
		if f.ID == "dw#2" && dwResizeSize > 0 {
			size = dwResizeSize
		}
		out[id+"size"] = size
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"mask"] = f.Props.Mask
		out[id+"is_open"] = inst.IsOpen()
		out[id+"panel_x"] = panel.Min.X
		out[id+"panel_y"] = panel.Min.Y
		out[id+"panel_w"] = panel.Max.X - panel.Min.X
		out[id+"panel_h"] = panel.Max.Y - panel.Min.Y
		out[id+"push"] = f.Props.Push
		out[id+"dragger_w"] = lay.Dragger.Max.X - lay.Dragger.Min.X
		out[id+"dragger_h"] = lay.Dragger.Max.Y - lay.Dragger.Min.Y
		out[id+"header_h"] = lay.Header.Max.Y - lay.Header.Min.Y
		out[id+"pad_block"] = ch.PadBlock
		out[id+"pad_inline"] = ch.PadInline
		out[id+"title_font"] = ch.FontSize
		out[id+"title_line"] = ch.LineHeight
		out[id+"close_size"] = ch.CloseSize
		out[id+"title_x"] = lay.Title.Min.X
		out[id+"body_pad"] = ch.BodyPad
		out[id+"lines"] = float64(len(strings.Split(f.Props.Content, "\n")))
	}
	out["dw.close_count"] = float64(dwCloseCount)
	out["dw.resize_count"] = float64(dwResizeCount)
	out["dw.resize_start"] = float64(dwResizeStartCount)
	out["dw.resize_end"] = float64(dwResizeEndCount)
	out["dw.resized_size"] = dwResizeSize
	out["dw.child_close_count"] = float64(dwChildCloseCount)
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

type dwPage struct{}

func (dwPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(dwPageMeta()) }

func dwPageMeta() doc.Meta {
	return doc.Meta{
		ID: "drawer", Title: "Drawer 抽屉",
		What: []string{
			"抽屉（对齐 antd Drawer 6.5.1：遮罩 + 侧边面板 right/left/top/bottom + header/body/footer）",
			"几何官方 style verbatim：默认 378、header padding 16/24 + 下边线 1（高 57）、关闭按钮 fontSizeLG+paddingXS=24、body padding 24、footer padding 8/16",
			"面板贴视口边缘；onClose/关闭叉/遮罩/Esc 只回调（开合由使用方控制）",
			"resizable：面板内缘 4px 拖拽手柄（悬停/拖动 colorPrimary 0.2/0.3），maxSize 钳制，onResizeStart/onResize/onResizeEnd 回调",
			"多级 push：子抽屉打开时父面板按 push 距离（默认 180）内移，两级独立开合与命中",
			"未实现：web 专属 portal（getContainer/focusable）/classNames",
		},
		Demos: []doc.Demo{
			{Title: dwBasic, Note: "官方 basic-right：右侧抽屉，标题 + 三段正文。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwBasic) }},
			{Title: dwSize, Note: "官方 size：大号抽屉 736。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwSize) }},
			{Title: dwMulti, Note: "官方 multi-level：父 520 被二级 320 推开 180，两级同时可见。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwMulti) }},
			{Title: dwResize, Note: "官方 resizable：拖动面板内缘改宽，maxSize 600。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwResize) }},
		},
		API: drawerAPITable(),
	}
}

func dwRow(demo string) kit.Widget {
	if demo == dwMulti {
		var layers []kit.Widget
		for _, f := range dwFixtures() {
			if f.Demo == dwMulti {
				layers = append(layers, kit.TrackedRect(f.ID, kit.Drawer(f.Props)))
			}
		}
		return kit.Stack(layers...)
	}
	var items []kit.Widget
	for _, f := range dwFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Drawer(f.Props)))
	}
	if len(items) == 0 {
		return kit.SizedBox(0, 0, nil)
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "drawer", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/drawer/testdata/spec_golden/drawer_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/drawer/testdata/spec_golden/drawer_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunDrawer(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(dwPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-drawer", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit drawer — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, dwPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "drawer: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-dw-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "drawer: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-drawer", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunDrawer(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-drawer-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit drawer — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, dwPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "drawer fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "drawer fp: run:", err)
		os.Exit(1)
	}
}
