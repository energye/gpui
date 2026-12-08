//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Locale 示例窗（文案表基座）：zh-CN / en-US 文案 + 注册自定义语言。
// kit.LocaleText + zh_CN/en_US 表逐条镜像 antd locale；本窗演示切换与断言。
//
//	go run ./examples/kit/locale [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	lcZh     = "中文文案"
	lcEn     = "English 文案"
	lcCustom = "注册自定义语言"
	lcPacks  = "官方全量语言包"
)

var lcKeys = []string{"Modal.okText", "Modal.cancelText", "Empty.description", "Pagination.nextText", "Transfer.searchPlaceholder"}

func lcCard(ctx kit.BuildContext, anchor, lang string) kit.Widget {
	t := ctx.Theme()
	var lines []kit.Widget
	for _, k := range lcKeys {
		lines = append(lines, kit.Text(k+" = "+kit.LocaleText(lang, k), kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)))
	}
	return kit.TrackedRect(anchor, kit.Padding(kit.EdgeInsetsAll(10), kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorBgContainer, Border: t.ColorBorder, BorderWidth: 1, Radius: t.Radius},
		kit.ColumnSpacing(4, lines...))))
}

func lcPacksCard(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	langs := kit.BuiltinLocaleLanguages()
	lines := []kit.Widget{kit.Text(fmt.Sprintf("内置语言包 = %d", len(langs)), kit.TextSize(t.FontSize), kit.TextColor(t.ColorText))}
	for _, lang := range []string{"ja-JP", "fr-FR", "de-DE"} {
		lines = append(lines, kit.Text(lang+" Modal.cancelText = "+kit.LocaleText(lang, "Modal.cancelText"), kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)))
		lines = append(lines, kit.Text(lang+" Empty.description = "+kit.LocaleText(lang, "Empty.description"), kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)))
	}
	return kit.TrackedRect("locale-packs", kit.Padding(kit.EdgeInsetsAll(10), kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorBgContainer, Border: t.ColorBorder, BorderWidth: 1, Radius: t.Radius},
		kit.ColumnSpacing(4, lines...))))
}

func lcCustomCard(ctx kit.BuildContext) kit.Widget {
	// 注册一门自定义语言（演示 RegisterLocale）。
	kit.RegisterLocale("xx-XX", kit.LocaleTable{
		"Modal.okText":      "Sehr gut",
		"Empty.description": "Keine Daten",
	})
	t := ctx.Theme()
	var lines []kit.Widget
	for _, k := range []string{"Modal.okText", "Empty.description"} {
		lines = append(lines, kit.Text(k+" = "+kit.LocaleText("xx-XX", k), kit.TextSize(t.FontSize), kit.TextColor(t.ColorText)))
	}
	return kit.TrackedRect("locale-custom", kit.Padding(kit.EdgeInsetsAll(10), kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorBgContainer, Border: t.ColorBorder, BorderWidth: 1, Radius: t.Radius},
		kit.ColumnSpacing(4, lines...))))
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return map[string]any{} }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return map[string]any{} }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type lcPage struct{}

func (lcPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(lcPageMeta()) }

func lcPageMeta() doc.Meta {
	return doc.Meta{
		ID: "locale", Title: "Locale 文案表基座",
		What: []string{
			"文案表基座（对齐 antd locale 6.5.1：组件内置文案走 LocaleText，逐条镜像 zh_CN/en_US）",
			"kit.LocaleText(lang,key,args...)：表→zh-CN 兜底→key 原文（缺失可见）；RegisterLocale 注册/覆盖语言",
			"内置 72 个官方 antd 语言包（locale_data.json，go:embed）；本窗演示 zh/en/ja/fr/de 切换 + 注册自定义语言",
			"Form validateMessages 从同一语言包读取（类型/长度/区间/模式全表，${label}→${name}）",
		},
		Demos: []doc.Demo{
			{Title: lcZh, Note: "zh-CN：Modal/Empty/Pagination/Transfer 内置文案（镜像 antd zh_CN）。", Build: func(ctx kit.BuildContext) kit.Widget { return lcCard(ctx, "locale-zh", "zh-CN") }},
			{Title: lcEn, Note: "en-US：对应英文文案（镜像 antd en_US）。", Build: func(ctx kit.BuildContext) kit.Widget { return lcCard(ctx, "locale-en", "en-US") }},
			{Title: lcPacks, Note: "官方全量语言包：72 个内置 tag 直接经 LocaleText 解析（ja/fr/de 抽样）。", Build: func(ctx kit.BuildContext) kit.Widget { return lcPacksCard(ctx) }},
			{Title: lcCustom, Note: "RegisterLocale：注册自定义语言 xx-XX 后 LocaleText 生效。", Build: func(ctx kit.BuildContext) kit.Widget { return lcCustomCard(ctx) }},
		},
		API: localeAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "locale", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/locale/testdata/spec_golden/locale_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/locale/testdata/spec_golden/locale_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunLocale(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(lcPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-locale", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit locale — 文案表基座（zh/en/custom）", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, lcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "locale: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-lc-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "locale: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F6-locale", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunLocale(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-locale-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit locale — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, lcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "locale fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "locale fp: run:", err)
		os.Exit(1)
	}
}
