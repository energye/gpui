//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// TreeSelect 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 已实现 搜索 showSearch / 异步加载 loadData / 空态 notFoundContent；
// 挂账 classNames/portal(DIFF-002)、
// 自定义渲染(DIFF-003)、动效(DIFF-004)。
//
//	go run ./examples/kit/tree-select [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	tsBasic    = "基本"
	tsCheck    = "可勾选"
	tsMultiple = "多选"
	tsExpand   = "默认展开"
	tsSearch   = "搜索"
	tsEmpty    = "空态"
	tsLazy     = "异步加载"
	tsLimit    = "数量限制"
)

var (
	tsLive4Open  bool
	tsLive8Query string
	tsLive8Open  bool
)

type tsFixture struct {
	ID    string
	Demo  string
	Props kit.TreeSelectProps
}

func tsTreeData() []kit.TreeSelectNode {
	return []kit.TreeSelectNode{
		{Value: "parent 1", Title: "parent 1", Children: []kit.TreeSelectNode{
			{Value: "parent 1-0", Title: "parent 1-0", Children: []kit.TreeSelectNode{
				{Value: "leaf1", Title: "leaf1"},
				{Value: "leaf2", Title: "leaf2"},
			}},
			{Value: "parent 1-1", Title: "parent 1-1", Children: []kit.TreeSelectNode{
				{Value: "leaf3", Title: "leaf3"},
			}},
		}},
	}
}

