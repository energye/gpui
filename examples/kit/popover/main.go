//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Popover 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 气泡 F4 出流（PopupHost：12 向 placement + 视口 flip/shift）；
// web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004)/内容控件(DIFF-005) 为声明差异。
//
//	go run ./examples/kit/popover [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	popBasic   = "基本"
	popPlace   = "位置"
	popArrow   = "箭头展示"
	popWire    = "线框风格"
	popContent = "内容控件"
)

var popLive0 bool

type popFixture struct {
	ID    string
	Demo  string
	Props kit.PopoverProps
}

func popFixtures() []popFixture {
	def := kit.DefaultPopoverProps()

	var out []popFixture
	add := func(id, demo string, p kit.PopoverProps) {
		p.TrackID = id
		if p.Child == nil {
			p.Child = kit.Text("Hover me", kit.TextSize(14))
		}
		out = append(out, popFixture{ID: id, Demo: demo, Props: p})
	}
	pick := func(label string) kit.Widget { return kit.Text(label, kit.TextSize(14)) }

	basic := def
	basic.Title = "Title"
	basic.Content = "Content\nContent"
	basic.OnOpenChange = func(o bool) { popLive0 = o }
	add("pop#0", popBasic, basic)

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
		p.Title = "Title"
		p.Content = "Content"
		p.Placement = pl.p
		p.Child = pick(pl.lb)
		add(fmt.Sprintf("pop#%d", 1+i), popPlace, p)
	}

	arrow := def
	arrow.Title = "Title"
	arrow.Content = "Content"
	arrow.Child = pick("Show")
	add("pop#13", popArrow, arrow)

	noArrow := arrow
	noArrow.Arrow = false
	noArrow.ArrowSet = true
	noArrow.Child = pick("Hide")
	add("pop#14", popArrow, noArrow)

	wire := def
	wire.Title = "Title"
	wire.Content = "Content\nContent"
	wire.Wireframe = true
	wire.Open = true
	wire.OpenSet = true
	wire.Child = pick("panel")
	add("pop#15", popWire, wire)

	// 翻转探针：右缘（Right→左翻转）与贴底（Bottom→上翻转）。
	flipR := def
	flipR.Title = "Title"
	flipR.Content = "Content"
	flipR.Placement = kit.TooltipRight
	flipR.Child = pick("FlipR")
	add("pop#16", popPlace, flipR)

	flipB := def
	flipB.Title = "Title"
	flipB.Content = "Content"
	flipB.Placement = kit.TooltipBottom
	flipB.Child = pick("FlipB")
	add("pop#17", popPlace, flipB)

	content := def
	content.Title = "Content widget"
	content.Trigger = "click"
	content.ContentWidget = kit.TrackedRect("pop#18.widget",
		kit.Button(kit.ButtonProps{Title: "Action", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined}))
	content.Child = pick("Widget")
	add("pop#18", popContent, content)

	return out
}

func popPopupCount() int {
	if popWin == nil {
		return 0
	}
	if reg := popWin.Popups(); reg != nil {
		return reg.Len()
	}
	return 0
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for _, f := range popFixtures() {
		id := f.ID + "."
		r := kit.ResolvePopover(tokens, f.Props)
		out[id+"title_min_width"] = r.TitleMinWidth
		out[id+"inner_padding"] = r.InnerPadding
		out[id+"title_margin_bottom"] = r.TitleMarginBottom
		out[id+"radius"] = r.Radius
		out[id+"pad_h"] = r.PadH
		out[id+"title_pad_top"] = r.TitlePadTop
		out[id+"content_pad_v"] = r.ContentPadV
		out[id+"arrow_size"] = r.ArrowSize
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"wireframe"] = f.Props.Wireframe
		out[id+"arrow"] = kit.PopoverArrowVisible(f.Props)
		out[id+"title"] = f.Props.Title
		out[id+"content_widget"] = f.Props.ContentWidget != nil
		if inst := kit.BuildPopover(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			w, h := inst.BubbleSize()
			out[id+"bubble_w"] = w
			out[id+"bubble_h"] = h
		}
	}
	out["pop#0.is_open"] = popLive0
	out["pop.popup_count"] = float64(popPopupCount())
	if popWin != nil {
		ids := map[string]bool{}
		if reg := popWin.Popups(); reg != nil {
			for _, e := range reg.Entries() {
				ids[e.ID] = true
			}
		}
		out["pop.hover_open"] = ids["pop#0.popup"]
		out["pop.wire_open"] = ids["pop#15.popup"]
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

type popPage struct{}

func (popPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，气泡出流到这里（placement/flip/shift）。
	return kit.Stack(doc.Page(popPageMeta()), kit.PopupHost{})
}

var popWin *kit.Window

func popPageMeta() doc.Meta {
	return doc.Meta{
		ID: "popover", Title: "Popover 气泡卡片",
		What: []string{
			"气泡卡片（对齐 antd Popover 6.5.1：title + content + placement 12 向 + wireframe）",
			"几何官方读数：普通 innerPadding=12、titleMarginBottom=marginXS（8/4）、radius=8、titleMinWidth=177；线框标题 padding 5/4×16、内容 12×16（compact 4/3×8、8×8）、标题底 1px 分隔线",
			"气泡走 F4 PopupHost 出流：12 向 placement + 视口 flip/shift；箭头 16×16、距触发区 12",
			"内容控件：ContentWidget Widget 槽；淡入动效、align/pointAtCenter、locale 待接",
		},
		Demos: []doc.Demo{
			{Title: popBasic, Note: "官方 basic：title + 两行 content。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popBasic) }},
			{Title: popPlace, Note: "官方 placement：12 个方向。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popPlace) }},
			{Title: popArrow, Note: "官方 arrow：无箭头。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popArrow) }},
			{Title: popWire, Note: "官方 wireframe：线框标题分隔线 + 内距。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popWire) }},
			{Title: popContent, Note: "内容控件：ContentWidget Widget 槽（Button）在气泡卡片内渲染。", Build: func(ctx kit.BuildContext) kit.Widget { return popRow(popContent) }},
		},
		API: popoverAPITable(),
	}
}

func popOne(f popFixture) kit.Widget {
	return kit.TrackedRect(f.ID, kit.Popover(f.Props))
}

func popRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range popFixtures() {
		if f.Demo == demo {
			items = append(items, popOne(f))
		}
	}
	if demo == popPlace && len(items) == 14 {
		row := func(from, to int) kit.Widget { return kit.RowSpacing(64, items[from:to]...) }
		return kit.ColumnSpacing(24,
			row(0, 3),
			// 左向组右移，避免贴左缘真实翻转（翻转本身由 pop#16/pop#17 专项验证）。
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
	specPath := filepath.Join("examples", "kit", "popover", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/popover/testdata/spec_golden/popover_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/popover/testdata/spec_golden/popover_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunPopover(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(popPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-popover", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popover — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, popPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popover: window:", err)
		os.Exit(1)
	}
	popWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pop-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "popover: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-popover", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunPopover(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-popover-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popover — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, popPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popover fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "popover fp: run:", err)
		os.Exit(1)
	}
}
