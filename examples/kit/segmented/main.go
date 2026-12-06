//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Segmented 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// tooltip 浮层（DIFF-001 F4）/thumb 滑动动效（DIFF-002）/classNames（DIFF-003 C11）/
// name radio（DIFF-004 无 input）/custom Node label（DIFF-005）挂账。
//
//	go run ./examples/kit/segmented [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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

// 官方 demo h3 标题 verbatim（读数卡名）。
const (
	sgBasic    = "基本"
	sgBlock    = "Block 分段选择器"
	sgContr    = "受控模式"
	sgCustom   = "自定义渲染"
	sgDisabled = "不可用"
	sgDynamic  = "动态数据"
	sgShape    = "胶囊形状"
	sgSize     = "三种大小"
	sgVertical = "垂直方向"
	sgIcon     = "设置图标"
	sgIconOnly = "只设置图标"
	sgName     = "配合 name 使用"
	sgTooltip  = "配置 tooltip"
	sgStyle    = "自定义语义结构的样式和类"
)

var (
	sgChangeCount int
	sgLiveBasic   kit.SegmentedValue = "Daily"
	sgWin         *kit.Window
)

func sgRebuild() {
	if sgWin != nil {
		sgWin.Rebuild()
	}
}

func sgOpts(labels ...string) []kit.SegmentedOption {
	out := make([]kit.SegmentedOption, len(labels))
	for i, l := range labels {
		out[i] = kit.SegmentedOption{Label: l, Value: l}
	}
	return out
}

type sgFixture struct {
	ID    string
	Demo  string
	Width float64 // 0 = 内容宽（非 block）
	Props kit.SegmentedProps
}

