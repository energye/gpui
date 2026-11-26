//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Statistic 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// loading Skeleton（F5）/animated 第三方 CountUp/component-token（F6）/
// style-class（C11）/Card 组合挂账。
//
//	go run ./examples/kit/statistic [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	statBasic      = "基本"
	statCard       = "在卡片中使用"
	statUnit       = "单位"
	statTimer      = "倒计时"
)

type statisticFixture struct {
	ID    string
	Demo  string
	Props kit.StatisticProps
	Timer *kit.StatisticTimerProps
}

func statisticFixtures() []statisticFixture {
	up := theme.Hex("#3f8600")
	down := theme.Hex("#cf1322")
	fx := []statisticFixture{
		{Demo: statBasic, Props: kit.StatisticProps{Title: "Active Users", Value: 112893}},
		{Demo: statBasic, Props: kit.StatisticProps{Title: "Account Balance (CNY)", Value: 112893,
			Precision: 2, PrecisionSet: true}},
		{Demo: statBasic, Props: kit.StatisticProps{Title: "Active Users (loading)", Value: 112893,
			Loading: true}},
		{Demo: statCard, Props: kit.StatisticProps{Title: "Active", Value: 11.28,
			Precision: 2, PrecisionSet: true,
			Prefix:  kit.Icon(kit.IconProps{Name: "arrow-up", Variant: "outlined"}),
			Suffix:  kit.Text("%"),
			Styles:  kit.StatisticStyles{ValueColor: &up}}},
		{Demo: statCard, Props: kit.StatisticProps{Title: "Idle", Value: 9.3,
			Precision: 2, PrecisionSet: true,
			Prefix:  kit.Icon(kit.IconProps{Name: "arrow-down", Variant: "outlined"}),
			Suffix:  kit.Text("%"),
			Styles:  kit.StatisticStyles{ValueColor: &down}}},
		{Demo: statUnit, Props: kit.StatisticProps{Title: "Feedback", Value: 1128,
			Prefix: kit.Icon(kit.IconProps{Name: "like", Variant: "outlined"})}},
		{Demo: statUnit, Props: kit.StatisticProps{Title: "Unmerged", Value: 93,
			Suffix: kit.Text("/ 100")}},
		{Demo: statTimer, Timer: &kit.StatisticTimerProps{
			Title: "Countdown（冻结）", ValueMs: 3661000, RunningSet: true, Running: false}},
		{Demo: statTimer, Timer: &kit.StatisticTimerProps{
			Title: "Deadline（冻结）", ValueMs: 90061000,
			Format: "D 天 H 时 m 分", RunningSet: true, Running: false}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("stat#%d", i)
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range statisticFixtures() {
		if f.Timer != nil {
			r := kit.ResolveStatistic(tokens, kit.StatisticProps{Styles: f.Timer.Styles})
			out[fmt.Sprintf("stat#%d.timer", i)] = true
			out[fmt.Sprintf("stat#%d.content_font_size", i)] = r.ContentFontSize
			out[fmt.Sprintf("stat#%d.value_color", i)] = r.ValueColor
			out[fmt.Sprintf("stat#%d.display", i)] = kit.FormatStatisticTimer(f.Timer.ValueMs, f.Timer.Format)
			continue
		}
		r := kit.ResolveStatistic(tokens, f.Props)
		out[fmt.Sprintf("stat#%d.title_font_size", i)] = r.TitleFontSize
		out[fmt.Sprintf("stat#%d.content_font_size", i)] = r.ContentFontSize
		out[fmt.Sprintf("stat#%d.value_color", i)] = r.ValueColor
		out[fmt.Sprintf("stat#%d.title_color", i)] = r.TitleColor
		out[fmt.Sprintf("stat#%d.header_pad_bottom", i)] = r.HeaderPadBottom
		out[fmt.Sprintf("stat#%d.prefix_margin", i)] = r.PrefixMarginEnd
		out[fmt.Sprintf("stat#%d.suffix_margin", i)] = r.SuffixMarginStart
		out[fmt.Sprintf("stat#%d.display", i)] = kit.FormatStatisticValue(tokens, f.Props, r)
		out[fmt.Sprintf("stat#%d.loading", i)] = f.Props.Loading
	}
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

type statisticPage struct{}

func (statisticPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(statisticPageMeta()) }

func statisticPageMeta() doc.Meta {
	return doc.Meta{
		ID: "statistic", Title: "Statistic 统计数值",
		What: []string{
			"统计数值展示（对齐 antd Statistic 6.5.1：value/precision/千分位/前后缀 + Timer 倒计时）",
			"content fontSizeHeading3=24 colorTextHeading；title fontSize=14 colorTextDescription；header/prefix/suffix marginXXS=2",
			"Timer：HH/mm/ss/D/H/m/s date-engine token 格式；countdown/countup；OnFinish/OnChange",
			"未实现：loading Skeleton（F5）/animated CountUp（第三方）/component-token（F6）/style-class（C11）/Card 组合（另案）",
		},
		Demos: []doc.Demo{
			{Title: statBasic, Note: "官方 basic：数值/precision/loading 结构。", Build: func(ctx kit.BuildContext) kit.Widget { return statCol(statBasic) }},
			{Title: statCard, Note: "官方 card：prefix 图标+suffix（Card 包裹组合另案）。", Build: func(ctx kit.BuildContext) kit.Widget { return statCol(statCard) }},
			{Title: statUnit, Note: "官方 unit：前缀/后缀单位。", Build: func(ctx kit.BuildContext) kit.Widget { return statCol(statUnit) }},
			{Title: statTimer, Note: "官方 timer：倒计时（窗内冻结演示）。", Build: func(ctx kit.BuildContext) kit.Widget { return statCol(statTimer) }},
		},
		API: statisticAPITable(),
	}
}

func statCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range statisticFixtures() {
		if f.Demo != demo {
			continue
		}
		// 只定宽（300），高度交给组件自身（官方 height auto：标题 22 + header
		// paddingBottom 4 + 正文 37.71 = 63.71）。禁止示例层写死内容高度——
		// 会把真实布局压扁（同 Button 方形兜底类缺陷）。
		if f.Timer != nil {
			items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(300, 0, kit.StatisticTimer(*f.Timer))))
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(300, 0, kit.Statistic(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "statistic", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/statistic/testdata/spec_golden/statistic_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/statistic/testdata/spec_golden/statistic_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunStatistic(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(statisticPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-statistic", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit statistic — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, statisticPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "statistic: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-statistic-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "statistic: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-statistic", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunStatistic(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-statistic-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit statistic — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, statisticPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "statistic fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "statistic fp: run:", err)
		os.Exit(1)
	}
}
