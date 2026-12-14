//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Table 示例窗：doc 标准窗 + 46 张官方非 debug demo 卡 + 审计接线。
//
//	go run ./examples/kit/table [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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

var tbCtl = map[string]*kit.TableController{}

func tbController(id string) *kit.TableController {
	if c := tbCtl[id]; c != nil {
		return c
	}
	c := &kit.TableController{}
	// Typed ref verbs: ScrollTo/NativeElement are wired on the controller.
	c.ScrollTo(kit.TableScrollTo{TopSet: true, Top: 0})
	tbCtl[id] = c
	return c
}

func tbTracked(id string, w kit.Widget) kit.Widget {
	return kit.TrackedRect("tb-"+id, w)
}

type tbDemoDef struct {
	ID    string
	Title string
	Note  string
	Build func(ctx kit.BuildContext, refresh func()) kit.Widget
}

func tbDemos() []tbDemoDef {
	var out []tbDemoDef
	out = append(out, tbDemosBasic()...)
	out = append(out, tbDemosSelect()...)
	out = append(out, tbDemosFixed()...)
	out = append(out, tbDemosHooks()...)
	return out
}

func tbPageMeta(ctx kit.BuildContext) doc.Meta {
	demos := tbDemos()
	cards := make([]doc.Demo, 0, len(demos))
	for i := range demos {
		d := demos[i]
		cards = append(cards, doc.Demo{Title: d.Title, Note: d.Note, Build: func(ctx kit.BuildContext) kit.Widget {
			return tbDemoMount{def: d}
		}})
	}
	return doc.Meta{
		ID: "table", Title: "Table 表格",
		What: []string{
			"表格（对齐 antd Table 6.5.1：列/排序/筛选/选择/展开/树/合并/汇总/固定列/固定头/虚拟滚动）",
			"几何官方 prepareComponentToken verbatim（headerBg=fillAlter、行高=cellPaddingBlock×2+行盒 22、选择列宽=controlHeight、headerSplit=borderSecondary）",
			"组合行 + 双轴滚动视口 + ScrollSticky（固定列/页面固定表头）；单元格复用 Checkbox/Input/Button/Pagination/Empty/Spin",
			"已实现：单元格钩子(onCell/onHeaderCell)、expandable/rowSelection 细节、tableLayout auto；未实现：语义 classNames/styles(C11)、component-token(F6)、自定义省略 tooltip 浮层、拖拽幽灵层",
		},
		Demos: cards,
		API:   tableAPITable(),
	}
}

// tbDemoMount keeps demo-local state alive across Table-internal rebuilds.
type tbDemoMount struct {
	def tbDemoDef
}

func (m tbDemoMount) CreateState() kit.State { return &tbDemoMountState{def: m.def} }

type tbDemoMountState struct {
	kit.StateBase
	def     tbDemoDef
	refresh func()
}

func (s *tbDemoMountState) Build(ctx kit.BuildContext) kit.Widget {
	if s.refresh == nil {
		s.refresh = func() { s.SetState(func() {}) }
	}
	if s.def.Build == nil {
		return kit.SizedBox(0, 0, nil)
	}
	return s.def.Build(ctx, s.refresh)
}

type tbPage struct{}

func (tbPage) Build(ctx kit.BuildContext) kit.Widget { return kit.Stack(doc.Page(tbPageMeta(ctx)), kit.PopupHost{}) }

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for id, c := range tbCtl {
		out["tb."+id+".keys"] = joinKeys(c.RowKeys())
		out["tb."+id+".total"] = c.TotalRows()
		out["tb."+id+".visible"] = c.VisibleRows()
		out["tb."+id+".mounted"] = c.MountedRows()
		out["tb."+id+".page"] = c.CurrentPage()
		out["tb."+id+".selected"] = len(c.SelectedKeys())
		out["tb."+id+".sorters"] = joinKeys(c.ActiveSorters())
		out["tb."+id+".filters"] = filterSummary(c.ActiveFilters())
		out["tb."+id+".expanded"] = len(c.ExpandedKeys())
		out["tb."+id+".scroll_top"] = c.ScrollTop()
		out["tb."+id+".native"] = c.NativeElement() != nil
	}
	for k, fn := range tbExtraFacts {
		out["tb."+k] = fn()
	}
	r := kit.ResolveTable(tokens, kit.DefaultTableProps())
	out["tb.geo.pad_block"] = r.CellPadBlock
	out["tb.geo.pad_inline"] = r.CellPadInline
	out["tb.geo.row_h"] = r.RowExtent
	out["tb.geo.font"] = r.FontSize
	out["tb.geo.header_bg"] = r.HeaderBg
	out["tb.geo.border"] = r.BorderColor
	return out
}

var tbExtraFacts = map[string]func() any{}

func joinKeys(keys []string) string {
	out := ""
	for i, k := range keys {
		if i > 0 {
			out += ","
		}
		out += k
	}
	return out
}

func filterSummary(f map[string][]string) string {
	out := ""
	first := true
	for k, v := range f {
		if !first {
			out += ";"
		}
		first = false
		out += k + ":"
		for i, x := range v {
			if i > 0 {
				out += "|"
			}
			out += x
		}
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

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "table", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/table/testdata/spec_golden/table_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/table/testdata/spec_golden/table_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTable(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tbPage{}, uitest.ThemeTokens(*themeName), windowW, 60000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-table", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit table — 46 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "table: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tb-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
		go func() {
			for i := 0; i < 120; i++ {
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
		fmt.Fprintln(os.Stderr, "table: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-table", "ok": true, "demos": len(tbDemos()), "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTable(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-table-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit table — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "table fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "table fp: run:", err)
		os.Exit(1)
	}
}
