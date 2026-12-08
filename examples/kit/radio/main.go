//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Radio 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// wave 已实现/classNames 剩余面（DIFF-005）/RTL 视觉镜像（DIFF-006）已实现/
// 焦点回调（DIFF-007）/Group name（DIFF-008）/vertical（DIFF-009）/
// 相邻按钮 -1px 边框折叠（DIFF-010）/block+badge（DIFF-011）挂账。
//
//	go run ./examples/kit/radio [-spec-auto|--audit|-fp baseline|check|restyle] [-theme ...]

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

// 官方 demo h3 标题 verbatim（读数卡名）。
const (
	rdBasic    = "基本"
	rdDis      = "不可用"
	rdSize     = "大小"
	rdGroup    = "单选组合"
	rdOption   = "Radio.Group 组合 - 配置方式"
	rdBtn      = "按钮样式"
	rdSolid    = "填底的按钮样式"
	rdVertical = "纵向/block 布局"
)

var (
	rdTapCount int   // rd#0 onChange 计数
	rdLive0    bool  // rd#0 活态镜像
	rdVal6     = "1" // 单选组合活值（图标组合 label 挂账 DIFF-002，文本镜像）
	rdVal7     = "Apple"
	rdWin      *kit.Window
)

func rdRebuild() {
	if rdWin != nil {
		rdWin.Rebuild()
	}
}

var rdCities = []kit.RadioOption{
	{Label: "Hangzhou", Value: "a"}, {Label: "Shanghai", Value: "b"},
	{Label: "Beijing", Value: "c"}, {Label: "Chengdu", Value: "d"},
}
var rdCitiesBDis = []kit.RadioOption{
	{Label: "Hangzhou", Value: "a"}, {Label: "Shanghai", Value: "b", Disabled: true},
	{Label: "Beijing", Value: "c"}, {Label: "Chengdu", Value: "d"},
}
var rdPlain = []kit.RadioOption{{Label: "Apple", Value: "Apple"}, {Label: "Pear", Value: "Pear"}, {Label: "Orange", Value: "Orange"}}
var rdPlainDis = []kit.RadioOption{{Label: "Apple", Value: "Apple"}, {Label: "Pear", Value: "Pear"}, {Label: "Orange", Value: "Orange", Disabled: true}}
var rdCharts = []kit.RadioOption{
	{Label: "LineChart", Value: "1", Icon: "line-chart"}, {Label: "DotChart", Value: "2", Icon: "dot-chart"},
	{Label: "BarChart", Value: "3", Icon: "bar-chart"}, {Label: "PieChart", Value: "4", Icon: "pie-chart"},
}

type rdFixture struct {
	ID    string
	Demo  string
	Props kit.RadioProps
	Group *kit.RadioGroupProps
}

