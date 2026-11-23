//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tabs 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 切换动效(DIFF-001)/editable-card 增删(DIFF-002)/overflow 折叠/placement(DIFF-003) 挂账。
//
//	go run ./examples/kit/tabs [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	tbBasic  = "基本"
	tbCard   = "卡片"
	tbCenter = "居中"
	tbDis    = "禁用"
)

func tbItems() []kit.TabItem {
	return []kit.TabItem{
		{Key: "1", Label: "Tab 1", Children: "Content of Tab Pane 1"},
		{Key: "2", Label: "Tab 2", Children: "Content of Tab Pane 2"},
		{Key: "3", Label: "Tab 3", Children: "Content of Tab Pane 3"},
	}
}

type tbFixture struct {
	ID    string
	Demo  string
	Props kit.TabsProps
}

func tbFixtures() []tbFixture {
	def := kit.DefaultTabsProps()

	f0 := def
	f0.TrackID = "tb#0"
	f0.Items = tbItems()

	f1 := def
	f1.TrackID = "tb#1"
	f1.Type = "card"
	f1.Items = tbItems()

	f2 := def
	f2.TrackID = "tb#2"
	f2.Centered = true
	f2.Items = tbItems()

	f3 := def
	f3.TrackID = "tb#3"
	f3.Items = []kit.TabItem{
		{Key: "1", Label: "Tab 1", Children: "Content 1"},
		{Key: "2", Label: "Tab 2", Disabled: true, Children: "Content 2"},
		{Key: "3", Label: "Tab 3", Children: "Content 3"},
	}

	return []tbFixture{
		{ID: "tb#0", Demo: tbBasic, Props: f0},
		{ID: "tb#1", Demo: tbCard, Props: f1},
		{ID: "tb#2", Demo: tbCenter, Props: f2},
		{ID: "tb#3", Demo: tbDis, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range tbFixtures() {
		id := fmt.Sprintf("tb#%d.", i)
		inst := kit.BuildTabs(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"tabs"] = inst.TabCount()
		out[id+"active"] = inst.ActiveKey()
		out[id+"type"] = f.Props.Type
		out[id+"centered"] = f.Props.Centered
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

type tbPage struct{}

func (tbPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(tbPageMeta()) }

func tbPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tabs", Title: "Tabs 标签页",
		What: []string{
			"标签页（对齐 antd Tabs 6.5.1：标签栏 + 内容面板，line/card 类型 + activeKey 切换）",
			"几何官方 prepareComponentToken verbatim（horizontalItemGutter=32、itemSelectedColor=colorPrimary、inkBarColor=colorPrimary、cardHeight=controlHeightLG=40、cardBg=colorFillAlter、titleFontSize=fontSize）",
			"实例模式：标签栏 + 底部 ink bar（line）/卡片边框（card）+ 当前面板内容；点击标签切换（受控只回调）",
			"未实现：切换动效(DIFF-001)/editable-card 增删(DIFF-002)/overflow 折叠+placement(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: tbBasic, Note: "官方 basic：line 类型 3 标签。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbBasic) }},
			{Title: tbCard, Note: "官方 card：卡片类型。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbCard) }},
			{Title: tbCenter, Note: "官方 centered：标签居中。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbCenter) }},
			{Title: tbDis, Note: "官方 disabled：禁用标签。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbDis) }},
		},
		API: tabsAPITable(),
	}
}

func tbRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tbFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Tabs(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "tabs", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tabs/testdata/spec_golden/tabs_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tabs/testdata/spec_golden/tabs_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTabs(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tbPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tabs", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tabs — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tabs: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tb-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tabs: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-tabs", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTabs(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tabs-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tabs — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tabs fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tabs fp: run:", err)
		os.Exit(1)
	}
}
