//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Checkbox 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// wave/键盘切换/autoFocus/focus ring/RTL/ref 焦点已实现；classNames 剩余面
// （DIFF-005）挂账。
//
//	go run ./examples/kit/checkbox [-spec-auto|--audit|-fp baseline|check|restyle] [-theme ...]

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
	cbBasic    = "基本用法"
	cbAll      = "全选"
	cbCtrl     = "受控的 Checkbox"
	cbDis      = "不可用"
	cbGroup    = "Checkbox 组"
	cbLayout   = "布局"
	cbChildren = "children 组合"
)

var (
	cbTapCount int  // cb#0 onChange 计数
	cbLive0    bool // cb#0 活态镜像

	// 受控的 Checkbox（controller demo：checked/disabled 宿主状态+联动文案）。
	cbCtrlChecked  = true
	cbCtrlDisabled = false
	// 全选（check-all demo：checkedList 宿主状态驱动 master indeterminate）。
	cbAllVals = []string{"Apple", "Orange"}
	// Checkbox 组（group demo 第一组活值镜像）。
	cbVals7 = []string{"Apple"}

	// 受控 Checkbox 的 typed ref（focus/blur/nativeElement 控制动词）。
	cbRef kit.CheckboxController

	cbWin *kit.Window
)

func cbRebuild() {
	if cbWin != nil {
		cbWin.Rebuild()
	}
}

type cbFixture struct {
	ID    string
	Demo  string
	Props kit.CheckboxProps
	Group *kit.CheckboxGroupProps
}

var cbPlain = []kit.CheckboxOption{{Label: "Apple", Value: "Apple"}, {Label: "Pear", Value: "Pear"}, {Label: "Orange", Value: "Orange"}}

func cbFixtures() []cbFixture {
	all := []cbFixture{
		// 基本用法：官方 basic。
		{ID: "cb#0", Demo: cbBasic, Props: kit.CheckboxProps{Label: "Checkbox",
			OnChange: func(v bool) { cbTapCount++; cbLive0 = v }}},
		// 全选：官方 check-all（master 受控 indeterminate + group 受控值列表；
		// Divider 分隔线用基础 DecoratedBox 等价）。
		{ID: "cb#1", Demo: cbAll, Props: kit.CheckboxProps{
			Label:         "Check all",
			Checked:       len(cbAllVals) == len(cbPlain),
			CheckedSet:    true,
			Indeterminate: len(cbAllVals) > 0 && len(cbAllVals) < len(cbPlain),
			OnChange: func(v bool) {
				if v {
					cbAllVals = []string{"Apple", "Pear", "Orange"}
				} else {
					cbAllVals = nil
				}
				cbRebuild()
			}}},
		{ID: "cb#2", Demo: cbAll,
			Group: &kit.CheckboxGroupProps{TrackID: "cb#2", Options: cbPlain, Value: append([]string{}, cbAllVals...), ValueSet: true,
				OnChange: func(vals []string) {
					cbAllVals = vals
					cbRebuild()
				}}},
		// 受控的 Checkbox：官方 controller（checked/disabled 宿主受控+联动文案；
		// 联动按钮跨组件不入窗——B-case 点击 checkbox 本身走受控链）。
		{ID: "cb#3", Demo: cbCtrl, Props: kit.CheckboxProps{
			Label:      fmt.Sprintf("%s-%s", map[bool]string{true: "Checked", false: "Unchecked"}[cbCtrlChecked], map[bool]string{true: "Disabled", false: "Enabled"}[cbCtrlDisabled]),
			Checked:    cbCtrlChecked,
			CheckedSet: true,
			Disabled:   cbCtrlDisabled,
			Controller: &cbRef,
			OnChange: func(v bool) {
				cbCtrlChecked = v
				cbRebuild()
			}}},
		// 不可用：官方 disabled 三行（unchecked/indeterminate/checked）。
		{ID: "cb#4", Demo: cbDis, Props: kit.CheckboxProps{Disabled: true}},
		{ID: "cb#5", Demo: cbDis, Props: kit.CheckboxProps{Indeterminate: true, Disabled: true}},
		{ID: "cb#6", Demo: cbDis, Props: kit.CheckboxProps{DefaultChecked: true, Disabled: true}},
		// Checkbox 组：官方 group 三组（plain/对象 options/disabled 组）。
		{ID: "cb#7", Demo: cbGroup,
			Group: &kit.CheckboxGroupProps{TrackID: "cb#7", Name: "cb-group", Options: cbPlain, DefaultCheckedValues: []string{"Apple"},
				OnChange: func(vals []string) { cbVals7 = vals }}},
		{ID: "cb#8", Demo: cbGroup,
			Group: &kit.CheckboxGroupProps{TrackID: "cb#8", Options: cbPlain, DefaultCheckedValues: []string{"Pear"},
				OnChange: func([]string) {}}},
		{ID: "cb#9", Demo: cbGroup,
			Group: &kit.CheckboxGroupProps{TrackID: "cb#9", Options: cbPlain, DefaultCheckedValues: []string{"Apple"},
				Disabled: true, OnChange: func([]string) {}}},
		// 布局：官方 layout（A-E 行摆位；Grid span 布局面挂账 DIFF-010）。
		{ID: "cb#10", Demo: cbLayout,
			Group: &kit.CheckboxGroupProps{TrackID: "cb#10", Width: 600,
				Children: []kit.CheckboxGroupChild{
					{Span: 8, Value: "A", Build: cbSpanCheckbox("A")},
					{Span: 8, Value: "B", Build: cbSpanCheckbox("B")},
					{Span: 8, Value: "C", Build: cbSpanCheckbox("C")},
					{Span: 8, Value: "D", Build: cbSpanCheckbox("D")},
					{Span: 8, Value: "E", Build: cbSpanCheckbox("E")},
				},
				OnChange: func([]string) {}}},
		{ID: "cb#11", Demo: cbChildren, Props: kit.CheckboxProps{DefaultChecked: true,
			Children: kit.Text("Rich children face"), TrackID: "cb#11"}},
		{ID: "cb#12", Demo: cbChildren, Group: &kit.CheckboxGroupProps{TrackID: "cb#12",
			Options:  []kit.CheckboxOption{{Value: "Apple", LabelWidget: kit.Text("Rich option label")}},
			OnChange: func([]string) {}}},
	}
	// 组 fixture 活值引用（非受控组活值在组 state 内；facts 走回调镜像）。
	return all
}

