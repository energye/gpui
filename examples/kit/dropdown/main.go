//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Dropdown 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 子菜单(DIFF-001)/web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/dropdown [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	ddBasic = "基本"
	ddPlace = "弹出位置"
	ddArrow = "箭头"
	ddDis   = "禁用"
)

var ddClickCount int

type ddFixture struct {
	ID    string
	Demo  string
	Props kit.DropdownProps
}

func ddItems() []kit.DropdownMenuItem {
	return []kit.DropdownMenuItem{
		{Key: "1", Label: "1st menu item"},
		{Key: "2", Label: "2nd menu item", Icon: "smile", Disabled: true},
		{Key: "3", Label: "3rd menu item"},
	}
}

func ddFixtures() []ddFixture {
	def := kit.DefaultDropdownProps()

	f0 := def
	f0.TrackID = "dd#0"
	f0.Items = ddItems()
	f0.Open = true
	f0.OpenSet = true
	f0.OnClick = func(kit.DropdownMenuItem) { ddClickCount++ }

	f1 := def
	f1.TrackID = "dd#1"
	f1.Items = ddItems()
	f1.Placement = kit.TooltipBottom

	f2 := def
	f2.TrackID = "dd#2"
	f2.Items = ddItems()
	f2.Arrow = false
	f2.ArrowSet = true

	f3 := def
	f3.TrackID = "dd#3"
	f3.Items = []kit.DropdownMenuItem{
		{Key: "1", Label: "item 1"},
		{Key: "2", Label: "item 2", Disabled: true},
	}

	f4 := def
	f4.TrackID = "dd#4"
	f4.Items = []kit.DropdownMenuItem{
		{Key: "1", Label: "item 1"},
		{Key: "d", Divider: true},
		{Key: "3", Label: "item 3"},
	}

	return []ddFixture{
		{ID: "dd#0", Demo: ddBasic, Props: f0},
		{ID: "dd#1", Demo: ddPlace, Props: f1},
		{ID: "dd#2", Demo: ddArrow, Props: f2},
		{ID: "dd#3", Demo: ddDis, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range ddFixtures() {
		id := fmt.Sprintf("dd#%d.", i)
		disabledN := 0
		for _, it := range f.Props.Items {
			if it.Disabled {
				disabledN++
			}
		}
		out[id+"row_h"] = 32.0
		out[id+"item_count"] = float64(len(f.Props.Items))
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"arrow"] = f.Props.Arrow || !f.Props.ArrowSet
		out[id+"disabled_items"] = float64(disabledN)
		if inst := kit.BuildDropdown(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["dd.click_count"] = float64(ddClickCount)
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

type ddPage struct{}

func (ddPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(ddPageMeta()) }

func ddPageMeta() doc.Meta {
	return doc.Meta{
		ID: "dropdown", Title: "Dropdown 下拉菜单",
		What: []string{
			"下拉菜单（对齐 antd Dropdown 6.5.1：触发内容 + 菜单列表弹层 + 选中项/禁用/分隔线）",
			"几何：rowH=32、menuRadius=borderRadius=6、menuBg=colorBgElevated",
			"实例模式：触发内容 + 菜单弹层（菜单项 OnTapAt 分区命中）；Build 注册 popup 浮层计数（K4）",
			"未实现：子菜单/嵌套/web 专属/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: ddBasic, Note: "官方 basic：菜单列表。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddBasic) }},
			{Title: ddPlace, Note: "官方 placement：bottom 定位。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddPlace) }},
			{Title: ddArrow, Note: "官方 arrow：无箭头。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddArrow) }},
			{Title: ddDis, Note: "官方 disabled：禁用项。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddDis) }},
		},
		API: dropdownAPITable(),
	}
}

func ddRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range ddFixtures() {
		if f.Demo != demo {
			continue
		}
		p := f.Props
		if p.Child == nil {
			p.Child = kit.Text("hover me", kit.TextSize(13))
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Dropdown(p)))
	}
	return kit.RowSpacing(48, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "dropdown", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/dropdown/testdata/spec_golden/dropdown_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/dropdown/testdata/spec_golden/dropdown_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunDropdown(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(ddPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-dropdown", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit dropdown — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ddPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dropdown: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-dd-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "dropdown: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-dropdown", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunDropdown(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-dropdown-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit dropdown — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ddPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dropdown fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dropdown fp: run:", err)
		os.Exit(1)
	}
}
