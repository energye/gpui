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
	bcIcon  = "带图标"
	bcMenu  = "带下拉"
)

type bcFixture struct {
	ID    string
	Demo  string
	Props kit.BreadcrumbProps
}

func bcFixtures() []bcFixture {
	def := kit.DefaultBreadcrumbProps()

	f0 := def
	f0.TrackID = "bc#0"
	f0.Items = []kit.BreadcrumbItem{
		{Title: "Home", Href: "/"},
		{Title: "Application Center"},
		{Title: "Application List"},
		{Title: "An Application"},
	}

	f1 := def
	f1.TrackID = "bc#1"
	f1.Separator = ">"
	f1.SeparatorSet = true
	f1.Items = []kit.BreadcrumbItem{{Title: "Home"}, {Title: "List"}, {Title: "App"}}

	f2 := def
	f2.TrackID = "bc#2"
	f2.Items = []kit.BreadcrumbItem{{Title: "Home"}, {Title: "Application"}, {Title: "Detail"}}

	f3 := def
	f3.TrackID = "bc#3"
	f3.Items = []kit.BreadcrumbItem{{Title: "Home"}, {Title: "Component", Menu: true}, {Title: "Button", Menu: true}}

	return []bcFixture{
		{ID: "bc#0", Demo: bcBasic, Props: f0},
		{ID: "bc#1", Demo: bcSep, Props: f1},
		{ID: "bc#2", Demo: bcIcon, Props: f2},
		{ID: "bc#3", Demo: bcMenu, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range bcFixtures() {
		id := fmt.Sprintf("bc#%d.", i)
		inst := kit.BuildBreadcrumb(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"items"] = inst.ItemCount()
		out[id+"separator"] = inst.SeparatorText()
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

type bcPage struct{}

func (bcPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(bcPageMeta()) }

func bcPageMeta() doc.Meta {
	return doc.Meta{
		ID: "breadcrumb", Title: "Breadcrumb 面包屑",
		What: []string{
			"面包屑导航（对齐 antd Breadcrumb 6.5.1：项列表 + separator 分隔符 + 末项当前页）",
			"几何官方 prepareComponentToken verbatim（itemColor=colorTextDescription、lastItemColor=colorText、separatorColor=colorTextDescription、separatorMargin=marginXS=8、paddingXXS=4）",
			"实例模式：横向项+分隔符交替；末项 colorText，其余 colorTextDescription；点击项命中区触发 onClick",
			"未实现：dropdown menu 下拉(DIFF-001)/itemRender 路由(DIFF-002)/classNames(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: bcBasic, Note: "官方 basic：4 层面包屑。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcBasic) }},
			{Title: bcSep, Note: "官方 separator：分隔符 >。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcSep) }},
			{Title: bcIcon, Note: "官方 withIcon：3 层。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcIcon) }},
			{Title: bcMenu, Note: "官方 overlay：带下拉标记项。", Build: func(ctx kit.BuildContext) kit.Widget { return bcRow(bcMenu) }},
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
		Title: "gpui kit breadcrumb — 4 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-breadcrumb", "ok": true, "demos": 4, "spec": "v2"})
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