func cbSpanCheckbox(label string) func(bool, func(bool)) kit.Widget {
	return func(checked bool, onChange func(bool)) kit.Widget {
		return kit.Checkbox(kit.CheckboxProps{Checked: checked, CheckedSet: true, Label: label, OnChange: onChange})
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range cbFixtures() {
		id := fmt.Sprintf("cb#%d.", i)
		if f.Group != nil {
			g := *f.Group
			r := kit.ResolveCheckbox(tokens, kit.CheckboxProps{Disabled: g.Disabled})
			out[id+"box_size"] = r.Size
			out[id+"radius"] = r.Radius
			out[id+"line_width"] = r.LineWidth
			out[id+"group_gap"] = r.GroupGap
			out[id+"disabled"] = g.Disabled
			out[id+"options"] = float64(len(g.Options) + len(g.Children))
			continue
		}
		r := kit.ResolveCheckbox(tokens, f.Props)
		out[id+"box_size"] = r.Size
		out[id+"radius"] = r.Radius
		out[id+"line_width"] = r.LineWidth
		out[id+"line_width_bold"] = r.LineWidthBold
		out[id+"indeterminate_size"] = r.IndeterminateSize
		out[id+"label_pad"] = r.LabelPad
		out[id+"checked"] = f.Props.Checked || (!f.Props.CheckedSet && f.Props.DefaultChecked)
		out[id+"controlled"] = f.Props.CheckedSet
		out[id+"indeterminate"] = f.Props.Indeterminate
		out[id+"disabled"] = f.Props.Disabled
		out[id+"box_bg"] = r.BoxBg
		out[id+"box_bg_checked"] = r.BoxBgChecked
		out[id+"box_border"] = r.BoxBorder
		out[id+"box_bg_disabled"] = r.BoxBgDisabled
		out[id+"check_color"] = r.CheckColor
		out[id+"label_color"] = r.LabelColor
	}
	// 活态镜像（翻转/组值/受控联动）。
	out["cb#0.checked"] = cbLive0
	out["cb.group7_vals"] = strings.Join(cbVals7, ",")
	out["cb.tap_count"] = float64(cbTapCount)
	out["cb.ctrl_label"] = cbFixtures()[3].Props.Label
	out["cb.ctrl.native"] = cbRef.NativeElement() != nil
	out["cb.all_vals"] = strings.Join(cbAllVals, ",")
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

type checkboxPage struct{}

func (checkboxPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(checkboxPageMeta()) }

func checkboxPageMeta() doc.Meta {
	return doc.Meta{
		ID: "checkbox", Title: "Checkbox 多选框",
		What: []string{
			"多选框（对齐 antd Checkbox 6.5.1：checked/defaultChecked/indeterminate/disabled + Group 值列表）",
			"几何全对齐官方 genCheckboxStyle：box=controlInteractiveSize=16、radius=borderRadiusSM=4、勾笔 lineWidthBold 白、半选方块 fontSizeLG/2=8",
			"实例模式：盒底/边框/勾笔/半选方块/文案色读活态零重建；Group 值列表 toggleOption",
			"已实现：children 图标组合/键盘切换/autoFocus/onFocus/onBlur/RTL/ref 焦点/Group name/Grid span 布局；wave 波纹已实现",
		},
		Demos: []doc.Demo{
			{Title: cbBasic, Note: "官方 basic：单框+onChange。", Build: func(ctx kit.BuildContext) kit.Widget { return cbRow(cbBasic) }},
			{Title: cbAll, Note: "官方 check-all：master indeterminate+组受控联动；分隔线用基础 DecoratedBox。", Build: func(ctx kit.BuildContext) kit.Widget { return cbAllCard() }},
			{Title: cbCtrl, Note: "官方 controller：受控 checked/disabled+联动文案；联动按钮跨组件不入窗。", Build: func(ctx kit.BuildContext) kit.Widget { return cbRow(cbCtrl) }},
			{Title: cbDis, Note: "官方 disabled：未选/半选/已选三失效行。", Build: func(ctx kit.BuildContext) kit.Widget { return cbRow(cbDis) }},
			{Title: cbGroup, Note: "官方 group：plain/对象 options/disabled 组。", Build: func(ctx kit.BuildContext) kit.Widget { return cbGroupCard(cbGroup) }},
			{Title: cbLayout, Note: "官方 layout：A-E 按 8/8/8 三列 Grid span 摆位。", Build: func(ctx kit.BuildContext) kit.Widget { return cbGroupCard(cbLayout) }},
			{Title: cbChildren, Note: "children 组合：Checkbox Children Widget 槽 + Group option LabelWidget。", Build: func(ctx kit.BuildContext) kit.Widget { return cbChildrenCard() }},
		},
		API: checkboxAPITable(),
	}
}

func cbRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range cbFixtures() {
		if f.Demo != demo || f.Group != nil {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Checkbox(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func cbAllCard() kit.Widget {
	var items []kit.Widget
	for _, f := range cbFixtures() {
		if f.Demo != cbAll {
			continue
		}
		if f.Group != nil {
			items = append(items, kit.TrackedRect(f.ID, kit.CheckboxGroup(*f.Group)))
		} else {
			items = append(items, kit.TrackedRect(f.ID, kit.Checkbox(f.Props)))
		}
	}
	// 官方 Divider 分隔：基础 DecoratedBox 1px 线等价（跨组件不入窗）。
	sep := kit.DecoratedBox(kit.PrimDecorSpec{FixedW: 320, FixedH: 1, Bg: uitest.ThemeTokens("default").ColorSplit}, nil)
	return kit.ColumnSpacing(12, items[0], sep, items[1])
}

func cbChildrenCard() kit.Widget {
	var items []kit.Widget
	for _, f := range cbFixtures() {
		if f.Demo != cbChildren {
			continue
		}
		w := kit.Widget(kit.Checkbox(f.Props))
		if f.Group != nil {
			w = kit.CheckboxGroup(*f.Group)
		}
		items = append(items, kit.TrackedRect(f.ID, w))
	}
	return kit.ColumnSpacing(16, items...)
}

func cbGroupCard(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range cbFixtures() {
		if f.Demo != demo || f.Group == nil {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.CheckboxGroup(*f.Group)))
	}
	return kit.ColumnSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "checkbox", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/checkbox/testdata/spec_golden/checkbox_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/checkbox/testdata/spec_golden/checkbox_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCheckbox(*fpMode, fpPath, *themeName)
			return
		case "restyle":
			off := os.Getenv("GPUI_OFFICIAL_JSON")
			if off == "" {
				fmt.Fprintln(os.Stderr, "-fp restyle: GPUI_OFFICIAL_JSON=<path> required")
				os.Exit(2)
			}
			fpRestyle(off)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check|restyle")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(checkboxPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-checkbox", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit checkbox — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, checkboxPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "checkbox: window:", err)
		os.Exit(1)
	}
	cbWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cb-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "checkbox: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-checkbox", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCheckbox(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-checkbox-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit checkbox — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, checkboxPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "checkbox fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "checkbox fp: run:", err)
		os.Exit(1)
	}
}
