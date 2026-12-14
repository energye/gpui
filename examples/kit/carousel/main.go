//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Carousel 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// adaptiveHeight/waitForAnimate + draggable 挂账。
//
//	go run ./examples/kit/carousel [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	csBasic   = "基本"
	csArrows  = "带箭头"
	csTop     = "顶部指示点"
	csFade     = "渐变"
	csDot      = "点进度"
	csAdaptive = "自适应高度"
)

type csFixture struct {
	ID    string
	Demo  string
	Props kit.CarouselProps
}

func csPanels() []kit.CarouselPanel {
	return []kit.CarouselPanel{
		{Title: "1", Body: "Slide 1"},
		{Title: "2", Body: "Slide 2"},
		{Title: "3", Body: "Slide 3"},
		{Title: "4", Body: "Slide 4"},
	}
}

func csFixtures() []csFixture {
	def := kit.DefaultCarouselProps()

	f0 := def
	f0.TrackID = "cs#0"
	f0.Panels = csPanels()

	f1 := def
	f1.TrackID = "cs#1"
	f1.Arrows = true
	f1.Panels = csPanels()

	f2 := def
	f2.TrackID = "cs#2"
	f2.DotPlacement = "top"
	f2.Panels = csPanels()

	f3 := def
	f3.TrackID = "cs#3"
	f3.Fade = true
	f3.Effect = "fade"
	f3.Panels = csPanels()

	f4 := def
	f4.TrackID = "cs#4"
	f4.Autoplay = true
	f4.DotDuration = true
	f4.AutoplaySpeed = 5000
	f4.Panels = csPanels()

	f5 := def
	f5.TrackID = "cs#5"
	f5.AdaptiveHeight = true
	f5.CurrentSet = true
	f5.Current = 1
	f5.Panels = []kit.CarouselPanel{{Title: "1", Body: "Slide 1"}, {Body: "Slide 2 body only"}, {Title: "3", Body: "Slide 3 with a longer body line"}}

	return []csFixture{
		{ID: "cs#0", Demo: csBasic, Props: f0},
		{ID: "cs#1", Demo: csArrows, Props: f1},
		{ID: "cs#2", Demo: csTop, Props: f2},
		{ID: "cs#3", Demo: csFade, Props: f3},
		{ID: "cs#4", Demo: csDot, Props: f4},
		{ID: "cs#5", Demo: csAdaptive, Props: f5},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range csFixtures() {
		id := fmt.Sprintf("cs#%d.", i)
		inst := kit.BuildCarousel(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"panels"] = inst.PanelCount()
		out[id+"current"] = inst.Current()
		out[id+"arrows"] = f.Props.Arrows
		out[id+"dot_placement"] = f.Props.DotPlacement
		out[id+"dot_duration"] = f.Props.DotDuration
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

type csPage struct{}

func (csPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(csPageMeta()) }

func csPageMeta() doc.Meta {
	return doc.Meta{
		ID: "carousel", Title: "Carousel 走马灯",
		What: []string{
			"走马灯（对齐 antd Carousel 6.5.1：当前面板 + 指示点 + 箭头 + 切换）",
			"几何官方 prepareComponentToken verbatim（arrowSize=16、dotWidth=16/dotHeight=3/dotActiveWidth=24、dotGap=marginXXS=4、dotOffset=12、arrowOffset=marginXS=8）",
			"实例模式：当前面板居中 + 指示点（bottom/top）+ 箭头点击切换（infinite 循环）",
			"dotDuration：autoplay={{dotDuration:true}} 时激活点内进度填充（autoplaySpeed/ease-out）；已实现 adaptiveHeight/waitForAnimate；余 draggable(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: csBasic, Note: "官方 basic：4 面板 + 底部指示点。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csBasic) }},
			{Title: csArrows, Note: "官方 arrows：左右箭头。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csArrows) }},
			{Title: csTop, Note: "官方 placement：顶部指示点。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csTop) }},
			{Title: csFade, Note: "官方 fade：渐变切换（静态画当前面板）。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csFade) }},
			{Title: csDot, Note: "官方 dot-duration：autoplay 5s + 激活指示点进度填充。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csDot) }},
			{Title: csAdaptive, Note: "官方 adaptiveHeight：高度随当前 slide 内容自适应；waitForAnimate 防切换打断。", Build: func(ctx kit.BuildContext) kit.Widget { return csRow(csAdaptive) }},
		},
		API: carouselAPITable(),
	}
}

func csRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range csFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Carousel(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "carousel", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/carousel/testdata/spec_golden/carousel_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/carousel/testdata/spec_golden/carousel_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCarousel(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(csPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-carousel", Theme: uitest.ThemeTokens(*themeName)}
	if *auditReal {
		// 动效窗审计：autoplay/点进度相位会扰动帧断言，审计车道 reduced-motion 冻结。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit carousel — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, csPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "carousel: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cs-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "carousel: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-carousel", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCarousel(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-carousel-fp", Theme: uitest.ThemeTokens(themeName)}
	cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true} // 指纹车道冻结 autoplay/点进度
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit carousel — fingerprint", Width: windowW, Height: windowH,
		Decorations: false, Resizable: false,
	}, csPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "carousel fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "carousel fp: run:", err)
		os.Exit(1)
	}
}
