//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Menu 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// horizontal 浮层(DIFF-001 F4)/折叠overflow(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/menu [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	mnVertical = "垂直菜单"
	mnInline   = "内嵌菜单"
	mnGroup    = "分组"
	mnMultiple = "多选"
)

type mnFixture struct {
	ID    string
	Demo  string
	Props kit.MenuProps
}

func mnFixtures() []mnFixture {
	def := kit.DefaultMenuProps()

	f0 := def
	f0.TrackID = "mn#0"
	f0.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindItem, Key: "1", Label: "Option 1"},
		{Kind: kit.MenuItemKindItem, Key: "2", Label: "Option 2"},
		{Kind: kit.MenuItemKindItem, Key: "3", Label: "Option 3", Disabled: true},
	}

	f1 := def
	f1.TrackID = "mn#1"
	f1.Mode = kit.MenuModeInline
	f1.DefaultOpenKeys = []string{"sub"}
	f1.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindItem, Key: "1", Label: "Option 1"},
		{Kind: kit.MenuItemKindSubMenu, Key: "sub", Label: "Navigation", Children: []kit.MenuItem{
			{Kind: kit.MenuItemKindItem, Key: "2-1", Label: "Option 2-1"},
			{Kind: kit.MenuItemKindItem, Key: "2-2", Label: "Option 2-2"},
		}},
	}

	f2 := def
	f2.TrackID = "mn#2"
	f2.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindGroup, Key: "g1", Label: "Group A", Children: []kit.MenuItem{
			{Kind: kit.MenuItemKindItem, Key: "a1", Label: "Item A1"},
			{Kind: kit.MenuItemKindItem, Key: "a2", Label: "Item A2"},
		}},
		{Kind: kit.MenuItemKindDivider, Key: "d1"},
		{Kind: kit.MenuItemKindItem, Key: "x", Label: "Item X"},
	}

	f3 := def
	f3.TrackID = "mn#3"
	f3.Multiple = true
	f3.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindItem, Key: "1", Label: "Option 1"},
		{Kind: kit.MenuItemKindItem, Key: "2", Label: "Option 2"},
	}

	return []mnFixture{
		{ID: "mn#0", Demo: mnVertical, Props: f0},
		{ID: "mn#1", Demo: mnInline, Props: f1},
		{ID: "mn#2", Demo: mnGroup, Props: f2},
		{ID: "mn#3", Demo: mnMultiple, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range mnFixtures() {
		id := fmt.Sprintf("mn#%d.", i)
		inst := kit.BuildMenu(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"row_h"] = inst.RowHeight()
		_, h := inst.Size()
		out[id+"row_count"] = h / 40.0
		out[id+"open_count"] = float64(len(inst.OpenKeys()))
		out[id+"multiple"] = f.Props.Multiple
		out[id+"mode"] = string(f.Props.Mode)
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

type mnPage struct{}

func (mnPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(mnPageMeta()) }

func mnPageMeta() doc.Meta {
	return doc.Meta{
		ID: "menu", Title: "Menu 导航菜单",
		What: []string{
			"导航菜单（对齐 antd Menu 6.5.1：vertical/inline/horizontal + SubMenu/分组/分隔线/多选）",
			"几何：rowH=40、inlineIndent=24、选中左 3px primary 指示条",
			"实例模式：菜单列表 + 子菜单内嵌展开 + 选中高亮；horizontal 弹出浮层挂 F4",
			"未实现：horizontal 浮层/折叠overflow/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: mnVertical, Note: "官方 vertical：垂直菜单。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnVertical) }},
			{Title: mnInline, Note: "官方 inline：内嵌子菜单展开。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnInline) }},
			{Title: mnGroup, Note: "官方 group：分组+分隔线。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnGroup) }},
			{Title: mnMultiple, Note: "官方 multiple：多选。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnMultiple) }},
		},
		API: menuAPITable(),
	}
}

func mnRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range mnFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Menu(f.Props)))
	}
	return kit.RowSpacing(24, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "menu", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/menu/testdata/spec_golden/menu_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/menu/testdata/spec_golden/menu_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMenu(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(mnPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-menu", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit menu — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, mnPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "menu: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-mn-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "menu: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-menu", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMenu(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-menu-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit menu — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, mnPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "menu fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "menu fp: run:", err)
		os.Exit(1)
	}
}
