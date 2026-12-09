//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// InputNumber 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// classNames(DIFF-003) 为 C11 永久项；bordered/formatter info/changeOnBlur/键盘滚轮/stringMode/spinner 已接。
//
//	go run ./examples/kit/input-number [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	inmBasic  = "基本"
	inmCtrl   = "步进器"
	inmSize   = "三种大小"
	inmPrec   = "精度"
	inmRange  = "范围"
	inmDis    = "禁用"
	inmVar    = "形态变体"
	inmSt     = "自定义状态"
	inmPs     = "前缀/后缀"
	inmFmt    = "格式化展示"
	inmKey    = "键盘行为"
	inmString = "高精度字符串"
	inmSpin   = "拨轮"
	inmWheel  = "鼠标滚轮"
	inmFocus  = "聚焦"
	inmAddon  = "前后置标签"
)

var (
	inmWin       *kit.Window
	inmChangeN   int
	inmLive1     float64 = 10 // inm#1 活值（步进器点击改写）
	inmKeyLive   float64 = 3  // inm#20 活值（键盘 ↑/↓ 改写）
	inmWheelLive float64 = 3  // inm#23 活值（滚轮改写）
	inmEnterN    int          // inm#20 Enter 回调次数
	inmStrLive   string       // inm#str stringMode 活值（精确十进制）
)

type inmFixture struct {
	ID    string
	Demo  string
	Props kit.InputNumberProps
}

