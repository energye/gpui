//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Popconfirm 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 12向定位(DIFF-001 F4)/web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/popconfirm [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	pcBasic = "基本"
	pcPlace = "位置"
	pcNoCan = "无取消按钮"
	pcDis   = "禁用"
)

var pcConfirmCount int

type pcFixture struct {
	ID    string
	Demo  string
	Props kit.PopconfirmProps
}

func pcFixtures() []pcFixture {
	def := kit.DefaultPopconfirmProps()

	f0 := def
	f0.TrackID = "pc#0"
	f0.Title = "Delete the task?"
	f0.Description = "Are you sure to delete this task?"
	f0.Open = true
	f0.OpenSet = true

	f1 := def
	f1.TrackID = "pc#1"
	f1.Title = "Top"
	f1.Placement = kit.TooltipTop

	f2 := def
	f2.TrackID = "pc#2"
	f2.Title = "No cancel"
	f2.ShowCancel = false
	f2.ShowCancelSet = true

	f3 := def
	f3.TrackID = "pc#3"
	f3.Title = "disabled"
	f3.Disabled = true

	f4 := def
	f4.TrackID = "pc#4"
	f4.Title = "With icon"
	f4.Description = "icon demo"
	f4.OnConfirm = func() { pcConfirmCount++ }

	return []pcFixture{
		{ID: "pc#0", Demo: pcBasic, Props: f0},
		{ID: "pc#1", Demo: pcPlace, Props: f1},
		{ID: "pc#2", Demo: pcNoCan, Props: f2},
		{ID: "pc#3", Demo: pcDis, Props: f3},
		{ID: "pc#4", Demo: pcBasic, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range pcFixtures() {
		id := fmt.Sprintf("pc#%d.", i)
		r := kit.ResolvePopover(tokens, kit.PopoverProps{Placement: f.Props.Placement})
		out[id+"radius"] = r.Radius
		out[id+"inner_padding"] = r.InnerPadding
		out[id+"pad_h"] = r.PadH
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"show_cancel"] = kit.PopconfirmShowCancel(f.Props)
		out[id+"disabled"] = f.Props.Disabled
		if inst := kit.BuildPopconfirm(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["pc.confirm_count"] = float64(pcConfirmCount)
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

type pcPage struct{}

func (pcPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(pcPageMeta()) }

func pcPageMeta() doc.Meta {
	return doc.Meta{
		ID: "popconfirm", Title: "Popconfirm 气泡确认框",
		What: []string{
			"气泡确认框（对齐 antd Popconfirm 6.5.1：图标 + title + description + 取消/确认按钮）",
			"几何复用 Popover：radius=borderRadiusLG=8、padH=padding=16、innerPadding=12、按钮高 32",
			"实例模式：触发内容 + 气泡（确认/取消按钮 OnTapAt 分区命中）；Build 注册 popup 浮层计数（K4）",
			"未实现：12 向精确定位(F4)/web 专属/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: pcBasic, Note: "官方 basic：title + description + 两按钮。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcBasic) }},
			{Title: pcPlace, Note: "官方 placement：top 定位。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcPlace) }},
			{Title: pcNoCan, Note: "官方 showCancel=false：无取消按钮。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcNoCan) }},
			{Title: pcDis, Note: "官方 disabled：禁用不弹。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcDis) }},
		},
		API: popconfirmAPITable(),
	}
}

func pcRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range pcFixtures() {
		if f.Demo != demo {
			continue
		}
		p := f.Props
		if p.Child == nil {
			p.Child = kit.Text("click me", kit.TextSize(13))
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Popconfirm(p)))
	}
	return kit.RowSpacing(48, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "popconfirm", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/popconfirm/testdata/spec_golden/popconfirm_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/popconfirm/testdata/spec_golden/popconfirm_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunPopconfirm(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(pcPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-popconfirm", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popconfirm — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, pcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pc-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "popconfirm: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-popconfirm", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunPopconfirm(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-popconfirm-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popconfirm — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, pcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm fp: run:", err)
		os.Exit(1)
	}
}
