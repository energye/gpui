//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Select 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 浮层 flip(DIFF-001 F4)/虚拟滚动(DIFF-002)/classNames(DIFF-003)/自定义图标(DIFF-004)/
// web 专属(DIFF-005)/onClear(DIFF-006)/键盘导航(DIFF-007) 挂账。
//
//	go run ./examples/kit/select [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	selBasic  = "基本使用"
	selMulti  = "多选"
	selTags   = "标签"
	selSearch = "搜索"
	selSize   = "三种大小"
	selVar    = "形态变体"
	selSt     = "自定义状态"
	selMax    = "最大选中数量"
	selSuffix = "前后缀"
	selGroup  = "分组"
	selBig    = "大数据"
	selLabeled = "获得选项的文本"
	selToken  = "自动分词"
	selHide   = "隐藏已选择选项"
	selPlace  = "弹出位置"
)

var (
	selWin        *kit.Window
	selChangeN    int
	selLive0Open  bool // sel#0 展开态（真窗点击改写）
	selSearchText string
	selSearchN    int
	selLabeledText string // label-in-value 最近一次 {value,label}
	selTokenValues string // 自动分词最近一次值
	selPopupScrollN int   // 大数据下拉滚动回调次数
)

func selOpts(labels ...string) []kit.SelectOption {
	out := make([]kit.SelectOption, len(labels))
	for i, l := range labels {
		out[i] = kit.SelectOption{Label: l, Value: l}
	}
	return out
}

type selFixture struct {
	ID    string
	Demo  string
	Props kit.SelectProps
}

