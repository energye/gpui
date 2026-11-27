//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Cascader 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 多选/搜索/异步 loadData 已实现；classNames(DIFF-002)/自定义渲染(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/cascader [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	caBasic    = "基本"
	caDefault  = "默认值"
	caDisabled = "禁用选项"
	caChange   = "点选每级"
	caMultiple = "多选"
	caSearch   = "搜索"
	caLazy     = "异步加载"
)

var (
	caLive4Open  bool
	caLive8Query string
	caLive8Open  bool
)

type caFixture struct {
	ID    string
	Demo  string
	Props kit.CascaderProps
}

func caOptions() []kit.CascaderOption {
	return []kit.CascaderOption{
		{Value: "zhejiang", Label: "Zhejiang", Children: []kit.CascaderOption{
			{Value: "hangzhou", Label: "Hangzhou", Children: []kit.CascaderOption{
				{Value: "xihu", Label: "West Lake"},
			}},
		}},
		{Value: "jiangsu", Label: "Jiangsu", Children: []kit.CascaderOption{
			{Value: "nanjing", Label: "Nanjing", Children: []kit.CascaderOption{
				{Value: "zhonghuamen", Label: "Zhong Hua Men"},
			}},
		}},
	}
}

func caFixtures() []caFixture {
	def := kit.DefaultCascaderProps()

	f0 := def
	f0.TrackID = "ca#0"
	f0.Options = caOptions()
	f0.Placeholder = "Please select"

	f1 := def
	f1.TrackID = "ca#1"
	f1.Options = caOptions()
	f1.DefaultValue = []string{"zhejiang", "hangzhou", "xihu"}

	f2 := def
	f2.TrackID = "ca#2"
	f2.Options = []kit.CascaderOption{
		{Value: "zhejiang", Label: "Zhejiang", Children: []kit.CascaderOption{
			{Value: "hangzhou", Label: "Hangzhou", Disabled: true},
		}},
		{Value: "jiangsu", Label: "Jiangsu"},
	}

	f3 := def
	f3.TrackID = "ca#3"
	f3.Options = caOptions()
	f3.ChangeOnSelect = true

	// 可交互实例（初始关闭、非受控）：点击开合，验证 onChanged 重建真渲染。
	f4 := def
	f4.TrackID = "ca#4"
	f4.Options = caOptions()
	f4.Placeholder = "Please select"
	f4.OnOpenChange = func(o bool) { caLive4Open = o }

	// 多选：默认选中两条路径，展开面板显示勾选（官方 multiple）。
	f5 := def
	f5.TrackID = "ca#5"
	f5.Options = caOptions()
	f5.Multiple = true
	f5.Placeholder = "Please select"
	f5.DefaultMultiValue = [][]string{
		{"zhejiang", "hangzhou", "xihu"},
		{"jiangsu", "nanjing", "zhonghuamen"},
	}

	// 搜索：showSearch + 受控搜索词 "zh"，展开显示扁平过滤结果（官方 search）。
	f6 := def
	f6.TrackID = "ca#6"
	f6.Options = caOptions()
	f6.ShowSearch = true
	f6.Placeholder = "Please select"
	f6.SearchValueSet = true
	f6.SearchValue = "zh"

	// 搜索键入（非受控，放首屏基本段）：K8 收尾——焦点通道修复后的真窗键入用例。
	f8 := def
	f8.TrackID = "ca#8"
	f8.Options = caOptions()
	f8.ShowSearch = true
	f8.Placeholder = "Please select"
	f8.OnSearch = func(t string) { caLive8Query = t }
	f8.OnOpenChange = func(o bool) { caLive8Open = o }

	return []caFixture{
		{ID: "ca#0", Demo: caBasic, Props: f0},
		{ID: "ca#1", Demo: caDefault, Props: f1},
		{ID: "ca#2", Demo: caDisabled, Props: f2},
		{ID: "ca#3", Demo: caChange, Props: f3},
		{ID: "ca#4", Demo: caBasic, Props: f4},
		{ID: "ca#5", Demo: caMultiple, Props: f5},
		{ID: "ca#6", Demo: caSearch, Props: f6},
		{ID: "ca#8", Demo: caBasic, Props: f8},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range caFixtures() {
		id := fmt.Sprintf("ca#%d.", i)
		out[id+"width"] = f.Props.Width
		out[id+"change_on_select"] = f.Props.ChangeOnSelect
		inst := kit.BuildCascader(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"is_open"] = inst.IsOpen()
		out[id+"value_len"] = len(inst.Value())
		out[id+"multi_len"] = len(inst.MultiValue())
		out[id+"search_len"] = len(inst.SearchText())
	}
	out["ca#4.is_open"] = caLive4Open
	out["ca.live8_query"] = caLive8Query
	out["ca.live8_open"] = caLive8Open
	out["ca.lazy_loading"] = caLazyLoading
	out["ca.lazy_loaded"] = caLazyLoaded
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["ca.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["ca.popup.h"] = es[0].Height
				out["ca.popup.w"] = es[0].Width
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

type caPage struct{}

func (caPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(caPageMeta()), kit.PopupHost{})
}

func caPageMeta() doc.Meta {
	return doc.Meta{
		ID: "cascader", Title: "Cascader 级联选择",
		What: []string{
			"级联选择（对齐 antd Cascader 6.5.1：触发框 + 多列级联下拉 + 选中路径高亮）",
			"几何官方 prepareComponentToken verbatim（controlWidth=184、controlItemWidth=111、dropdownHeight=180、optionHeight=controlHeight=32、optionPadH=paddingSM=12、menuPadding=paddingXXS=4）；触发框复用 Input 几何",
			"实例模式：点击有子节点→展开下一列，点击叶子→取值并关闭；changeOnSelect 点选每级即取值；allowClear 清除",
			"多选（multiple：触发框 tags + 面板勾选 + 保持展开）/ 搜索（showSearch：触发框内可编辑输入 + 扁平过滤结果）/ 异步加载（loadData：spinner + 子级回填）",
			"未实现：classNames/styles(CSS)/portal 自定义渲染(DIFF-002/003)/展开动效(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: caBasic, Note: "官方 basic：三列级联，展开首列。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caBasic) }},
			{Title: caDefault, Note: "官方 default-value：默认选中浙江/杭州/西湖。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caDefault) }},
			{Title: caDisabled, Note: "官方 disabled-option：禁用节点不可选。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caDisabled) }},
			{Title: caChange, Note: "官方 change-on-select：点选每级即取值。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caChange) }},
			{Title: caMultiple, Note: "官方 multiple：多路径 tags + 面板勾选，保持展开。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caMultiple) }},
			{Title: caSearch, Note: "官方 search：输入过滤，扁平匹配路径。", Build: func(ctx kit.BuildContext) kit.Widget { return caRow(caSearch) }},
			{Title: caLazy, Note: "官方 lazy-load：点击加载子级（spinner 600ms）。", Build: func(ctx kit.BuildContext) kit.Widget { return caLazyDemo{} }},
		},
		API: cascaderAPITable(),
	}
}

func caRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range caFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Cascader(f.Props)))
	}
	if len(items) == 0 {
		return kit.SizedBox(0, 0, nil)
	}
	return kit.ColumnSpacing(12, items...)
}

