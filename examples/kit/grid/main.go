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
// 响应式对象写法(DIFF-002)/classNames(DIFF-003) 挂账；push/pull 相对位移已接。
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
	grBasic   = "基础栅格"
	grGutter  = "区块间隔"
	grJustify = "对齐"
)

type grFixture struct {
	ID    string
	Demo  string
	Props kit.RowProps
	Rows  [][]int
}

const grRowWidth = 1152.0

func grFixtures() []grFixture {
	def := kit.DefaultRowProps()
	def.Width = grRowWidth

	f0 := def
	f0.TrackID = "gr#0"

	f1 := def
	f1.TrackID = "gr#1"
	f1.Gutter = 16

	f2 := def
	f2.TrackID = "gr#2"
	f2.Justify = kit.FlexJustifyCenter
	f2.JustifySet = true

	return []grFixture{
		{ID: "gr#0", Demo: grBasic, Props: f0, Rows: [][]int{{24}, {12, 12}, {8, 8, 8}, {6, 6, 6, 6}}},
		{ID: "gr#1", Demo: grGutter, Props: f1, Rows: [][]int{{6, 6, 6, 6}}},
		{ID: "gr#2", Demo: grJustify, Props: f2, Rows: [][]int{{4, 4, 4, 4}}},
	}
}

func grCell(span int, label string) kit.Widget {
	t := theme.DefaultTokens()
	return kit.GridCol(kit.ColProps{Span: span},
		kit.Padding(kit.EdgeInsetsAll(8),
			kit.SizedBox(0, 40, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimaryBg, Radius: 4},
				kit.Center(kit.Text(label, kit.TextColor(t.ColorText)))))))
}

func grRowWidget(f grFixture) kit.Widget {
	var rows []kit.Widget
	for _, spans := range f.Rows {
		var cols []kit.Widget
		for _, sp := range spans {
			cols = append(cols, grCell(sp, fmt.Sprintf("col-%d", sp)))
		}
		rows = append(rows, kit.GridRow(f.Props, cols...))
	}
	return kit.ColumnSpacing(12, rows...)
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range grFixtures() {
		id := fmt.Sprintf("gr#%d.", i)
		cols := 0
		sum := 0
		for _, row := range f.Rows {
			cols += len(row)
			for _, sp := range row {
				sum += sp
			}
		}
		out[id+"gutter"] = f.Props.Gutter
		out[id+"gutter_pad"] = f.Props.Gutter / 2
		out[id+"wrap"] = kit.RowWrap(f.Props)
		out[id+"cols"] = float64(cols)
		out[id+"span_sum"] = float64(sum)
		out[id+"justify"] = int(f.Props.Justify)
		out[id+"row_w"] = f.Props.Width
		out[id+"col6_w"] = f.Props.Width / kit.GridColumns * 6
	}
	// 响应式断点：span=6 + xs24 sm12 md8 lg6 xl4 xxl2 在六个宽度下的命中 span。
	sample := kit.ColProps{Span: 6, XS: 24, SM: 12, MD: 8, LG: 6, XL: 4, XXL: 2}
	widths := []float64{400, 600, 800, 1100, 1300, 1700}
	for i, wgt := range widths {
		out[fmt.Sprintf("gr.bp%d", i)] = float64(kit.ResolveColSpan(sample, wgt))
	}
	out["gr.bp_xs"] = kit.GridBreakpointWidth(kit.GridXS)
	out["gr.bp_sm"] = kit.GridBreakpointWidth(kit.GridSM)
	out["gr.bp_md"] = kit.GridBreakpointWidth(kit.GridMD)
	out["gr.bp_lg"] = kit.GridBreakpointWidth(kit.GridLG)
	out["gr.bp_xl"] = kit.GridBreakpointWidth(kit.GridXL)
	out["gr.bp_xxl"] = kit.GridBreakpointWidth(kit.GridXXL)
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

type grPage struct{}

func (grPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(grPageMeta()) }

func grPageMeta() doc.Meta {
	return doc.Meta{
		ID: "grid", Title: "Grid 栅格",
		What: []string{
			"栅格系统（对齐 antd Grid 6.5.1：24 栏 Row/Col + gutter/offset/order/justify/align + 响应式断点）",
			"列宽 = span/24 × 行宽；官方 gutter 模型：列内距 gutter/2（内容间距 = gutter，外缘不出血）；offset 以等宽占位列前移；justify/align 复用引擎 Flex",
			"响应式断点：xs 480 / sm 576 / md 768 / lg 992 / xl 1200 / xxl 1600 / xxxl 1920，命中最大断点生效",
			"已实现：push/pull 相对位移（RenderTransform 纯平移）；未实现：响应式对象写法(DIFF-002)/classNames(DIFF-003)/gutter 外缘负边距出血(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: grBasic, Note: "官方 basic：24/12/8/6 四种栏数。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grBasic) }},
			{Title: grGutter, Note: "官方 gutter：间隔 16，4 列 span 6。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grGutter) }},
			{Title: grJustify, Note: "官方 flex-align：居中（4 列 span 4）。", Build: func(ctx kit.BuildContext) kit.Widget { return grRow(grJustify) }},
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
		items = append(items, kit.TrackedRect(f.ID, grRowWidget(f)))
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
		Title: "gpui kit grid — 3 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-grid", "ok": true, "demos": 3, "spec": "v2"})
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
