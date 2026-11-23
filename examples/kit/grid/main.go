//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Grid 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// push/pull(DIFF-001)/响应式对象写法(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/grid [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	grBasic  = "基本"
	grGutter = "间隔"
	grOffset = "偏移"
	grJustify = "对齐"
)

func grCell(span int, label string) kit.Widget {
	t := theme.DefaultTokens()
	return kit.GridCol(kit.ColProps{Span: span},
		kit.Padding(kit.EdgeInsetsAll(8),
			kit.SizedBox(0, 40, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimaryBg, Radius: 4},
				kit.Center(kit.Text(label, kit.TextColor(t.ColorText)))))))
}

type grFixture struct {
	ID    string
	Demo  string
	Props kit.RowProps
	Spans []int
}

func grFixtures() []grFixture {
	def := kit.DefaultRowProps()
	def.Width = 720

	f0 := def
	f0.TrackID = "gr#0"

	f1 := def
	f1.TrackID = "gr#1"
	f1.Gutter = 16

	f2 := def
	f2.TrackID = "gr#2"

	f3 := def
	f3.TrackID = "gr#3"
	f3.Justify = kit.FlexJustifySpaceBetween

	return []grFixture{
		{ID: "gr#0", Demo: grBasic, Props: f0, Spans: []int{8, 8, 8}},
		{ID: "gr#1", Demo: grGutter, Props: f1, Spans: []int{6, 6, 6, 6}},
		{ID: "gr#2", Demo: grOffset, Props: f2, Spans: []int{12, 12}},
		{ID: "gr#3", Demo: grJustify, Props: f3, Spans: []int{6, 6}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range grFixtures() {
		id := fmt.Sprintf("gr#%d.", i)
		out[id+"gutter"] = f.Props.Gutter
		out[id+"wrap"] = kit.RowWrap(f.Props)
		out[id+"cols"] = len(f.Spans)
		out[id+"span_sum"] = sumSpans(f.Spans)
		out[id+"justify"] = int(f.Props.Justify)
	}
	return out
}

func sumSpans(s []int) int {
	n := 0
	for _, v := range s {
		n += v
	}
	return n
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

type grPage struct{}

func (grPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(grPageMeta()) }

func grPageMeta() doc.Meta {
	return doc.Meta{
		ID: "grid", Title: "Grid 栅格",
		What: []string{
			"栅格系统（对齐 antd Grid 6.5.1：24 栏 Row/Col + gutter/offset/order/justify/align）",
			"Col 宽 = span/24 × 行宽（flex 份额实现）；offset 前置 spacer；order 稳定排序；wrap 默认 true",
			"实例模式：Row 容器 + GridCol 列；justify/align 复用引擎 Flex（space-between 等）",
			"未实现：push/pull 相对位移(DIFF-001)/响应式对象写法(DIFF-002)/classNames(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: grBasic, Note: "官方 basic：3 列各 span 8。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grBasic) }},
			{Title: grGutter, Note: "官方 gutter：间隔 16，4 列各 span 6。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grGutter) }},
			{Title: grOffset, Note: "官方 offset：2 列各 span 12。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grOffset) }},
			{Title: grJustify, Note: "官方 justify：space-between。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grJustify) }},
		},
		API: gridAPITable(),
	}
}

func grRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range grFixtures() {
		if f.Demo != demo {
			continue
		}
		var cols []kit.Widget
		for i, sp := range f.Spans {
			cols = append(cols, grCell(sp, fmt.Sprintf("%d", i+1)))
		}
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(720, 0, kit.GridRow(f.Props, cols...))))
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
	specPath := filepath.Join("examples", "kit", "grid", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/grid/testdata/spec_golden/grid_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/grid/testdata/spec_golden/grid_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunGrid(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(grPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-grid", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit grid — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, grPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "grid: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-gr-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "grid: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-grid", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunGrid(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-grid-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit grid — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, grPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "grid fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "grid fp: run:", err)
		os.Exit(1)
	}
}
