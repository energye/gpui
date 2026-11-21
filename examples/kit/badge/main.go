//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Badge 示例窗（唯一用户层代码）：doc 标准窗 + fixtures 单源 + 审计接线。
// 包裹件官方用 Avatar/Card——组合验证窗另案；本窗用白名单 DecoratedBox
// 占位（DIFF）。动态/独立使用的 Switch/Input 控制待 F2/F3 回填（静态摆态）。
//
//	go run ./examples/kit/badge [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	cardBasic      = "基本"
	cardStandalone = "独立使用"
	cardOverflow   = "封顶数字"
	cardDot        = "讨嫌的小红点"
	cardSize       = "大小"
	cardStatus     = "状态点"
	cardColorful   = "多彩徽标"
	cardRibbon     = "缎带"
	cardOffset     = "自定义位置偏移"
	cardTitle      = "自定义标题"
	cardStyleClass = "自定义语义结构的样式和类"
	cardCompToken  = "组件 Token"
	cardChange     = "动态"
	cardLink       = "可点击"
	cardMix        = "各种混用的情况"
)

type badgeFixture struct {
	ID    string
	Card  string
	Props kit.BadgeProps
}

type ribbonFixture struct {
	ID    string
	Card  string
	Props kit.RibbonProps
}

var demoLinkCount int

// wrapChild 白名单占位包裹件（官方 Avatar/Card 组合另窗，DIFF）。
func wrapChild() kit.Widget {
	return kit.SizedBox(40, 40, kit.DecoratedBox(kit.PrimDecorSpec{
		FixedW: 40, FixedH: 40, Bg: theme.Hex("#f0f0f0"), Radius: 4,
	}, nil))
}

func badgeFixtures() []badgeFixture {
	var all []badgeFixture
	add := func(card string, p kit.BadgeProps) {
		if p.Child != nil {
			p.ChildW, p.ChildH = 40, 40
		}
		all = append(all, badgeFixture{Card: card, Props: p})
	}
	// 基本（3）
	add(cardBasic, kit.BadgeProps{Count: 5, CountSet: true, Child: wrapChild()})
	add(cardBasic, kit.BadgeProps{Count: 0, CountSet: true, ShowZero: true, Child: wrapChild()})
	add(cardBasic, kit.BadgeProps{CountIcon: "clock-circle", CountSet: true, Count: 1, Child: wrapChild()})
	// 独立使用（4，Switch 待 F2）
	add(cardStandalone, kit.BadgeProps{Count: 11, CountSet: true, ShowZero: true, Color: "#faad14"})
	add(cardStandalone, kit.BadgeProps{Count: 25, CountSet: true})
	add(cardStandalone, kit.BadgeProps{CountIcon: "clock-circle", CountSet: true, Count: 1})
	green := theme.Hex("#52c41a")
	add(cardStandalone, kit.BadgeProps{Count: 109, CountSet: true, Styles: kit.BadgeStyles{IndicatorBg: &green}})
	// 封顶数字（4）
	add(cardOverflow, kit.BadgeProps{Count: 99, CountSet: true, Child: wrapChild()})
	add(cardOverflow, kit.BadgeProps{Count: 100, CountSet: true, Child: wrapChild()})
	add(cardOverflow, kit.BadgeProps{Count: 99, CountSet: true, OverflowCount: 10, Child: wrapChild()})
	add(cardOverflow, kit.BadgeProps{Count: 1000, CountSet: true, OverflowCount: 999, Child: wrapChild()})
	// 小红点（2）
	add(cardDot, kit.BadgeProps{Dot: true, Child: wrapChild()})
	add(cardDot, kit.BadgeProps{Dot: true, Href: "https://ant.design", OnLinkClick: func() { demoLinkCount++ }, Child: wrapChild()})
	// 大小（2）
	add(cardSize, kit.BadgeProps{Count: 5, CountSet: true, Size: kit.BadgeMedium, Child: wrapChild()})
	add(cardSize, kit.BadgeProps{Count: 5, CountSet: true, Size: kit.BadgeSmall, Child: wrapChild()})
	// 状态点（5 裸 + 5 带文本）
	for _, s := range []string{"success", "error", "default", "processing", "warning"} {
		add(cardStatus, kit.BadgeProps{Status: s})
	}
	for _, s := range []string{"success", "error", "default", "processing", "warning"} {
		add(cardStatus, kit.BadgeProps{Status: s, Text: s})
	}
	// 多彩徽标（13 预设 + 3 自定义）
	for _, c := range []string{"pink", "red", "yellow", "orange", "cyan", "green", "blue", "purple", "geekblue", "magenta", "volcano", "gold", "lime"} {
		add(cardColorful, kit.BadgeProps{Color: c, Text: c})
	}
	for _, c := range []string{"#f50", "rgb(45, 183, 245)", "hsl(102, 53%, 61%)", "hwb(205 6% 9%)"} {
		add(cardColorful, kit.BadgeProps{Color: c, Text: c})
	}
	// 自定义位置偏移（1）
	add(cardOffset, kit.BadgeProps{Count: 5, CountSet: true, Offset: [2]float64{10, 10}, OffsetSet: true, Child: wrapChild()})
	// 自定义标题（2）
	add(cardTitle, kit.BadgeProps{Count: 5, CountSet: true, Title: "Custom hover text", Child: wrapChild()})
	add(cardTitle, kit.BadgeProps{Count: -5, CountSet: true, Title: "Negative", Child: wrapChild()})
	// 自定义语义结构（2）
	indBg := theme.Hex("#e6f7ff")
	indColor := theme.Hex("#1677ff")
	add(cardStyleClass, kit.BadgeProps{Count: 5, CountSet: true, Styles: kit.BadgeStyles{IndicatorBg: &indBg}, Child: wrapChild()})
	add(cardStyleClass, kit.BadgeProps{Count: 5, CountSet: true, Styles: kit.BadgeStyles{IndicatorColor: &indColor}, Child: wrapChild()})
	// 组件 Token（2，ConfigProvider 待 F6）
	tokBg := theme.Hex("#f9f0ff")
	tokColor := theme.Hex("#4b34d3")
	add(cardCompToken, kit.BadgeProps{Count: 5, CountSet: true, Styles: kit.BadgeStyles{IndicatorBg: &tokBg, IndicatorColor: &tokColor}, Child: wrapChild()})
	add(cardCompToken, kit.BadgeProps{Dot: true, Styles: kit.BadgeStyles{IndicatorBg: &tokBg}, Child: wrapChild()})
	// 动态（2 静态摆态，Switch/Input 待 F2/F3）
	add(cardChange, kit.BadgeProps{Count: 5, CountSet: true, Child: wrapChild()})
	add(cardChange, kit.BadgeProps{Count: 99, CountSet: true, Child: wrapChild()})
	// 可点击（1）
	add(cardLink, kit.BadgeProps{Count: 5, CountSet: true, Href: "https://ant.design", OnLinkClick: func() { demoLinkCount++ }, Child: wrapChild()})
	// 混用（3）
	add(cardMix, kit.BadgeProps{Dot: true, Child: wrapChild()})
	add(cardMix, kit.BadgeProps{Count: 25, CountSet: true})
	add(cardMix, kit.BadgeProps{Status: "success", Text: "Success"})

	for i := range all {
		all[i].ID = fmt.Sprintf("badge#%d", i)
	}
	return all
}

