//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Mentions 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 浮层定位(DIFF-001 F4)/placement(DIFF-002)/classNames(DIFF-003)/键盘导航(DIFF-004) 挂账。
//
//	go run ./examples/kit/mentions [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	menBasic = "基本使用"
	menPrefix = "自定义前缀"
	menMulti = "多行"
	menClear = "带移除图标"
	menDis   = "禁用"
	menPlace = "弹出位置"
)

var (
	menWin       *kit.Window
	menLive0     bool
	menLive0Text string
	menLive1Text string
	menLive5Text string
)

func menOptions(labels ...string) []kit.SelectOption {
	out := make([]kit.SelectOption, len(labels))
	for i, l := range labels {
		out[i] = kit.SelectOption{Label: l, Value: l}
	}
	return out
}

type menFixture struct {
	ID    string
	Demo  string
	Props kit.MentionsProps
}

func menFixtures() []menFixture {
	def := kit.DefaultMentionsProps()

	f0 := def
	f0.TrackID = "men#0"
	f0.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f0.OnOpenChange = func(o bool) { menLive0 = o }
	f0.OnChange = func(s string) { menLive0Text = s }

	f1 := def
	f1.TrackID = "men#1"
	f1.Options = menOptions("1", "2", "3")
	f1.Prefix = "#"
	f1.OnChange = func(s string) { menLive1Text = s }

	f2 := def
	f2.TrackID = "men#2"
	f2.Options = menOptions("a", "b", "c")
	f2.Rows = 4

	f3 := def
	f3.TrackID = "men#3"
	f3.Options = menOptions("x", "y", "z")
	f3.AllowClear = true
	f3.DefaultValue = "x"

	f4 := def
	f4.TrackID = "men#4"
	f4.Options = menOptions("a", "b", "c")
	f4.Disabled = true

	// 只读（官方 readonly）：可聚焦但不可编辑、不出 @ 建议。
	f5 := def
	f5.TrackID = "men#5"
	f5.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f5.ReadOnly = true
	f5.Placeholder = "this is readOnly Mentions"
	f5.OnChange = func(s string) { menLive5Text = s }

	// 弹出位置（官方 placement）：placement=top → 弹层在触发框上方。
	f6 := def
	f6.TrackID = "men#6"
	f6.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f6.Placement = "top"
	f6.Placeholder = "placement top"

	return []menFixture{
		{ID: "men#0", Demo: menBasic, Props: f0},
		{ID: "men#1", Demo: menPrefix, Props: f1},
		{ID: "men#2", Demo: menMulti, Props: f2},
		{ID: "men#3", Demo: menClear, Props: f3},
		{ID: "men#4", Demo: menDis, Props: f4},
		{ID: "men#5", Demo: menDis, Props: f5},
		{ID: "men#6", Demo: menPlace, Props: f6},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range menFixtures() {
		id := fmt.Sprintf("men#%d.", i)
		out[id+"prefix"] = kit.MentionsPrefix(f.Props)
		out[id+"split"] = kit.MentionsSplit(f.Props)
		out[id+"rows"] = float64(f.Props.Rows)
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"readonly"] = f.Props.ReadOnly
		out[id+"placement"] = f.Props.Placement
		out[id+"allow_clear"] = f.Props.AllowClear
		out[id+"option_count"] = float64(len(f.Props.Options))
		if inst := kit.BuildMentions(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
		}
	}
	out["men#0.is_open"] = menLive0
	out["men#0.text"] = menLive0Text
	out["men#1.text"] = menLive1Text
	out["men#5.text"] = menLive5Text
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["men.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["men.popup.h"] = es[0].Height
			}
		}
	}
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens, nil) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens, c.win) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type menPage struct{}

func (menPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(menPageMeta()), kit.PopupHost{})
}

func menPageMeta() doc.Meta {
	return doc.Meta{
		ID: "mentions", Title: "Mentions 提及",
		What: []string{
			"提及（对齐 antd Mentions 6.5.1：多行输入 + @ 触发建议下拉）",
			"几何官方 prepareComponentToken verbatim：dropdownHeight=250、controlItemWidth=100、itemPaddingVertical=(controlHeight-fontHeight)/2",
			"实例模式：多行输入内核 textinput.Box + @ 触发建议下拉叠层；选后拼接 prefix+name+split",
			"未实现：浮层定位(F4)/placement/classNames/键盘导航",
		},
		Demos: []doc.Demo{
			{Title: menBasic, Note: "官方 basic：@ 提及。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menBasic) }},
			{Title: menPrefix, Note: "官方 prefix：自定义 # 前缀。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menPrefix) }},
			{Title: menMulti, Note: "官方 autoSize：多行。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menMulti) }},
			{Title: menClear, Note: "官方 allowClear：清除。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menClear) }},
			{Title: menDis, Note: "官方 disabled/readonly：禁用 / 只读。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menDis) }},
			{Title: menPlace, Note: "官方 placement：弹层在触发框上方。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menPlace) }},
		},
		API: mentionsAPITable(),
	}
}

func menRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range menFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Mentions(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "mentions", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/mentions/testdata/spec_golden/mentions_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/mentions/testdata/spec_golden/mentions_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMentions(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(menPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-mentions", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit mentions — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, menPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mentions: window:", err)
		os.Exit(1)
	}
	menWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-men-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "mentions: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-mentions", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMentions(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-mentions-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit mentions — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, menPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mentions fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "mentions fp: run:", err)
		os.Exit(1)
	}
}
