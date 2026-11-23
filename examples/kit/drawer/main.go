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
// 多级/拖拽(DIFF-001)/web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/drawer [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	dwRight = "右侧"
	dwLeft  = "左侧"
	dwTop   = "顶部"
	dwNoMask = "无遮罩"
)

type dwFixture struct {
	ID    string
	Demo  string
	Props kit.DrawerProps
}

func dwFixtures() []dwFixture {
	def := kit.DefaultDrawerProps()

	f0 := def
	f0.TrackID = "dw#0"
	f0.Open = true
	f0.OpenSet = true
	f0.Title = "Basic Drawer"
	f0.Content = "Some contents..."

	f1 := def
	f1.TrackID = "dw#1"
	f1.Open = true
	f1.OpenSet = true
	f1.Title = "Left"
	f1.Placement = kit.DrawerLeft

	f2 := def
	f2.TrackID = "dw#2"
	f2.Open = true
	f2.OpenSet = true
	f2.Title = "Top"
	f2.Placement = kit.DrawerTop

	f3 := def
	f3.TrackID = "dw#3"
	f3.Open = true
	f3.OpenSet = true
	f3.Title = "No Mask"
	f3.Mask = false
	f3.MaskSet = true

	return []dwFixture{
		{ID: "dw#0", Demo: dwRight, Props: f0},
		{ID: "dw#1", Demo: dwLeft, Props: f1},
		{ID: "dw#2", Demo: dwTop, Props: f2},
		{ID: "dw#3", Demo: dwNoMask, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range dwFixtures() {
		id := fmt.Sprintf("dw#%d.", i)
		out[id+"size"] = kit.DrawerSize(f.Props)
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"mask"] = f.Props.Mask
		inst := kit.BuildDrawer(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		pr := inst.PanelRect()
		out[id+"panel_w"] = pr.Max.X - pr.Min.X
		out[id+"panel_h"] = pr.Max.Y - pr.Min.Y
		out[id+"is_open"] = inst.IsOpen()
	}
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
			"抽屉（对齐 antd Drawer 6.5.1：遮罩 + 侧边面板 right/left/top/bottom + title/content/footer）",
			"几何官方 prepareComponentToken verbatim：defaultSize=378、footerPaddingBlock=paddingXS、footerPaddingInline=padding、draggerSize=4、mask=colorBgMask",
			"实例模式：全屏遮罩 + 侧边面板（mask 点击关闭）；Build 注册 drawer 浮层计数（K4）",
			"未实现：多级/拖拽/web 专属 portal/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: dwRight, Note: "官方 basic-right：右侧抽屉。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwRight) }},
			{Title: dwLeft, Note: "官方 placement：左侧。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwLeft) }},
			{Title: dwTop, Note: "官方 placement：顶部。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwTop) }},
			{Title: dwNoMask, Note: "官方 no-mask：无遮罩。", Build: func(ctx kit.BuildContext) kit.Widget { return dwRow(dwNoMask) }},
		},
		API: drawerAPITable(),
	}
}

func dwRow(demo string) kit.Widget {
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
		Title: "gpui kit drawer — 4 official demos + API 表", Width: windowW, Height: windowH,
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