func tsFixtures() []tsFixture {
	def := kit.DefaultTreeSelectProps()

	f0 := def
	f0.TrackID = "ts#0"
	f0.TreeData = tsTreeData()
	f0.TreeDefaultExpandedKeys = []string{"parent 1"}
	f0.Placeholder = "Please select"

	f1 := def
	f1.TrackID = "ts#1"
	f1.TreeData = tsTreeData()
	f1.TreeCheckable = true
	f1.TreeLine = true
	f1.DefaultValue = []string{"leaf1", "leaf2"}
	f1.TreeDefaultExpandAll = true

	f2 := def
	f2.TrackID = "ts#2"
	f2.TreeData = tsTreeData()
	f2.Multiple = true
	f2.DefaultValue = []string{"leaf1"}
	f2.TreeDefaultExpandAll = true
	f2.TagRender = func(value, label string) kit.Widget {
		return kit.Text(label, kit.TextSize(12), kit.TextColor(kit.DefaultScopeCtx().Theme.ColorPrimary))
	}

	f3 := def
	f3.TrackID = "ts#3"
	f3.TreeData = tsTreeData()
	f3.TreeExpandAction = "click"
	f3.TreeDefaultExpandAll = true

	// 可交互实例（初始关闭、非受控）：点击开合，验证 onChanged 重建真渲染。
	f4 := def
	f4.TrackID = "ts#4"
	f4.TreeData = tsTreeData()
	f4.Placeholder = "Please select"
	f4.OnOpenChange = func(o bool) { tsLive4Open = o }

	// 搜索：showSearch + 受控查询词 "leaf"，命中叶子保留祖先链（官方 basic）。
	f5 := def
	f5.TrackID = "ts#5"
	f5.TreeData = tsTreeData()
	f5.ShowSearchSet = true
	f5.ShowSearch = true
	f5.SearchValueSet = true
	f5.SearchValue = "leaf"
	f5.Placeholder = "Please select"

	// 空态：无命中 → 下拉显示 notFoundContent（官方 locale，可自定义）。
	f6 := def
	f6.TrackID = "ts#6"
	f6.TreeData = tsTreeData()
	f6.ShowSearchSet = true
	f6.ShowSearch = true
	f6.SearchValueSet = true
	f6.SearchValue = "zzz"
	f6.NotFoundContentSet = true
	f6.NotFoundContent = "无匹配数据"
	f6.Placeholder = "Please select"

	// 真窗键入搜索（非受控）：OnSearch/OnOpenChange 观测，供真窗 text 注入用例。
	f7 := def
	f7.TrackID = "ts#8"
	f7.TreeData = tsTreeData()
	f7.ShowSearchSet = true
	f7.ShowSearch = true
	f7.Placeholder = "Please select"
	f7.OnSearch = func(t string) { tsLive8Query = t }
	f7.OnOpenChange = func(o bool) { tsLive8Open = o }

	f8 := def
	f8.TrackID = "ts#9"
	f8.TreeData = tsTreeData()
	f8.Multiple = true
	f8.MaxCount = 2
	f8.DefaultValue = []string{"leaf1"}
	f8.TreeDefaultExpandAll = true
	f8.Placeholder = "max 2"

	return []tsFixture{
		{ID: "ts#0", Demo: tsBasic, Props: f0},
		{ID: "ts#1", Demo: tsCheck, Props: f1},
		{ID: "ts#2", Demo: tsMultiple, Props: f2},
		{ID: "ts#3", Demo: tsExpand, Props: f3},
		{ID: "ts#4", Demo: tsBasic, Props: f4},
		{ID: "ts#5", Demo: tsSearch, Props: f5},
		{ID: "ts#6", Demo: tsEmpty, Props: f6},
		{ID: "ts#8", Demo: tsSearch, Props: f7},
		{ID: "ts#9", Demo: tsLimit, Props: f8},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range tsFixtures() {
		id := fmt.Sprintf("ts#%d.", i)
		out[id+"checkable"] = f.Props.TreeCheckable
		out[id+"multiple"] = f.Props.Multiple
		out[id+"width"] = f.Props.Width
		inst := kit.BuildTreeSelect(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"is_open"] = inst.IsOpen()
		out[id+"value_len"] = len(inst.Value())
		out[id+"expanded"] = len(inst.ExpandedKeys())
		out[id+"rows"] = float64(inst.RowCount())
		out[id+"search_len"] = len(inst.SearchText())
	}
	out["ts#4.is_open"] = tsLive4Open
	out["ts.live8_query"] = tsLive8Query
	out["ts.live8_open"] = tsLive8Open
	out["ts.lazy_loading"] = tsLazyLoading
	out["ts.lazy_loaded"] = tsLazyLoaded
	out["ts.lazy_open"] = tsLazyOpen
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["ts.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["ts.popup.h"] = es[0].Height
				out["ts.popup.w"] = es[0].Width
			}
		}
	}
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens, nil) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens, c.win) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type tsPage struct{}

func (tsPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(tsPageMeta()), kit.PopupHost{})
}

func tsPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tree-select", Title: "TreeSelect 树选择",
		What: []string{
			"树选择（对齐 antd TreeSelect 6.5.1：触发框 + 树下拉 + 单选/多选/勾选）",
			"几何复用 Tree initComponentToken（titleHeight=controlHeightSM=24、indentSize=24、nodeSelectedBg=controlItemBgActive）+ Input 触发框几何",
			"实例模式：树展平/缩进/展开 + 勾选父子联动（treeCheckStrictly 关）+ 单选/多选取值",
			"搜索（showSearch：触发框内可编辑输入 + 命中叶子保留祖先链）/ 异步加载（loadData：spinner + 子级回填）/ 空态（notFoundContent）",
			"未实现：虚拟滚动/受控 treeLoadedKeys/onPopupScroll(classNames 等平台项见 spec 差异表)",
		},
		Demos: []doc.Demo{
			{Title: tsBasic, Note: "官方 basic：单选树下拉。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsBasic) }},
			{Title: tsLazy, Note: "官方 async：loadData 异步加载子级，加载中显示 spinner。", Build: func(ctx kit.BuildContext) kit.Widget { return tsLazyDemo{} }},
			{Title: tsCheck, Note: "官方 checkable：勾选父子联动。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsCheck) }},
			{Title: tsMultiple, Note: "官方 multiple：多选（tag 链）。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsMultiple) }},
			{Title: tsExpand, Note: "官方 treeDefaultExpandAll：全展开。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsExpand) }},
			{Title: tsSearch, Note: "官方 basic/showSearch：输入过滤，命中叶子保留祖先链。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsSearch) }},
			{Title: tsEmpty, Note: "官方 notFoundContent：无命中时显示空态。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsEmpty) }},
			{Title: tsLimit, Note: "官方 maxCount：最多选 2 项，超出选择被忽略。", Build: func(ctx kit.BuildContext) kit.Widget { return tsRow(tsLimit) }},
		},
		API: treeSelectAPITable(),
	}
}

func tsRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tsFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.TreeSelect(f.Props)))
	}
	if len(items) == 0 {
		return kit.SizedBox(0, 0, nil)
	}
	return kit.ColumnSpacing(12, items...)
}