func selFixtures() []selFixture {
	def := kit.DefaultSelectProps()
	opts := selOpts("Lucy", "Jack", "Tom", "Jerry")

	f0 := def
	f0.TrackID = "sel#0"
	f0.Options = opts
	f0.Placeholder = "Select"
	f0.OnChange = func([]string) { selChangeN++ }
	f0.OnOpenChange = func(o bool) { selLive0Open = o }

	f1 := def
	f1.TrackID = "sel#1"
	f1.Options = opts
	f1.Mode = kit.SelectModeMultiple
	f1.Placeholder = "Multiple"

	f2 := def
	f2.TrackID = "sel#2"
	f2.Options = opts
	f2.Mode = kit.SelectModeTags
	f2.Placeholder = "Tags"

	f3 := def
	f3.TrackID = "sel#3"
	f3.Options = opts
	f3.ShowSearch = true
	f3.Placeholder = "Search"
	f3.OnSearch = func(s string) { selSearchText = s; selSearchN++ }

	f4 := def
	f4.TrackID = "sel#4"
	f4.Options = opts
	f4.AllowClear = true
	f4.DefaultValue = []string{"Lucy"}
	f4.DefaultSet = true

	f5 := def
	f5.TrackID = "sel#5"
	f5.Options = opts
	f5.Size = kit.InputSizeSmall

	f6 := def
	f6.TrackID = "sel#6"
	f6.Options = opts
	f6.Size = kit.InputSizeLarge

	f7 := def
	f7.TrackID = "sel#7"
	f7.Options = opts
	f7.Disabled = true

	f8 := def
	f8.TrackID = "sel#8"
	f8.Options = nil
	f8.Placeholder = "Empty"

	f9 := def
	f9.TrackID = "sel#9"
	f9.Options = nil
	f9.Placeholder = "Empty"
	f9.NotFoundContent = "No options"
	f9.NotFoundContentSet = true

	f10 := def
	f10.TrackID = "sel#10"
	f10.Options = opts
	f10.Variant = kit.InputVariantOutlined
	f10.VariantSet = true
	f11 := def
	f11.TrackID = "sel#11"
	f11.Options = opts
	f11.Variant = kit.InputVariantFilled
	f11.VariantSet = true
	f12 := def
	f12.TrackID = "sel#12"
	f12.Options = opts
	f12.Variant = kit.InputVariantBorderless
	f12.VariantSet = true
	f13 := def
	f13.TrackID = "sel#13"
	f13.Options = opts
	f13.Variant = kit.InputVariantUnderlined
	f13.VariantSet = true
	f14 := def
	f14.TrackID = "sel#14"
	f14.Options = opts
	f14.Status = kit.InputStatusError
	f14.Placeholder = "Error"
	f15 := def
	f15.TrackID = "sel#15"
	f15.Options = opts
	f15.Status = kit.InputStatusWarning
	f15.Placeholder = "Warning"
	f16 := def
	f16.TrackID = "sel#16"
	f16.Options = opts
	f16.Mode = kit.SelectModeMultiple
	f16.MaxCount = 2
	f16.Placeholder = "Max 2"

	defLucy := func(id string) kit.SelectProps {
		p := def
		p.TrackID = id
		p.Options = opts
		p.DefaultValue = []string{"Lucy"}
		p.DefaultSet = true
		return p
	}
	f17 := defLucy("sel#17")
	f17.Prefix = "User"
	f17.Placeholder = "Select User"
	f17.AllowClear = true
	f17.ShowSearch = true
	f17.Width = 200
	f18 := defLucy("sel#18")
	f18.SuffixIcon = "SmileOutlined"
	f18.Width = 120
	f19 := defLucy("sel#19")
	f19.SuffixIcon = "MehOutlined"
	f19.Disabled = true
	f19.Width = 120
	f20 := defLucy("sel#20")
	f20.Prefix = "User"
	f20.Mode = kit.SelectModeMultiple
	f20.Width = 200
	f21 := defLucy("sel#21")
	f21.SuffixIcon = "SmileOutlined"
	f21.Mode = kit.SelectModeMultiple
	f21.Width = 120
	f22 := defLucy("sel#22")
	f22.SuffixIcon = "MehOutlined"
	f22.Mode = kit.SelectModeMultiple
	f22.Disabled = true
	f22.Width = 120

	f23 := def
	f23.TrackID = "sel#23"
	f23.Options = []kit.SelectOption{
		{Label: "Manager", Options: selOpts("Lucy", "Jack")},
		{Label: "Engineer", Options: selOpts("Tom", "Jerry")},
	}
	f23.Placeholder = "Group"

	bigOpts := make([]kit.SelectOption, 1000)
	for i := range bigOpts {
		v := fmt.Sprintf("Item %d", i)
		bigOpts[i] = kit.SelectOption{Label: v, Value: v}
	}
	f24 := def
	f24.TrackID = "sel#24"
	f24.Options = bigOpts
	f24.Placeholder = "Big data"
	f24.OnPopupScroll = func() { selPopupScrollN++ }

	f25 := def
	f25.TrackID = "sel#25"
	f25.Options = opts
	f25.LabelInValue = true
	f25.Placeholder = "Label in value"
	f25.OnChangeLabeled = func(v []kit.SelectLabeledValue) {
		parts := make([]string, 0, len(v))
		for _, x := range v {
			parts = append(parts, x.Value+":"+x.Label)
		}
		selLabeledText = strings.Join(parts, ",")
	}

	f26 := def
	f26.TrackID = "sel#26"
	f26.Mode = kit.SelectModeTags
	f26.ShowSearch = true
	f26.TokenSeparators = []string{","}
	f26.Placeholder = "Tokenize"
	f26.OnChange = func(v []string) { selTokenValues = strings.Join(v, ",") }

	f27 := def
	f27.TrackID = "sel#27"
	f27.Options = selOpts("Lucy", "Jack", "Jerry")
	f27.Mode = kit.SelectModeMultiple
	f27.DefaultValue = []string{"Tom"}
	f27.DefaultSet = true
	f27.Placeholder = "Hide selected"

	f28 := def
	f28.TrackID = "sel#28"
	f28.Options = opts
	f28.Placement = kit.SelectPlacementTopLeft
	f28.Placeholder = "Top left"

	return []selFixture{
		{ID: "sel#0", Demo: selBasic, Props: f0},
		{ID: "sel#1", Demo: selMulti, Props: f1},
		{ID: "sel#2", Demo: selTags, Props: f2},
		{ID: "sel#3", Demo: selSearch, Props: f3},
		{ID: "sel#4", Demo: selBasic, Props: f4},
		{ID: "sel#5", Demo: selSize, Props: f5},
		{ID: "sel#6", Demo: selSize, Props: f6},
		{ID: "sel#7", Demo: selBasic, Props: f7},
		{ID: "sel#8", Demo: selBasic, Props: f8},
		{ID: "sel#9", Demo: selBasic, Props: f9},
		{ID: "sel#10", Demo: selVar, Props: f10},
		{ID: "sel#11", Demo: selVar, Props: f11},
		{ID: "sel#12", Demo: selVar, Props: f12},
		{ID: "sel#13", Demo: selVar, Props: f13},
		{ID: "sel#14", Demo: selSt, Props: f14},
		{ID: "sel#15", Demo: selSt, Props: f15},
		{ID: "sel#16", Demo: selMax, Props: f16},
		{ID: "sel#17", Demo: selSuffix, Props: f17},
		{ID: "sel#18", Demo: selSuffix, Props: f18},
		{ID: "sel#19", Demo: selSuffix, Props: f19},
		{ID: "sel#20", Demo: selSuffix, Props: f20},
		{ID: "sel#21", Demo: selSuffix, Props: f21},
		{ID: "sel#22", Demo: selSuffix, Props: f22},
		{ID: "sel#23", Demo: selGroup, Props: f23},
		{ID: "sel#24", Demo: selBig, Props: f24},
		{ID: "sel#25", Demo: selLabeled, Props: f25},
		{ID: "sel#26", Demo: selToken, Props: f26},
		{ID: "sel#27", Demo: selHide, Props: f27},
		{ID: "sel#28", Demo: selPlace, Props: f28},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range selFixtures() {
		id := fmt.Sprintf("sel#%d.", i)
		r := kit.ResolveSelect(tokens, f.Props)
		out[id+"height"] = r.Height
		out[id+"option_height"] = r.OptionHeight
		out[id+"option_font_size"] = r.OptionFontSize
		out[id+"multiple_item_height"] = r.MultipleItemHeight
		out[id+"show_arrow_pad"] = r.ShowArrowPad
		out[id+"selector_bg"] = kit.ColorRGBA(r.SelectorBg)
		out[id+"option_selected_bg"] = kit.ColorRGBA(r.OptionSelectedBg)
		out[id+"size"] = string(f.Props.Size)
		out[id+"mode"] = string(f.Props.Mode)
		out[id+"is_multiple"] = kit.SelectIsMultiple(f.Props)
		out[id+"show_search"] = f.Props.ShowSearch
		out[id+"allow_clear"] = f.Props.AllowClear
		out[id+"disabled"] = f.Props.Disabled
		out[id+"variant"] = string(kit.InputResolveVariant(kit.InputProps{Variant: f.Props.Variant, VariantSet: f.Props.VariantSet}))
		out[id+"status"] = string(f.Props.Status)
		out[id+"max_count"] = float64(f.Props.MaxCount)
		out[id+"prefix"] = f.Props.Prefix
		out[id+"suffix_icon"] = f.Props.SuffixIcon
		out[id+"placement"] = string(f.Props.Placement)
		if inst := kit.BuildSelect(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			out[id+"rows"] = float64(inst.RowCount())
			out[id+"nav"] = float64(inst.NavCount())
		}
	}
	out["sel#0.is_open"] = selLive0Open
	out["sel.change_count"] = float64(selChangeN)
	out["sel.search_text"] = selSearchText
	out["sel.search_count"] = float64(selSearchN)
	out["sel.labeled_text"] = selLabeledText
	out["sel.token_values"] = selTokenValues
	out["sel.popup_scroll_count"] = float64(selPopupScrollN)
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["sel.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["sel.popup.h"] = es[0].Height
				out["sel.popup.w"] = es[0].Width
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

type selPage struct{}

func (selPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠一个全窗 PopupHost，Select 下拉出流到这里渲染（可翻转到触发框上方）。
	return kit.Stack(doc.Page(selPageMeta()), kit.PopupHost{})
}

func selPageMeta() doc.Meta {
	return doc.Meta{
		ID: "select", Title: "Select 选择器",
		What: []string{
			"选择器（对齐 antd Select 6.5.1：单选/多选/tags/搜索/清除/分组/虚拟滚动/分词/labelInValue/placement + size/variant/status）",
			"几何官方 prepareComponentToken verbatim：optionHeight=controlHeight=32、optionFontSize=fontSize=14、optionSelectedBg=controlItemBgActive、multipleItemHeight=24、showArrowPad=18、组标题 fontSizeSM",
			"实例模式：触发框 paint 面（底/边框/tag/箭头/清除）+ 下拉列表经 F4 PopupHost 出流（placement/flip/shift，默认 bottomLeft）+ 窗口化渲染（虚拟滚动）+ 键盘 active 高亮",
			"未实现：自定义渲染插槽 optionRender/tagRender/labelRender（组合 Widget 承载）/classNames·CSS/IME 组字（平台）",
		},
		Demos: []doc.Demo{
			{Title: selBasic, Note: "官方 basic：单选下拉；下行为空 options 空态实例。", Build: func(ctx kit.BuildContext) kit.Widget {
				return kit.ColumnSpacing(12, selRow(selBasic), selEmptyCol())
			}},
			{Title: selMulti, Note: "官方 multiple：多选 tag。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selMulti) }},
			{Title: selTags, Note: "官方 tags：标签模式。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selTags) }},
			{Title: selSearch, Note: "官方 search：真键入过滤 + ↑↓ 键盘 active 高亮 + Enter 选中。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selSearch) }},
			{Title: selSize, Note: "官方 size：small/large。", Build: func(ctx kit.BuildContext) kit.Widget { return selCol(selSize) }},
			{Title: selVar, Note: "官方 variant：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return selCol(selVar) }},
			{Title: selSt, Note: "官方 status：error/warning。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selSt) }},
			{Title: selSuffix, Note: "官方 前后缀：prefix 文本 + suffixIcon + 多选/禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return selCol(selSuffix) }},
			{Title: selMax, Note: "官方 maxCount：多选上限 2。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selMax) }},
			{Title: selGroup, Note: "官方 optgroup：一层分组，组标题（fontSizeSM/colorTextDescription）+ 组内选项。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selGroup) }},
			{Title: selBig, Note: "官方 big-data：1000 选项，窗口化渲染（只画可见行，滚动换窗）。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selBig) }},
			{Title: selLabeled, Note: "官方 label-in-value：onChange 携带 {value,label}。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selLabeled) }},
			{Title: selToken, Note: "官方 automatic-tokenization：tokenSeparators（逗号）自动分词成 tag。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selToken) }},
			{Title: selHide, Note: "官方 hide-selected：宿主按已选过滤 options（下拉不含已选项 Tom）。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selHide) }},
			{Title: selPlace, Note: "官方 placement：topLeft 弹层方向。", Build: func(ctx kit.BuildContext) kit.Widget { return selRow(selPlace) }},
		},
		API: selectAPITable(),
	}
}

func selRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range selFixtures() {
		if f.Demo != demo || isSelectEmptyFixture(f.ID) {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Select(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func isSelectEmptyFixture(id string) bool { return id == "sel#8" || id == "sel#9" }

// selEmptyCol renders the empty-options instances (default locale Empty +
// explicit notFoundContent) in their own row inside the basic card.
func selEmptyCol() kit.Widget {
	var items []kit.Widget
	for _, f := range selFixtures() {
		if !isSelectEmptyFixture(f.ID) {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Select(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func selCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range selFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Select(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "select", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/select/testdata/spec_golden/select_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/select/testdata/spec_golden/select_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSelect(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(selPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-select", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit select — 7 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, selPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "select: window:", err)
		os.Exit(1)
	}
	selWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sel-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "select: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-select", "ok": true, "demos": 7, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSelect(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-select-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit select — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, selPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "select fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "select fp: run:", err)
		os.Exit(1)
	}
}
