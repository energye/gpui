//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tabs 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 切换动效(DIFF-001)/editable-card 增删(DIFF-002)/overflow 折叠/placement(DIFF-003) 挂账。
//
//	go run ./examples/kit/tabs [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	tbBasic    = "基本"
	tbCard     = "卡片式页签"
	tbEditable = "可编辑卡片"
)

var (
	tbLastKey     string
	tbChangeCount int
	tbEditItems   = []kit.TabItem{
		{Key: "1", Label: "Tab 1", Children: "Content of Tab 1"},
		{Key: "2", Label: "Tab 2", Children: "Content of Tab 2"},
		{Key: "3", Label: "Tab 3", Children: "Content of Tab 3", Closable: false, ClosableSet: true},
	}
	tbEditActive  = "1"
	tbEditAdds    int
	tbEditRemoves int
	tbEditRefresh func()
)

func tbItems() []kit.TabItem {
	return []kit.TabItem{
		{Key: "1", Label: "Tab 1", Children: "Content of Tab Pane 1"},
		{Key: "2", Label: "Tab 2", Children: "Content of Tab Pane 2"},
		{Key: "3", Label: "Tab 3", Children: "Content of Tab Pane 3"},
	}
}

type tbFixture struct {
	ID    string
	Demo  string
	Props kit.TabsProps
}

func tbFixtures() []tbFixture {
	def := kit.DefaultTabsProps()
	def.Width = 1152

	f0 := def
	f0.TrackID = "tb#0"
	f0.Items = tbItems()
	f0.OnChange = func(key string) { tbLastKey = key; tbChangeCount++ }

	f1 := def
	f1.TrackID = "tb#1"
	f1.Type = "card"
	f1.Items = tbItems()
	f1.OnChange = func(key string) { tbLastKey = key; tbChangeCount++ }

	f2 := def
	f2.TrackID = "tb#2"
	f2.Type = "editable-card"
	f2.Items = append([]kit.TabItem(nil), tbEditItems...)
	f2.ActiveKey = tbEditActive
	f2.ActiveKeySet = true
	f2.OnChange = func(key string) {
		tbEditActive = key
		if tbEditRefresh != nil {
			tbEditRefresh()
		}
	}
	f2.OnEdit = tbEdit

	return []tbFixture{
		{ID: "tb#0", Demo: tbBasic, Props: f0},
		{ID: "tb#1", Demo: tbCard, Props: f1},
		{ID: "tb#2", Demo: tbEditable, Props: f2},
	}
}

