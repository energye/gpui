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
	trBasic  = "基本"
	trNoMask = "非模态"
)

var (
	trNextCount   int
	trChangeCount int
	trCloseCount  int
)

type trFixture struct {
	ID    string
	Demo  string
	Props kit.TourProps
}

// trSteps mirrors the official basic demo steps against fixed targets inside
// the demo canvas (official targets are page buttons; the canvas stands in).
func trSteps() []kit.TourStepProps {
	targets := []kit.TourMaskRect{
		{X: 20, Y: 200, W: 80, H: 32},
		{X: 220, Y: 200, W: 60, H: 32},
		{X: 360, Y: 200, W: 72, H: 32},
	}
	titles := []string{"Upload File", "Save", "Other Actions"}
	descs := []string{"Put your files here.", "Save your changes.", "Click to see other actions."}
	steps := make([]kit.TourStepProps, len(targets))
	for i := range targets {
		steps[i] = kit.TourStepProps{
			Target: targets[i], TargetSet: true,
			Title: titles[i], Description: descs[i],
		}
	}
	steps[0].NextButtonProps = kit.TourButtonProps{OnClick: func() { trNextCount++ }}
	return steps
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
	f0.OnChange = func(int) { trChangeCount++ }
	f0.OnClose = func() { trCloseCount++ }

	f1 := def
	f1.TrackID = "tr#1"
	f1.Open = true
	f1.OpenSet = true
	f1.CurrentSet = true
	f1.Current = 0
	f1.Mask = false
	f1.MaskSet = true
	f1.Steps = trSteps()
	f1.OnChange = func(int) { trChangeCount++ }
	f1.OnClose = func() { trCloseCount++ }

	return []trFixture{
		{ID: "tr#0", Demo: trBasic, Props: f0},
		{ID: "tr#1", Demo: trNoMask, Props: f1},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ch := kit.ResolveTourChrome(tokens)
	for i, f := range trFixtures() {
		id := fmt.Sprintf("tr#%d.", i)
		inst := kit.BuildTour(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		hole := inst.HoleRect()
		panel := inst.PanelRect()
		out[id+"step_count"] = float64(inst.StepCount())
		out[id+"current"] = float64(inst.Current())
		out[id+"mask"] = f.Props.Mask
		out[id+"is_open"] = inst.IsOpen()
		out[id+"hole_x"] = hole.X
		out[id+"hole_y"] = hole.Y
		out[id+"hole_w"] = hole.W
		out[id+"hole_h"] = hole.H
		out[id+"hole_radius"] = hole.Radius
		out[id+"panel_x"] = panel.X
		out[id+"panel_y"] = panel.Y
		out[id+"panel_w"] = panel.W
		out[id+"panel_h"] = panel.H
		out[id+"panel_max"] = ch.MaxWidth
		out[id+"placement"] = string(panel.Placement)
		out[id+"radius"] = ch.Radius
		out[id+"pad"] = ch.Pad
		out[id+"pad_xs"] = ch.PadXS
		out[id+"close"] = ch.CloseSize
		out[id+"title_font"] = ch.TitleFont
		out[id+"desc_font"] = ch.DescFont
		out[id+"desc_line"] = ch.DescLine
		out[id+"arrow"] = ch.ArrowSize
		out[id+"panel_gap"] = ch.PanelGap
		out[id+"indicator"] = ch.Indicator
		out[id+"indicator_gap"] = ch.IndicatorGap
		out[id+"btn_h"] = ch.BtnH
		out[id+"btn_pad"] = ch.BtnPad
		out[id+"btn_radius"] = ch.BtnRadius
		out[id+"btn_gap"] = ch.BtnGap
		out[id+"header_h"] = inst.HeaderHeight()
		out[id+"footer_h"] = inst.FooterHeight()
	}
	out["tr.next_count"] = float64(trNextCount)
	out["tr.change_count"] = float64(trChangeCount)
	out["tr.close_count"] = float64(trCloseCount)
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
			"漫游式引导（对齐 antd Tour 6.5.1：打洞遮罩 + 引导卡片 title/description/indicators/actions）",
			"几何官方 style verbatim：hole=target±gap(6)、面板 fit-content 最大 520、圆角 8、内距 16（compact 8）、header 16/16/8、footer 8/16/16、关闭 22/20、指示点 6 + 间距 6、小按钮 24/21（内距 7/圆角 4/间距 8）",
			"面板到洞口 12、箭头 16；点击路由 G3 Next/Prev/Close/ClickHole",
			"未实现：cover 图片(DIFF-001)/classNames(DIFF-002)/getPopupContainer(DIFF-003)/动效(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: trBasic, Note: "官方 basic：3 步引导 + 打洞 + 指示器。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trBasic) }},
			{Title: trNoMask, Note: "官方 non-modal：无遮罩引导。", Build: func(ctx kit.BuildContext) kit.Widget { return trRow(trNoMask) }},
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
	if *auditReal {
		// 动效窗审计：洞口过渡相位会扰动帧断言，审计车道 reduced-motion 冻结。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tour — 2 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-tour", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTour(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tour-fp", Theme: uitest.ThemeTokens(themeName)}
	cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true} // 指纹车道冻结洞口过渡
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