func inmFixtures() []inmFixture {
	def := kit.DefaultInputNumberProps()

	f0 := def
	f0.TrackID = "inm#0"
	f0.OnChange = func(float64) { inmChangeN++ }

	f1 := def
	f1.TrackID = "inm#1"
	f1.DefaultValue = 10
	f1.OnChange = func(v float64) { inmChangeN++; inmLive1 = v }

	f2 := def
	f2.TrackID = "inm#2"
	f2.Size = kit.InputSizeSmall

	f3 := def
	f3.TrackID = "inm#3"
	f3.Size = kit.InputSizeLarge

	f4 := def
	f4.TrackID = "inm#4"
	f4.Precision = 2
	f4.PrecisionSet = true

	f5 := def
	f5.TrackID = "inm#5"
	f5.Min = 0
	f5.MinSet = true
	f5.Max = 100
	f5.MaxSet = true

	f6 := def
	f6.TrackID = "inm#6"
	f6.Disabled = true

	f7 := def
	f7.TrackID = "inm#7"
	f7.Width = 200
	f8 := def
	f8.TrackID = "inm#8"
	f8.Width = 200
	f8.Variant = kit.InputVariantFilled
	f8.VariantSet = true
	f9 := def
	f9.TrackID = "inm#9"
	f9.Width = 200
	f9.Variant = kit.InputVariantBorderless
	f9.VariantSet = true
	f10 := def
	f10.TrackID = "inm#10"
	f10.Width = 200
	f10.Variant = kit.InputVariantUnderlined
	f10.VariantSet = true

	f11 := def
	f11.TrackID = "inm#11"
	f11.Width = 300
	f11.Status = kit.InputStatusError
	f12 := def
	f12.TrackID = "inm#12"
	f12.Width = 300
	f12.Status = kit.InputStatusWarning
	f13 := def
	f13.TrackID = "inm#13"
	f13.Width = 300
	f13.Status = kit.InputStatusError
	f13.Prefix = "ClockCircleOutlined"
	f14 := def
	f14.TrackID = "inm#14"
	f14.Width = 300
	f14.Status = kit.InputStatusWarning
	f14.Prefix = "ClockCircleOutlined"

	f15 := def
	f15.TrackID = "inm#15"
	f15.Width = 300
	f15.Prefix = "￥"
	f16 := def
	f16.TrackID = "inm#16"
	f16.Width = 300
	f16.Prefix = "￥"
	f16.Disabled = true
	f17 := def
	f17.TrackID = "inm#17"
	f17.Width = 300
	f17.Suffix = "RMB"

	f18 := def
	f18.TrackID = "inm#18"
	f18.DefaultValue = 1000
	f18.Formatter = formatUSD
	f18.Parser = parseUSD
	f19 := def
	f19.TrackID = "inm#19"
	f19.DefaultValue = 100
	f19.Min, f19.MinSet = 0, true
	f19.Max, f19.MaxSet = 100, true
	f19.Formatter = func(v float64, info kit.InputNumberFormatterInfo) string {
		if info.UserTyping {
			return info.Input // 输入中回显原始文本，正式展示再走格式化
		}
		return strconv.FormatFloat(v, 'f', 0, 64) + "%"
	}
	f19.Parser = func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSpace(strings.ReplaceAll(s, "%", "")), 64)
		return v
	}

	f20 := def
	f20.TrackID = "inm#20"
	f20.Min, f20.MinSet = 1, true
	f20.Max, f20.MaxSet = 10, true
	f20.DefaultValue = 3
	f20.OnChange = func(v float64) { inmChangeN++; inmKeyLive = v }
	f20.OnPressEnter = func() { inmEnterN++ }

	f21 := def
	f21.TrackID = "inm#21"
	f21.Mode = "spinner"
	f21.Width = 150
	f21.DefaultValue = 3
	f22 := f21
	f22.TrackID = "inm#22"
	f22.Variant = kit.InputVariantFilled
	f22.VariantSet = true

	f23 := def
	f23.TrackID = "inm#23"
	f23.Min, f23.MinSet = 1, true
	f23.Max, f23.MaxSet = 10, true
	f23.DefaultValue = 3
	f23.ChangeOnWheel = true
	f23.OnChange = func(v float64) { inmChangeN++; inmWheelLive = v }

	f24 := def
	f24.TrackID = "inm#24"
	f24.DefaultValue = 3
	f24.Width = 200

	// stringMode：精确十进制字符串（0.1 + step 0.2 = 0.3，无 float 漂移）。
	f25 := def
	f25.TrackID = "inm#str"
	f25.StringMode = true
	f25.DefaultStrSet, f25.DefaultValueStr = true, "0.1"
	f25.Step, f25.StepSet = 0.2, true
	f25.Width = 160
	f25.OnChangeStr = func(v string) { inmStrLive = v }

	// 前后置标签（addon，官方 deprecated 但仍渲染）：Space.Compact 贴边拼。
	f26 := kit.DefaultInputNumberProps()
	f26.AddonBefore = "元"
	f26.AddonAfter = "个"
	f26.TrackID = "inm#26"

	// bordered 弃用别名：BorderedSet=true + Bordered=false → borderless。
	f27 := def
	f27.TrackID = "inm#27"
	f27.Width = 200
	f27.Bordered = false
	f27.BorderedSet = true

	return []inmFixture{
		{ID: "inm#0", Demo: inmBasic, Props: f0},
		{ID: "inm#1", Demo: inmCtrl, Props: f1},
		{ID: "inm#2", Demo: inmSize, Props: f2},
		{ID: "inm#3", Demo: inmSize, Props: f3},
		{ID: "inm#4", Demo: inmPrec, Props: f4},
		{ID: "inm#5", Demo: inmRange, Props: f5},
		{ID: "inm#6", Demo: inmDis, Props: f6},
		{ID: "inm#7", Demo: inmVar, Props: f7},
		{ID: "inm#8", Demo: inmVar, Props: f8},
		{ID: "inm#9", Demo: inmVar, Props: f9},
		{ID: "inm#10", Demo: inmVar, Props: f10},
		{ID: "inm#11", Demo: inmSt, Props: f11},
		{ID: "inm#12", Demo: inmSt, Props: f12},
		{ID: "inm#13", Demo: inmSt, Props: f13},
		{ID: "inm#14", Demo: inmSt, Props: f14},
		{ID: "inm#15", Demo: inmPs, Props: f15},
		{ID: "inm#16", Demo: inmPs, Props: f16},
		{ID: "inm#17", Demo: inmPs, Props: f17},
		{ID: "inm#18", Demo: inmFmt, Props: f18},
		{ID: "inm#19", Demo: inmFmt, Props: f19},
		{ID: "inm#20", Demo: inmKey, Props: f20},
		{ID: "inm#21", Demo: inmSpin, Props: f21},
		{ID: "inm#22", Demo: inmSpin, Props: f22},
		{ID: "inm#23", Demo: inmWheel, Props: f23},
		{ID: "inm#24", Demo: inmFocus, Props: f24},
		{ID: "inm#str", Demo: inmString, Props: f25},
		{ID: "inm#26", Demo: inmAddon, Props: f26},
		{ID: "inm#27", Demo: inmVar, Props: f27},
	}
}

