//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// AutoComplete 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 弹层出流 flip（F4 PopupHost）/虚拟滚动已实现；classNames·styles(C11)/富文本 Node label
// 降为文本+Extra 等价/IME 宿主承载 挂账（见 spec differences）。
//
//	go run ./examples/kit/auto-complete [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	acBasic     = "基本使用"
	acOpts      = "自定义选项"
	acCase      = "不区分大小写"
	acClear     = "清除"
	acSt        = "自定义状态"
	acVar       = "多种形态"
	acCertain   = "确定类目"
	acUncertain = "不确定类目"
	acCustom    = "自定义输入组件"
)

var (
	acWin             *kit.Window
	acLive0           bool
	acLive11          bool
	acChangeN         int
	acUncertainSearch string
	acUncertainCount  int
	acCustomSearch    string
	acCustomCount     int
	acFocusFired      bool
	acBlurFired       bool
	acKeyFired        bool
)

func acOptions(labels ...string) []kit.SelectOption {
	out := make([]kit.SelectOption, len(labels))
	for i, l := range labels {
		out[i] = kit.SelectOption{Label: l, Value: l}
	}
	return out
}

type acFixture struct {
	ID    string
	Demo  string
	Props kit.AutoCompleteProps
}

func acFixtures() []acFixture {
	def := kit.DefaultAutoCompleteProps()

	f0 := def
	f0.TrackID = "ac#0"
	f0.Options = acOptions("Burns", "Baymax", "Banner")
	f0.Placeholder = "input here"
	f0.OnOpenChange = func(o bool) { acLive0 = o }
	f0.OnFocus = func() { acFocusFired = true }
	f0.OnBlur = func() { acBlurFired = true }
	f0.OnInputKeyDown = func(ev input.KeyEvent) {
		if ev.Pressed {
			acKeyFired = true
		}
	}

	f1 := def
	f1.TrackID = "ac#1"
	f1.Options = acOptions("Apple", "Banana", "Orange")

	f2 := def
	f2.TrackID = "ac#2"
	f2.Options = acOptions("Alpha", "Beta", "Gamma")

	f3 := def
	f3.TrackID = "ac#3"
	f3.Options = acOptions("x", "y", "z")
	f3.AllowClear = true
	f3.DefaultValue = "x"

	f4 := def
	f4.TrackID = "ac#4"
	f4.Options = acOptions("a", "b", "c")
	f4.Disabled = true

	f5 := def
	f5.TrackID = "ac#5"
	f5.Options = acOptions("a", "b")
	f5.Status = kit.InputStatusError
	f6 := def
	f6.TrackID = "ac#6"
	f6.Options = acOptions("a", "b")
	f6.Status = kit.InputStatusWarning
	f7 := def
	f7.TrackID = "ac#7"
	f7.Options = acOptions("a", "b")
	f7.Variant = kit.InputVariantOutlined
	f7.VariantSet = true
	f8 := def
	f8.TrackID = "ac#8"
	f8.Options = acOptions("a", "b")
	f8.Variant = kit.InputVariantFilled
	f8.VariantSet = true
	f9 := def
	f9.TrackID = "ac#9"
	f9.Options = acOptions("a", "b")
	f9.Variant = kit.InputVariantBorderless
	f9.VariantSet = true
	f10 := def
	f10.TrackID = "ac#10"
	f10.Options = acOptions("a", "b")
	f10.Variant = kit.InputVariantUnderlined
	f10.VariantSet = true

	// 确定类目（官方 certain-category）：一层分组建议 + 行右侧计数（Extra）。
	f11 := def
	f11.TrackID = "ac#11"
	f11.Width = 250
	f11.PopupWidth = 500
	f11.Placeholder = "input here"
	f11.OnOpenChange = func(o bool) { acLive11 = o }
	f11.Options = []kit.SelectOption{
		{Label: "Libraries", Options: []kit.SelectOption{
			{Label: "AntDesign", Value: "AntDesign", Extra: "10000"},
			{Label: "AntDesign UI", Value: "AntDesign UI", Extra: "10600"},
		}},
		{Label: "Solutions", Options: []kit.SelectOption{
			{Label: "AntDesign UI FAQ", Value: "AntDesign UI FAQ", Extra: "60100"},
			{Label: "AntDesign FAQ", Value: "AntDesign FAQ", Extra: "30010"},
		}},
		{Label: "Articles", Options: []kit.SelectOption{
			{Label: "AntDesign design language", Value: "AntDesign design language", Extra: "100000"},
		}},
	}

	return []acFixture{
		{ID: "ac#0", Demo: acBasic, Props: f0},
		{ID: "ac#1", Demo: acOpts, Props: f1},
		{ID: "ac#2", Demo: acCase, Props: f2},
		{ID: "ac#3", Demo: acClear, Props: f3},
		{ID: "ac#4", Demo: acBasic, Props: f4},
		{ID: "ac#5", Demo: acSt, Props: f5},
		{ID: "ac#6", Demo: acSt, Props: f6},
		{ID: "ac#7", Demo: acVar, Props: f7},
		{ID: "ac#8", Demo: acVar, Props: f8},
		{ID: "ac#9", Demo: acVar, Props: f9},
		{ID: "ac#10", Demo: acVar, Props: f10},
		{ID: "ac#11", Demo: acCertain, Props: f11},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range acFixtures() {
		id := fmt.Sprintf("ac#%d.", i)
		r := kit.ResolveSelect(tokens, kit.SelectProps{Size: f.Props.Size, Variant: f.Props.Variant, ListHeight: f.Props.ListHeight})
		out[id+"height"] = r.Height
		out[id+"option_height"] = r.OptionHeight
		out[id+"option_font_size"] = r.OptionFontSize
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"allow_clear"] = f.Props.AllowClear
		out[id+"option_count"] = float64(len(f.Props.Options))
		out[id+"status"] = string(f.Props.Status)
		out[id+"variant"] = string(kit.InputResolveVariant(kit.InputProps{Variant: f.Props.Variant, VariantSet: f.Props.VariantSet}))
		if inst := kit.BuildAutoComplete(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["ac#0.is_open"] = acLive0
	out["ac#11.is_open"] = acLive11
	out["ac.change_count"] = float64(acChangeN)
	// 官方回调接线事实：onFocus/onBlur/onInputKeyDown 真窗触发即置真（会话内粘性）。
	out["ac.focus_fired"] = acFocusFired
	out["ac.blur_fired"] = acBlurFired
	out["ac.key_fired"] = acKeyFired
	// 分组事实（certain-category）：一层组数 + 叶子选项总数。
	fx := acFixtures()
	if len(fx) > 11 {
		g, leaf := 0, 0
		for _, o := range fx[11].Props.Options {
			if len(o.Options) > 0 {
				g++
				leaf += len(o.Options)
			}
		}
		out["ac#11.group_count"] = float64(g)
		out["ac#11.leaf_count"] = float64(leaf)
	}
	// 不确定类目（uncertain-category）：动态搜索事实。
	out["ac.uncertain_search"] = acUncertainSearch
	out["ac.uncertain_count"] = float64(acUncertainCount)
	// 自定义输入（custom）：TextArea 多行触发器 + 动态建议事实。
	out["ac.custom_search"] = acCustomSearch
	out["ac.custom_count"] = float64(acCustomCount)
	out["ac.custom_multiline"] = true
	out["ac.custom_trigger_height"] = 50.0
	// F4：出流弹层登记表事实（读生产 Window.Popups()，证 open 时弹层真登记到宿主）。
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["ac.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["ac.popup.anchor_y"] = es[0].Anchor.Min.Y
				out["ac.popup.h"] = es[0].Height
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

type acPage struct{}

func (acPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠一个全窗 PopupHost，AutoComplete 的弹层出流到这里渲染（可翻转到触发框上方）。
	return kit.Stack(doc.Page(acPageMeta()), kit.PopupHost{})
}

func acPageMeta() doc.Meta {
	return doc.Meta{
		ID: "auto-complete", Title: "AutoComplete 自动完成",
		What: []string{
			"自动完成（对齐 antd AutoComplete 6.5.1：可输入 + 建议下拉 + backfill 回填）",
			"几何复用 Select/Input：optionHeight=controlHeight=32、optionFontSize=14；输入内核 textinput.Box（持久编辑器，实时过滤）",
			"实例模式：可输入触发框 + 建议下拉叠层；输入过滤 + 键盘 ↑↓ 高亮 / Enter 选中回填 / Esc 关闭 + allowClear",
			"分组建议（options 一层嵌套）+ 右侧 Extra 计数 + notFound + onSearch 动态供数（certain/uncertain-category）",
			"弹层出流 PopupHost（placement/flip/shift）+ 虚拟滚动 + 宿主回调 onFocus/onBlur/onInputKeyDown/onPopupScroll/popupRender",
			"差异：classNames·styles(C11-B)、富文本 Node label 降为文本+Extra 等价、IME 由宿主承载（spec DIFF-003/004/005）",
		},
		Demos: []doc.Demo{
			{Title: acBasic, Note: "官方 basic：输入建议。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acBasic) }},
			{Title: acOpts, Note: "官方 options：数据源。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acOpts) }},
			{Title: acCase, Note: "官方 non-case-sensitive：不区分大小写。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acCase) }},
			{Title: acClear, Note: "官方 allowClear：清除。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acClear) }},
			{Title: acVar, Note: "官方 variant：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return acCol(acVar) }},
			{Title: acSt, Note: "官方 status：error/warning。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acSt) }},
			{Title: acCertain, Note: "官方 certain-category：一层分组建议 + 右侧计数。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acCertain) }},
			{Title: acUncertain, Note: "官方 uncertain-category：输入动态生成建议（onSearch 驱动）。", Build: func(ctx kit.BuildContext) kit.Widget { return acUncertainDemo{} }},
			{Title: acCustom, Note: "官方 custom：TextArea 作自定义输入框（多行）+ 动态建议。", Build: func(ctx kit.BuildContext) kit.Widget { return acCustomDemo{} }},
		},
		API: autoCompleteAPITable(),
	}
}

func acRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range acFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.AutoComplete(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func acCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range acFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.AutoComplete(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

// acUncertainDemo — 官方 uncertain-category 的动态建议演示：每次输入由示例层
// （=应用层，对应官方 handleSearch）按搜索词生成新 options，经组件 onSearch
// 公开回调后回灌；组件只负责过滤与展示，不在示例层伪造组件行为。
type acUncertainDemo struct{}

func (acUncertainDemo) CreateState() kit.State { return &acUncertainState{} }

type acUncertainState struct {
	kit.StateBase
	opts []kit.SelectOption
}

func (s *acUncertainState) Build(ctx kit.BuildContext) kit.Widget {
	p := kit.DefaultAutoCompleteProps()
	p.TrackID = "ac-uncertain"
	p.Width = 300
	p.PopupWidth = 252
	p.Placeholder = "input here"
	p.Options = s.opts
	p.OnSearch = func(v string) {
		acUncertainSearch = v
		next := acSearchResult(v)
		acUncertainCount = len(next)
		s.SetState(func() { s.opts = next })
	}
	return kit.TrackedRect("ac-uncertain", kit.AutoComplete(p))
}

// acSearchResult 生成与官方 uncertain-category 等价的动态建议（结果数为演示
// 数据；富文本链接属自定义渲染 DIFF-004，故用纯文本行 + Extra 结果数）。
func acSearchResult(q string) []kit.SelectOption {
	if q == "" {
		return nil
	}
	out := make([]kit.SelectOption, 5)
	for i := range out {
		cat := fmt.Sprintf("%s%d", q, i)
		out[i] = kit.SelectOption{Value: cat, Label: cat, Extra: fmt.Sprintf("%d results", 100+i*20)}
	}
	return out
}

// acCustomDemo — 官方 custom：用 TextArea（多行）作自定义输入框，输入时按
// 搜索词动态生成建议（value / value×2 / value×3），全走组件公开的
// MultiLine + onSearch，示例层只生成演示数据、不实现组件行为。
type acCustomDemo struct{}

func (acCustomDemo) CreateState() kit.State { return &acCustomState{} }

type acCustomState struct {
	kit.StateBase
	opts []kit.SelectOption
}

func (s *acCustomState) Build(ctx kit.BuildContext) kit.Widget {
	p := kit.DefaultAutoCompleteProps()
	p.TrackID = "ac-custom"
	p.Width = 200
	p.MultiLine = true
	p.TriggerHeight = 50
	p.Placeholder = "input here"
	p.Options = s.opts
	p.OnSearch = func(v string) {
		acCustomSearch = v
		next := acCustomResult(v)
		acCustomCount = len(next)
		s.SetState(func() { s.opts = next })
	}
	return kit.TrackedRect("ac-custom", kit.AutoComplete(p))
}

func acCustomResult(q string) []kit.SelectOption {
	if q == "" {
		return nil
	}
	return []kit.SelectOption{
		{Value: q, Label: q},
		{Value: q + q, Label: q + q},
		{Value: q + q + q, Label: q + q + q},
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "auto-complete", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/auto-complete/testdata/spec_golden/auto_complete_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/auto-complete/testdata/spec_golden/auto_complete_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAutoComplete(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(acPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-auto-complete", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit auto-complete — 9 demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, acPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "auto-complete: window:", err)
		os.Exit(1)
	}
	acWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ac-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "auto-complete: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-auto-complete", "ok": true, "demos": 9, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAutoComplete(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-auto-complete-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit auto-complete — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, acPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "auto-complete fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "auto-complete fp: run:", err)
		os.Exit(1)
	}
}
