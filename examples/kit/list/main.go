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
	lsSimple     = "简单列表"
	lsBasic      = "基础列表"
	lsCustom     = "自定义渲染与分页"
	lsVirtual    = "虚拟列表"
	lsResponsive = "响应式网格"
)

type lsFixture struct {
	ID    string
	Demo  string
	Props kit.ListProps
}

var lsCtlByID = map[string]*kit.ListController{}

func lsFixtures() []lsFixture {
	def := kit.DefaultListProps()

	f0 := def
	f0.TrackID = "ls#0"
	f0.Bordered = true
	f0.Header = "Header"
	f0.Footer = "Footer"
	f0.Items = []kit.ListItem{
		{Title: "Racing car sprays burning fuel into crowd."},
		{Title: "Japanese princess to wed commoner."},
		{Title: "Australian walks 100km after outback crash."},
	}

	f1 := def
	f1.TrackID = "ls#1"
	f1.Items = []kit.ListItem{
		{Title: "Ant Design Title 1", Description: "Ant Design, a design language for background applications."},
		{Title: "Ant Design Title 2", Description: "Ant Design, a design language for background applications."},
		{Title: "Ant Design Title 3", Description: "Ant Design, a design language for background applications."},
	}

	f2 := def
	f2.TrackID = "ls#2"
	f2.Width = 420
	f2.Items = []kit.ListItem{{Title: "Ant Design Title 1"}, {Title: "Ant Design Title 2"}, {Title: "Ant Design Title 3"}, {Title: "Ant Design Title 4"}, {Title: "Ant Design Title 5"}}
	f2.RenderItem = func(item kit.ListItem, index int) kit.Widget {
		return kit.Text("★ "+item.Title, kit.TextColor(theme.Hex("#1677ff")))
	}
	f2.Pagination = &kit.ListPagination{PageSize: 2}
	f2.Controller = &kit.ListController{}
	lsCtlByID["ls#2"] = f2.Controller

	f3 := def
	f3.TrackID = "ls#3"
	f3.Width = 420
	f3.Virtual = true
	f3.Height = 120
	for i := 0; i < 50; i++ {
		f3.Items = append(f3.Items, kit.ListItem{Title: fmt.Sprintf("Virtual row %d", i)})
	}
	f3.Controller = &kit.ListController{}
	lsCtlByID["ls#3"] = f3.Controller

	f4 := def
	f4.TrackID = "ls#4"
	f4.Width = 420
	f4.GridColumnMap = map[string]int{"xs": 1, "md": 2, "lg": 4}
	f4.Screens = kit.ScreensOf(1000)
	f4.Items = []kit.ListItem{{Title: "Grid A"}, {Title: "Grid B"}, {Title: "Grid C"}, {Title: "Grid D"}}

	f5 := def
	f5.TrackID = "ls#5"
	f5.Width = 420
	f5.GridColumnMap = map[string]int{"xs": 1, "md": 2, "lg": 4}
	f5.Screens = kit.ScreensOf(500)
	f5.Items = []kit.ListItem{{Title: "Grid A"}, {Title: "Grid B"}}

	return []lsFixture{
		{ID: "ls#0", Demo: lsSimple, Props: f0},
		{ID: "ls#1", Demo: lsBasic, Props: f1},
		{ID: "ls#2", Demo: lsCustom, Props: f2},
		{ID: "ls#3", Demo: lsVirtual, Props: f3},
		{ID: "ls#4", Demo: lsResponsive, Props: f4},
		{ID: "ls#5", Demo: lsResponsive, Props: f5},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range lsFixtures() {
		id := fmt.Sprintf("ls#%d.", i)
		inst := kit.BuildList(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		r := kit.ResolveList(tokens, f.Props)
		out[id+"items"] = float64(inst.ItemCount())
		out[id+"bordered"] = f.Props.Bordered
		out[id+"split"] = kit.ListSplit(f.Props)
		out[id+"pad_v"] = r.ItemPadV
		out[id+"pad_h"] = r.ItemPadH
		out[id+"item_h"] = r.ItemHeight
		out[id+"radius"] = r.Radius
		out[id+"border"] = r.Border
		out[id+"split_color"] = r.Split
		out[id+"grid_cols"] = kit.ListGridColumn(f.Props)
		page, pageSize, total, scroll := 0, 0, len(f.Props.Items), 0.0
		if f.Props.Pagination != nil {
			page = f.Props.Pagination.Current
			if page <= 0 {
				page = 1
			}
			pageSize = f.Props.Pagination.PageSize
			if pageSize <= 0 {
				pageSize = 10
			}
		}
		if c := lsCtlByID[f.ID]; c != nil && c.Total() > 0 {
			page, pageSize, total = c.Page(), c.PageSize(), c.Total()
		}
		if c := lsCtlByID[f.ID]; c != nil {
			scroll = c.ScrollOffset()
		}
		out[id+"page"], out[id+"page_size"], out[id+"total"], out[id+"scroll"] = page, pageSize, total, scroll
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
			"官方几何：条目 padding 12·0（bordered 24；sm 8·16）、条目高 = 内距×2 + 行高 + 1px 分割线（47/37）、header 高含分割线（47）、footer 不含（46）、bordered 根边框 1px colorBorder + 圆角 8、分割线 colorSplit",
			"实例模式：header + items（横向/竖直 itemLayout + avatar/extra）+ footer + loadMore + 空态；分割线/边框/网格列",
			"已实现：renderItem/pagination/virtual-list/响应式 GridColumnMap；余 drag-sorting(DIFF-002)/classNames(DIFF-004)/头像图片(DIFF-005)",
		},
		Demos: []doc.Demo{
			{Title: lsSimple, Note: "官方 simple：bordered + header/footer + 纯文本项。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsSimple) }},
			{Title: lsBasic, Note: "官方 basic：无边框 + 标题/描述两项内容。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsBasic) }},
			{Title: lsCustom, Note: "官方 renderItem/pagination：自定义行 Widget + 每页 2 条分页。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsCustom) }},
			{Title: lsVirtual, Note: "官方 virtual-list：50 行只画视口 120px 窗口。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsVirtual) }},
			{Title: lsResponsive, Note: "官方 responsive：lg 4 列 / xs 1 列 GridColumnMap。", Build: func(ctx kit.BuildContext) kit.Widget { return lsRow(lsResponsive) }},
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
		Title: "gpui kit list — 2 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-list", "ok": true, "demos": 2, "spec": "v2"})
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
