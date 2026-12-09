//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Rate 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// tooltips 浮层（DIFF-001 F4）/hover 预览与 scale 动效（DIFF-002）/键盘面
// （DIFF-003）/character 函数形态（DIFF-004）/classNames 剩余面（DIFF-005）挂账。
//
//	go run ./examples/kit/rate [-spec-auto|--audit|-fp baseline|check|restyle] [-theme ...]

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
	rtBasic  = "基本"
	rtHalf   = "半星"
	rtClear  = "清除"
	rtDis    = "只读"
	rtSize   = "尺寸"
	rtText   = "文案展现"
	rtChar   = "其他字符"
	rtCharFn = "自定义字符"
)

var (
	rtTapCount int          // rt#0 onChange 计数
	rtLive0    float64      // rt#0 活值
	rtLive1    float64      // rt#1 活值（半星卡）
	rtTextVal  = float64(3) // 文案展现卡受控值（desc 联动）
	rtWin      *kit.Window
)

var rtDesc = []string{"terrible", "bad", "normal", "good", "wonderful"}

func rtRebuild() {
	if rtWin != nil {
		rtWin.Rebuild()
	}
}

type rtFixture struct {
	ID    string
	Demo  string
	Props kit.RateProps
}

func rtFixtures() []rtFixture {
	return []rtFixture{
		// 基本：官方 basic。
		{ID: "rt#0", Demo: rtBasic, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			OnChange: func(v float64) { rtTapCount++; rtLive0 = v }}},
		// 半星：官方 half（allowHalf defaultValue 2.5）。
		{ID: "rt#1", Demo: rtHalf, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			AllowHalf: true, DefaultValue: 2.5,
			OnChange: func(v float64) { rtLive1 = v }}},
		// 清除：官方 clear（allowClear true/false 对照 + 静态说明文本）。
		{ID: "rt#2", Demo: rtClear, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true, DefaultValue: 3}},
		{ID: "rt#3", Demo: rtClear, Props: kit.RateProps{Count: 5, AllowClear: false, AllowClearSet: true, DefaultValue: 3}},
		// 只读：官方 disabled（defaultValue 2）。
		{ID: "rt#4", Demo: rtDis, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			Disabled: true, DefaultValue: 2}},
		// 尺寸：官方 size 三档。
		{ID: "rt#5", Demo: rtSize, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true, Size: kit.RateSizeLarge}},
		{ID: "rt#6", Demo: rtSize, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true}},
		{ID: "rt#7", Demo: rtSize, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true, Size: kit.RateSizeSmall}},
		// 文案展现：官方 text（tooltips 浮层挂账 F4；desc 文字联动）。
		{ID: "rt#8", Demo: rtText, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			TrackID: "rt#8", Value: rtTextVal, ValueSet: true, Tooltips: rtDesc,
			OnChange: func(v float64) { rtTextVal = v; rtRebuild() }}},
		// 其他字符：官方 character（HeartOutlined icon/文本"好" → icon 名/文本等价）。
		{ID: "rt#9", Demo: rtChar, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			AllowHalf: true, CharacterIcon: "heart"}},
		{ID: "rt#10", Demo: rtChar, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			AllowHalf: true, CharacterText: "好"}},
		// 自定义字符：官方 character-function（数字 per-index/customIcons map）。
		{ID: "rt#11", Demo: rtCharFn, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			DefaultValue:          2,
			CharacterTextsByIndex: map[int]string{0: "1", 1: "2", 2: "3", 3: "4", 4: "5"}}},
		{ID: "rt#12", Demo: rtCharFn, Props: kit.RateProps{Count: 5, AllowClear: true, AllowClearSet: true,
			DefaultValue:          3,
			CharacterIconsByIndex: map[int]string{0: "frown", 1: "frown", 2: "meh", 3: "smile", 4: "smile"}}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range rtFixtures() {
		r := kit.ResolveRate(tokens, f.Props)
		id := fmt.Sprintf("rt#%d.", i)
		out[id+"star_size"] = r.StarSize
		out[id+"gap"] = r.Gap
		out[id+"width"] = r.Width
		out[id+"count"] = float64(r.Count)
		out[id+"allow_half"] = f.Props.AllowHalf
		out[id+"allow_clear"] = !f.Props.AllowClearSet || f.Props.AllowClear
		out[id+"disabled"] = f.Props.Disabled
		out[id+"value"] = f.Props.Value
		out[id+"default_value"] = f.Props.DefaultValue
		out[id+"star_color"] = r.StarColor
		out[id+"star_bg"] = kit.ColorRGBA(r.StarBg)
	}
	out["rt#0.value"] = rtLive0
	out["rt#1.value"] = rtLive1
	out["rt.tap_count"] = float64(rtTapCount)
	out["rt.text_val"] = rtTextVal
	out["rt.text_desc"] = rtDesc[int(rtTextVal)-1]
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

type ratePage struct{}

func (ratePage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(ratePageMeta()), kit.PopupHost{})
}

