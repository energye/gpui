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
// 浮层 flip(DIFF-001 F4)/虚拟滚动(DIFF-002)/classNames(DIFF-003)/web 专属(DIFF-004)/
// 键盘导航(DIFF-005) 挂账。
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
	acBasic = "基本使用"
	acOpts  = "自定义选项"
	acCase  = "不区分大小写"
	acClear = "清除"
	acSt    = "自定义状态"
	acVar   = "多种形态"
)

var (
	acWin     *kit.Window
	acLive0   bool
	acChangeN int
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
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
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
	out["ac.change_count"] = float64(acChangeN)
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

type acPage struct{}

func (acPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(acPageMeta()) }

func acPageMeta() doc.Meta {
	return doc.Meta{
		ID: "auto-complete", Title: "AutoComplete 自动完成",
		What: []string{
			"自动完成（对齐 antd AutoComplete 6.5.1：可输入 + 建议下拉 + backfill 回填）",
			"几何复用 Select/Input：optionHeight=controlHeight=32、optionFontSize=14；输入内核 textinput.Box",
			"实例模式：可输入触发框 + 建议下拉叠层（输入过滤）；backfill 回填 + allowClear",
			"未实现：浮层 flip(F4)/虚拟滚动/classNames/自定义渲染/键盘导航",
		},
		Demos: []doc.Demo{
			{Title: acBasic, Note: "官方 basic：输入建议。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acBasic) }},
			{Title: acOpts, Note: "官方 options：数据源。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acOpts) }},
			{Title: acCase, Note: "官方 non-case-sensitive：不区分大小写。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acCase) }},
			{Title: acClear, Note: "官方 allowClear：清除。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acClear) }},
			{Title: acSt, Note: "官方 status：error/warning。", Build: func(ctx kit.BuildContext) kit.Widget { return acRow(acSt) }},
			{Title: acVar, Note: "官方 variant：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return acCol(acVar) }},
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
		Title: "gpui kit auto-complete — 5 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-auto-complete", "ok": true, "demos": 5, "spec": "v2"})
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
