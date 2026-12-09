//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Dropdown 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 菜单 F4 出流（PopupHost：12 向 placement + 视口 flip/shift，间距 4）；
// 子菜单/contextMenu/web 专属/classNames/动效 为声明差异。
//
//	go run ./examples/kit/dropdown [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	ddBasic = "基本"
	ddPlace = "弹出位置"
	ddArrow = "箭头"
	ddSub   = "子菜单/额外节点"
)

var (
	ddWin     *kit.Window
	ddLive0   bool
	ddClicked string
	ddClicks  int
)

type ddFixture struct {
	ID    string
	Demo  string
	Props kit.DropdownProps
}

func ddBasicItems() []kit.DropdownMenuItem {
	return []kit.DropdownMenuItem{
		{Key: "1", Label: "1st menu item"},
		{Key: "2", Label: "2nd menu item (disabled)", Icon: "SmileOutlined", Disabled: true},
		{Key: "3", Label: "3rd menu item (disabled)", Disabled: true},
		{Key: "4", Label: "a danger item", Danger: true},
	}
}

func ddPlaceItems() []kit.DropdownMenuItem {
	return []kit.DropdownMenuItem{
		{Key: "1", Label: "1st menu item"},
		{Key: "2", Label: "2nd menu item"},
		{Key: "3", Label: "3rd menu item"},
	}
}

func ddFixtures() []ddFixture {
	def := kit.DefaultDropdownProps()

	var out []ddFixture
	add := func(id, demo, label string, p kit.DropdownProps) {
		p.TrackID = id
		if p.Child == nil {
			p.Child = kit.Text(label, kit.TextSize(14))
		}
		out = append(out, ddFixture{ID: id, Demo: demo, Props: p})
	}

	basic := def
	basic.Items = ddBasicItems()
	basic.OnOpenChange = func(o bool) { ddLive0 = o }
	basic.OnClick = func(it kit.DropdownMenuItem) { ddClicked = it.Key; ddClicks++ }
	add("dd#0", ddBasic, "Hover me", basic)

	placements := []struct {
		p  kit.TooltipPlacement
		lb string
	}{
		{kit.TooltipTopLeft, "TL"}, {kit.TooltipTop, "Top"}, {kit.TooltipTopRight, "TR"},
		{kit.TooltipLeftTop, "LT"}, {kit.TooltipLeft, "Left"}, {kit.TooltipLeftBottom, "LB"},
		{kit.TooltipRightTop, "RT"}, {kit.TooltipRight, "Right"}, {kit.TooltipRightBottom, "RB"},
		{kit.TooltipBottomLeft, "BL"}, {kit.TooltipBottom, "Bottom"}, {kit.TooltipBottomRight, "BR"},
	}
	for i, pl := range placements {
		p := def
		p.Items = ddPlaceItems()
		p.Placement = pl.p
		p.Child = kit.Text(pl.lb, kit.TextSize(14))
		add(fmt.Sprintf("dd#%d", 1+i), ddPlace, pl.lb, p)
	}

	arrow := def
	arrow.Items = ddPlaceItems()
	arrow.Arrow = true
	arrow.ArrowSet = true
	arrow.Child = kit.Text("Show", kit.TextSize(14))
	add("dd#13", ddArrow, "Show", arrow)

	noArrow := def
	noArrow.Items = ddPlaceItems()
	noArrow.Child = kit.Text("Hide", kit.TextSize(14))
	add("dd#14", ddArrow, "Hide", noArrow)

	flipR := def
	flipR.Items = ddPlaceItems()
	flipR.Placement = kit.TooltipRight
	flipR.Child = kit.Text("FlipR", kit.TextSize(14))
	add("dd#15", ddPlace, "FlipR", flipR)

	flipB := def
	flipB.Items = ddPlaceItems()
	flipB.Placement = kit.TooltipBottom
	flipB.Child = kit.Text("FlipB", kit.TextSize(14))
	add("dd#16", ddPlace, "FlipB", flipB)

	sub := def
	sub.Items = []kit.DropdownMenuItem{
		{Key: "1", Label: "1st menu item", Extra: "⌘K"},
		{Key: "sub", Label: "Submenu", Children: []kit.DropdownMenuItem{{Key: "s1", Label: "Sub item 1"}, {Key: "s2", Label: "Sub item 2", Disabled: true}}},
		{Key: "2", Label: "2nd menu item"},
	}
	sub.OnOpenChange = func(o bool) { ddLive0 = o }
	sub.OnClick = func(it kit.DropdownMenuItem) { ddClicked = it.Key; ddClicks++ }
	add("dd#17", ddSub, "Submenu", sub)

	return out
}

func ddPopupCount() int {
	if ddWin == nil {
		return 0
	}
	if reg := ddWin.Popups(); reg != nil {
		return reg.Len()
	}
	return 0
}

