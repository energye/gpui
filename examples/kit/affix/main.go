//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Affix 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 实时滚动联动(DIFF-001)/target 自定义容器(DIFF-002) 挂账。
//
//	go run ./examples/kit/affix [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	afBasic  = "基本"
	afBottom = "底部固定"
	afAffixed = "已固定"
	afChange = "回调"
)

var afChangeCount int

type afFixture struct {
	ID    string
	Demo  string
	Props kit.AffixProps
}

func afFixtures() []afFixture {
	def := kit.DefaultAffixProps()

	f0 := def
	f0.TrackID = "af#0"
	f0.OffsetTopSet = true
	f0.OffsetTop = 100
	f0.ScrollY = 0 // 未固定

	f1 := def
	f1.TrackID = "af#1"
	f1.OffsetBottomSet = true
	f1.OffsetBottom = 100
	f1.ChildHeight = 32
	f1.ScrollY = 0

	f2 := def
	f2.TrackID = "af#2"
	f2.OffsetTopSet = true
	f2.OffsetTop = 100
	f2.ScrollY = 200 // 已固定

	f3 := def
	f3.TrackID = "af#3"
	f3.OffsetTopSet = true
	f3.OffsetTop = 50
	f3.ScrollY = 100
	f3.OnChange = func(affixed bool) { afChangeCount++ }

	return []afFixture{
		{ID: "af#0", Demo: afBasic, Props: f0},
		{ID: "af#1", Demo: afBottom, Props: f1},
		{ID: "af#2", Demo: afAffixed, Props: f2},
		{ID: "af#3", Demo: afChange, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range afFixtures() {
		id := fmt.Sprintf("af#%d.", i)
		inst := kit.BuildAffix(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"affixed"] = inst.Affixed()
		out[id+"offset_top"] = kit.AffixOffsetTop(f.Props)
		out[id+"scroll_y"] = f.Props.ScrollY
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

type afPage struct{}

func (afPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(afPageMeta()) }

func afPageMeta() doc.Meta {
	return doc.Meta{
		ID: "affix", Title: "Affix 固钉",
		What: []string{
			"固钉（对齐 antd Affix 6.5.1：offsetTop/offsetBottom 固定态 + onChange 回调）",
			"几何官方 prepareComponentToken verbatim（zIndexPopup=zIndexBase+10=1010、fixed 定位）",
			"实例模式：按给定 ScrollY 判定固定态（scrollY>=offsetTop 顶部固定 / 底部固定），固定态主色底+边框",
			"未实现：实时滚动联动(DIFF-001)/target 自定义滚动容器(DIFF-002)",
		},
		Demos: []doc.Demo{
			{Title: afBasic, Note: "官方 basic：offsetTop=100 未固定态。", Build: func(ctx kit.BuildContext) kit.Widget { return afRow(afBasic) }},
			{Title: afBottom, Note: "官方 basic：offsetBottom 底部固定。", Build: func(ctx kit.BuildContext) kit.Widget { return afRow(afBottom) }},
			{Title: afAffixed, Note: "已固定：scrollY 超过 offsetTop。", Build: func(ctx kit.BuildContext) kit.Widget { return afRow(afAffixed) }},
			{Title: afChange, Note: "官方 on-change：固定态回调。", Build: func(ctx kit.BuildContext) kit.Widget { return afRow(afChange) }},
		},
		API: affixAPITable(),
	}
}

func afRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range afFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Affix(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "affix", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/affix/testdata/spec_golden/affix_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/affix/testdata/spec_golden/affix_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAffix(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(afPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-affix", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit affix — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, afPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "affix: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-af-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "affix: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-affix", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAffix(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-affix-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit affix — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, afPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "affix fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "affix fp: run:", err)
		os.Exit(1)
	}
}