func ribbonFixtures() []ribbonFixture {
	all := []ribbonFixture{
		{Card: cardRibbon, Props: kit.RibbonProps{Text: "Hippies", Child: wrapChild(), ChildW: 40, ChildH: 40}},
		{Card: cardRibbon, Props: kit.RibbonProps{Text: "Hippies", Color: "pink", Child: wrapChild(), ChildW: 40, ChildH: 40}},
		{Card: cardRibbon, Props: kit.RibbonProps{Text: "Hippies", Color: "red", Child: wrapChild(), ChildW: 40, ChildH: 40}},
		{Card: cardRibbon, Props: kit.RibbonProps{Text: "Hippies", Color: "cyan", Placement: "start", Child: wrapChild(), ChildW: 40, ChildH: 40}},
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("ribbon#%d", i)
	}
	return all
}

// ---- facts ----

func badgeFacts(tokens theme.Tokens, p kit.BadgeProps) map[string]any {
	r := kit.ResolveBadge(tokens, p)
	return map[string]any{
		"mode": r.Mode, "status": r.Status, "color_kind": r.ColorKind,
		"overflow_text": r.OverflowText, "bg": r.Bg, "text": r.TextColor,
		"indicator_height": r.IndicatorHeight, "dot_size": r.DotSize,
		"status_size": r.StatusSize, "font_size": r.FontSize, "radius": r.Radius,
		"multiple_words": r.MultipleWords, "processing": r.Processing,
		"offset_x": r.Offset[0], "offset_y": r.Offset[1],
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range badgeFixtures() {
		for k, v := range badgeFacts(tokens, f.Props) {
			out[fmt.Sprintf("badge#%d.%s", i, k)] = v
		}
	}
	for i, f := range ribbonFixtures() {
		r := kit.ResolveRibbon(tokens, f.Props)
		out[fmt.Sprintf("ribbon#%d.bg", i)] = r.Bg
		out[fmt.Sprintf("ribbon#%d.placement", i)] = r.Placement
		out[fmt.Sprintf("ribbon#%d.height", i)] = r.Height
		out[fmt.Sprintf("ribbon#%d.color_kind", i)] = r.ColorKind
	}
	out["demo.link_count"] = float64(demoLinkCount)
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

// ---- 窗 ----

type badgePage struct{}

func (badgePage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(badgeMeta()) }

func badgeMeta() doc.Meta {
	return doc.Meta{
		ID:    "badge",
		Title: "Badge 徽标数",
		What: []string{
			"图标右上角的圆形徽标数字（对齐 antd Badge 6.5.1：Badge + Badge.Ribbon）",
			"count/dot/status 三形态 × 预设/自定义色 × medium/small；封顶 overflowCount（99+）；showZero",
			"status processing 脉冲动画（1.2s ring scale/opacity）；包裹/独立两形态",
			"Ribbon 缎带：start/end placement + 折角（brightness75%）",
			"未实现：包裹件 Avatar/Card（组合验证窗另案，白名单占位 DIFF）；Switch/Input 动态控制（待 F2/F3）；ConfigProvider token（待 F6）",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic：count5 / showZero / 自定义计数图标。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardBasic) }},
			{Title: cardStandalone, Note: "官方 no-wrapper：独立徽标（Switch 待 F2）。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardStandalone) }},
			{Title: cardOverflow, Note: "官方 overflow：99/100/自定义封顶。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardOverflow) }},
			{Title: cardDot, Note: "官方 dot：小红点 + 链接。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardDot) }},
			{Title: cardSize, Note: "官方 size：medium/small。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardSize) }},
			{Title: cardStatus, Note: "官方 status：5 状态点 + 带文本（processing 脉冲）。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeWrap(cardStatus) }},
			{Title: cardColorful, Note: "官方 colorful：13 预设 + 3 自定义色。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeWrap(cardColorful) }},
			{Title: cardRibbon, Note: "官方 ribbon：缎带 + 折角（Card 占位）。", Build: func(ctx kit.BuildContext) kit.Widget { return ribbonRow() }},
			{Title: cardOffset, Note: "官方 offset：[10,10] 偏移。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardOffset) }},
			{Title: cardTitle, Note: "官方 title：自定义标题/负数。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardTitle) }},
			{Title: cardStyleClass, Note: "官方 style-class：styles 类型化等价。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardStyleClass) }},
			{Title: cardCompToken, Note: "官方 component-token：Styles 等价（ConfigProvider 待 F6）。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardCompToken) }},
			{Title: cardChange, Note: "官方 change：静态摆态（Switch/Input 待 F2/F3）。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardChange) }},
			{Title: cardLink, Note: "官方 link：可点击徽标（OnLinkClick回调）。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardLink) }},
			{Title: cardMix, Note: "官方 mix：dot/count/status 混用。", Build: func(ctx kit.BuildContext) kit.Widget { return badgeRow(cardMix) }},
		},
		API: badgeAPITable(),
	}
}

func badgeRow(card string) kit.Widget {
	var items []kit.Widget
	for _, f := range badgeFixtures() {
		if f.Card == card {
			items = append(items, kit.TrackedRect(f.ID, kit.Badge(f.Props)))
		}
	}
	return kit.RowSpacing(16, items...)
}

func badgeWrap(card string) kit.Widget {
	var items []kit.Widget
	for _, f := range badgeFixtures() {
		if f.Card == card {
			items = append(items, kit.TrackedRect(f.ID, kit.Badge(f.Props)))
		}
	}
	var rows []kit.Widget
	for i := 0; i < len(items); i += 6 {
		end := i + 6
		if end > len(items) {
			end = len(items)
		}
		rows = append(rows, kit.RowSpacing(16, items[i:end]...))
	}
	return kit.ColumnSpacing(10, rows...)
}

func ribbonRow() kit.Widget {
	var items []kit.Widget
	for _, f := range ribbonFixtures() {
		items = append(items, kit.TrackedRect(f.ID, kit.Ribbon(f.Props)))
	}
	return kit.RowSpacing(24, items...)
}

// ---- 入口 ----

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "badge", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/badge/testdata/spec_golden/badge_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/badge/testdata/spec_golden/badge_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunBadge(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(badgePage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-badge", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit badge — 15 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, badgePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "badge: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-badge-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "badge: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-badge", "ok": true, "demos": 15, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunBadge(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-badge-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit badge — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, badgePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "badge fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "badge fp: run:", err)
		os.Exit(1)
	}
}
