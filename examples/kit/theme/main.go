//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Theme 示例窗（换肤基座）：主题算法 / 自定义 seed / Token 读数。
// ui/theme 的 Seed→算法→Tokens 已 F0-1 golden 对齐官方（四套主题×130 token）；
// 本窗演示换肤（ConfigProvider 注入 Tokens）与 Token 读数。
//
//	go run ./examples/kit/theme [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	thAlgo   = "主题算法"
	thSeed   = "自定义主色"
	thTokens = "Token 读数"
)

func hexOf(c theme.Color) string {
	// theme.Color 通道为 0..1。
	r := int(c.R*255 + 0.5)
	g := int(c.G*255 + 0.5)
	b := int(c.B*255 + 0.5)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// tokenSample reads ctx.Theme() so a wrapping ConfigProvider recolors it.
type tokenSample struct{ label string }

func (w tokenSample) Build(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	return kit.SizedBox(160, 96, kit.DecoratedBox(kit.PrimDecorSpec{
		Bg: t.ColorBgContainer, Border: t.ColorBorder, BorderWidth: 1, Radius: t.Radius,
	}, kit.Padding(kit.EdgeInsetsAll(10), kit.ColumnSpacing(8,
		kit.Text(w.label, kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)),
		kit.SizedBox(0, t.ControlHeight/2, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimary, Radius: t.RadiusSM}, nil)),
	))))
}

func themeAlgoCard() kit.Widget {
	def := theme.DefaultTokens()
	dark := theme.DarkTokens()
	compact := theme.CompactTokens()
	return kit.RowSpacing(12,
		kit.ConfigProvider(kit.ConfigProviderProps{Theme: &def, Child: tokenSample{label: "Default"}}),
		kit.ConfigProvider(kit.ConfigProviderProps{Theme: &dark, Child: tokenSample{label: "Dark"}}),
		kit.ConfigProvider(kit.ConfigProviderProps{Theme: &compact, Child: tokenSample{label: "Compact"}}),
	)
}

func themeSeedCard() kit.Widget {
	s := theme.DefaultSeed()
	s.ColorPrimary = "#722ed1"
	custom := theme.DefaultAlgorithm(s)
	return kit.RowSpacing(12,
		kit.ConfigProvider(kit.ConfigProviderProps{Theme: &custom, Child: tokenSample{label: "Custom #722ed1"}}),
	)
}

func themeTokensCard() kit.Widget {
	t := theme.DefaultTokens()
	rows := []string{
		fmt.Sprintf("colorPrimary    = %s", hexOf(t.ColorPrimary)),
		fmt.Sprintf("colorBgContainer= %s", hexOf(t.ColorBgContainer)),
		fmt.Sprintf("colorText       = %s", hexOf(t.ColorText)),
		fmt.Sprintf("controlHeight   = %.0f", t.ControlHeight),
		fmt.Sprintf("borderRadius    = %.0f", t.Radius),
		fmt.Sprintf("fontSize        = %.0f", t.FontSize),
	}
	var lines []kit.Widget
	for _, r := range rows {
		lines = append(lines, kit.Text(r, kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)))
	}
	return kit.Padding(kit.EdgeInsetsAll(10), kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorBgContainer, Border: t.ColorBorder, BorderWidth: 1, Radius: t.Radius},
		kit.ColumnSpacing(4, lines...)))
}

// namespacedFacts reports token values（官方 golden 值，F0-1 已对账）。
// 颜色按 0..255 通道取整（数值事实；hex 字符串不算数事实）。
func ch255(v float64) float64 { return float64(int(v*255 + 0.5)) }

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	def := theme.DefaultTokens()
	dark := theme.DarkTokens()
	compact := theme.CompactTokens()
	out["theme.default.control_height"] = def.ControlHeight
	out["theme.default.radius"] = def.Radius
	out["theme.default.primary_r"] = ch255(def.ColorPrimary.R)
	out["theme.default.primary_g"] = ch255(def.ColorPrimary.G)
	out["theme.default.primary_b"] = ch255(def.ColorPrimary.B)
	out["theme.dark.bg_r"] = ch255(dark.ColorBgContainer.R)
	out["theme.dark.bg_g"] = ch255(dark.ColorBgContainer.G)
	out["theme.dark.bg_b"] = ch255(dark.ColorBgContainer.B)
	out["theme.compact.control_height"] = compact.ControlHeight
	s := theme.DefaultSeed()
	s.ColorPrimary = "#722ed1"
	custom := theme.DefaultAlgorithm(s).ColorPrimary
	out["theme.custom.primary_r"] = ch255(custom.R)
	out["theme.custom.primary_g"] = ch255(custom.G)
	out["theme.custom.primary_b"] = ch255(custom.B)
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

type themePage struct{}

func (themePage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(themePageMeta()) }

func themePageMeta() doc.Meta {
	return doc.Meta{
		ID: "theme", Title: "Theme 换肤基座",
		What: []string{
			"主题基座（对齐 antd theme 6.5.1：Seed → default/dark/compact 算法 → Tokens）",
			"ui/theme 四套主题×130 token 已 F0-1 golden 对齐官方（seed_ant_test）；本窗演示换肤与 Token 读数",
			"换肤 = ConfigProvider 注入 Tokens（同 antd ConfigProvider theme）；useToken 等价 = ctx.Theme()",
			"未实现：自定义 component token、动态 CSS 变量、按需主题包（见 spec differences）",
		},
		Demos: []doc.Demo{
			{Title: thAlgo, Note: "三种算法：default / dark / compact 并列（ConfigProvider 注入 Tokens）。", Build: func(ctx kit.BuildContext) kit.Widget { return themeAlgoCard() }},
			{Title: thSeed, Note: "自定义主色 Seed.ColorPrimary=#722ed1 → 全量 Token 随之派生。", Build: func(ctx kit.BuildContext) kit.Widget { return themeSeedCard() }},
			{Title: thTokens, Note: "当前主题 Token 读数（colorPrimary/controlHeight/borderRadius 等）。", Build: func(ctx kit.BuildContext) kit.Widget { return themeTokensCard() }},
		},
		API: themeAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "theme", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/theme/testdata/spec_golden/theme_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/theme/testdata/spec_golden/theme_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTheme(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(themePage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-theme", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit theme — 换肤基座（算法/Seed/Token）", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, themePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-th-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "theme: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F6-theme", "ok": true, "demos": 3, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTheme(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-theme-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit theme — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, themePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "theme fp: run:", err)
		os.Exit(1)
	}
}