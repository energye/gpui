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
	pgBasic      = "基本"
	pgMany       = "更多"
	pgChanger    = "size changer/quick jumper"
	pgResponsive = "响应式"
	pgItemRender = "自定义页码"
)

var (
	pgLastPage    int
	pgItemPage    int
	pgChangeCount int
	pgSizeLive    int
)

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
	f0.OnChange = func(page, size int) { pgLastPage = page; pgChangeCount++ }

	f1 := def
	f1.TrackID = "pg#1"
	f1.Total = 500
	f1.CurrentSet = true
	f1.Current = 6
	f1.OnChange = func(page, size int) { pgLastPage = page; pgChangeCount++ }

	f2 := def
	f2.TrackID = "pg#2"
	f2.Total = 500
	f2.ShowSizeChanger = true
	f2.ShowQuickJumper = true
	f2.ShowTotal = true
	f2.OnChange = func(page, size int) { pgLastPage = page; pgChangeCount++ }
	f2.OnShowSizeChange = func(cur, size int) { pgSizeLive = size }

	f3 := def
	f3.TrackID = "pg#3"
	f3.Total = 50
	f3.Responsive = true
	f3.Screens = kit.ScreensOf(500)

	f4 := def
	f4.TrackID = "pg#4"
	f4.Total = 500
	f4.CurrentSet, f4.Current = true, 6
	f4.OnChange = func(page, size int) { pgItemPage = page }
	f4.ItemRender = func(page int, itemType kit.PaginationItemType, original kit.Widget) kit.Widget {
		switch itemType {
		case kit.PaginationItemPrev:
			return kit.TrackedRect("pg#4-prev", kit.Text("Prev", kit.TextSize(12)))
		case kit.PaginationItemNext:
			return kit.TrackedRect("pg#4-next", kit.Text("Next", kit.TextSize(12)))
		}
		return nil // 页码项保持内置绘制
	}

	return []pgFixture{
		{ID: "pg#0", Demo: pgBasic, Props: f0},
		{ID: "pg#1", Demo: pgMany, Props: f1},
		{ID: "pg#2", Demo: pgChanger, Props: f2},
		{ID: "pg#3", Demo: pgResponsive, Props: f3},
		{ID: "pg#4", Demo: pgItemRender, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	r := kit.ResolvePagination(tokens)
	for i, f := range pgFixtures() {
		id := fmt.Sprintf("pg#%d.", i)
		inst := kit.BuildPagination(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"page_count"] = float64(inst.PageCount())
		out[id+"current"] = float64(inst.Current())
		out[id+"item_size"] = kit.PaginationItemSize(f.Props, r.ItemSize, r.ItemSizeSM, r.ItemSizeLG)
		out[id+"gap"] = r.ItemGap
		out[id+"radius"] = r.Radius
		out[id+"active_color"] = r.ItemActiveColor
		out[id+"item_bg"] = r.ItemBg
		out[id+"border"] = r.Border
		out[id+"item_render"] = f.Props.ItemRender != nil
	}
	out["pg.last_page"] = float64(pgLastPage)
	out["pg#4.last_page"] = float64(pgItemPage)
	out["pg.size_live"] = float64(pgSizeLive)
	out["pg.change_count"] = float64(pgChangeCount)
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
			"分页器（对齐 antd Pagination 6.5.1：页码列表 + prev/next 图标 + 省略号 + 尺寸）",
			"官方几何：itemSize=controlHeight 32（small 24 / large 40，compact 28）、项间距 marginXS 8（compact 4）、圆角 6、页码项白底+选中主色描边、prev/next 无边框图标（12px）、激活文字 colorPrimary",
			"实例模式：页码计算（首末页常显 + 当前页±窗口 + 省略号）；点击项命中区切页（受控只回调）",
			"响应式：xs 视口且未显式尺寸→small 档（item 24）；size changer/quick jumper 已实现；itemRender Widget 槽（prev/next 自定义）；classNames 按 C11 收窄",
		},
		Demos: []doc.Demo{
			{Title: pgBasic, Note: "官方 basic：total 50 五页。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgBasic) }},
			{Title: pgMany, Note: "官方 more：total 500 当前第 6 页省略号。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgMany) }},
			{Title: pgChanger, Note: "官方 size changer/quick jumper：每页条数切换 chip + 跳至 [N] 页输入 + 总数。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgChanger) }},
			{Title: pgResponsive, Note: "官方 responsive：500px 视口未设尺寸→small（item 24）。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgResponsive) }},
			{Title: pgItemRender, Note: "官方 itemRender：prev/next 自定义文字（页码项保留内置绘制）。", Build: func(ctx kit.BuildContext) kit.Widget { return pgRow(pgItemRender) }},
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
		Title: "gpui kit pagination — 2 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-pagination", "ok": true, "demos": 2, "spec": "v2"})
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
