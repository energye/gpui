//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Progress 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// classNames(DIFF-002)/自定义 format 函数(DIFF-003) 挂账。
//
//	go run ./examples/kit/progress [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	prLine     = "线形"
	prSteps    = "分段"
	prCircle   = "环形"
	prStatus   = "状态"
	prGradient = "渐变"
	prInfo     = "信息位置"
	prDash     = "仪表盘"
)

type prFixture struct {
	ID    string
	Demo  string
	Props kit.ProgressProps
}

func prFixtures() []prFixture {
	def := kit.DefaultProgressProps()

	f0 := def
	f0.TrackID = "pr#0"
	f0.Percent = 30

	f1 := def
	f1.TrackID = "pr#1"
	f1.Percent = 50
	f1.Steps = 5

	f2 := def
	f2.TrackID = "pr#2"
	f2.Type = "circle"
	f2.Percent = 75

	f3 := def
	f3.TrackID = "pr#3"
	f3.Percent = 70
	f3.Status = "exception"

	f4 := def
	f4.TrackID = "pr#4"
	f4.Percent = 99.9
	f4.StrokeGradient = &kit.ProgressGradient{Stops: map[string]string{"0%": "#108ee9", "100%": "#87d068"}}

	f5 := def
	f5.TrackID = "pr#5"
	f5.Percent = 50
	f5.Status = "active"
	f5.StrokeGradient = &kit.ProgressGradient{From: "#108ee9", To: "#87d068"}

	f6 := def
	f6.TrackID = "pr#6"
	f6.Type = "circle"
	f6.Percent = 90
	f6.StrokeGradient = &kit.ProgressGradient{Stops: map[string]string{"0%": "#108ee9", "100%": "#87d068"}}

	f7 := def
	f7.TrackID = "pr#7"
	f7.Type = "circle"
	f7.Percent = 93
	f7.StrokeGradient = &kit.ProgressGradient{Stops: map[string]string{"0%": "#87d068", "50%": "#ffe58f", "100%": "#ffccc7"}}

	f8 := def
	f8.TrackID = "pr#8"
	f8.Percent = 60
	f8.PercentPosition = &kit.ProgressPercentPosition{Align: "center", Type: "inner"}

	f9 := def
	f9.TrackID = "pr#9"
	f9.Percent = 60
	f9.PercentPosition = &kit.ProgressPercentPosition{Align: "start", Type: "outer"}

	f10 := def
	f10.TrackID = "pr#10"
	f10.Type = "dashboard"
	f10.Percent = 75
	f10.GapPlacement = "bottom"

	f11 := def
	f11.TrackID = "pr#11"
	f11.Type = "dashboard"
	f11.Percent = 75
	f11.GapPlacement = "top"

	return []prFixture{
		{ID: "pr#0", Demo: prLine, Props: f0},
		{ID: "pr#1", Demo: prSteps, Props: f1},
		{ID: "pr#2", Demo: prCircle, Props: f2},
		{ID: "pr#3", Demo: prStatus, Props: f3},
		{ID: "pr#4", Demo: prGradient, Props: f4},
		{ID: "pr#5", Demo: prGradient, Props: f5},
		{ID: "pr#6", Demo: prGradient, Props: f6},
		{ID: "pr#7", Demo: prGradient, Props: f7},
		{ID: "pr#8", Demo: prInfo, Props: f8},
		{ID: "pr#9", Demo: prInfo, Props: f9},
		{ID: "pr#10", Demo: prDash, Props: f10},
		{ID: "pr#11", Demo: prDash, Props: f11},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range prFixtures() {
		id := fmt.Sprintf("pr#%d.", i)
		inst := kit.BuildProgress(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"percent"] = inst.Percent()
		out[id+"type"] = f.Props.Type
		out[id+"status"] = f.Props.Status
		out[id+"steps"] = f.Props.Steps
		align, typ := kit.ProgressPercentPositionResolved(f.Props)
		out[id+"info_align"] = align
		out[id+"info_type"] = typ
		out[id+"gap_placement"] = kit.ProgressGapPlacement(f.Props)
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

type prPage struct{}

func (prPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(prPageMeta()) }

func prPageMeta() doc.Meta {
	return doc.Meta{
		ID: "progress", Title: "Progress 进度条",
		What: []string{
			"进度条（对齐 antd Progress 6.5.1：line/circle/dashboard + 分段 + status）",
			"几何官方 prepareComponentToken verbatim（defaultColor=colorInfo、remainingColor=colorFillSecondary、lineBorderRadius=100、circleTextColor=colorText、line 高 medium 8/small 6）",
			"实例模式：line 轨道+填充条（steps 分段）+ 右侧信息；circle/dashboard 圆弧+中心信息",
			"渐变：strokeColor object（from/to/direction 与多停靠点百分比）——line 沿进度方向线性、circle/dashboard 水平线性（SVG x1=100%→x2=0%）；status=active 仅 line 扫光（colorBgContainer，2.4s/motionEaseOutQuint）",
			"信息位置：line percentPosition（align/start/center/end，inner/outer）；仪表盘 gapPlacement（top/bottom/start/end，默认 bottom）；classNames 保留 C11",
		},
		Demos: []doc.Demo{
			{Title: prLine, Note: "官方 line：30% 线形。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prLine) }},
			{Title: prSteps, Note: "官方 steps：5 段 50%。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prSteps) }},
			{Title: prCircle, Note: "官方 circle：环形 75%。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prCircle) }},
			{Title: prStatus, Note: "官方 exception：异常态红条。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prStatus) }},
			{Title: prGradient, Note: "官方 gradient-line：双色渐变线 99.9%、active 双色渐变线 50%、环形双色 90%、环形三色 93%。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prGradient) }},
			{Title: prInfo, Note: "官方 info-position：inner center / outer start。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prInfo) }},
			{Title: prDash, Note: "官方 dashboard：gapPlacement bottom/top。", Build: func(ctx kit.BuildContext) kit.Widget { return prRow(prDash) }},
		},
		API: progressAPITable(),
	}
}

func prRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range prFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Progress(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "progress", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/progress/testdata/spec_golden/progress_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/progress/testdata/spec_golden/progress_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunProgress(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(prPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-progress", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit progress — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, prPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "progress: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pr-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "progress: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-progress", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunProgress(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-progress-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit progress — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, prPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "progress fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "progress fp: run:", err)
		os.Exit(1)
	}
}