// tbEdit mirrors the official editable-card demo: append on add, remove the
// target and re-point active to the previous (or first) remaining tab.
func tbEdit(key, action string) {
	switch action {
	case "add":
		n := len(tbEditItems) + 1
		next := kit.TabItem{Key: fmt.Sprintf("new%d", n), Label: "New Tab", Children: "Content of new Tab"}
		tbEditItems = append(tbEditItems, next)
		tbEditActive = next.Key
		tbEditAdds++
	case "remove":
		idx := -1
		for i, it := range tbEditItems {
			if it.Key == key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		tbEditItems = append(tbEditItems[:idx], tbEditItems[idx+1:]...)
		tbEditRemoves++
		if tbEditActive == key {
			switch {
			case len(tbEditItems) == 0:
				tbEditActive = ""
			case idx > 0:
				tbEditActive = tbEditItems[idx-1].Key
			default:
				tbEditActive = tbEditItems[0].Key
			}
		}
	}
	if tbEditRefresh != nil {
		tbEditRefresh()
	}
}

// tbEditableMount keeps the editable-card demo stateful across add/remove.
type tbEditableMount struct{}

func (tbEditableMount) CreateState() kit.State { return &tbEditableState{} }

type tbEditableState struct{ kit.StateBase }

func (s *tbEditableState) Build(ctx kit.BuildContext) kit.Widget {
	tbEditRefresh = func() { s.SetState(func() {}) }
	return tbRow(tbEditable)
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range tbFixtures() {
		id := fmt.Sprintf("tb#%d.", i)
		inst := kit.BuildTabs(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		r := kit.ResolveTabs(tokens, f.Props)
		barH := 46.0
		if f.Props.Type == "card" || f.Props.Type == "editable-card" {
			barH = r.CardHeight
		} else {
			barH = r.ItemPadV*2 + r.TitleFontSize*tokens.LineHeight
		}
		out[id+"tabs"] = float64(inst.TabCount())
		out[id+"active"] = inst.ActiveKey()
		out[id+"type"] = f.Props.Type
		out[id+"gutter"] = kit.TabsGutter(f.Props)
		out[id+"bar_h"] = barH
		out[id+"nav_gap"] = r.NavGap
		out[id+"height"] = barH + r.NavGap + r.TitleFontSize*tokens.LineHeight
		out[id+"title_font"] = r.TitleFontSize
		out[id+"ink_h"] = r.InkBarHeight
		out[id+"editable"] = f.Props.Type == "editable-card"
		out[id+"add_visible"] = f.Props.Type == "editable-card" && !f.Props.HideAdd
		if f.Props.Type == "editable-card" {
			out[id+"close_count"] = float64(inst.CloseCount())
			if x, y, ok := inst.AddFrac(); ok {
				out[id+"add_frac_x"] = x
				out[id+"add_frac_y"] = y
			}
			if x, y, ok := inst.CloseFrac("1"); ok {
				out[id+"close1_frac_x"] = x
				out[id+"close1_frac_y"] = y
			}
		}
	}
	out["tb.last_key"] = tbLastKey
	out["tb.change_count"] = float64(tbChangeCount)
	out["tb.edit_adds"] = float64(tbEditAdds)
	out["tb.edit_removes"] = float64(tbEditRemoves)
	out["tb.edit_active"] = tbEditActive
	out["tb.edit_items"] = float64(len(tbEditItems))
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

type tbPage struct{}

func (tbPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(tbPageMeta()) }

func tbPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tabs", Title: "Tabs 标签页",
		What: []string{
			"标签页（对齐 antd Tabs 6.5.1：line/card/editable-card 标签栏 + ink 指示条 + 内容面板）",
			"官方几何：line 标签内距 12·0（高 46，compact 36）、标签间距 gutter 32、ink 2px 主色、栏底 1px colorSplit、栏下 16 再晒内容、标签 14/22（compact 12/20）；卡片间距 cardGutter 2、加号按钮 40×40（compact 32/large 48）",
			"实例模式：点击标签切 active（受控只回调）；line/card 两型；内容面板无底色随页面背景",
			"可编辑卡片：加号新增 / 关闭删除（官方 nav-add 40×40、tab-remove marginXS 8 负尾距 4、closable 默认 true 可显式关）",
			"未实现：overflow 折叠/placement 自定义 bar(DIFF-003)",
		},
		Demos: []doc.Demo{
			{Title: tbBasic, Note: "官方 basic：3 个 line 标签。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbBasic) }},
			{Title: tbCard, Note: "官方 card：卡片式页签。", Build: func(ctx kit.BuildContext) kit.Widget { return tbRow(tbCard) }},
			{Title: tbEditable, Note: "官方 editable-card：加号新增、关闭删除（Tab 3 不可关闭）。", Build: func(ctx kit.BuildContext) kit.Widget { return tbEditableMount{} }},
		},
		API: tabsAPITable(),
	}
}

func tbRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tbFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Tabs(f.Props)))
	}
	if len(items) == 0 {
		return kit.SizedBox(0, 0, nil)
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "tabs", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tabs/testdata/spec_golden/tabs_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tabs/testdata/spec_golden/tabs_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTabs(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tbPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tabs", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tabs — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tabs: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tb-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tabs: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-tabs", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTabs(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tabs-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tabs — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, tbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tabs fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tabs fp: run:", err)
		os.Exit(1)
	}
}