func rdFixtures() []rdFixture {
	return []rdFixture{
		// 基本：官方 basic。
		{ID: "rd#0", Demo: rdBasic, Props: kit.RadioProps{Label: "Radio",
			OnChange: func(v bool) { rdTapCount++; rdLive0 = v }}},
		// 不可用：官方 disabled 两行（未选/已选；Toggle 按钮跨组件不入窗）。
		{ID: "rd#1", Demo: rdDis, Props: kit.RadioProps{Disabled: true, Label: "Disabled"}},
		{ID: "rd#2", Demo: rdDis, Props: kit.RadioProps{DefaultChecked: true, Disabled: true, Label: "Disabled"}},
		// 大小：官方 size 三档按钮组（Radio.Button children 直出 → Options+
		// OptionType=button 桌面等价消费，挂账 DIFF-012）。
		{ID: "rd#3", Demo: rdSize, Group: &kit.RadioGroupProps{TrackID: "rd#3", Options: rdCities,
			DefaultValue: "a", OptionType: "button", Size: kit.RadioSizeLarge, OnChange: func(string) {}}},
		{ID: "rd#4", Demo: rdSize, Group: &kit.RadioGroupProps{TrackID: "rd#4", Options: rdCities,
			DefaultValue: "a", OptionType: "button", OnChange: func(string) {}}},
		{ID: "rd#5", Demo: rdSize, Group: &kit.RadioGroupProps{TrackID: "rd#5", Options: rdCities,
			DefaultValue: "a", OptionType: "button", Size: kit.RadioSizeSmall, OnChange: func(string) {}}},
		// 单选组合：官方 radiogroup（icon+文字 label 纵排组合，RadionOption.Icon；
		// 受控 value=1）。
		{ID: "rd#6", Demo: rdGroup, Group: &kit.RadioGroupProps{TrackID: "rd#6", Options: rdCharts,
			Value: rdVal6, ValueSet: true, OnChange: func(v string) { rdVal6 = v; rdRebuild() }}},
		// Radio.Group 组合 - 配置方式：官方 radiogroup-options 四组。
		{ID: "rd#7", Demo: rdOption, Group: &kit.RadioGroupProps{TrackID: "rd#7", Options: rdPlain,
			Value: rdVal7, ValueSet: true, OnChange: func(v string) { rdVal7 = v; rdRebuild() }}},
		{ID: "rd#8", Demo: rdOption, Group: &kit.RadioGroupProps{TrackID: "rd#8", Options: rdPlainDis,
			Value: "Apple", ValueSet: true, OnChange: func(string) {}}},
		{ID: "rd#9", Demo: rdOption, Group: &kit.RadioGroupProps{TrackID: "rd#9", Options: rdPlain,
			Value: "Apple", ValueSet: true, OptionType: "button", OnChange: func(string) {}}},
		{ID: "rd#10", Demo: rdOption, Group: &kit.RadioGroupProps{TrackID: "rd#10", Options: rdPlainDis,
			Value: "Apple", ValueSet: true, OptionType: "button", OnChange: func(string) {}}},
		// 按钮样式：官方 radiobutton 三组（plain/b 失效/整组失效）。
		{ID: "rd#11", Demo: rdBtn, Group: &kit.RadioGroupProps{TrackID: "rd#11", Options: rdCities,
			DefaultValue: "a", OptionType: "button", OnChange: func(string) {}}},
		{ID: "rd#12", Demo: rdBtn, Group: &kit.RadioGroupProps{TrackID: "rd#12", Options: rdCitiesBDis,
			DefaultValue: "a", OptionType: "button", OnChange: func(string) {}}},
		{ID: "rd#13", Demo: rdBtn, Group: &kit.RadioGroupProps{TrackID: "rd#13", Options: rdCities,
			DefaultValue: "a", OptionType: "button", Disabled: true, OnChange: func(string) {}}},
		// 填底的按钮样式：官方 radiobutton-solid 两组（solid outline 对照）。
		{ID: "rd#14", Demo: rdSolid, Group: &kit.RadioGroupProps{TrackID: "rd#14", Options: rdCities,
			DefaultValue: "a", OptionType: "button", ButtonStyle: kit.RadioStyleSolid, OnChange: func(string) {}}},
		{ID: "rd#15", Demo: rdSolid, Group: &kit.RadioGroupProps{TrackID: "rd#15", Options: rdCitiesBDis,
			DefaultValue: "c", OptionType: "button", ButtonStyle: kit.RadioStyleSolid, OnChange: func(string) {}}},
		// 纵向/block：orientation=vertical（vertical 别名同义）+ block 铺满。
		{ID: "rd#16", Demo: rdVertical, Group: &kit.RadioGroupProps{TrackID: "rd#16", Options: rdPlain,
			Orientation: "vertical", Block: true, Width: 360, OnChange: func(string) {}}},
		{ID: "rd#17", Demo: rdVertical, Group: &kit.RadioGroupProps{TrackID: "rd#17", Options: rdPlain,
			Vertical: true, OnChange: func(string) {}}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range rdFixtures() {
		id := fmt.Sprintf("rd#%d.", i)
		if f.Group != nil {
			g := *f.Group
			seed := tokens
			var face kit.ResolvedRadio
			if g.OptionType == "button" {
				face = kit.ResolveRadioButtonFace(seed, g, kit.RadioProps{Button: true, BtnFirst: true, BtnLast: true})
				out[id+"btn_height"] = face.BtnHeight
				out[id+"btn_pad_inline"] = face.BtnPadInline
				out[id+"btn_radius"] = face.BtnRadius
				out[id+"btn_font"] = face.BtnTextFontSize
				out[id+"btn_solid"] = g.ButtonStyle == kit.RadioStyleSolid
				out[id+"btn_checked_bg"] = face.BtnSolidCheckedBg
			} else {
				face = kit.ResolveRadio(seed, kit.RadioProps{})
				out[id+"box_size"] = face.RadioSize
				out[id+"dot_size"] = face.DotSize
			}
			out[id+"disabled"] = g.Disabled
			out[id+"options"] = float64(len(g.Options))
			out[id+"vertical"] = kit.RadioGroupVertical(g)
			out[id+"block"] = g.Block
			continue
		}
		r := kit.ResolveRadio(tokens, f.Props)
		out[id+"box_size"] = r.RadioSize
		out[id+"dot_size"] = r.DotSize
		out[id+"line_width"] = r.LineWidth
		out[id+"label_pad"] = r.LabelPad
		out[id+"margin_end"] = r.WrapperMarginEnd
		out[id+"checked"] = f.Props.Checked || (!f.Props.CheckedSet && f.Props.DefaultChecked)
		out[id+"controlled"] = f.Props.CheckedSet
		out[id+"disabled"] = f.Props.Disabled
		out[id+"box_bg"] = r.BoxBg
		out[id+"box_bg_checked"] = r.BoxBgChecked
		out[id+"box_border"] = r.BoxBorder
		out[id+"box_bg_disabled"] = r.BoxBgDisabled
		out[id+"dot_color"] = r.DotColor
		out[id+"dot_color_disabled"] = r.DotColorDisabled
		out[id+"label_color"] = r.LabelColor
	}
	out["rd#0.checked"] = rdLive0
	out["rd.group6_vals"] = rdVal6
	out["rd.group7_vals"] = rdVal7
	out["rd.tap_count"] = float64(rdTapCount)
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

type radioPage struct{}

func (radioPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(radioPageMeta()) }

func radioPageMeta() doc.Meta {
	return doc.Meta{
		ID: "radio", Title: "Radio 单选框",
		What: []string{
			"单选框（对齐 antd Radio 6.5.1：单选恒真回调、Group 单值、Radio.Button 三档面、outline/solid）",
			"几何官方 prepareComponentToken verbatim：radioSize=fontSizeLG=16、dotSize=radioSize-(4+lineWidth)×2=6、按钮面高 40/32/24",
			"实例模式：圆盒/圆点/按钮面（位次圆角）读活态零重建；相邻边框 -1px 折叠挂账 DIFF-010",
			"未实现：vertical/block/wireframe；wave 波纹已实现",
		},
		Demos: []doc.Demo{
			{Title: rdBasic, Note: "官方 basic：单框+onChange。", Build: func(ctx kit.BuildContext) kit.Widget { return rdRow(rdBasic) }},
			{Title: rdDis, Note: "官方 disabled：未选/已选两失效行；Toggle 按钮跨组件不入窗。", Build: func(ctx kit.BuildContext) kit.Widget { return rdRow(rdDis) }},
			{Title: rdSize, Note: "官方 size：按钮组 large/medium/small 三档。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdSize) }},
			{Title: rdGroup, Note: "官方 radiogroup：受控单值（icon+文字 label 纵排组合）。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdGroup) }},
			{Title: rdOption, Note: "官方 radiogroup-options：plain/带失效项/button 形态四组。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdOption) }},
			{Title: rdBtn, Note: "官方 radiobutton：plain/b 失效/整组失效。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdBtn) }},
			{Title: rdSolid, Note: "官方 radiobutton-solid：solid 选中 primary 底白字。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdSolid) }},
			{Title: rdVertical, Note: "官方 orientation/vertical：纵向布局 + block 铺满（360 宽）与 vertical 别名。", Build: func(ctx kit.BuildContext) kit.Widget { return rdCol(rdVertical) }},
		},
		API: radioAPITable(),
	}
}

func rdRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range rdFixtures() {
		if f.Demo != demo || f.Group != nil {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Radio(f.Props)))
	}
	return kit.RowSpacing(8, items...)
}

func rdCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range rdFixtures() {
		if f.Demo != demo || f.Group == nil {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.RadioGroup(*f.Group)))
	}
	return kit.ColumnSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	dirName := flag.String("dir", "", "direction lane: rtl")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "radio", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/radio/testdata/spec_golden/radio_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/radio/testdata/spec_golden/radio_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunRadio(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(radioPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-radio", Theme: uitest.ThemeTokens(*themeName)}
	if *dirName == "rtl" {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit radio — 7 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, radioPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "radio: window:", err)
		os.Exit(1)
	}
	rdWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-rd-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "radio: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-radio", "ok": true, "demos": 7, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunRadio(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-radio-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit radio — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, radioPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "radio fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "radio fp: run:", err)
		os.Exit(1)
	}
}
