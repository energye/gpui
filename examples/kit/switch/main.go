//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Switch 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// wave 已实现/checkedChildren 图标与组合 face（DIFF-002）/loading
// classNames+styles 剩余面（DIFF-005 C11）/RTL（DIFF-006）挂账；按压 inner
// 微移已接（官方 active margin ±trackPadding*2 / small ±marginXXS/2）。
//
//	go run ./examples/kit/switch [-spec-auto|--audit|-fp baseline|check|restyle] [-theme ...]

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
	swBasic   = "基本"
	swText    = "文字和图标"
	swSize    = "两种大小"
	swDisable = "不可用"
	swLoading = "加载中"
)

var (
	swTapCount        int // sw#0 非受控 onChange 计数
	swControlledCount int // sw#1 受控 onChange 计数（不落库）
	swDisableCount    int // sw#6 失效计数（应恒 0）
	swLoadingCount    int // sw#7 loading 计数（应恒 0）
	// swLive 活态镜像：非受控翻转/失效不翻转的可观察真值（OnChange 记录；
	// 受控件只计数不落库，活态仍读 props 公式）。
	swLive0, swLive2, swLive6, swLive7 = true, true, true, true
)

type swFixture struct {
	ID    string
	Demo  string
	Props kit.SwitchProps
}