func formatUSD(v float64, info kit.InputNumberFormatterInfo) string {
	if info.UserTyping {
		return info.Input
	}
	s := strconv.FormatFloat(v, 'f', 0, 64)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 && r != '-' {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return "$ " + b.String()
}

func parseUSD(s string) float64 {
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range inmFixtures() {
		id := fmt.Sprintf("inm#%d.", i)
		r := kit.ResolveInputNumber(tokens, f.Props)
		out[id+"control_width"] = r.ControlWidth
		out[id+"handle_width"] = r.HandleWidth
		out[id+"handle_font"] = r.HandleFont
		out[id+"height"] = r.Height
		out[id+"handle_bg"] = kit.ColorRGBA(r.HandleBg)
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"precision"] = float64(f.Props.Precision)
		out[id+"min"] = f.Props.Min
		out[id+"max"] = f.Props.Max
		out[id+"variant"] = string(kit.InputResolveVariant(kit.InputProps{Variant: f.Props.Variant, VariantSet: f.Props.VariantSet,
			Bordered: f.Props.Bordered, BorderedSet: f.Props.BorderedSet}))
		out[id+"status"] = string(f.Props.Status)
		out[id+"prefix"] = f.Props.Prefix
		out[id+"suffix"] = f.Props.Suffix
		out[id+"addon_before"] = f.Props.AddonBefore
		out[id+"addon_after"] = f.Props.AddonAfter
		out[id+"mode"] = f.Props.Mode
		out[id+"keyboard"] = f.Props.Keyboard
		out[id+"change_on_wheel"] = f.Props.ChangeOnWheel
		out[id+"change_on_blur"] = f.Props.ChangeOnBlur
		out[id+"bordered"] = f.Props.Bordered
		out[id+"formatter"] = f.Props.Formatter != nil
		if f.Props.Formatter != nil {
			out[id+"formatter_typing"] = kit.FormatInputNumberInfo(f.Props, 0,
				kit.InputNumberFormatterInfo{UserTyping: true, Input: "TYPING"})
		}
		// 活值（步进器点击改写）。
		if inst := kit.BuildInputNumber(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"value"] = inst.Value()
			out[id+"display"] = kit.FormatInputNumber(f.Props, inst.Value())
		}
	}
	out["inm#1.value"] = inmLive1
	out["inm#20.value"] = inmKeyLive
	out["inm#23.value"] = inmWheelLive
	out["inm.enter_count"] = float64(inmEnterN)
	out["inm.change_count"] = float64(inmChangeN)
	out["inm.str"] = inmStrLive
	smp := kit.DefaultInputNumberProps()
	smp.StringMode = true
	smp.DefaultStrSet, smp.DefaultValueStr = true, "0.1"
	out["inm.str.initial"] = kit.BuildInputNumber(kit.DefaultScopeCtx().WithTheme(tokens), smp).ValueStr()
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

type inmPage struct{}

func (inmPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(inmPageMeta()) }

func inmPageMeta() doc.Meta {
	return doc.Meta{
		ID: "input-number", Title: "InputNumber 数字输入框",
		What: []string{
			"数字输入框（对齐 antd InputNumber 6.5.1：step/min/max/precision/controls/formatter）",
			"几何官方 prepareComponentToken verbatim：controlWidth=90、handleWidth=controlHeightSM-lineWidth×2=22、handleFontSize=fontSize/2=7、handleBg=colorBgContainer、handleHoverColor=colorPrimary",
			"实例模式：外壳 paint 面 + 内嵌编辑内核 + 右侧上下步进器（点击 stepBy 钳制 [min,max]+precision）",
			"classNames 为 C11 永久项；bordered/formatter info/changeOnBlur/键盘滚轮/stringMode/spinner 已接",
		},
		Demos: []doc.Demo{
			{Title: inmBasic, Note: "官方 basic：默认数字框。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmBasic) }},
			{Title: inmCtrl, Note: "官方 controls：步进器加减。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmCtrl) }},
			{Title: inmSize, Note: "官方 size：small/large。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmSize) }},
			{Title: inmPrec, Note: "官方 precision：精度 2。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmPrec) }},
			{Title: inmRange, Note: "官方 out-of-range：min 0/max 100。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmRange) }},
			{Title: inmDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmDis) }},
			{Title: inmVar, Note: "官方 variant：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmVar) }},
			{Title: inmSt, Note: "官方 status：error/warning ± prefix。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmSt) }},
			{Title: inmPs, Note: "官方 presuffix：文本前缀/后缀 + 禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmPs) }},
			{Title: inmFmt, Note: "官方 formatter/parser：$ 千分位 / 百分比。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmFmt) }},
			{Title: inmKey, Note: "官方 keyboard：↑/↓ 步进。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmKey) }},
			{Title: inmSpin, Note: "官方 spinner：左右 action 拨轮。", Build: func(ctx kit.BuildContext) kit.Widget { return inmCol(inmSpin) }},
			{Title: inmWheel, Note: "官方 change-on-wheel：滚轮步进（消费滚轮不滚页）。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmWheel) }},
			{Title: inmFocus, Note: "官方 focus：输入框聚焦。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmFocus) }},
			{Title: inmString, Note: "stringMode：精确十进制字符串步进（0.1+0.2=0.3 无 float 漂移；官方 API 无 demo）。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmString) }},
			{Title: inmAddon, Note: "官方 addon（deprecated 仍渲染）：前后置标签经 Space.Compact 贴边拼、共享边框。", Build: func(ctx kit.BuildContext) kit.Widget { return inmRow(inmAddon) }},
		},
		API: inputNumberAPITable(),
	}
}

func inmRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inmFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.InputNumber(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func inmCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inmFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.InputNumber(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "input-number", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/input-number/testdata/spec_golden/input_number_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/input-number/testdata/spec_golden/input_number_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunInputNumber(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(inmPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-input-number", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input-number — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, inmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input-number: window:", err)
		os.Exit(1)
	}
	inmWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-inm-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "input-number: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-input-number", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunInputNumber(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-input-number-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input-number — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, inmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input-number fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "input-number fp: run:", err)
		os.Exit(1)
	}
}
