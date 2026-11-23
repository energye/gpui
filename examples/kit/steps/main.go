//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Steps 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// inline/navigation/panel 类型(DIFF-001)/maxCount 聚合(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/steps [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	stBasic    = "基本"
	stError    = "错误态"
	stDot      = "点状"
	stVertical = "垂直"
)

type stFixture struct {
	ID    string
	Demo  string
	Props kit.StepsProps
}

func stItems() []kit.StepsItem {
	return []kit.StepsItem{
		{Title: "Finished", Description: "This is a description."},
		{Title: "In Process", SubTitle: "Left 00:00:08", Description: "This is a description."},
		{Title: "Waiting", Description: "This is a description."},
	}
}

func stFixtures() []stFixture {
	def := kit.DefaultStepsProps()

	f0 := def
	f0.TrackID = "st#0"
	f0.CurrentSet = true
	f0.Current = 1
	f0.Items = stItems()

	f1 := def
	f1.TrackID = "st#1"
	f1.CurrentSet = true
	f1.Current = 2
	f1.Status = kit.StepsError
	f1.StatusSet = true
	f1.Items = stItems()

	f2 := def
	f2.TrackID = "st#2"
	f2.Type = "dot"
	f2.CurrentSet = true
	f2.Current = 1
	f2.Items = stItems()

	f3 := def
	f3.TrackID = "st#3"
	f3.Orientation = "vertical"
	f3.CurrentSet = true
	f3.Current = 1
	f3.Items = stItems()

	return []stFixture{
		{ID: "st#0", Demo: stBasic, Props: f0},
		{ID: "st#1", Demo: stError, Props: f1},
		{ID: "st#2", Demo: stDot, Props: f2},
		{ID: "st#3", Demo: stVertical, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range stFixtures() {
		id := fmt.Sprintf("st#%d.", i)
		inst := kit.BuildSteps(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"steps"] = inst.StepCount()
		out[id+"current"] = inst.Current()
		out[id+"status"] = string(f.Props.Status)
		out[id+"vertical"] = kit.StepsIsVertical(f.Props)
		out[id+"type"] = f.Props.Type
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

type stPage struct{}

func (stPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(stPageMeta()) }

func stPageMeta() doc.Meta {
	return doc.Meta{
		ID: "steps", Title: "Steps 步骤条",
		What: []string{
			"步骤条（对齐 antd Steps 6.5.1：水平/垂直 + 图标/点状 + wait/process/finish/error 四态）",
			"几何官方 prepareComponentToken verbatim（iconSize=controlHeight=32/iconSizeSM=fontSizeHeading3=24/dotSize=controlHeight/4=8/titleLineHeight=32、waitIconBg=colorFillContent、finishIconBg=controlItemBgActive、finishBorder=colorPrimary）",
			"实例模式：图标圆（finish 勾/process 序号/wait 灰/error ×）+ 连接线；dot 类型圆点；点击项切步（onChange）",
			"未实现：inline/navigation/panel 类型(DIFF-001)/maxCount 聚合(DIFF-002)/classNames(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: stBasic, Note: "官方 basic：3 步当前第 2 步。", Build: func(ctx kit.BuildContext) kit.Widget { return stRow(stBasic) }},
			{Title: stError, Note: "官方 error：错误态步骤。", Build: func(ctx kit.BuildContext) kit.Widget { return stRow(stError) }},
			{Title: stDot, Note: "官方 progress-dot：点状步骤条。", Build: func(ctx kit.BuildContext) kit.Widget { return stRow(stDot) }},
			{Title: stVertical, Note: "官方 vertical：垂直步骤条。", Build: func(ctx kit.BuildContext) kit.Widget { return stRow(stVertical) }},
		},
		API: stepsAPITable(),
	}
}

func stRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range stFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Steps(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "steps", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/steps/testdata/spec_golden/steps_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/steps/testdata/spec_golden/steps_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSteps(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(stPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-steps", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit steps — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, stPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "steps: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-st-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "steps: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-steps", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSteps(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-steps-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit steps — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, stPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "steps fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "steps fp: run:", err)
		os.Exit(1)
	}
}
