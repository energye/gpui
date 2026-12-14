//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Splitter 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// classNames(DIFF-003) 挂账；collapsible/lazy/draggerIcon/collapsibleIcon 已实现。
//
//	go run ./examples/kit/splitter [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	slBasic       = "基本用法"
	slVertical    = "垂直方向"
	slCollapsible = "可折叠"
	slDragger     = "自定义拖拽/双击"
)

var (
	slResizeCount    int
	slResizeEndCount int
	slLastSizes      []float64
	slCollapseCount  int
	slCollapseSizes  []float64
	slDoubleClick    int
)

type slFixture struct {
	ID    string
	Demo  string
	Props kit.SplitterProps
}

func slFixtures() []slFixture {
	def := kit.DefaultSplitterProps()

	f0 := def
	f0.TrackID = "sl#0"
	f0.Width = 1152
	f0.Height = 200
	f0.Panels = []kit.SplitterPanel{{DefaultSizePct: 40, MinPct: 20, MaxPct: 70}, {}}
	f0.OnResize = func(sizes []float64) { slResizeCount++; slLastSizes = append([]float64(nil), sizes...) }
	f0.OnResizeEnd = func(sizes []float64) { slResizeEndCount++; slLastSizes = append([]float64(nil), sizes...) }

	f1 := def
	f1.TrackID = "sl#1"
	f1.Orientation = "vertical"
	f1.Width = 720
	f1.Height = 200
	f1.Panels = []kit.SplitterPanel{{}, {}}
	f1.OnResize = func(sizes []float64) { slResizeCount++; slLastSizes = append([]float64(nil), sizes...) }
	f1.OnResizeEnd = func(sizes []float64) { slResizeEndCount++; slLastSizes = append([]float64(nil), sizes...) }

	f2 := def
	f2.TrackID = "sl#2"
	f2.Width, f2.Height = 1152, 200
	f2.Panels = []kit.SplitterPanel{{DefaultSizePct: 50, Collapsible: true}, {Collapsible: true}}
	f2.OnCollapse = func(collapsed []bool, sizes []float64) {
		slCollapseCount++
		slCollapseSizes = append([]float64(nil), sizes...)
	}

	f3 := def
	f3.TrackID = "sl#3"
	f3.Width, f3.Height = 1152, 200
	f3.Panels = []kit.SplitterPanel{{DefaultSizePct: 50}, {}}
	f3.DraggerIcon = kit.TrackedRect("sl#3.dragger-icon", kit.Text("⋮", kit.TextSize(14)))
	f3.OnDraggerDoubleClick = func(int) { slDoubleClick++ }

	return []slFixture{
		{ID: "sl#0", Demo: slBasic, Props: f0},
		{ID: "sl#1", Demo: slVertical, Props: f1},
		{ID: "sl#2", Demo: slCollapsible, Props: f2},
		{ID: "sl#3", Demo: slDragger, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	r := kit.ResolveSplitter(tokens)
	for i, f := range slFixtures() {
		id := fmt.Sprintf("sl#%d.", i)
		inst := kit.BuildSplitter(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		sizes := inst.Sizes()
		out[id+"panels"] = float64(len(f.Props.Panels))
		out[id+"vertical"] = kit.SplitterIsVertical(f.Props)
		out[id+"first_size"] = sizes[0]
		out[id+"bar"] = r.BarSize
		out[id+"trigger"] = r.TriggerSize
		out[id+"draggable"] = r.DraggableSize
		out[id+"line_color"] = r.LineColor
		out[id+"handle_color"] = r.HandleColor
		out[id+"collapse_zones"] = float64(len(inst.CollapseZones()))
		out[id+"dragger_icon"] = f.Props.DraggerIcon != nil
	}
	out["sl.resize_count"] = float64(slResizeCount)
	out["sl.resize_end_count"] = float64(slResizeEndCount)
	first := 0.0
	if len(slLastSizes) > 0 {
		first = slLastSizes[0]
	}
	out["sl.first_size_after"] = first
	out["sl.collapse_count"] = float64(slCollapseCount)
	out["sl.double_click_count"] = float64(slDoubleClick)
	out["sl.collapse_first"] = -1.0
	if len(slCollapseSizes) > 0 {
		out["sl.collapse_first"] = slCollapseSizes[0]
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

type slPage struct{}

func (slPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(slPageMeta()) }

func slPageMeta() doc.Meta {
	return doc.Meta{
		ID: "splitter", Title: "Splitter 分隔面板",
		What: []string{
			"分隔面板（对齐 antd Splitter 6.5.1：可拖拽调整面板大小 + 水平/垂直 + min/max 阈值）",
			"官方几何：splitBarSize=2（分隔线）、splitTriggerSize=6（拖拽柄）、splitBarDraggableSize=20（手柄长度）；线色 controlItemBgHover（hover/active 用 controlItemBgActive）、手柄 colorFill、拖动预览 colorPrimary",
			"面板内容按 Panels 顺序承载 children；拖拽条命中区内拖动调整相邻面板（min/max 钳制），OnResize/Start/End 回调",
			"collapsible 折叠、draggerIcon 自定义拖拽图标、onDraggerDoubleClick 已接；lazy 延迟渲染/拖动预览线/classNames 保留",
		},
		Demos: []doc.Demo{
			{Title: slBasic, Note: "官方 size：两面板 40% / 60%，min 20 max 70。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slBasic, ctx) }},
			{Title: slVertical, Note: "官方 vertical：垂直两面板 50/50。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slVertical, ctx) }},
			{Title: slCollapsible, Note: "collapsible：点击 bar 两侧折叠/恢复，OnCollapse 回调。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slCollapsible, ctx) }},
			{Title: slDragger, Note: "draggerIcon：自定义拖拽图标；双击 bar 触发 OnDraggerDoubleClick。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slDragger, ctx) }},
		},
		API: splitterAPITable(),
	}
}

func slPanelBox(label string, t theme.Tokens) kit.Widget {
	return kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimaryBg},
		kit.Center(kit.Text(label, kit.TextColor(t.ColorText))))
}

func slRow(demo string, ctx kit.BuildContext) kit.Widget {
	var items []kit.Widget
	t := ctx.Theme()
	labels := []string{"First", "Second"}
	for _, f := range slFixtures() {
		if f.Demo != demo {
			continue
		}
		kids := make([]kit.Widget, len(f.Props.Panels))
		for i := range f.Props.Panels {
			kids[i] = slPanelBox(labels[i%len(labels)], t)
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Splitter(f.Props, kids...)))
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
	specPath := filepath.Join("examples", "kit", "splitter", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/splitter/testdata/spec_golden/splitter_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/splitter/testdata/spec_golden/splitter_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSplitter(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(slPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-splitter", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit splitter — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, slPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "splitter: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sl-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "splitter: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-splitter", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSplitter(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-splitter-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit splitter — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, slPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "splitter fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "splitter fp: run:", err)
		os.Exit(1)
	}
}
