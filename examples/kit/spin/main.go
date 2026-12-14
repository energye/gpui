//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Spin 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 包裹内容(DIFF-002)/custom indicator(DIFF-003)/classNames(DIFF-004) 挂账。
//
//	go run ./examples/kit/spin [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	spBasic  = "基本"
	spTip    = "带描述"
	spSize   = "尺寸"
	spPct    = "百分比"
	spNested = "包裹内容"
	spCustom     = "自定义指示符"
	spFullscreen = "全屏"
)

var spFullscreenOn bool

type spFixture struct {
	ID    string
	Demo  string
	Props kit.SpinProps
}

func spFixtures() []spFixture {
	def := kit.DefaultSpinProps()

	f0 := def
	f0.TrackID = "sp#0"

	f1 := def
	f1.TrackID = "sp#1"
	f1.Description = "Loading..."

	f2 := def
	f2.TrackID = "sp#2"
	f2.Size = "large"

	f3 := def
	f3.TrackID = "sp#3"
	f3.Percent = 50
	f3.PercentSet = true

	f4 := def
	f4.TrackID = "sp#4"
	f4.Children = []kit.Widget{kit.TrackedRect("sp#4.child",
		kit.SizedBox(360, 120, kit.DecoratedBox(kit.PrimDecorSpec{Bg: kit.DefaultScopeCtx().Theme.ColorFillAlter},
			kit.Center(kit.Text("Content", kit.TextSize(14))))))}

	f5 := def
	f5.TrackID = "sp#5"
	f5.Indicator = kit.TrackedRect("sp#5.indicator", kit.Text("Loading…", kit.TextSize(14)))

	return []spFixture{
		{ID: "sp#0", Demo: spBasic, Props: f0},
		{ID: "sp#1", Demo: spTip, Props: f1},
		{ID: "sp#2", Demo: spSize, Props: f2},
		{ID: "sp#3", Demo: spPct, Props: f3},
		{ID: "sp#4", Demo: spNested, Props: f4},
		{ID: "sp#5", Demo: spCustom, Props: f5},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range spFixtures() {
		id := fmt.Sprintf("sp#%d.", i)
		inst := kit.BuildSpin(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"spinning"] = inst.IsSpinning()
		out[id+"size"] = f.Props.Size
		out[id+"percent"] = f.Props.Percent
		out[id+"has_children"] = len(f.Props.Children) > 0
		out[id+"custom_indicator"] = f.Props.Indicator != nil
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

func spFullscreenCard(ctx kit.BuildContext) kit.Widget {
	children := []kit.Widget{kit.TrackedRect("sp-fullscreen-toggle", kit.GestureBox(kit.Text("Show fullscreen loading (2s)"),
		kit.GestureProps{Label: "sp-fullscreen-toggle", OnTap: func() {
			spFullscreenOn = true
			w := ctx.Window()
			if w == nil {
				return
			}
			w.Rebuild()
			w.Post(func() {
				time.AfterFunc(2*time.Second, func() {
					w.Post(func() {
						spFullscreenOn = false
						w.Rebuild()
					})
				})
			})
		}}))}
	if spFullscreenOn {
		children = append(children, kit.Spin(kit.SpinProps{Fullscreen: true, Spinning: true, TrackID: "sp#fullscreen"}))
	}
	return kit.ColumnSpacing(8, children...)
}

type spPage struct{}

func (spPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(spPageMeta()), kit.PopupHost{})
}

func spPageMeta() doc.Meta {
	return doc.Meta{
		ID: "spin", Title: "Spin 加载中",
		What: []string{
			"加载指示器（对齐 antd Spin 6.5.1：旋转环 + 描述 + percent + 尺寸）",
			"几何官方 prepareComponentToken verbatim（dotSize=controlHeightLG/2=20/dotSizeSM=controlHeightLG*0.35=14/dotSizeLG=controlHeight=32、spinDotDefault=colorTextDescription）",
			"实例模式：圆弧环（静态表示 spinner 一帧）+ 描述文本 + percent；spinning=false 不渲染",
			"包裹内容：Children 由 Spin 居中承载 spinner；custom indicator：Indicator Widget 槽；fullscreen 走 PopupHost 窗口遮罩；classNames(DIFF-004) 保留 C11",
		},
		Demos: []doc.Demo{
			{Title: spBasic, Note: "官方 basic：默认 spinner。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spBasic) }},
			{Title: spTip, Note: "官方 tip：带描述。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spTip) }},
			{Title: spSize, Note: "官方 size：large 大号。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spSize) }},
			{Title: spPct, Note: "官方 percent：50% 进度。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spPct) }},
			{Title: spNested, Note: "包裹内容：Spin 覆盖在 Content 上，spinner 居中。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spNested) }},
			{Title: spCustom, Note: "custom indicator：Indicator Widget 槽替代内置 spinner。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spCustom) }},
			{Title: spFullscreen, Note: "官方 fullscreen：点击文字显示 2 秒窗口级 Loading 遮罩（PopupHost）。", Build: func(ctx kit.BuildContext) kit.Widget { return spFullscreenCard(ctx) }},
		},
		API: spinAPITable(),
	}
}

func spRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range spFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Spin(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "spin", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/spin/testdata/spec_golden/spin_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/spin/testdata/spec_golden/spin_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSpin(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(spPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-spin", Theme: uitest.ThemeTokens(*themeName)}
	if *auditReal {
		// 动效窗审计：旋转相位会扰动 ink/帧断言，审计车道 reduced-motion 冻结；
		// 动效本身由单测 + 普通真窗（无 audit 参数）观察。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit spin — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, spPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "spin: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sp-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "spin: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-spin", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSpin(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-spin-fp", Theme: uitest.ThemeTokens(themeName),
		Motion: kit.MotionConfig{Enabled: true, ReducedMotion: true}} // 动效窗：指纹车道 reduced-motion 冻结
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit spin — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, spPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "spin fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "spin fp: run:", err)
		os.Exit(1)
	}
}
