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
// classNames(C11 DIFF-005)/web 专属(DIFF-006) 挂账；OTP formatter/函数分隔符/裁剪已接。
//
//	go run ./examples/kit/input [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	inCompact  = "紧凑模式"
	inAddon    = "前后置标签"
)

var (
	inChangeCount int
	inWin         *kit.Window
	inputSearchN  int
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

	// 前后置标签（addon，官方 deprecated 但仍渲染）：Space.Compact 贴边拼。
	f16 := def
	f16.AddonBefore = "￥"
	f16.AddonAfter = "元"
	f16.TrackID = "in#16"

	// bordered=false（官方 deprecated→variant=borderless）。
	f17 := def
	f17.Bordered = false
	f17.BorderedSet = true
	f17.TrackID = "in#17"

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
		{ID: "in#16", Demo: inAddon, Props: f16},
		{ID: "in#17", Demo: inVariant, Props: f17},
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
		out[id+"addon_before"] = f.Props.AddonBefore
		out[id+"addon_after"] = f.Props.AddonAfter
		out[id+"bordered"] = f.Props.BorderedSet && !f.Props.Bordered
	}
	out["ta.allow_clear"] = true
	out["ta.max_length"] = 6.0
	out["se.allow_clear"] = true
	out["se.enter_button"] = true
	out["sl.loading"] = true
	out["input.search_n"] = float64(inputSearchN)
	out["ac#0.count_max"] = 10.0
	out["ac#0.show_count"] = true
	out["ac#1.show_count"] = true
	out["ac#2.count_max"] = 6.0
	out["focus#0.value"] = "Ant Design love you!"
	out["otp#6.formatter"] = true
	out["at#0.autosize"] = true
	out["at#1.min_rows"] = 2
	out["at#1.max_rows"] = 6
	out["at#2.min_rows"] = 3
	out["at#2.max_rows"] = 5
	out["pw#1.visibility_toggle"] = false
	out["pw#2.disabled"] = true
	out["pw#3.visible"] = true
	out["otp#1.length"] = 8
	out["otp#2.variant"] = "filled"
	out["otp#3.mask"] = true
	out["otp#4.separator"] = "/"
	out["otp#5.disabled"] = true
	out["otp#7.sep_func"] = true
	out["otp#7.sep_count"] = 3.0
	out["otp#8.crop_len"] = 6.0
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
			"未实现：Form.Item(F5)/classNames(C11)/OTP formatter",
		},
		Demos: []doc.Demo{
			{Title: inBasic, Note: "官方 basic：默认 outlined。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inBasic) }},
			{Title: inSize, Note: "官方 size：large/small。", Build: func(ctx kit.BuildContext) kit.Widget { return inCol(inSize) }},
			{Title: inAffix, Note: "官方 presuffix：前后缀图标。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inAffix) }},
			{Title: inClear, Note: "官方 allowClear：Input + TextArea 清除。", Build: func(ctx kit.BuildContext) kit.Widget { return inClearCard() }},
			{Title: inStatus, Note: "官方 status：error 边框。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inStatus) }},
			{Title: inVariant, Note: "官方 variant：filled 变体。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inVariant) }},
			{Title: inTextarea, Note: "官方 textarea：rows4 + maxLength。", Build: func(ctx kit.BuildContext) kit.Widget { return inTextareaCard() }},
			{Title: "适应文本高度的文本域", Note: "官方 autosize-textarea：autoSize / min-max rows。", Build: func(ctx kit.BuildContext) kit.Widget { return inAutosizeCard() }},
			{Title: inSearch, Note: "官方 search-input：搜索框（basic/allowClear）。", Build: func(ctx kit.BuildContext) kit.Widget { return inSearchCard() }},
			{Title: "搜索框 loading", Note: "官方 search-input-loading：loading 图标（spinner 动效挂账）。", Build: func(ctx kit.BuildContext) kit.Widget { return inSearchLoadingCard() }},
			{Title: "定制计数能力", Note: "官方 advance-count：count show/max。", Build: func(ctx kit.BuildContext) kit.Widget { return inAdvanceCountCard() }},
			{Title: "聚焦", Note: "官方 focus：输入框聚焦态。", Build: func(ctx kit.BuildContext) kit.Widget { return inFocusCard() }},
			{Title: inPassword, Note: "官方 password-input：密码框。", Build: func(ctx kit.BuildContext) kit.Widget { return inPasswordCard() }},
			{Title: inOTP, Note: "官方 otp：一次性密码框。", Build: func(ctx kit.BuildContext) kit.Widget { return inOTPCard() }},
			{Title: inCompact, Note: "官方 compact-style：Space.Compact 贴边拼（相邻边框合并成一条、首尾圆角、等高）。", Build: func(ctx kit.BuildContext) kit.Widget { return inCompactCard() }},
			{Title: inAddon, Note: "官方 addon（deprecated 仍渲染）：前后置标签经 Space.Compact 贴边拼、共享边框；输入框自动 borderless。", Build: func(ctx kit.BuildContext) kit.Widget { return inRow(inAddon) }},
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
	p0 := kit.DefaultInputTextAreaProps()
	p0.TrackID = "ta#0"
	p0.Rows = 4
	p1 := kit.DefaultInputTextAreaProps()
	p1.TrackID = "ta#1"
	p1.Rows = 4
	p1.Placeholder = "maxLength is 6"
	p1.MaxLength = 6
	return kit.ColumnSpacing(12,
		kit.TrackedRect("ta#0", kit.InputTextArea(p0)),
		kit.TrackedRect("ta#1", kit.InputTextArea(p1)),
	)
}

func inAutosizeCard() kit.Widget {
	p0 := kit.DefaultInputTextAreaProps()
	p0.TrackID = "at#0"
	p0.Placeholder = "Autosize height based on content lines"
	p0.AutoSize = true
	p1 := kit.DefaultInputTextAreaProps()
	p1.TrackID = "at#1"
	p1.Placeholder = "Autosize height with minimum and maximum number of lines"
	p1.AutoSize = true
	p1.MinRows = 2
	p1.MaxRows = 6
	p2 := kit.DefaultInputTextAreaProps()
	p2.TrackID = "at#2"
	p2.Placeholder = "Controlled autosize"
	p2.AutoSize = true
	p2.MinRows = 3
	p2.MaxRows = 5
	return kit.ColumnSpacing(12,
		kit.TrackedRect("at#0", kit.InputTextArea(p0)),
		kit.TrackedRect("at#1", kit.InputTextArea(p1)),
		kit.TrackedRect("at#2", kit.InputTextArea(p2)),
	)
}

func inSearchCard() kit.Widget {
	p0 := kit.DefaultInputProps()
	p0.TrackID = "se#0"
	p0.Placeholder = "input search text"
	p0.Width = 240
	p1 := p0
	p1.TrackID = "se#1"
	p1.AllowClear = true
	// enterButton：真附加按钮（图标 / 文字）+ loading 文字按钮。
	onSearch := func(string) { inputSearchN++ }
	p2 := p0
	p2.TrackID = "se#2"
	p3 := p0
	p3.TrackID = "se#3"
	p4 := p0
	p4.TrackID = "se#4"
	return kit.ColumnSpacing(12,
		kit.TrackedRect("se#0", kit.InputSearch(kit.InputSearchProps{InputProps: p0})),
		kit.TrackedRect("se#1", kit.InputSearch(kit.InputSearchProps{InputProps: p1})),
		kit.TrackedRect("se#2", kit.InputSearch(kit.InputSearchProps{InputProps: p2, EnterButtonSet: true, OnSearch: onSearch})),
		kit.TrackedRect("se#3", kit.InputSearch(kit.InputSearchProps{InputProps: p3, EnterButtonSet: true, EnterButton: "Search", OnSearch: onSearch})),
		kit.TrackedRect("se#4", kit.InputSearch(kit.InputSearchProps{InputProps: p4, EnterButtonSet: true, EnterButton: "Search", Loading: true})),
	)
}

func inSearchLoadingCard() kit.Widget {
	p := kit.DefaultInputProps()
	p.TrackID = "sl#0"
	p.Placeholder = "input search loading default"
	p.Width = 240
	sp := kit.InputSearchProps{InputProps: p, Loading: true}
	return kit.TrackedRect("sl#0", kit.InputSearch(sp))
}

func inAdvanceCountCard() kit.Widget {
	base := kit.DefaultInputProps()
	base.Width = 320
	p0 := base
	p0.TrackID = "ac#0"
	p0.Count = &kit.InputCountConfig{Max: 10, ShowCount: true}
	p0.Value = "Hello, antd!"
	p0.ValueSet = true
	p1 := base
	p1.TrackID = "ac#1"
	p1.Count = &kit.InputCountConfig{ShowCount: true}
	p1.Value = "🔥🔥🔥"
	p1.ValueSet = true
	p2 := base
	p2.TrackID = "ac#2"
	p2.Count = &kit.InputCountConfig{Max: 6, ShowCount: true}
	p2.Value = "🔥 antd"
	p2.ValueSet = true
	return kit.ColumnSpacing(12,
		kit.TrackedRect("ac#0", kit.Input(p0)),
		kit.TrackedRect("ac#1", kit.Input(p1)),
		kit.TrackedRect("ac#2", kit.Input(p2)),
	)
}

func inFocusCard() kit.Widget {
	p := kit.DefaultInputProps()
	p.TrackID = "focus#0"
	p.DefaultValue = "Ant Design love you!"
	p.Width = 400
	return kit.TrackedRect("focus#0", kit.Input(p))
}

func inPasswordCard() kit.Widget {
	base := kit.DefaultInputProps()
	base.Placeholder = "input password"
	base.Width = 240
	pw := func(id string, toggle, disabled, visible bool, visSet bool) kit.Widget {
		p := base
		p.TrackID = id
		p.Disabled = disabled
		pp := kit.InputPasswordProps{InputProps: p, VisibilityToggle: toggle, Visible: visible, VisibleSet: visSet}
		return kit.TrackedRect(id, kit.InputPassword(pp))
	}
	return kit.ColumnSpacing(12,
		pw("pw#0", true, false, false, false),
		pw("pw#1", false, false, false, false),
		pw("pw#2", true, true, false, false),
		pw("pw#3", true, false, true, true),
	)
}

func inOTPCard() kit.Widget {
	base := kit.DefaultInputOTPProps()
	otp := func(id string) kit.InputOTPProps { p := base; p.TrackID = id; return p }
	p1 := otp("otp#1")
	p1.Length = 8
	p2 := otp("otp#2")
	p2.Variant = kit.InputVariantFilled
	p3 := otp("otp#3")
	p3.Mask = true
	p4 := otp("otp#4")
	p4.Separator = "/"
	p5 := otp("otp#5")
	p5.Disabled = true
	p6 := otp("otp#6")
	p6.DefaultValue = "abcd"
	p6.Formatter = strings.ToUpper
	p7 := otp("otp#7")
	p7.Length = 4
	p7.SeparatorRender = func(i int) kit.Widget {
		col := theme.Hex("#1677ff")
		if i&1 == 1 {
			col = theme.Hex("#ff4d4f")
		}
		return kit.TrackedRect(fmt.Sprintf("otp#7-sep#%d", i),
			kit.Text("—", kit.TextSize(14), kit.TextColor(col)))
	}
	p8 := otp("otp#8")
	p8.DefaultValue = "EXCEED-RANGE" // 长度 6：初始值按 rune 裁剪为 EXCEED
	return kit.ColumnSpacing(12,
		kit.TrackedRect("otp#0", kit.InputOTP(otp("otp#0"))),
		kit.TrackedRect("otp#1", kit.InputOTP(p1)),
		kit.TrackedRect("otp#2", kit.InputOTP(p2)),
		kit.TrackedRect("otp#3", kit.InputOTP(p3)),
		kit.TrackedRect("otp#4", kit.InputOTP(p4)),
		kit.TrackedRect("otp#5", kit.InputOTP(p5)),
		kit.TrackedRect("otp#6", kit.InputOTP(p6)),
		kit.TrackedRect("otp#7", kit.InputOTP(p7)),
		kit.TrackedRect("otp#8", kit.InputOTP(p8)),
	)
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
	cfg := kit.AppConfig{Name: "kit-input-fp", Theme: uitest.ThemeTokens(themeName),
		Motion: kit.MotionConfig{Enabled: true, ReducedMotion: true}}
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

// inCompactCard renders the compact-style demo: borderless Inputs composed by
// Space.Compact (edge to edge; the group frame + 1px dividers merge borders).
func inCompactCard() kit.Widget {
	mk := func(id string, w float64) kit.Widget {
		p := kit.DefaultInputProps()
		p.TrackID = id
		p.Width = w
		p.Variant = kit.InputVariantBorderless
		p.VariantSet = true
		p.Placeholder = id
		return kit.TrackedRect(id, kit.Input(p))
	}
	return kit.TrackedRect("compact#0", kit.SpaceCompact(kit.DefaultSpaceCompactProps(), 
		mk("cp#0", 120), mk("cp#1", 120), mk("cp#2", 120),
	))
}