func ratePageMeta() doc.Meta {
	return doc.Meta{
		ID: "rate", Title: "Rate 评分",
		What: []string{
			"评分（对齐 antd Rate 6.5.1：count 5/allowHalf 半星/allowClear/disabled/三档尺寸/自定义字符）",
			"几何官方 prepareComponentToken verbatim：starSize=controlHeight×0.625=20（15/25 三档）、starColor=yellow6、starBg=colorFillContent",
			"实例模式：三层 opacity 活态（empty=bg 层/full=active 层/half=左半 clip active 层）零重建；OnTapAt 命中点通道解析半区命中",
			"tooltips 浮层：每星 Tooltips 文本经 PopupHost 悬浮显示；hover 星预览+scale、键盘、character 函数形态已接",
		},
		Demos: []doc.Demo{
			{Title: rtBasic, Note: "官方 basic：默认五星。", Build: func(ctx kit.BuildContext) kit.Widget { return rtRow(rtBasic) }},
			{Title: rtHalf, Note: "官方 half：allowHalf defaultValue 2.5（左半亮）。", Build: func(ctx kit.BuildContext) kit.Widget { return rtRow(rtHalf) }},
			{Title: rtClear, Note: "官方 clear：allowClear true/false 对照（说明文本为静态文字）。", Build: func(ctx kit.BuildContext) kit.Widget { return rtClearCard() }},
			{Title: rtDis, Note: "官方 disabled：只读 defaultValue 2。", Build: func(ctx kit.BuildContext) kit.Widget { return rtRow(rtDis) }},
			{Title: rtSize, Note: "官方 size：large/medium/small 三档。", Build: func(ctx kit.BuildContext) kit.Widget { return rtCol(rtSize) }},
			{Title: rtText, Note: "官方 text：tooltips 浮层 + desc 文字联动。", Build: func(ctx kit.BuildContext) kit.Widget { return rtTextCard() }},
			{Title: rtChar, Note: "官方 character：icon 名/文本自定义字符。", Build: func(ctx kit.BuildContext) kit.Widget { return rtCol(rtChar) }},
			{Title: rtCharFn, Note: "官方 character-function：per-index 数字文本/customIcons 图标。", Build: func(ctx kit.BuildContext) kit.Widget { return rtCol(rtCharFn) }},
		},
		API: rateAPITable(),
	}
}

func rtRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range rtFixtures() {
		if f.Demo != demo {
			continue
		}
		r := kit.ResolveRate(uitest.ThemeTokens("default"), f.Props)
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(r.Width, r.Height, kit.Rate(f.Props))))
	}
	return kit.RowSpacing(16, items...)
}

func rtCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range rtFixtures() {
		if f.Demo != demo {
			continue
		}
		r := kit.ResolveRate(uitest.ThemeTokens("default"), f.Props)
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(r.Width, r.Height, kit.Rate(f.Props))))
	}
	return kit.ColumnSpacing(16, items...)
}

func rtClearCard() kit.Widget {
	var items []kit.Widget
	for _, f := range rtFixtures() {
		if f.Demo != rtClear {
			continue
		}
		r := kit.ResolveRate(uitest.ThemeTokens("default"), f.Props)
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(r.Width, r.Height, kit.Rate(f.Props))))
	}
	return kit.ColumnSpacing(16, items[0], items[1])
}

func rtTextCard() kit.Widget {
	var items []kit.Widget
	for _, f := range rtFixtures() {
		if f.Demo != rtText {
			continue
		}
		r := kit.ResolveRate(uitest.ThemeTokens("default"), f.Props)
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(r.Width, r.Height, kit.Rate(f.Props))))
	}
	// 官方 desc 文字联动（tooltips 浮层面挂账 F4）。
	desc := "-"
	if rtTextVal >= 1 && int(rtTextVal) <= len(rtDesc) {
		desc = rtDesc[int(rtTextVal)-1]
	}
	return kit.ColumnSpacing(12, items[0], kit.Text(desc, kit.TextSize(14)))
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "rate", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/rate/testdata/spec_golden/rate_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/rate/testdata/spec_golden/rate_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunRate(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(ratePage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-rate", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit rate — 8 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ratePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "rate: window:", err)
		os.Exit(1)
	}
	rtWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-rt-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "rate: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-rate", "ok": true, "demos": 8, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunRate(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-rate-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit rate — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ratePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "rate fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "rate fp: run:", err)
		os.Exit(1)
	}
}
