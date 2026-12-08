//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Button 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// preset 20 色（DIFF-004 色阶基建）/href 链接（DIFF-006）；wave 已实现
// （DIFF-007）/Group（legacy 挂账）/component-token（F6）/style-class（C11）挂账。
//
//	go run ./examples/kit/button [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	btnPreset   = "预设色彩"
	btnBasic    = "语法糖"
	btnGhost    = "幽灵按钮"
	btnDanger   = "危险按钮"
	btnDisabled = "不可用状态"
	btnLoading  = "加载中状态"
	btnSize     = "尺寸"
	btnGroup    = "Group 尺寸级联"
	btnGradient = "linear-gradient 渐变"
)

var btnTapCount int

type btnFixture struct {
	ID    string
	Demo  string
	Props kit.ButtonProps
}

func btnFixtures() []btnFixture {
	fx := []btnFixture{
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Primary", TrackID: "btn#0",
			OnTap: func() { btnTapCount++ }}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorDefault, Title: "Default", TrackID: "btn#1"}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorDefault, Variant: kit.ButtonVariantDashed, Title: "Dashed", TrackID: "btn#2"}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantText, Title: "Text", TrackID: "btn#3"}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantLink, Title: "Link", TrackID: "btn#4"}},
		{Demo: btnDanger, Props: kit.ButtonProps{Color: kit.ButtonColorDanger, Variant: kit.ButtonVariantSolid, Title: "Danger", TrackID: "btn#5"}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantFilled, Title: "Filled", TrackID: "btn#6"}},
		{Demo: btnGhost, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Ghost: true, Title: "Ghost", TrackID: "btn#7"}},
		{Demo: btnLoading, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Loading", Loading: true, TrackID: "btn#8"}},
		{Demo: btnDisabled, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Disabled", Disabled: true, TrackID: "btn#9"}},
		{Demo: btnDisabled, Props: kit.ButtonProps{Color: kit.ButtonColorDefault, Title: "Disabled", Disabled: true, TrackID: "btn#10"}},
		{Demo: btnBasic, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Icon", Icon: "search", TrackID: "btn#11"}},
		{Demo: btnSize, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Large", Size: kit.ButtonSizeLarge, TrackID: "btn#12"}},
		{Demo: btnSize, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Middle", TrackID: "btn#13"}},
		{Demo: btnSize, Props: kit.ButtonProps{Color: kit.ButtonColorPrimary, Title: "Small", Size: kit.ButtonSizeSmall, TrackID: "btn#14"}},
		{Demo: btnPreset, Props: kit.ButtonProps{Color: "gold", Variant: kit.ButtonVariantSolid, Title: "Gold", TrackID: "btn#15"}},
		{Demo: btnPreset, Props: kit.ButtonProps{Color: "purple", Variant: kit.ButtonVariantOutlined, Title: "Purple", TrackID: "btn#16"}},
		{Demo: btnPreset, Props: kit.ButtonProps{Color: "magenta", Variant: kit.ButtonVariantFilled, Title: "Magenta", TrackID: "btn#17"}},
		{Demo: btnPreset, Props: kit.ButtonProps{Color: "volcano", Variant: kit.ButtonVariantText, Title: "Volcano", TrackID: "btn#18"}},
	}
	for i := range fx {
		if fx[i].ID == "" {
			fx[i].ID = fmt.Sprintf("btn#%d", i)
		}
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range btnFixtures() {
		r := kit.ResolveButton(tokens, f.Props)
		out[fmt.Sprintf("btn#%d.height", i)] = r.Height
		out[fmt.Sprintf("btn#%d.pad_h", i)] = r.PadH
		out[fmt.Sprintf("btn#%d.font_size", i)] = r.FontSize
		out[fmt.Sprintf("btn#%d.radius", i)] = r.Radius
		out[fmt.Sprintf("btn#%d.bg", i)] = r.Face.Bg
		out[fmt.Sprintf("btn#%d.text", i)] = r.Face.Text
		out[fmt.Sprintf("btn#%d.border", i)] = r.Face.Border
		out[fmt.Sprintf("btn#%d.disabled", i)] = f.Props.Disabled
		out[fmt.Sprintf("btn#%d.loading", i)] = f.Props.Loading
	}
	out["btn.tap_count"] = float64(btnTapCount)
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

type buttonPage struct{}

func (buttonPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(buttonPageMeta()) }

func buttonPageMeta() doc.Meta {
	return doc.Meta{
		ID: "button", Title: "Button 按钮",
		What: []string{
			"按钮（对齐 antd Button 6.5.1：primary/default/danger × solid/outlined/dashed/filled/text/link）",
			"五态面（rest/hover/active/disabled/loading）状态解析油漆零重建；size 三档（32/24/40）",
			"block/ghost/icon/autoInsertSpace/loading spin；preset 20 色挂账（色阶基建另轮）",
			"未实现：href 链接/Dangerous legacy 别名外/preset 色/Group（legacy）；wave 波纹已实现（behavior.Wave）",
		},
		Demos: []doc.Demo{
			{Title: btnBasic, Note: "官方 basic：五变体。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnBasic) }},
			{Title: btnDanger, Note: "官方 danger：危险色。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnDanger) }},
			{Title: btnGhost, Note: "官方 ghost：透明底。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnGhost) }},
			{Title: btnDisabled, Note: "官方 disabled：禁用双态。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnDisabled) }},
			{Title: btnLoading, Note: "官方 loading：spin+阻断。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnLoading) }},
			{Title: btnSize, Note: "官方 size：三档。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnSize) }},
			{Title: btnPreset, Note: "官方 preset：金色阶/紫描边/品红填充/火山文字。", Build: func(ctx kit.BuildContext) kit.Widget { return btnCol(btnPreset) }},
			{Title: btnGroup, Note: "Group：尺寸经 ConfigProvider 下发（large），子按钮不显式设尺寸。", Build: func(ctx kit.BuildContext) kit.Widget { return btnGroupDemo() }},
			{Title: btnGradient, Note: "linear-gradient：主按钮 rest 态 135deg #6253e1→#04befe。", Build: func(ctx kit.BuildContext) kit.Widget { return btnGradientDemo() }},
		},
		API: buttonAPITable(),
	}
}

func btnGroupDemo() kit.Widget {
	return kit.TrackedRect("btn-group", kit.ButtonGroup(kit.ButtonGroupProps{
		Size: kit.ButtonSizeLarge,
		Children: []kit.Widget{
			kit.Button(kit.ButtonProps{Title: "Large A", TrackID: "btn-group-a"}),
			kit.Button(kit.ButtonProps{Title: "Large B", TrackID: "btn-group-b"}),
			kit.Button(kit.ButtonProps{Title: "Large C", TrackID: "btn-group-c"}),
		},
	}))
}

func btnGradientDemo() kit.Widget {
	grad := &kit.ButtonGradient{From: theme.Hex("#6253e1"), To: theme.Hex("#04befe")}
	return kit.TrackedRect("btn-gradient", kit.Button(kit.ButtonProps{
		Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid, Size: kit.ButtonSizeLarge,
		Title: "Gradient Button", TrackID: "btn-gradient-0",
		Styles: kit.ButtonStyles{Gradient: grad},
	}))
}

func btnCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range btnFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Button(f.Props)))
	}
	return kit.RowSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "button", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/button/testdata/spec_golden/button_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/button/testdata/spec_golden/button_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunButton(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(buttonPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-button", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit button — 7 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, buttonPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "button: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-btn-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "button: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-button", "ok": true, "demos": 7, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunButton(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-btn-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit button — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, buttonPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "button fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "button fp: run:", err)
		os.Exit(1)
	}
}
