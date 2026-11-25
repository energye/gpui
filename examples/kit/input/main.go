//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Input 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// Form.Item(DIFF-001)/addon(DIFF-002)/bordered(DIFF-003)/clear 图标命中(DIFF-004)/
// classNames(C11 DIFF-005)/web 专属(DIFF-006)/OTP formatter(DIFF-007) 挂账。
//
//	go run ./examples/kit/input [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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

// 官方 demo h3 标题 verbatim。
const (
	inBasic    = "基本使用"
	inSize     = "三种大小"
	inAffix    = "带前缀/后缀"
	inClear    = "带移除图标"
	inStatus   = "状态"
	inVariant  = "变体"
	inTextarea = "文本域"
	inSearch   = "搜索框"
	inPassword = "密码框"
	inOTP      = "一次性密码框"
)

var (
	inChangeCount int
	inWin         *kit.Window
)

func inRebuild() {
	if inWin != nil {
		inWin.Rebuild()
	}
}

type inFixture struct {
	ID    string
	Demo  string
	Props kit.InputProps
}

func inFixtures() []inFixture {
	def := kit.DefaultInputProps()

	f0 := def
	f0.TrackID = "in#0"
	f0.Placeholder = "Basic usage"
	f0.OnChange = func(string) { inChangeCount++ }

	f1 := def
	f1.Size = kit.InputSizeLarge
	f1.Prefix = "UserOutlined"
	f1.Placeholder = "large size"
	f1.TrackID = "in#1"

	f2 := def
	f2.Size = kit.InputSizeSmall
	f2.Prefix = "UserOutlined"
	f2.Placeholder = "small size"
	f2.TrackID = "in#2"

	f3 := def
	f3.Prefix = "UserOutlined"
	f3.Suffix = "InfoCircleOutlined"
	f3.Placeholder = "Enter your username"
	f3.TrackID = "in#3"

	f4 := def
	f4.AllowClear = true
	f4.Placeholder = "input with clear icon"
	f4.TrackID = "in#4"

	f5 := def
	f5.Status = kit.InputStatusError
	f5.TrackID = "in#5"

	f6 := def
	f6.Variant = kit.InputVariantFilled
	f6.VariantSet = true
	f6.TrackID = "in#6"

	// 中号（官方 size 第二实例，带 userId 前缀）
	f7 := def
	f7.Size = kit.InputSizeMedium
	f7.Prefix = "UserOutlined"
	f7.Placeholder = "default size"
	f7.TrackID = "in#7"

	// 状态：warning / error+prefix / warning+prefix
	f8 := def
	f8.Status = kit.InputStatusWarning
	f8.Placeholder = "Warning"
	f8.TrackID = "in#8"

	f9 := def
	f9.Status = kit.InputStatusError
	f9.Prefix = "ClockCircleOutlined"
	f9.Placeholder = "Error with prefix"
	f9.TrackID = "in#9"

	f10 := def
	f10.Status = kit.InputStatusWarning
	f10.Prefix = "ClockCircleOutlined"
	f10.Placeholder = "Warning with prefix"
	f10.TrackID = "in#10"

	// 变体：borderless / underlined / outlined
	f11 := def
	f11.Variant = kit.InputVariantBorderless
	f11.VariantSet = true
	f11.Placeholder = "Borderless"
	f11.TrackID = "in#11"

	f12 := def
	f12.Variant = kit.InputVariantUnderlined
	f12.VariantSet = true
	f12.Placeholder = "Underlined"
	f12.TrackID = "in#12"

	f13 := def
	f13.Variant = kit.InputVariantOutlined
	f13.VariantSet = true
	f13.Placeholder = "Outlined"
	f13.TrackID = "in#13"

	// 前后缀文本（￥/RMB）与禁用
	f14 := def
	f14.Prefix = "￥"
	f14.Suffix = "RMB"
	f14.TrackID = "in#14"

	f15 := def
	f15.Prefix = "￥"
	f15.Suffix = "RMB"
	f15.Disabled = true
	f15.TrackID = "in#15"

	return []inFixture{
		{ID: "in#0", Demo: inBasic, Props: f0},
		{ID: "in#1", Demo: inSize, Props: f1},
		{ID: "in#2", Demo: inSize, Props: f2},
		{ID: "in#3", Demo: inAffix, Props: f3},
		{ID: "in#4", Demo: inClear, Props: f4},
		{ID: "in#5", Demo: inStatus, Props: f5},
		{ID: "in#6", Demo: inVariant, Props: f6},
		{ID: "in#7", Demo: inSize, Props: f7},
		{ID: "in#8", Demo: inStatus, Props: f8},
		{ID: "in#9", Demo: inStatus, Props: f9},
		{ID: "in#10", Demo: inStatus, Props: f10},
		{ID: "in#11", Demo: inVariant, Props: f11},
		{ID: "in#12", Demo: inVariant, Props: f12},
		{ID: "in#13", Demo: inVariant, Props: f13},
		{ID: "in#14", Demo: inAffix, Props: f14},
		{ID: "in#15", Demo: inAffix, Props: f15},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range inFixtures() {
		id := fmt.Sprintf("in#%d.", i)
		r := kit.ResolveInput(tokens, f.Props)
		out[id+"height"] = r.Height
		out[id+"pad_block"] = r.PadBlock
		out[id+"pad_inline"] = r.PadInline
		out[id+"font_size"] = r.FontSize
		out[id+"radius"] = r.Radius
		out[id+"affix_padding"] = r.AffixPadding
		out[id+"bg"] = kit.ColorRGBA(r.Bg)
		out[id+"border"] = kit.ColorRGBA(kit.InputBorderColor(r, f.Props, kit.InputResolveVariant(f.Props)))
		out[id+"text_color"] = kit.ColorRGBA(r.TextColor)
		out[id+"size"] = string(f.Props.Size)
		out[id+"variant"] = string(kit.InputResolveVariant(f.Props))
		out[id+"status"] = string(f.Props.Status)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"allow_clear"] = f.Props.AllowClear
		out[id+"prefix"] = f.Props.Prefix
		out[id+"suffix"] = f.Props.Suffix
	}
	out["ta.allow_clear"] = true
	out["in.change_count"] = float64(inChangeCount)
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

type inPage struct{}

func (inPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(inPageMeta()) }

func inPageMeta() doc.Meta {
	return doc.Meta{
		ID: "input", Title: "Input 输入框",
		What: []string{
			"输入框（对齐 antd Input 6.5.1：Input/TextArea/Search/Password/OTP 家族）",
			"几何官方 initComponentToken verbatim：paddingBlock=round((controlHeight-fontSize×lineHeight)/2)-lineWidth、paddingInline=paddingSM-lineWidth=11、radius 6/4/8",
			"实例模式：外壳 paint 面画边框/底/焦点环 + 内嵌 textinput.Box 编辑内核 + 前后缀/清除/计数；焦点走窗口 FocusManager",
			"未实现：Form.Item(F5)/addon(deprecated)/bordered(deprecated)/classNames(C11)/OTP formatter",
		},
		Demos: []doc.Demo{
			{Title: inBasic, Note: "官方 basic：默认 outlined。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inBasic) }},
			{Title: inSize, Note: "官方 size：large/small。", Build: func(ctx kit.BuildContext) kit.Widget { return inCol(inSize) }},
			{Title: inAffix, Note: "官方 presuffix：前后缀图标。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inAffix) }},
			{Title: inClear, Note: "官方 allowClear：Input + TextArea 清除。", Build: func(ctx kit.BuildContext) kit.Widget { return inClearCard() }},
			{Title: inStatus, Note: "官方 status：error 边框。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inStatus) }},
			{Title: inVariant, Note: "官方 variant：filled 变体。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inVariant) }},
			{Title: inTextarea, Note: "官方 textarea：多行。", Build: func(ctx kit.BuildContext) kit.Widget { return inTextareaCard() }},
			{Title: inSearch, Note: "官方 search-input：搜索框。", Build: func(ctx kit.BuildContext) kit.Widget { return inSearchCard() }},
			{Title: inPassword, Note: "官方 password-input：密码框。", Build: func(ctx kit.BuildContext) kit.Widget { return inPasswordCard() }},
			{Title: inOTP, Note: "官方 otp：一次性密码框。", Build: func(ctx kit.BuildContext) kit.Widget { return inOTPCard() }},
		},
		API: inputAPITable(),
	}
}

func inRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Input(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func inCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range inFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Input(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func inClearCard() kit.Widget {
	p := kit.DefaultInputTextAreaProps()
	p.TrackID = "ta-clear"
	p.Placeholder = "textarea with clear icon"
	p.AllowClear = true
	return kit.ColumnSpacing(12, inRow(inClear), kit.TrackedRect("ta-clear", kit.InputTextArea(p)))
}

func inTextareaCard() kit.Widget {
	p := kit.DefaultInputTextAreaProps()
	p.TrackID = "ta#0"
	p.Placeholder = "TextArea"
	return kit.TrackedRect("ta#0", kit.InputTextArea(p))
}

func inSearchCard() kit.Widget {
	p := kit.DefaultInputProps()
	p.TrackID = "se#0"
	p.Placeholder = "Search"
	p.Width = 240
	sp := kit.InputSearchProps{InputProps: p}
	return kit.TrackedRect("se#0", kit.InputSearch(sp))
}

func inPasswordCard() kit.Widget {
	p := kit.DefaultInputProps()
	p.TrackID = "pw#0"
	p.Placeholder = "Password"
	p.Width = 240
	pp := kit.InputPasswordProps{InputProps: p, VisibilityToggle: true}
	return kit.TrackedRect("pw#0", kit.InputPassword(pp))
}

func inOTPCard() kit.Widget {
	p := kit.DefaultInputOTPProps()
	p.TrackID = "otp#0"
	return kit.TrackedRect("otp#0", kit.InputOTP(p))
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "input", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/input/testdata/spec_golden/input_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/input/testdata/spec_golden/input_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunInput(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(inPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-input", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input — 11 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, inPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input: window:", err)
		os.Exit(1)
	}
	inWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-in-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "input: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-input", "ok": true, "demos": 11, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunInput(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-input-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit input — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, inPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "input fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "input fp: run:", err)
		os.Exit(1)
	}
}
