//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tooltip 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 气泡 F4 出流（PopupHost：12 向 placement + 视口 flip/shift）；
// web 专属(DIFF-002)/classNames(DIFF-003)/动效·locale(DIFF-004) 为声明差异。
//
//	go run ./examples/kit/tooltip [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	ttBasic   = "基本"
	ttPlace   = "位置"
	ttArrow   = "箭头展示"
	ttColor   = "多彩文字提示"
	ttDisable = "禁用"
	ttContent = "内容控件"
)

var (
	ttWin   *kit.Window
	ttLive0 bool
)

type ttFixture struct {
	ID    string
	Demo  string
	Label string
	Props kit.TooltipProps
}

func ttFixtures() []ttFixture {
	def := kit.DefaultTooltipProps()

	var out []ttFixture
	add := func(id, demo, label string, p kit.TooltipProps) {
		p.TrackID = id
		p.Child = kit.Text(label, kit.TextSize(14))
		out = append(out, ttFixture{ID: id, Demo: demo, Label: label, Props: p})
	}

	basic := def
	basic.Title = "prompt text"
	basic.OnOpenChange = func(o bool) { ttLive0 = o }
	add("tt#0", ttBasic, "Hover me", basic)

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
		p.Title = "prompt text"
		p.Placement = pl.p
		add(fmt.Sprintf("tt#%d", 1+i), ttPlace, pl.lb, p)
	}

	arrow := def
	arrow.Title = "prompt text"
	add("tt#13", ttArrow, "Show", arrow)

	noArrow := def
	noArrow.Title = "prompt text"
	noArrow.Arrow = false
	noArrow.ArrowSet = true
	add("tt#14", ttArrow, "Hide", noArrow)

	for i, hex := range []string{"#eb2f96", "#fadb14", "#2db7f5"} {
		p := def
		p.Title = "prompt text"
		p.Color = hex
		add(fmt.Sprintf("tt#%d", 15+i), ttColor, hex, p)
	}

	muted := def
	muted.Title = ""
	add("tt#18", ttDisable, "disabled", muted)

	// 翻转探针：右缘（Right→左翻转）与贴底（Bottom→上翻转）。
	flipR := def
	flipR.Title = "prompt text"
	flipR.Placement = kit.TooltipRight
	add("tt#19", ttPlace, "FlipR", flipR)

	flipB := def
	flipB.Title = "prompt text"
	flipB.Placement = kit.TooltipBottom
	add("tt#20", ttPlace, "FlipB", flipB)

	point := def
	point.Title = "prompt text"
	point.Placement = kit.TooltipTopLeft
	point.ArrowPointAtCenter = true
	add("tt#21", ttArrow, "PointAtCenter", point)

	content := def
	content.ContentWidget = kit.TrackedRect("tt#22.content", kit.Text("custom content", kit.TextSize(14)))
	content.IconWidget = kit.TrackedRect("tt#22.icon", kit.Text("i", kit.TextSize(14)))
	add("tt#22", ttContent, "Widget", content)

	return out
}

func ttPopupCount() int {
	if ttWin == nil {
		return 0
	}
	if reg := ttWin.Popups(); reg != nil {
		return reg.Len()
	}
	return 0
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for _, f := range ttFixtures() {
		id := f.ID + "."
		r := kit.ResolveTooltip(tokens, f.Props)
		out[id+"max_width"] = r.MaxWidth
		out[id+"radius"] = r.Radius
		out[id+"pad_h"] = r.PadH
		out[id+"pad_v"] = r.PadV
		out[id+"font_size"] = r.FontSize
		out[id+"min_height"] = r.MinHeight
		out[id+"arrow_size"] = r.ArrowSize
		out[id+"fg"] = r.Fg
		out[id+"placement"] = string(kit.TooltipPlacementOf(f.Props))
		out[id+"arrow"] = kit.TooltipArrowVisible(f.Props)
		out[id+"point_at_center"] = f.Props.ArrowPointAtCenter
		out[id+"color"] = f.Props.Color
		out[id+"title"] = f.Props.Title
		out[id+"content_widget"] = f.Props.ContentWidget != nil
		out[id+"icon_widget"] = f.Props.IconWidget != nil
		if inst := kit.BuildTooltip(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			w, h := inst.BubbleSize()
			out[id+"bubble_w"] = w
			out[id+"bubble_h"] = h
		}
	}
	out["tt#0.is_open"] = ttLive0
	out["tt.popup_count"] = float64(ttPopupCount())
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

type ttPage struct{}

func (ttPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，气泡出流到这里（placement/flip/shift）。
	return kit.Stack(doc.Page(ttPageMeta()), kit.PopupHost{})
}

func ttPageMeta() doc.Meta {
	return doc.Meta{
		ID: "tooltip", Title: "Tooltip 文字提示",
		What: []string{
			"文字提示（对齐 antd Tooltip 6.5.1：title 气泡 + 箭头 + placement 12 向 + trigger）",
			"几何官方读数：padding=paddingSM/2×paddingXS（6/8、compact 4/4）、minHeight=controlHeight（32/28）、radius=6、箭头 16×16、气泡距触发区 12",
			"气泡走 F4 PopupHost 出流：12 向 placement + 视口 flip/shift（不再 in-tree 贴下方撑高）",
			"未实现（声明差异）：淡入动效、mouseEnter/LeaveDelay 精确定时、focus trigger、locale（默认 zh）",
		},
		Demos: []doc.Demo{
			{Title: ttBasic, Note: "官方 basic：悬停触发气泡。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttBasic) }},
			{Title: ttPlace, Note: "官方 placement：12 个方向。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttPlace) }},
			{Title: ttArrow, Note: "官方 arrow：无箭头。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttArrow) }},
			{Title: ttColor, Note: "官方 colorful：自定义底色（文字按亮度自适应）。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttColor) }},
			{Title: ttDisable, Note: "官方 disabled：空 title 不出气泡。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttDisable) }},
			{Title: ttContent, Note: "内容控件：ContentWidget/IconWidget Widget 槽。", Build: func(ctx kit.BuildContext) kit.Widget { return ttRow(ttContent) }},
		},
		API: tooltipAPITable(),
	}
}

func ttOne(f ttFixture) kit.Widget {
	return kit.TrackedRect(f.ID, kit.Tooltip(f.Props))
}

func ttRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range ttFixtures() {
		if f.Demo == demo {
			items = append(items, ttOne(f))
		}
	}
	if demo == ttPlace && len(items) == 14 {
		row := func(from, to int) kit.Widget { return kit.RowSpacing(64, items[from:to]...) }
		return kit.ColumnSpacing(24,
			row(0, 3),
			// 左向组右移，避免贴左缘真实翻转（翻转本身由 tt#19/tt#20 专项验证）。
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
	specPath := filepath.Join("examples", "kit", "tooltip", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/tooltip/testdata/spec_golden/tooltip_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tooltip/testdata/spec_golden/tooltip_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTooltip(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(ttPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tooltip", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tooltip — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ttPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooltip: window:", err)
		os.Exit(1)
	}
	ttWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tt-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tooltip: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-tooltip", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTooltip(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tooltip-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit tooltip — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ttPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tooltip fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tooltip fp: run:", err)
		os.Exit(1)
	}
}