func swFixtures() []swFixture {
	return []swFixture{
		// 基本：官方 basic（defaultChecked+onChange）。
		{ID: "sw#0", Demo: swBasic, Props: kit.SwitchProps{DefaultChecked: true,
			OnChange: func(v bool) { swTapCount++; swLive0 = v }}},
		// 官方 index.test 受控语义镜像：checked 只回调不落库。
		{ID: "sw#1", Demo: swBasic, Props: kit.SwitchProps{Checked: true, CheckedSet: true,
			OnChange: func(bool) { swControlledCount++ }}},
		// 文字和图标：官方 text 四行（On/Off、1/0、icon-only、icon+文字）。
		{ID: "sw#2", Demo: swText, Props: kit.SwitchProps{CheckedChildren: "On",
			UncheckedChildren: "Off", DefaultChecked: true,
			OnChange: func(v bool) { swLive2 = v }}},
		{ID: "sw#3", Demo: swText, Props: kit.SwitchProps{CheckedChildren: "1",
			UncheckedChildren: "0", DefaultChecked: true}},
		// 两种大小：官方 size。
		{ID: "sw#4", Demo: swSize, Props: kit.SwitchProps{DefaultChecked: true}},
		{ID: "sw#5", Demo: swSize, Props: kit.SwitchProps{Size: kit.SwitchSizeSmall, DefaultChecked: true}},
		// 不可用：官方 disabled（初始 disabled=true；Toggle 按钮跨组件不入窗）。
		{ID: "sw#6", Demo: swDisable, Props: kit.SwitchProps{Disabled: true, DefaultChecked: true,
			OnChange: func(bool) { swDisableCount++ }}},
		// 加载中：官方 loading（medium+small；spinner 静态油漆，旋转挂账 DIFF-003）。
		{ID: "sw#7", Demo: swLoading, Props: kit.SwitchProps{Loading: true, DefaultChecked: true,
			OnChange: func(bool) { swLoadingCount++ }}},
		{ID: "sw#8", Demo: swLoading, Props: kit.SwitchProps{Size: kit.SwitchSizeSmall, Loading: true}},
		// 文字和图标 3/4：官方 text 后两行（icon-only Check/Close、icon+文字
		// Smile Happy / Frown Sad）。
		{ID: "sw#9", Demo: swText, Props: kit.SwitchProps{CheckedIcon: "check", UncheckedIcon: "close",
			DefaultChecked: true}},
		{ID: "sw#10", Demo: swText, Props: kit.SwitchProps{CheckedChildren: "Happy", UncheckedChildren: "Sad",
			CheckedIcon: "smile", UncheckedIcon: "frown", DefaultChecked: true}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range swFixtures() {
		r := kit.ResolveSwitch(tokens, f.Props)
		id := fmt.Sprintf("sw#%d.", i)
		out[id+"track_height"] = r.TrackHeight
		out[id+"track_height_sm"] = r.TrackHeightSM
		out[id+"height"] = r.Height
		out[id+"min_width"] = r.MinWidth
		out[id+"track_min_width"] = r.TrackMinWidth
		out[id+"handle"] = r.Handle
		out[id+"min_margin"] = r.MinMargin
		out[id+"max_margin"] = r.MaxMargin
		out[id+"track_padding"] = r.TrackPadding
		out[id+"width"] = kit.MeasureSwitchTrackWidth(tokens, nil, f.Props)
		out[id+"checked"] = f.Props.Checked || (!f.Props.CheckedSet && f.Props.DefaultChecked)
		out[id+"controlled"] = f.Props.CheckedSet
		out[id+"disabled"] = f.Props.Disabled
		out[id+"loading"] = f.Props.Loading
		out[id+"small"] = r.Small
		out[id+"track_bg"] = r.TrackBg
		out[id+"track_bg_checked"] = r.TrackBgChecked
		out[id+"text_color"] = r.TextColor
		out[id+"handle_bg"] = r.HandleBg
		out[id+"loading_icon_size"] = r.LoadingIconSize
		out[id+"disabled_opacity"] = r.DisabledOpacity
		out[id+"press_shift"] = r.PressShift
	}
	out["sw#0.checked"] = swLive0
	out["sw#2.checked"] = swLive2
	out["sw#6.checked"] = swLive6
	out["sw#7.checked"] = swLive7
	out["sw#6.disable_count"] = float64(swDisableCount)
	out["sw#7.loading_count"] = float64(swLoadingCount)
	out["sw.tap_count"] = float64(swTapCount)
	out["sw.controlled_count"] = float64(swControlledCount)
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

type switchPage struct{}

func (switchPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(switchPageMeta()) }

func switchPageMeta() doc.Meta {
	return doc.Meta{
		ID: "switch", Title: "Switch 开关",
		What: []string{
			"开关（对齐 antd Switch 6.5.1：受控/非受控切换、small 档、disabled/loading 态）",
			"几何全对齐官方 prepareComponentToken：trackHeight=fontSize×lineHeight=22、handle=18、minWidth=44、innerMin/Max=9/24",
			"五态实例模式：轨道底/把手位/按压拉伸 30%/按压 inner 文字微移（4/2）/文字摆位读活态零重建",
			"未实现：classNames 剩余面（C11）；wave 波纹与按压 inner 微移已实现",
		},
		Demos: []doc.Demo{
			{Title: swBasic, Note: "官方 basic：非受控翻转+onChange；受控行只回调不落库（index.test 语义镜像）。", Build: func(ctx kit.BuildContext) kit.Widget { return swRow(swBasic) }},
			{Title: swText, Note: "官方 text：文字开关（On/Off、1/0）；图标与图标+文字组合行挂账 DIFF-002。", Build: func(ctx kit.BuildContext) kit.Widget { return swRow(swText) }},
			{Title: swSize, Note: "官方 size：medium 22 高 / small 16 高。", Build: func(ctx kit.BuildContext) kit.Widget { return swRow(swSize) }},
			{Title: swDisable, Note: "官方 disabled：失效态整体 opacity 0.65；Toggle 联动按钮跨组件不入窗。", Build: func(ctx kit.BuildContext) kit.Widget { return swRow(swDisable) }},
			{Title: swLoading, Note: "官方 loading：把手 spinner 真转圈（reduced-motion 冻结）+阻断切换。", Build: func(ctx kit.BuildContext) kit.Widget { return swRow(swLoading) }},
		},
		API: switchAPITable(),
	}
}

func swRow(demo string) kit.Widget {
	seed := uitest.ThemeTokens("default")
	var items []kit.Widget
	for _, f := range swFixtures() {
		if f.Demo != demo {
			continue
		}
		w := kit.MeasureSwitchTrackWidth(seed, nil, f.Props)
		h := kit.ResolveSwitch(seed, f.Props).Height
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(w, h, kit.Switch(f.Props))))
	}
	return kit.RowSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	dirName := flag.String("dir", "", "direction lane: rtl")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "switch", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/switch/testdata/spec_golden/switch_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/switch/testdata/spec_golden/switch_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSwitch(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(switchPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-switch", Theme: uitest.ThemeTokens(*themeName)}
	if *dirName == "rtl" {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit switch — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, switchPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "switch: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sw-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "switch: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-switch", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSwitch(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-switch-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit switch — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, switchPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "switch fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "switch fp: run:", err)
		os.Exit(1)
	}
}