// ---- 异步加载（官方 loadData）：宿主帧计时 600ms 模拟请求，期间组件显示 spinner。 ----

var (
	caLazyLoading bool
	caLazyLoaded  bool
)

type caLazyDemo struct{}

func (caLazyDemo) CreateState() kit.State { return &caLazyState{} }

type caLazyState struct {
	kit.StateBase
	win     *kit.Window
	tk      *caLazyTicker
	opts    []kit.CascaderOption
	pending bool
	elapsed float64
	loading bool
}

type caLazyTicker struct{ s *caLazyState }

func (t *caLazyTicker) Tick(dt float64) bool {
	s := t.s
	if !s.pending {
		return false
	}
	s.elapsed += dt
	if s.elapsed < 0.6 {
		return true
	}
	s.pending = false
	s.loading = false
	caLazyLoading = false
	for i := range s.opts {
		if s.opts[i].Value == "lazy" {
			s.opts[i].Children = []kit.CascaderOption{
				{Value: "child1", Label: "Child 1", IsLeaf: true},
				{Value: "child2", Label: "Child 2", IsLeaf: true},
			}
		}
	}
	caLazyLoaded = true
	if s.win != nil {
		s.win.RemoveTicker(t)
	}
	s.SetState(func() {})
	return false
}

func (s *caLazyState) Build(ctx kit.BuildContext) kit.Widget {
	if s.win == nil {
		s.win = ctx.Window()
	}
	if s.tk == nil {
		s.tk = &caLazyTicker{s: s}
	}
	if s.opts == nil {
		s.opts = []kit.CascaderOption{
			{Value: "lazy", Label: "Lazy Load"},
			{Value: "leaf", Label: "Leaf", IsLeaf: true},
		}
	}
	p := kit.DefaultCascaderProps()
	p.TrackID = "ca#7"
	p.Options = s.opts
	p.Placeholder = "Please select"
	p.LoadData = func(selected []kit.CascaderOption) {
		s.loading = true
		s.pending = true
		s.elapsed = 0
		caLazyLoading = true
		if s.win != nil && s.tk != nil {
			s.win.AddTicker(s.tk)
		}
		s.SetState(func() {})
	}
	return kit.TrackedRect("ca#7", kit.Cascader(p))
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "cascader", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/cascader/testdata/spec_golden/cascader_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/cascader/testdata/spec_golden/cascader_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCascader(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(caPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-cascader", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit cascader — 7 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, caPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "cascader: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ca-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "cascader: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-cascader", "ok": true, "demos": 7, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCascader(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-cascader-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit cascader — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, caPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "cascader fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "cascader fp: run:", err)
		os.Exit(1)
	}
}
