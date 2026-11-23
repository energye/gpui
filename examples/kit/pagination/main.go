//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Pagination 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// size changer(DIFF-001)/quick jumper(DIFF-002)/classNames(DIFF-003) 挂账。
//
//	go run ./examples/kit/pagination [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	pgBasic = "基本"
	pgMany  = "多页"
	pgSmall = "小尺寸"
	pgDis   = "禁用"
)

var pgLastPage int

type pgFixture struct {
	ID    string
	Demo  string
	Props kit.PaginationProps
}

func pgFixtures() []pgFixture {
	def := kit.DefaultPaginationProps()

	f0 := def
	f0.TrackID = "pg#0"
	f0.Total = 50

	f1 := def
	f1.TrackID = "pg#1"
	f1.Total = 500
	f1.CurrentSet = true
	f1.Current = 6

	f2 := def
	f2.TrackID = "pg#2"
	f2.Total = 50
	f2.Size = "small"

	f3 := def
	f3.TrackID = "pg#3"
	f3.Total = 50
	f3.Disabled = true

	return []pgFixture{
		{ID: "pg#0", Demo: pgBasic, Props: f0},
		{ID: "pg#1", Demo: pgMany, Props: f1},
		{ID: "pg#2", Demo: pgSmall, Props: f2},
		{ID: "pg#3", Demo: pgDis, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range pgFixtures() {
		id := fmt.Sprintf("pg#%d.", i)
		inst := kit.BuildPagination(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"page_count"] = inst.PageCount()
		out[id+"current"] = inst.Current()
		out[id+"size"] = f.Props.Size
		out[id+"disabled"] = f.Props.Disabled
	}
	out["pg.last_page"] = float64(pgLastPage)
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

type pgPage struct{}

func (pgPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(pgPageMeta()) }

func pgPageMeta() doc.Meta {
	return doc.Meta{
		ID: "pagination", Title: "Pagination 分页",
		What: []string{
			"分页器（对齐 antd Pagination 6.5.1：页码列表 + prev/next + 省略号 + 尺寸）",
			"几何官方 prepareComponentToken verbatim（itemSize=controlHeight=32/itemSizeSM=24/itemSizeLG=40、itemActiveColor=colorPrimary、itemActiveBg=colorBgContainer、项间距 marginXS=8）",
			"实例模式：页码计算（首末页常显 + 当前页±窗口 + 省略号）；点击项命中区切页（受控只回调）",
			"未实现：size changer(DIFF-001)/quick jumper(DIFF-002)/classNames(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: pgBasic, Note: "官方 basic：total 50 五页。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgBasic) }},
			{Title: pgMany, Note: "官方 more：total 500 当前第 6 页省略号。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgMany) }},
			{Title: pgSmall, Note: "官方 mini：small 尺寸。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgSmall) }},
			{Title: pgDis, Note: "官方 disabled：禁用态。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgDis) }},
		},
		API: paginationAPITable(),
	}
}

func pgRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range pgFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Pagination(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "pagination", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/pagination/testdata/spec_golden/pagination_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/pagination/testdata/spec_golden/pagination_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunPagination(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(pgPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-pagination", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit pagination — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, pgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "pagination: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pg-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "pagination: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-pagination", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunPagination(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-pagination-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit pagination — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, pgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "pagination fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "pagination fp: run:", err)
		os.Exit(1)
	}
}