// ---- 异步加载（官方 loadData）：宿主帧计时 600ms 模拟请求，期间组件显示 spinner。 ----

var (
	tsLazyLoading bool
	tsLazyLoaded  bool
	tsLazyOpen    bool
)

type tsLazyDemo struct{}

func (tsLazyDemo) CreateState() kit.State { return &tsLazyState{} }

type tsLazyState struct {
	kit.StateBase
	win     *kit.Window
	tk      *tsLazyTicker
	data    []kit.TreeSelectNode
	target  string
	pending bool
	elapsed float64
}

type tsLazyTicker struct{ s *tsLazyState }

func (t *tsLazyTicker) Tick(dt float64) bool {
	s := t.s
	if !s.pending {
		return false
	}
	s.elapsed += dt
	if s.elapsed < 0.6 {
		return true
	}
	s.pending = false
	tsLazyLoading = false
	for i := range s.data {
		if s.data[i].Value == s.target {
			s.data[i].Children = []kit.TreeSelectNode{
				{Value: s.target + "-1", Title: "Tree Node", IsLeaf: true},
				{Value: s.target + "-2", Title: "Expand to load"},
			}
		}
	}
	tsLazyLoaded = true
	if s.win != nil {
		s.win.RemoveTicker(t)
	}
	s.SetState(func() {})
	return false
}

func (s *tsLazyState) Build(ctx kit.BuildContext) kit.Widget {
	if s.win == nil {
		s.win = ctx.Window()
	}
	if s.tk == nil {
		s.tk = &tsLazyTicker{s: s}
	}
	if s.data == nil {
		// 官方 async 初始树：两个未加载节点 + 一个真叶子。
		s.data = []kit.TreeSelectNode{
			{Value: "1", Title: "Expand to load"},
			{Value: "2", Title: "Expand to load"},
			{Value: "3", Title: "Tree Node", IsLeaf: true},
		}
	}
	p := kit.DefaultTreeSelectProps()
	p.TrackID = "ts#7"
	p.TreeData = s.data
	p.OnOpenChange = func(o bool) { tsLazyOpen = o }
	p.Placeholder = "Please select"
	p.LoadData = func(node kit.TreeSelectNode) {
		s.target = node.Value
		s.pending = true
		s.elapsed = 0
		tsLazyLoading = true
		if s.win != nil && s.tk != nil {
			s.win.AddTicker(s.tk)
		}
		s.SetState(func() {})
	}
	return kit.TrackedRect("ts#7", kit.TreeSelect(p))
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "tree-select", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tree-select/testdata/spec_golden/tree_select_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tree-select/testdata/spec_golden/tree_select_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTreeSelect(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tsPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tree-select", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tree-select — 7 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, tsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tree-select: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ts-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tree-select: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-tree-select", "ok": true, "demos": 7, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTreeSelect(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tree-select-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tree-select — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, tsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tree-select fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tree-select fp: run:", err)
		os.Exit(1)
	}
}
