//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Popover 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 12向定位(DIFF-001 F4)/web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/popover [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	popBasic = "基本"
	popPlace = "位置"
	popCtrl  = "受控模式"
	popWire  = "线框"
)

type popFixture struct {
	ID    string
	Demo  string
	Props kit.PopoverProps
}

func popFixtures() []popFixture {
	def := kit.DefaultPopoverProps()

	f0 := def
	f0.TrackID = "pop#0"
	f0.Title = "Title"
	f0.Content = "Content\nContent"
	f0.Open = true
	f0.OpenSet = true

	f1 := def
	f1.TrackID = "pop#1"
	f1.Title = "Title"
	f1.Content = "Content"
	f1.Placement = kit.TooltipTop

	f2 := def
	f2.TrackID = "pop#2"
	f2.Title = "Title"
	f2.Content = "Content"
	f2.Open = true
	f2.OpenSet = true

	f3 := def
	f3.TrackID = "pop#3"
	f3.Title = "Title"
	f3.Content = "Content"
	f3.Wireframe = true

	return []popFixture{
		{ID: "pop#0", Demo: popBasic, Props: f0},
		{ID: "pop#1", Demo: popPlace, Props: f1},
		{ID: "pop#2", Demo: popCtrl, Props: f2},
		{ID: "pop#3", Demo: popWire, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range popFixtures() {
		id := fmt.Sprintf("pop#%d.", i)
		r := kit.ResolvePopover(tokens, f.Props)
		out[id+"title_min_width"] = r.TitleMinWidth
		out[id+"inner_padding"] = r.InnerPadding
		out[id+"title_margin_bottom"] = r.TitleMarginBottom
		out[id+"radius"] = r.Radius
		out[id+"pad_h"] = r.PadH
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"wireframe"] = f.Props.Wireframe
		if inst := kit.BuildPopover(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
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

type popPage struct{}

func (popPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(popPageMeta()) }

func popPageMeta() doc.Meta {
	return doc.Meta{
		ID: "popover", Title: "Popover 气泡卡片",
		What: []string{
			"气泡卡片（对齐 antd Popover 6.5.1：title + content + placement + wireframe）",
			"几何官方 prepareComponentToken verbatim：titleMinWidth=177、innerPadding=12（wireframe 0）、titleMarginBottom=marginXS=8、radius=borderRadiusLG=8、padH=padding=16",
			"实例模式：触发内容 + 气泡叠层（title 行 + 可选分隔线 + content 多行）；Build 注册 popup 浮层计数（K4）",
			"未实现：12 向精确定位/overflow(F4)/web 专属/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: popBasic, Note: "官方 basic：title + 两行 content。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popBasic) }},
			{Title: popPlace, Note: "官方 placement：top 定位。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popPlace) }},
			{Title: popCtrl, Note: "官方 control：受控常显。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popCtrl) }},
			{Title: popWire, Note: "官方 wireframe：线框样式。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popWire) }},
		},
		API: popoverAPITable(),
	}
}

func popRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range popFixtures() {
		if f.Demo != demo {
			continue
		}
		p := f.Props
		if p.Child == nil {
			p.Child = kit.Text("hover me", kit.TextSize(13))
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Popover(p)))
	}
	return kit.RowSpacing(48, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "popover", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/popover/testdata/spec_golden/popover_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/popover/testdata/spec_golden/popover_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunPopover(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(popPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-popover", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popover — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, popPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popover: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pop-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "popover: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-popover", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunPopover(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-popover-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popover — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, popPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popover fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "popover fp: run:", err)
		os.Exit(1)
	}
}
