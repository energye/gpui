//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Anchor 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 滚动联动高亮(DIFF-001)/affix 固定(DIFF-002)/horizontal/replace(DIFF-003) 挂账。
//
//	go run ./examples/kit/anchor [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	anBasic  = "基本"
	anNested = "嵌套"
	anActive = "指定高亮"
	anHoriz  = "水平"
)

func anItems() []kit.AnchorItem {
	return []kit.AnchorItem{
		{Key: "1", Href: "components", Title: "Components"},
		{Key: "2", Href: "api", Title: "API"},
		{Key: "3", Href: "design", Title: "Design Token"},
	}
}

type anFixture struct {
	ID    string
	Demo  string
	Props kit.AnchorProps
}

func anFixtures() []anFixture {
	def := kit.DefaultAnchorProps()

	f0 := def
	f0.TrackID = "an#0"
	f0.Items = anItems()

	f1 := def
	f1.TrackID = "an#1"
	f1.Items = []kit.AnchorItem{
		{Key: "1", Href: "#part-1", Title: "Part 1", Children: []kit.AnchorItem{
			{Key: "1-1", Href: "#part-1-1", Title: "Part 1-1"},
			{Key: "1-2", Href: "#part-1-2", Title: "Part 1-2"},
		}},
		{Key: "2", Href: "#part-2", Title: "Part 2"},
	}

	f2 := def
	f2.TrackID = "an#2"
	f2.Items = anItems()
	f2.CurrentAnchor = "api"

	f3 := def
	f3.TrackID = "an#3"
	f3.Direction = "horizontal"
	f3.Items = anItems()

	return []anFixture{
		{ID: "an#0", Demo: anBasic, Props: f0},
		{ID: "an#1", Demo: anNested, Props: f1},
		{ID: "an#2", Demo: anActive, Props: f2},
		{ID: "an#3", Demo: anHoriz, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range anFixtures() {
		id := fmt.Sprintf("an#%d.", i)
		inst := kit.BuildAnchor(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"links"] = inst.LinkCount()
		out[id+"active"] = inst.ActiveLink()
		out[id+"direction"] = f.Props.Direction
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

type anPage struct{}

func (anPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(anPageMeta()) }

func anPageMeta() doc.Meta {
	return doc.Meta{
		ID: "anchor", Title: "Anchor 锚点",
		What: []string{
			"锚点导航（对齐 antd Anchor 6.5.1：链接列表 + 嵌套 + 当前高亮 + 点击）",
			"几何官方 prepareComponentToken verbatim（linkPaddingBlock=paddingXXS=4、linkPaddingInlineStart=padding=16、高亮色 colorPrimary）",
			"实例模式：链接列表 + 嵌套缩进 + 当前项左侧 ink 条 + 主色文字；点击链接触发 onClick/onChange",
			"未实现：滚动联动高亮(DIFF-001)/affix 固定(DIFF-002)/horizontal/replace(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: anBasic, Note: "官方 basic：3 个锚点链接。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anBasic) }},
			{Title: anNested, Note: "官方 basic：嵌套锚点。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anNested) }},
			{Title: anActive, Note: "官方 customizeHighlight：指定高亮。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anActive) }},
			{Title: anHoriz, Note: "官方 horizontal：水平方向。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anHoriz) }},
		},
		API: anchorAPITable(),
	}
}

func anRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range anFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Anchor(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "anchor", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/anchor/testdata/spec_golden/anchor_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/anchor/testdata/spec_golden/anchor_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAnchor(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(anPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-anchor", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit anchor — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, anPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "anchor: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-an-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "anchor: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-anchor", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAnchor(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-anchor-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit anchor — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, anPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "anchor fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "anchor fp: run:", err)
		os.Exit(1)
	}
}
