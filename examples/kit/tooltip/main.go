//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tooltip 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 12向定位/overflow(DIFF-001 F4)/web 专属(DIFF-002)/classNames(DIFF-003)/动效locale(DIFF-004) 挂账。
//
//	go run ./examples/kit/tooltip [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	ttBasic = "基本"
	ttPlace = "位置"
	ttArrow = "箭头"
	ttColor = "多彩样式"
	ttDis   = "隐藏后不消失"
)

var (
	ttWin   *kit.Window
	ttLive0 bool
	ttLive1 bool
)

type ttFixture struct {
	ID    string
	Demo  string
	Props kit.TooltipProps
}

func ttFixtures() []ttFixture {
	def := kit.DefaultTooltipProps()

	f0 := def
	f0.TrackID = "tt#0"
	f0.Title = "prompt text"
	f0.Open = true
	f0.OpenSet = true // 窗内常显便于断言（真窗点击用例走 toggle）
	f0.OnOpenChange = func(o bool) { ttLive0 = o }

	f1 := def
	f1.TrackID = "tt#1"
	f1.Title = "top tooltip"
	f1.Placement = kit.TooltipTop
	f1.Trigger = "click"
	f1.OnOpenChange = func(o bool) { ttLive1 = o }

	f2 := def
	f2.TrackID = "tt#2"
	f2.Title = "no arrow"
	f2.Arrow = false
	f2.ArrowSet = true

	f3 := def
	f3.TrackID = "tt#3"
	f3.Title = "colorful"
	f3.Color = "#ff4d4f"

	f4 := def
	f4.TrackID = "tt#4"
	f4.Title = "" // 空 title 不显示（官方 disabled 语义）

	return []ttFixture{
		{ID: "tt#0", Demo: ttBasic, Props: f0},
		{ID: "tt#1", Demo: ttPlace, Props: f1},
		{ID: "tt#2", Demo: ttArrow, Props: f2},
		{ID: "tt#3", Demo: ttColor, Props: f3},
		{ID: "tt#4", Demo: ttDis, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range ttFixtures() {
		id := fmt.Sprintf("tt#%d.", i)
		r := kit.ResolveTooltip(tokens, f.Props)
		out[id+"max_width"] = r.MaxWidth
		out[id+"radius"] = r.Radius
		out[id+"pad_h"] = r.PadH
		out[id+"pad_v"] = r.PadV
		out[id+"font_size"] = r.FontSize
		out[id+"arrow_size"] = r.ArrowSize
		out[id+"placement"] = string(kit.TooltipPlacementOf(f.Props))
		out[id+"arrow"] = kit.TooltipArrowVisible(f.Props)
		out[id+"color"] = f.Props.Color
		out[id+"title"] = f.Props.Title
		if inst := kit.BuildTooltip(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["tt#1.is_open"] = ttLive1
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

type ttPage struct{}

func (ttPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(ttPageMeta()) }

func ttPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tooltip", Title: "Tooltip 文字提示",
		What: []string{
			"文字提示（对齐 antd Tooltip 6.5.1：title 气泡 + 箭头 + placement 12 向 + trigger）",
			"几何官方 prepareComponentToken verbatim：maxWidth=250、radius=borderRadius=6、padH=paddingXS=8、padV=paddingXXS=4、fontSize=14、bg=colorBgSpotlight",
			"实例模式：触发内容 + 气泡叠层（placement 偏移）；Build 时向窗口注册 popup 浮层计数（K4 采集接线）",
			"未实现：12 向精确定位/overflow(F4)/web 专属/classNames/动效locale",
		},
		Demos: []doc.Demo{
			{Title: ttBasic, Note: "官方 basic：常显气泡。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttBasic) }},
			{Title: ttPlace, Note: "官方 placement：top 定位。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttPlace) }},
			{Title: ttArrow, Note: "官方 arrow：无箭头。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttArrow) }},
			{Title: ttColor, Note: "官方 colorful：自定义底色。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttColor) }},
			{Title: ttDis, Note: "官方 disabled：空 title 不显示。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttDis) }},
		},
		API: tooltipAPITable(),
	}
}

func ttRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range ttFixtures() {
		if f.Demo != demo {
			continue
		}
		p := f.Props
		if p.Child == nil {
			p.Child = kit.Text("hover me", kit.TextSize(13))
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Tooltip(p)))
	}
	return kit.RowSpacing(48, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "tooltip", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tooltip/testdata/spec_golden/tooltip_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tooltip/testdata/spec_golden/tooltip_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTooltip(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(ttPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tooltip", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tooltip — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ttPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooltip: window:", err)
		os.Exit(1)
	}
	ttWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tt-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tooltip: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-tooltip", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTooltip(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tooltip-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tooltip — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ttPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooltip fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tooltip fp: run:", err)
		os.Exit(1)
	}
}
