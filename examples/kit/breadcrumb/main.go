//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Breadcrumb 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// dropdown menu(DIFF-001)/itemRender 路由(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/breadcrumb [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	bcBasic = "基本"
	bcSep   = "分隔符"
	bcMenu  = "下拉菜单"
)

var (
	bcClick     string
	bcMenuClick string
)

type bcFixture struct {
	ID    string
	Demo  string
	Props kit.BreadcrumbProps
}

func bcFixtures() []bcFixture {
	def := kit.DefaultBreadcrumbProps()

	items := []kit.BreadcrumbItem{
		{Title: "Home", Href: "/", OnClick: func() { bcClick = "Home" }},
		{Title: "Application Center", Href: "/app"},
		{Title: "Application List", Href: "/list"},
		{Title: "An Application"},
	}

	f0 := def
	f0.TrackID = "bc#0"
	f0.Items = items

	f1 := def
	f1.TrackID = "bc#1"
	f1.Separator = ">"
	f1.SeparatorSet = true
	f1.Items = items

	f2 := def
	f2.TrackID = "bc#2"
	f2.DropdownIcon = true
	f2.Items = []kit.BreadcrumbItem{
		{Title: "Home", Href: "/"},
		{Title: "Application Center", Href: "/app"},
		{Title: "Application List", Menu: &kit.BreadcrumbMenu{
			Items: []kit.MenuItem{{Key: "1", Label: "General"}, {Key: "2", Label: "Layout"}, {Key: "3", Label: "Navigation"}},
			OnClick: func(mi kit.MenuItem) { bcMenuClick = mi.Key },
		}},
		{Title: "An Application"},
	}

	return []bcFixture{
		{ID: "bc#0", Demo: bcBasic, Props: f0},
		{ID: "bc#1", Demo: bcSep, Props: f1},
		{ID: "bc#2", Demo: bcMenu, Props: f2},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	r := kit.ResolveBreadcrumb(tokens)
	for i, f := range bcFixtures() {
		id := fmt.Sprintf("bc#%d.", i)
		inst := kit.BuildBreadcrumb(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"items"] = float64(inst.ItemCount())
		out[id+"separator"] = inst.SeparatorText()
		out[id+"row_h"] = r.FontSize * tokens.LineHeight
		out[id+"sep_margin"] = r.SeparatorMargin
		out[id+"item_color"] = r.ItemColor
		out[id+"last_color"] = r.LastItemColor
		out[id+"sep_color"] = r.SeparatorColor
	}
	out["bc.clicked_home"] = bcClick == "Home"
	out["bc.menu_clicked"] = bcMenuClick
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

type bcPage struct{}

func (bcPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(bcPageMeta()), kit.PopupHost{})
}

func bcPageMeta() doc.Meta {
	return doc.Meta{
		ID: "breadcrumb", Title: "Breadcrumb 面包屑",
		What: []string{
			"面包屑（对齐 antd Breadcrumb 6.5.1：条目 + 分隔符 + 末项当前页）",
			"官方几何：条目 = 文字宽（链接 padding 4 由负 margin 抵消）、分隔符左右 marginXS=8、行高 22（compact 20）、条目 colorTextDescription / 末项 colorText / 分隔符 colorTextDescription",
			"实例模式：横向条目+分隔符交替，末项深色；可点击项触发 onClick",
			"已实现菜单下拉（DropdownIcon + Menu 浮层）；未实现：滚动联动高亮/classNames(DIFF-002)/图标项(DIFF-003)/separator 独立项精确间距(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: bcBasic, Note: "官方 basic：4 级面包屑，默认 / 分隔。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcBasic) }},
			{Title: bcSep, Note: "官方 separator：> 分隔符。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcSep) }},
			{Title: bcMenu, Note: "官方 overlay：Breadcrumb 菜单下拉（点击菜单项回调）。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcMenu) }},
		},
		API: breadcrumbAPITable(),
	}
}

func bcRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range bcFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Breadcrumb(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "breadcrumb", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/breadcrumb/testdata/spec_golden/breadcrumb_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/breadcrumb/testdata/spec_golden/breadcrumb_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunBreadcrumb(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(bcPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-breadcrumb", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit breadcrumb — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, bcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "breadcrumb: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-bc-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "breadcrumb: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-breadcrumb", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunBreadcrumb(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-breadcrumb-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit breadcrumb — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, bcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "breadcrumb fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "breadcrumb fp: run:", err)
		os.Exit(1)
	}
}
