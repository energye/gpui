//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tour 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// cover 图片(DIFF-001)/classNames(DIFF-002)/getPopupContainer(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/tour [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	trBasic = "基本"
	trPrimary = "主色"
	trNoMask = "无遮罩"
	trPlace  = "放置"
)

var trFinishCount int

type trFixture struct {
	ID    string
	Demo  string
	Props kit.TourProps
}

func trSteps() []kit.TourStepProps {
	target := kit.TourMaskRect{X: 420, Y: 240, W: 160, H: 40}
	return []kit.TourStepProps{
		{Target: target, TargetSet: true, Title: "Upload File", Description: "Put your files here."},
		{Target: kit.TourMaskRect{X: 600, Y: 300, W: 160, H: 40}, TargetSet: true, Title: "Save", Description: "Save your changes."},
		{Target: kit.TourMaskRect{X: 780, Y: 360, W: 160, H: 40}, TargetSet: true, Title: "Other Actions", Description: "Click to see other actions."},
	}
}

func trFixtures() []trFixture {
	def := kit.DefaultTourProps()

	f0 := def
	f0.TrackID = "tr#0"
	f0.Open = true
	f0.OpenSet = true
	f0.CurrentSet = true
	f0.Current = 0
	f0.Steps = trSteps()

	f1 := def
	f1.TrackID = "tr#1"
	f1.Open = true
	f1.OpenSet = true
	f1.CurrentSet = true
	f1.Current = 1
	f1.Type = kit.TourTypePrimary
	f1.Steps = trSteps()

	f2 := def
	f2.TrackID = "tr#2"
	f2.Open = true
	f2.OpenSet = true
	f2.CurrentSet = true
	f2.Current = 0
	f2.Mask = false
	f2.MaskSet = true
	f2.Steps = trSteps()

	f3 := def
	f3.TrackID = "tr#3"
	f3.Open = true
	f3.OpenSet = true
	f3.CurrentSet = true
	f3.Current = 0
	f3.Placement = kit.TourMaskPlacementRight
	f3.PlacementSet = true
	f3.Steps = trSteps()

	return []trFixture{
		{ID: "tr#0", Demo: trBasic, Props: f0},
		{ID: "tr#1", Demo: trPrimary, Props: f1},
		{ID: "tr#2", Demo: trNoMask, Props: f2},
		{ID: "tr#3", Demo: trPlace, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range trFixtures() {
		id := fmt.Sprintf("tr#%d.", i)
		out[id+"step_count"] = len(f.Props.Steps)
		out[id+"current"] = f.Props.Current
		out[id+"type"] = string(f.Props.Type)
		out[id+"mask"] = f.Props.Mask
		inst := kit.BuildTour(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"panel_w"] = inst.PanelRect().W
		out[id+"panel_h"] = inst.PanelRect().H
		out[id+"hole_w"] = inst.HoleRect().W
		out[id+"hole_h"] = inst.HoleRect().H
		out[id+"is_open"] = inst.IsOpen()
	}
	out["tr.finish_count"] = float64(trFinishCount)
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

type trPage struct{}

func (trPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(trPageMeta()) }

func trPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tour", Title: "Tour 漫游式引导",
		What: []string{
			"漫游式引导（对齐 antd Tour 6.5.1：打洞遮罩 + 引导卡片 title/description/cover/指示器/上下步）",
			"几何复用 G3 ComputeTourMaskHole/Panel：hole=target±gap(6)、radius=borderRadiusLG=8、panel 宽 520",
			"卡片分区：close/title/description/cover/indicators/actions；点击路由 G3 Next/Prev/Close/ClickHole 语义",
			"未实现：cover 图片(DIFF-001)/classNames(DIFF-002)/getPopupContainer(DIFF-003)/动效(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: trBasic, Note: "官方 basic：3 步引导 + 打洞 + 指示器。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trBasic) }},
			{Title: trPrimary, Note: "官方 type=primary：主色卡片。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trPrimary) }},
			{Title: trNoMask, Note: "官方 non-modal：无遮罩。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trNoMask) }},
			{Title: trPlace, Note: "官方 placement=right：右侧放置。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trPlace) }},
		},
		API: tourAPITable(),
	}
}

func trRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range trFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Tour(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "tour", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tour/testdata/spec_golden/tour_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tour/testdata/spec_golden/tour_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTour(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(trPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tour", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tour — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tour: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tr-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tour: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-tour", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTour(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tour-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tour — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, trPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tour fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tour fp: run:", err)
		os.Exit(1)
	}
}
