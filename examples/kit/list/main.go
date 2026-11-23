//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// List 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// renderItem 自定义渲染(DIFF-001)/drag-sorting(DIFF-002)/virtual-list(DIFF-003)/classNames(DIFF-004) 挂账。
//
//	go run ./examples/kit/list [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	lsBasic    = "基本"
	lsBordered = "边框"
	lsVertical = "竖直"
	lsGrid     = "网格"
)

type lsFixture struct {
	ID    string
	Demo  string
	Props kit.ListProps
}

func lsItems() []kit.ListItem {
	return []kit.ListItem{
		{Title: "Racing car sprays burning fuel into crowd.", Description: "1st item"},
		{Title: "Japanese princess to wed commoner.", Description: "2nd item"},
		{Title: "Australian walks 100km after outback crash.", Description: "3rd item"},
	}
}

func lsFixtures() []lsFixture {
	def := kit.DefaultListProps()

	f0 := def
	f0.TrackID = "ls#0"
	f0.Header = "Header"
	f0.Footer = "Footer"
	f0.Items = lsItems()

	f1 := def
	f1.TrackID = "ls#1"
	f1.Bordered = true
	f1.Items = lsItems()

	f2 := def
	f2.TrackID = "ls#2"
	f2.ItemLayout = "vertical"
	f2.Items = lsItems()

	f3 := def
	f3.TrackID = "ls#3"
	f3.GridColumn = 3
	f3.Items = lsItems()

	return []lsFixture{
		{ID: "ls#0", Demo: lsBasic, Props: f0},
		{ID: "ls#1", Demo: lsBordered, Props: f1},
		{ID: "ls#2", Demo: lsVertical, Props: f2},
		{ID: "ls#3", Demo: lsGrid, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range lsFixtures() {
		id := fmt.Sprintf("ls#%d.", i)
		inst := kit.BuildList(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"items"] = inst.ItemCount()
		out[id+"bordered"] = f.Props.Bordered
		out[id+"split"] = kit.ListSplit(f.Props)
		out[id+"grid_col"] = f.Props.GridColumn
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

type lsPage struct{}

func (lsPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(lsPageMeta()) }

func lsPageMeta() doc.Meta {
	return doc.Meta{
		ID: "list", Title: "List 列表",
		What: []string{
			"列表（对齐 antd List 6.5.1：header + items + footer，分割线/边框/尺寸/网格）",
			"几何官方 prepareComponentToken verbatim（itemPadding=paddingContentVertical·0、itemPaddingSM=paddingContentVerticalSM·paddingContentHorizontal、contentWidth=220、headerBg/footerBg=transparent）",
			"实例模式：header + items（横向/竖直 itemLayout + avatar/extra）+ footer + loadMore + 空态；分割线/边框/网格列",
			"未实现：renderItem 自定义渲染(DIFF-001)/drag-sorting(DIFF-002)/virtual-list(DIFF-003)/classNames(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: lsBasic, Note: "官方 basic：header/footer + 3 项。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsBasic) }},
			{Title: lsBordered, Note: "官方 bordered：带边框。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsBordered) }},
			{Title: lsVertical, Note: "官方 vertical：竖直 itemLayout。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsVertical) }},
			{Title: lsGrid, Note: "官方 grid：3 列网格。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsGrid) }},
		},
		API: listAPITable(),
	}
}

func lsRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range lsFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.List(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "list", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/list/testdata/spec_golden/list_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/list/testdata/spec_golden/list_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunList(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(lsPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-list", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit list — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, lsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "list: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ls-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "list: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-list", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunList(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-list-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit list — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, lsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "list fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "list fp: run:", err)
		os.Exit(1)
	}
}
