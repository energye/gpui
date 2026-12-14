//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Menu 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 子菜单浮层（顶部导航/垂直菜单）经 F4 PopupHost 出流；内嵌模式就地展开。
// 水平 overflow 收纳已接；overflowedIndicator/web 专属/classNames/动效 为声明差异。
//
//	go run ./examples/kit/menu [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	mnHorizontal = "顶部导航"
	mnInline     = "内嵌菜单"
	mnVertical   = "垂直菜单"
	mnItemWidget = "item 渲染槽"
	mnOverflow   = "水平折叠"
)

var (
	mnWin     *kit.Window
	mnSel     = map[string]string{}
	mnOpen    = map[string]string{}
	mnClicked string
)

type mnFixture struct {
	ID    string
	Demo  string
	Props kit.MenuProps
}

func mnGroup(key, label, g1, g2 string) kit.MenuItem {
	return kit.MenuItem{Kind: kit.MenuItemKindGroup, Key: key, Label: label, Children: []kit.MenuItem{
		{Key: g1 + ":1", Label: "Option 1"},
		{Key: g1 + ":2", Label: "Option 2"},
	}}
}

func mnFixtures() []mnFixture {
	def := kit.DefaultMenuProps()

	hor := def
	hor.TrackID = "mn#0"
	hor.Mode = kit.MenuModeHorizontal
	hor.Width = 1100
	hor.DefaultSelectedKeys = []string{"mail"}
	hor.Items = []kit.MenuItem{
		{Key: "mail", Label: "Navigation One", Icon: "MailOutlined"},
		{Key: "app", Label: "Navigation Two", Icon: "AppstoreOutlined", Disabled: true},
		{Kind: kit.MenuItemKindSubMenu, Key: "SubMenu", Label: "Navigation Three - Submenu", Icon: "SettingOutlined", Children: []kit.MenuItem{
			{Kind: kit.MenuItemKindGroup, Key: "g1", Label: "Item 1", Children: []kit.MenuItem{
				{Key: "setting:1", Label: "Option 1"},
				{Key: "setting:2", Label: "Option 2"},
			}},
			{Kind: kit.MenuItemKindGroup, Key: "g2", Label: "Item 2", Children: []kit.MenuItem{
				{Key: "setting:3", Label: "Option 3"},
				{Key: "setting:4", Label: "Option 4"},
			}},
		}},
		{Key: "four", Label: "Navigation Four - Link"},
	}
	hor.OnSelect = func(keys []string) { mnSel[hor.TrackID] = strings.Join(keys, ",") }
	hor.OnOpenChange = func(keys []string) { mnOpen[hor.TrackID] = strings.Join(keys, ",") }
	hor.OnClick = func(it kit.MenuItem) { mnClicked = it.Key }

	inline := def
	inline.TrackID = "mn#1"
	inline.Mode = kit.MenuModeInline
	inline.Width = 256
	inline.DefaultOpenKeys = []string{"sub1"}
	inline.DefaultSelectedKeys = []string{"1"}
	inline.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindSubMenu, Key: "sub1", Label: "Navigation One", Icon: "MailOutlined", Children: []kit.MenuItem{
			{Kind: kit.MenuItemKindGroup, Key: "g1", Label: "Item 1", Children: []kit.MenuItem{
				{Key: "1", Label: "Option 1"},
				{Key: "2", Label: "Option 2"},
			}},
			{Kind: kit.MenuItemKindGroup, Key: "g2", Label: "Item 2", Children: []kit.MenuItem{
				{Key: "3", Label: "Option 3"},
				{Key: "4", Label: "Option 4"},
			}},
		}},
		{Kind: kit.MenuItemKindSubMenu, Key: "sub2", Label: "Navigation Two", Icon: "AppstoreOutlined", Children: []kit.MenuItem{
			{Key: "5", Label: "Option 5"},
			{Key: "6", Label: "Option 6"},
		}},
		{Kind: kit.MenuItemKindSubMenu, Key: "sub3", Label: "Navigation Three", Icon: "SettingOutlined", Children: []kit.MenuItem{
			{Key: "7", Label: "Option 7"},
			{Key: "8", Label: "Option 8"},
		}},
		{Key: "11", Label: "Option 11", Disabled: true},
	}
	inline.OnSelect = func(keys []string) { mnSel[inline.TrackID] = strings.Join(keys, ",") }
	inline.OnOpenChange = func(keys []string) { mnOpen[inline.TrackID] = strings.Join(keys, ",") }
	inline.OnClick = func(it kit.MenuItem) { mnClicked = it.Key }

	vert := def
	vert.TrackID = "mn#2"
	vert.Mode = kit.MenuModeVertical
	vert.Width = 256
	vert.Items = []kit.MenuItem{
		{Kind: kit.MenuItemKindSubMenu, Key: "sub1", Label: "Navigation One", Icon: "MailOutlined", Children: []kit.MenuItem{
			{Key: "1-1", Label: "Option 1"},
			{Key: "1-2", Label: "Option 2"},
		}},
		{Kind: kit.MenuItemKindSubMenu, Key: "sub2", Label: "Navigation Two", Icon: "AppstoreOutlined", Children: []kit.MenuItem{
			{Key: "2-1", Label: "Option 3"},
			{Key: "2-2", Label: "Option 4"},
		}},
		{Kind: kit.MenuItemKindSubMenu, Key: "sub3", Label: "Navigation Three", Icon: "SettingOutlined", Children: []kit.MenuItem{
			{Key: "3-1", Label: "Option 5"},
		}},
	}
	vert.OnSelect = func(keys []string) { mnSel[vert.TrackID] = strings.Join(keys, ",") }
	vert.OnOpenChange = func(keys []string) { mnOpen[vert.TrackID] = strings.Join(keys, ",") }
	vert.OnClick = func(it kit.MenuItem) { mnClicked = it.Key }

	over := def
	over.TrackID = "mn#4"
	over.Mode = kit.MenuModeHorizontal
	over.Width = 360
	over.Items = []kit.MenuItem{
		{Key: "o1", Label: "Navigation One"},
		{Key: "o2", Label: "Navigation Two"},
		{Key: "o3", Label: "Navigation Three"},
		{Key: "o4", Label: "Navigation Four"},
		{Key: "o5", Label: "Navigation Five"},
		{Key: "o6", Label: "Navigation Six"},
	}
	over.OnSelect = func(keys []string) { mnSel[over.TrackID] = strings.Join(keys, ",") }
	over.OnClick = func(it kit.MenuItem) { mnClicked = it.Key }

	itemW := def
	itemW.TrackID = "mn#3"
	itemW.Width = 260
	itemW.Items = []kit.MenuItem{
		{Key: "rich", Label: "Plain", LabelWidget: kit.Text("Rich label", kit.TextWeight(600)), ExtraWidget: kit.Text("EXTRA")},
		{Key: "extra", Label: "Item with extra", ExtraWidget: kit.Text("⌘K")},
		{Key: "normal", Label: "Normal item"},
	}

	return []mnFixture{
		{ID: "mn#0", Demo: mnHorizontal, Props: hor},
		{ID: "mn#1", Demo: mnInline, Props: inline},
		{ID: "mn#2", Demo: mnVertical, Props: vert},
		{ID: "mn#3", Demo: mnItemWidget, Props: itemW},
		{ID: "mn#4", Demo: mnOverflow, Props: over},
	}
}