func ddRegistryIDs() map[string]bool {
	ids := map[string]bool{}
	if ddWin == nil {
		return ids
	}
	if reg := ddWin.Popups(); reg != nil {
		for _, e := range reg.Entries() {
			ids[e.ID] = true
		}
	}
	return ids
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for _, f := range ddFixtures() {
		id := f.ID + "."
		r := kit.ResolveDropdown(tokens, f.Props)
		out[id+"pad"] = r.Pad
		out[id+"radius"] = r.Radius
		out[id+"item_h"] = r.ItemH
		out[id+"item_pad_v"] = r.ItemPadV
		out[id+"item_pad_h"] = r.ItemPadH
		out[id+"item_radius"] = r.ItemRadius
		out[id+"icon_size"] = r.IconSize
		out[id+"icon_w"] = r.IconW
		out[id+"icon_gap"] = r.IconGap
		out[id+"font_size"] = r.FontSize
		out[id+"line_height"] = r.FontSize * r.LineHeight
		out[id+"arrow_size"] = r.ArrowSize
		out[id+"gap"] = r.Gap
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"arrow"] = kit.DropdownArrowVisible(f.Props)
		out[id+"item_count"] = float64(len(f.Props.Items))
		hasSub, hasExtra := false, false
		for _, it := range f.Props.Items {
			if len(it.Children) > 0 {
				hasSub = true
			}
			if it.Extra != "" {
				hasExtra = true
			}
		}
		out[id+"has_submenu"] = hasSub
		out[id+"has_extra"] = hasExtra
		if inst := kit.BuildDropdown(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			w, h := inst.MenuSize()
			out[id+"menu_w"] = w
			out[id+"menu_h"] = h
		}
	}
	out["dd#0.is_open"] = ddLive0
	out["dd.clicked"] = ddClicked
	out["dd.clicks"] = float64(ddClicks)
	out["dd.popup_count"] = float64(ddPopupCount())
	ids := ddRegistryIDs()
	out["dd.open0"] = ids["dd#0.popup"]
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

type ddPage struct{}

func (ddPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，菜单出流到这里（placement/flip/shift）。
	return kit.Stack(doc.Page(ddPageMeta()), kit.PopupHost{})
}

func ddPageMeta() doc.Meta {
	return doc.Meta{
		ID: "dropdown", Title: "Dropdown 下拉菜单",
		What: []string{
			"下拉菜单（对齐 antd Dropdown 6.5.1：菜单列表 + 图标/禁用/危险项 + placement 12 向 + arrow）",
			"几何官方读数：菜单 padding=4、radius=8、bg=colorBgElevated；菜单项高 controlHeight（32/28）、纵向内距 5/4、横向 12、圆角 4；图标 fontSizeSM（12/10）+盒宽 2、图标间距 marginXS（8/4）；菜单与触发区偏移 4；箭头 16×16",
			"菜单走 F4 PopupHost 出流：12 向 placement + 视口 flip/shift；菜单项命中在气泡内容内路由",
			"子菜单/嵌套：item.Children（一级子菜单弹层）；额外节点：item.Extra 右侧文本；contextMenu/popupRender/classNames/动效保留",
		},
		Demos: []doc.Demo{
			{Title: ddBasic, Note: "官方 basic：4 项（含图标禁用/禁用/危险项）。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddBasic) }},
			{Title: ddPlace, Note: "官方 placement：12 个方向。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddPlace) }},
			{Title: ddArrow, Note: "官方 arrow：带箭头菜单。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddArrow) }},
			{Title: ddSub, Note: "子菜单/额外节点：Submenu 嵌套 + item.Extra 右侧文本。", Build: func(ctx kit.BuildContext) kit.Widget { return ddRow(ddSub) }},
		},
		API: dropdownAPITable(),
	}
}

func ddOne(f ddFixture) kit.Widget {
	return kit.TrackedRect(f.ID, kit.Dropdown(f.Props))
}

func ddRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range ddFixtures() {
		if f.Demo == demo {
			items = append(items, ddOne(f))
		}
	}
	if demo == ddPlace && len(items) == 14 {
		row := func(from, to int) kit.Widget { return kit.RowSpacing(64, items[from:to]...) }
		return kit.ColumnSpacing(24,
			row(0, 3),
			// 左向组右移，避免贴左缘真实翻转（翻转本身由 dd#15/dd#16 专项验证）。
			kit.RowSpacing(64, kit.SizedBox(480, 1, nil), items[3], items[4], items[5]),
			row(6, 9), row(9, 12),
			kit.RowSpacing(24, kit.SizedBox(1040, 1, nil), items[12]),
			// 贴底探针：先撑出一段竖直空间，滚动后触发区贴近视口底。
			kit.ColumnSpacing(0, kit.SizedBox(0, 260, nil), items[13]))
	}
	return kit.RowSpacing(48, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "dropdown", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/dropdown/testdata/spec_golden/dropdown_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/dropdown/testdata/spec_golden/dropdown_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunDropdown(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(ddPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-dropdown", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit dropdown — 3 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ddPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dropdown: window:", err)
		os.Exit(1)
	}
	ddWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-dd-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "dropdown: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-dropdown", "ok": true, "demos": 3, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunDropdown(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-dropdown-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit dropdown — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ddPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dropdown fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dropdown fp: run:", err)
		os.Exit(1)
	}
}
