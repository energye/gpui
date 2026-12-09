//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Collapse 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// extra 渲染/custom icon(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/collapse [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	clBasic     = "基本"
	clAccordion = "手风琴"
	clGhost     = "幽灵"
	clSize      = "小尺寸"
	clCustom    = "自定义展开图标"
)

func clItems() []kit.CollapseItem {
	return []kit.CollapseItem{
		{Key: "1", Label: "This is panel header 1", Children: "A dog is a type of domesticated animal."},
		{Key: "2", Label: "This is panel header 2", Children: "A dog is a type of domesticated animal."},
		{Key: "3", Label: "This is panel header 3", Children: "A dog is a type of domesticated animal."},
	}
}

type clFixture struct {
	ID    string
	Demo  string
	Props kit.CollapseProps
}

func clFixtures() []clFixture {
	def := kit.DefaultCollapseProps()

	f0 := def
	f0.TrackID = "cl#0"
	f0.DefaultActiveKey = []string{"1"}
	f0.Items = clItems()

	f1 := def
	f1.TrackID = "cl#1"
	f1.Accordion = true
	f1.Items = clItems()

	f2 := def
	f2.TrackID = "cl#2"
	f2.Ghost = true
	f2.Items = clItems()

	f3 := def
	f3.TrackID = "cl#3"
	f3.Size = "small"
	f3.DefaultActiveKey = []string{"1"}
	f3.Items = clItems()

	f4 := def
	f4.TrackID = "cl#4"
	f4.DefaultActiveKey = []string{"1"}
	f4.Items = clItems()
	for i := range f4.Items {
		if i == 0 {
			f4.Items[i].ExtraWidget = kit.Text("custom extra")
		}
	}
	f4.ExpandIcon = func(active bool) kit.Widget {
		if active {
			return kit.Text("−")
		}
		return kit.Text("+")
	}

	return []clFixture{
		{ID: "cl#0", Demo: clBasic, Props: f0},
		{ID: "cl#1", Demo: clAccordion, Props: f1},
		{ID: "cl#2", Demo: clGhost, Props: f2},
		{ID: "cl#3", Demo: clSize, Props: f3},
		{ID: "cl#4", Demo: clCustom, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range clFixtures() {
		id := fmt.Sprintf("cl#%d.", i)
		inst := kit.BuildCollapse(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"items"] = len(f.Props.Items)
		out[id+"active"] = len(inst.ActiveKeys())
		out[id+"accordion"] = f.Props.Accordion
		out[id+"ghost"] = f.Props.Ghost
		out[id+"size"] = f.Props.Size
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

type clPage struct{}

func (clPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(clPageMeta()) }

func clPageMeta() doc.Meta {
	return doc.Meta{
		ID: "collapse", Title: "Collapse 折叠面板",
		What: []string{
			"折叠面板（对齐 antd Collapse 6.5.1：header + body，展开/收起 + 手风琴 + ghost + 尺寸）",
			"几何官方 prepareComponentToken verbatim（headerPadding=paddingSM·padding、headerBg=colorFillAlter、contentPadding=padding·16、contentBg=colorBgContainer、borderRadius=borderRadiusLG=8）",
			"实例模式：header 点击切换 active（手风琴互斥）；展开项画 body；expandIconPlacement start/end",
			"未实现：custom icon+extra 渲染(DIFF-002)/classNames(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: clBasic, Note: "官方 basic：3 面板首项展开。", Build: func(ctx kit.BuildContext) kit.Widget { return clRow(clBasic) }},
			{Title: clAccordion, Note: "官方 accordion：手风琴互斥。", Build: func(ctx kit.BuildContext) kit.Widget { return clRow(clAccordion) }},
			{Title: clGhost, Note: "官方 ghost：透明无边框。", Build: func(ctx kit.BuildContext) kit.Widget { return clRow(clGhost) }},
			{Title: clSize, Note: "官方 size：small 小尺寸。", Build: func(ctx kit.BuildContext) kit.Widget { return clRow(clSize) }},
			{Title: clCustom, Note: "官方 custom-icon/extra：ExpandIcon Widget 函数 + ExtraWidget。", Build: func(ctx kit.BuildContext) kit.Widget { return clRow(clCustom) }},
		},
		API: collapseAPITable(),
	}
}

func clRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range clFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Collapse(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "collapse", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/collapse/testdata/spec_golden/collapse_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/collapse/testdata/spec_golden/collapse_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCollapse(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(clPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-collapse", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit collapse — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, clPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "collapse: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cl-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "collapse: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-collapse", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCollapse(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-collapse-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit collapse — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, clPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "collapse fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "collapse fp: run:", err)
		os.Exit(1)
	}
}