func mnRegistryIDs() map[string]bool {
	ids := map[string]bool{}
	if mnWin == nil {
		return ids
	}
	if reg := mnWin.Popups(); reg != nil {
		for _, e := range reg.Entries() {
			ids[e.ID] = true
		}
	}
	return ids
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ids := mnRegistryIDs()
	for _, f := range mnFixtures() {
		id := f.ID + "."
		r := kit.ResolveMenu(tokens, f.Props)
		inst := kit.BuildMenu(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		w, h := inst.Size()
		out[id+"mode"] = string(f.Props.Mode)
		out[id+"row_h"] = inst.RowHeight()
		out[id+"item_margin"] = r.ItemMargin
		out[id+"item_radius"] = r.ItemRadius
		out[id+"item_pad_h"] = r.ItemPadH
		out[id+"icon_size"] = r.IconSize
		out[id+"icon_gap"] = r.IconGap
		out[id+"group_h"] = r.GroupH
		out[id+"inline_step"] = r.InlineStep
		out[id+"popup_pad"] = r.PopupPad
		out[id+"popup_item_pad"] = r.PopupPadL
		out[id+"size_w"] = w
		out[id+"size_h"] = h
		out[id+"selected"] = strings.Join(inst.SelectedKeys(), ",")
		out[id+"open"] = strings.Join(inst.OpenKeys(), ",")
		out[id+"live_selected"] = mnSel[f.ID]
		out[id+"live_open"] = mnOpen[f.ID]
		out[id+"popup_sub"] = ids[f.ID+".sub.SubMenu"]
		out[id+"popup_sub1"] = ids[f.ID+".sub.sub1"]
	}
	out["mn.clicked"] = mnClicked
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

type mnPage struct{}

func (mnPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，子菜单浮层出流到这里。
	return kit.Stack(doc.Page(mnPageMeta()), kit.PopupHost{})
}

func mnPageMeta() doc.Meta {
	return doc.Meta{
		ID: "menu", Title: "Menu 导航菜单",
		What: []string{
			"导航菜单（对齐 antd Menu 6.5.1：顶部导航/内嵌/垂直 + SubMenu/分组/分隔线/选中）",
			"几何官方读数：纵向/内嵌行高 40、外边距 4、圆角 8、图标 14+间距 10；内嵌缩进 24（标题 24/组标题 8+24×depth/组内条目 24+24×depth）；组标题高 38；顶部导航行高 46、左右内距 16、选中下划线 2px primary",
			"子菜单浮层（顶部导航下开/垂直右开）：朝向侧 padding 8、内层圆角 8、组标题 38（8/16）、条目高 40/外边距 4/左内距 28/圆角 4；间隙 0",
			"已实现 item 渲染槽 LabelWidget/ExtraWidget + 水平 overflow 收纳；未实现（声明差异）：overflowedIndicator 自定义、classNames/styles、展开动画、href",
		},
		Demos: []doc.Demo{
			{Title: mnHorizontal, Note: "官方 horizontal：顶部导航 + 子菜单浮层。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnHorizontal) }},
			{Title: mnInline, Note: "官方 inline：内嵌子菜单就地展开。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnInline) }},
			{Title: mnVertical, Note: "官方 vertical：垂直菜单 + 子菜单浮层。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnVertical) }},
			{Title: mnItemWidget, Note: "官方 item 渲染面：LabelWidget/ExtraWidget 槽（hitTransparent 保留菜单选择）。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnItemWidget) }},
			{Title: mnOverflow, Note: "官方 horizontal overflow：窄容器末尾收纳为 … 子菜单。", Build: func(ctx kit.BuildContext) kit.Widget { return mnRow(mnOverflow) }},
		},
		API: menuAPITable(),
	}
}

func mnRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range mnFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Menu(f.Props)))
	}
	return kit.RowSpacing(24, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "menu", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/menu/testdata/spec_golden/menu_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/menu/testdata/spec_golden/menu_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMenu(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(mnPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-menu", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit menu — 3 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, mnPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "menu: window:", err)
		os.Exit(1)
	}
	mnWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-mn-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "menu: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-menu", "ok": true, "demos": 3, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMenu(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-menu-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit menu — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, mnPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "menu fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "menu fp: run:", err)
		os.Exit(1)
	}
}