func sgFixtures() []sgFixture {
	days := sgOpts("Daily", "Weekly", "Monthly", "Quarterly", "Yearly")

	// 基本
	f0 := kit.DefaultSegmentedProps()
	f0.Options = days
	f0.TrackID = "sg#0"
	f0.OnChange = func(v kit.SegmentedValue) { sgChangeCount++; sgLiveBasic = v }

	// Block（撑满 360 宽）
	f1 := kit.DefaultSegmentedProps()
	f1.Options = []kit.SegmentedOption{
		{Label: "123", Value: 123}, {Label: "456", Value: 456},
		{Label: "longtext-longtext-longtext", Value: "long"},
	}
	f1.Block = true
	f1.TrackID = "sg#1"

	// 受控（value=Map）
	f2 := kit.DefaultSegmentedProps()
	f2.Options = sgOpts("Map", "Transit", "Satellite")
	f2.Value = "Transit"
	f2.ValueSet = true
	f2.TrackID = "sg#2"

	// 自定义渲染（多行文本）
	f3 := kit.DefaultSegmentedProps()
	f3.Options = []kit.SegmentedOption{
		{Label: "Spring", Value: "spring"}, {Label: "Summer", Value: "summer"},
		{Label: "Autumn", Value: "autumn"}, {Label: "Winter", Value: "winter"},
	}
	f3.TrackID = "sg#3"

	// 不可用（整体 disabled）
	f4 := kit.DefaultSegmentedProps()
	f4.Options = sgOpts("Map", "Transit", "Satellite")
	f4.Disabled = true
	f4.TrackID = "sg#4"

	// 不可用（单项 disabled）
	f5 := kit.DefaultSegmentedProps()
	f5.Options = []kit.SegmentedOption{
		{Label: "Daily", Value: "Daily"},
		{Label: "Weekly", Value: "Weekly", Disabled: true},
		{Label: "Monthly", Value: "Monthly"},
		{Label: "Quarterly", Value: "Quarterly", Disabled: true},
		{Label: "Yearly", Value: "Yearly"},
	}
	f5.TrackID = "sg#5"

	// 动态数据（初始 3 项）
	f6 := kit.DefaultSegmentedProps()
	f6.Options = sgOpts("Daily", "Weekly", "Monthly")
	f6.TrackID = "sg#6"

	// 胶囊形状（round，图标）
	f7 := kit.DefaultSegmentedProps()
	f7.Options = []kit.SegmentedOption{
		{Icon: "sun", Value: "light"}, {Icon: "moon", Value: "dark"},
	}
	f7.Shape = kit.SegmentedShapeRound
	f7.TrackID = "sg#7"

	// 三种大小
	f8 := kit.DefaultSegmentedProps()
	f8.Options = days
	f8.Size = kit.SegmentedSizeLarge
	f8.TrackID = "sg#8"
	f9 := kit.DefaultSegmentedProps()
	f9.Options = days
	f9.TrackID = "sg#9"
	f10 := kit.DefaultSegmentedProps()
	f10.Options = days
	f10.Size = kit.SegmentedSizeSmall
	f10.TrackID = "sg#10"

	// 垂直方向（图标）
	f11 := kit.DefaultSegmentedProps()
	f11.Options = []kit.SegmentedOption{
		{Icon: "bars", Value: "List"}, {Icon: "appstore", Value: "Kanban"},
	}
	f11.Orientation = "vertical"
	f11.TrackID = "sg#11"

	// 设置图标（label + icon）
	f12 := kit.DefaultSegmentedProps()
	f12.Options = []kit.SegmentedOption{
		{Label: "List", Icon: "bars", Value: "List"},
		{Label: "Kanban", Icon: "appstore", Value: "Kanban"},
	}
	f12.TrackID = "sg#12"

	// 只设置图标
	f13 := kit.DefaultSegmentedProps()
	f13.Options = []kit.SegmentedOption{
		{Icon: "bars", Value: "List"}, {Icon: "appstore", Value: "Kanban"},
	}
	f13.TrackID = "sg#13"

	// 配合 name 使用
	f14 := kit.DefaultSegmentedProps()
	f14.Options = days
	f14.Name = "group"
	f14.TrackID = "sg#14"

	// 自定义语义样式（root 底/padding）
	f15 := kit.DefaultSegmentedProps()
	f15.Options = sgOpts("Daily", "Weekly", "Monthly")
	pad := 4.0
	f15.Styles = kit.SegmentedStyles{RootRadius: &pad}
	f15.TrackID = "sg#15"

	// 配置 tooltip（官网 docs 用例：options[].tooltip）
	f16 := kit.DefaultSegmentedProps()
	f16.Options = []kit.SegmentedOption{
		{Label: "Daily", Value: "Daily", Tooltip: "Daily 提示"},
		{Label: "Weekly", Value: "Weekly", Tooltip: "Weekly 提示"},
		{Label: "Monthly", Value: "Monthly"},
	}
	f16.TrackID = "sg#16"

	return []sgFixture{
		{ID: "sg#0", Demo: sgBasic, Props: f0},
		{ID: "sg#1", Demo: sgBlock, Width: 360, Props: f1},
		{ID: "sg#2", Demo: sgContr, Props: f2},
		{ID: "sg#3", Demo: sgCustom, Props: f3},
		{ID: "sg#4", Demo: sgDisabled, Props: f4},
		{ID: "sg#5", Demo: sgDisabled, Props: f5},
		{ID: "sg#6", Demo: sgDynamic, Props: f6},
		{ID: "sg#7", Demo: sgShape, Props: f7},
		{ID: "sg#8", Demo: sgSize, Props: f8},
		{ID: "sg#9", Demo: sgSize, Props: f9},
		{ID: "sg#10", Demo: sgSize, Props: f10},
		{ID: "sg#11", Demo: sgVertical, Props: f11},
		{ID: "sg#12", Demo: sgIcon, Props: f12},
		{ID: "sg#13", Demo: sgIconOnly, Props: f13},
		{ID: "sg#14", Demo: sgName, Props: f14},
		{ID: "sg#15", Demo: sgStyle, Props: f15},
		{ID: "sg#16", Demo: sgTooltip, Props: f16},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range sgFixtures() {
		id := fmt.Sprintf("sg#%d.", i)
		r := kit.ResolveSegmented(tokens, f.Props)
		out[id+"track_padding"] = r.TrackPadding
		out[id+"label_height"] = r.LabelHeight
		out[id+"pad_h"] = r.PadH
		out[id+"font_size"] = r.FontSize
		out[id+"track_radius"] = r.TrackRadius
		out[id+"item_radius"] = r.ItemRadius
		out[id+"icon_gap"] = r.IconGap
		out[id+"outer_height"] = r.OuterHeight
		out[id+"track_bg"] = kit.ColorRGBA(r.TrackBg)
		out[id+"item_color"] = kit.ColorRGBA(r.ItemColor)
		out[id+"selected_bg"] = kit.ColorRGBA(r.ItemSelectedBg)
		out[id+"selected_color"] = kit.ColorRGBA(r.ItemSelectedColor)
		out[id+"block"] = f.Props.Block
		out[id+"disabled"] = f.Props.Disabled
		out[id+"size"] = string(f.Props.Size)
		out[id+"shape"] = string(f.Props.Shape)
		out[id+"vertical"] = kit.SegmentedIsVertical(f.Props)
		out[id+"option_count"] = float64(len(f.Props.Options))
		if len(f.Props.Options) > 0 {
			out[id+"option0_tooltip"] = f.Props.Options[0].Tooltip
		}
		// 实例活值 + 选中索引
		if inst := kit.BuildSegmented(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"selected_index"] = float64(inst.SelectedIndex())
			out[id+"value"] = fmt.Sprint(inst.Value())
		}
	}
	out["sg.change_count"] = float64(sgChangeCount)
	out["sg.basic_value"] = fmt.Sprint(sgLiveBasic)
	// 活值镜像（真窗点击改写全局，facts 读活态）。
	out["sg#0.value"] = fmt.Sprint(sgLiveBasic)
	out["sg.tooltip_open"] = false
	out["sg.tooltip_count"] = 0.0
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

func (c realController) Facts() map[string]any {
	out := namespacedFacts(c.tokens)
	if c.win != nil {
		n := 0
		for _, e := range c.win.Popups().Entries() {
			if strings.HasPrefix(e.ID, "sg#16.tip") {
				n++
			}
		}
		out["sg.tooltip_open"] = n > 0
		out["sg.tooltip_count"] = float64(n)
	}
	return out
}
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type sgPage struct{}

func (sgPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(sgPageMeta()) }

func sgPageMeta() doc.Meta {
	return doc.Meta{
		ID: "segmented", Title: "Segmented 分段控制器",
		What: []string{
			"分段控制器（对齐 antd Segmented 6.5.1：options/value/defaultValue/onChange/disabled/size/block/orientation/shape/icon）",
			"几何官方 genSegmentedStyle verbatim：trackPadding=lineWidthBold=2、labelHeight=controlHeight-2×2（28/20/36）、padH=controlPaddingHorizontal-lineWidth（11/7）、圆角阶梯 6/4/8·4/2/6",
			"实例模式：单 region + OnTapAt 命中点反查点击项 → 切换选中；track/thumb/item 文字全 paint 面读活态零重建",
			"能力：vertical 列排布/RTL 镜像/键盘单选组（Tab 入组，←→↑↓ 移动选中）/hover 态/option.tooltip 浮层/thumb 滑动动效（motionDurationSlow+motionEaseInOut）",
			"未实现：classNames(C11)/name radio（桌面无 input）/custom Node label（文本+图标名等价）",
		},
		Demos: []doc.Demo{
			{Title: sgBasic, Note: "官方 basic：5 项文本选项。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgBasic) }},
			{Title: sgBlock, Note: "官方 block：撑满父宽，item 均分。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgBlock) }},
			{Title: sgContr, Note: "官方 controlled：受控 value=Transit。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgContr) }},
			{Title: sgCustom, Note: "官方 custom：多行文本选项（Node label 文本等价）。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgCustom) }},
			{Title: sgDisabled, Note: "官方 disabled：整体失效 + 单项失效。", Build: func(ctx kit.BuildContext) kit.Widget { return sgCol(sgDisabled) }},
			{Title: sgDynamic, Note: "官方 dynamic：动态数据初始 3 项。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgDynamic) }},
			{Title: sgShape, Note: "官方 shape：胶囊形状（图标）。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgShape) }},
			{Title: sgSize, Note: "官方 size：large/medium/small 三档。", Build: func(ctx kit.BuildContext) kit.Widget { return sgCol(sgSize) }},
			{Title: sgVertical, Note: "官方 vertical：垂直方向（图标）。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgVertical) }},
			{Title: sgIcon, Note: "官方 with-icon：label + icon。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgIcon) }},
			{Title: sgIconOnly, Note: "官方 icon-only：仅图标。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgIconOnly) }},
			{Title: sgName, Note: "官方 with-name：name=group（无 input，语义挂账）。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgName) }},
			{Title: sgTooltip, Note: "option.tooltip：悬停显示 Tooltip（F4 PopupHost）。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgTooltip) }},
			{Title: sgStyle, Note: "官方 style-class：styles root 覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return sgRow(sgStyle) }},
		},
		API: segmentedAPITable(),
	}
}

func sgRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range sgFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, sgWidget(f))
	}
	return kit.RowSpacing(16, items...)
}

func sgCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range sgFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, sgWidget(f))
	}
	return kit.ColumnSpacing(16, items...)
}

func sgWidget(f sgFixture) kit.Widget {
	w := kit.Segmented(f.Props)
	if f.Width > 0 {
		// block：外层给定宽（实例 SetWidth 均分）。
		return kit.TrackedRect(f.ID, kit.SizedBox(f.Width, 0, w))
	}
	r := kit.ResolveSegmented(uitest.ThemeTokens("default"), f.Props)
	_ = r
	return kit.TrackedRect(f.ID, w)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "segmented", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/segmented/testdata/spec_golden/segmented_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/segmented/testdata/spec_golden/segmented_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSegmented(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(sgPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-segmented", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit segmented — 13 official demos + tooltip + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, sgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "segmented: window:", err)
		os.Exit(1)
	}
	sgWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sg-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "segmented: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-segmented", "ok": true, "demos": 14, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSegmented(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-segmented-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit segmented — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, sgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "segmented fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "segmented fp: run:", err)
		os.Exit(1)
	}
}
