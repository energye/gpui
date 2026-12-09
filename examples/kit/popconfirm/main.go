//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Popconfirm 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 气泡 F4 出流（PopupHost：12 向 placement + 视口 flip/shift）；
// web 专属/classNames/动效/异步关闭/内容控件 为声明差异。
//
//	go run ./examples/kit/popconfirm [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	pcBasic   = "基本"
	pcPlace   = "位置"
	pcIcon    = "自定义 Icon 图标"
	pcContent = "内容控件"
)

var (
	pcWin       *kit.Window
	pcLive0     bool
	pcConfirmed int
	pcCanceled  int
)

type pcFixture struct {
	ID    string
	Demo  string
	Props kit.PopconfirmProps
}

func pcFixtures() []pcFixture {
	def := kit.DefaultPopconfirmProps()

	var out []pcFixture
	add := func(id, demo, label string, p kit.PopconfirmProps) {
		p.TrackID = id
		if p.Child == nil {
			p.Child = kit.Text(label, kit.TextSize(14))
		}
		out = append(out, pcFixture{ID: id, Demo: demo, Props: p})
	}

	basic := def
	basic.Title = "Delete the task"
	basic.Description = "Are you sure to delete this task?"
	basic.OkText = "Yes"
	basic.CancelText = "No"
	basic.OnOpenChange = func(o bool) { pcLive0 = o }
	basic.OnConfirm = func() { pcConfirmed++ }
	basic.OnCancel = func() { pcCanceled++ }
	add("popc#0", pcBasic, "Delete", basic)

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
		p.Title = "Are you sure to delete this task?"
		p.Description = "Delete the task"
		p.OkText = "Yes"
		p.CancelText = "No"
		p.Placement = pl.p
		add(fmt.Sprintf("popc#%d", 1+i), pcPlace, pl.lb, p)
	}

	icon := def
	icon.Title = "Delete the task"
	icon.Description = "Are you sure to delete this task?"
	icon.Icon = "QuestionCircleOutlined"
	icon.IconColor = "#ff0000"
	add("popc#13", pcIcon, "Delete", icon)

	// 翻转探针：右缘（Right→左翻转）与贴底（Bottom→上翻转）。
	flipR := def
	flipR.Title = "Delete the task"
	flipR.Description = "Are you sure to delete this task?"
	flipR.OkText = "Yes"
	flipR.CancelText = "No"
	flipR.Placement = kit.TooltipRight
	add("popc#14", pcPlace, "FlipR", flipR)

	flipB := def
	flipB.Title = "Delete the task"
	flipB.Description = "Are you sure to delete this task?"
	flipB.OkText = "Yes"
	flipB.CancelText = "No"
	flipB.Placement = kit.TooltipBottom
	add("popc#15", pcPlace, "FlipB", flipB)

	content := def
	content.Title = "Custom content"
	content.ContentWidget = kit.TrackedRect("popc#16.content", kit.Text("Custom content", kit.TextSize(14)))
	content.IconWidget = kit.TrackedRect("popc#16.icon", kit.Text("!", kit.TextSize(14)))
	add("popc#16", pcContent, "Widget", content)

	return out
}

func pcPopupCount() int {
	if pcWin == nil {
		return 0
	}
	if reg := pcWin.Popups(); reg != nil {
		return reg.Len()
	}
	return 0
}

func pcRegistryIDs() map[string]bool {
	ids := map[string]bool{}
	if pcWin == nil {
		return ids
	}
	if reg := pcWin.Popups(); reg != nil {
		for _, e := range reg.Entries() {
			ids[e.ID] = true
		}
	}
	return ids
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for _, f := range pcFixtures() {
		id := f.ID + "."
		r := kit.ResolvePopconfirm(tokens, f.Props)
		okText, cancelText := kit.ResolvePopconfirmLocale("zh-CN")
		if f.Props.OkText != "" {
			okText = f.Props.OkText
		}
		if f.Props.CancelText != "" {
			cancelText = f.Props.CancelText
		}
		out[id+"pad"] = r.Pad
		out[id+"radius"] = r.Radius
		out[id+"font_size"] = r.FontSize
		out[id+"icon_w"] = r.IconW
		out[id+"icon_h"] = r.IconH
		out[id+"desc_gap"] = r.DescGap
		out[id+"msg_gap"] = r.MsgGap
		out[id+"btn_gap"] = r.BtnGap
		out[id+"btn_h"] = r.BtnH
		out[id+"btn_radius"] = r.BtnRadius
		out[id+"arrow_size"] = r.ArrowSize
		out[id+"icon_color"] = r.IconColor
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"version_text"] = okText + "/" + cancelText
		out[id+"title"] = f.Props.Title
		out[id+"no_icon"] = f.Props.NoIcon
		out[id+"content_widget"] = f.Props.ContentWidget != nil
		out[id+"icon_widget"] = f.Props.IconWidget != nil
		if inst := kit.BuildPopconfirm(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			w, h := inst.BubbleSize()
			out[id+"bubble_w"] = w
			out[id+"bubble_h"] = h
		}
	}
	out["popc#0.is_open"] = pcLive0
	out["popc.confirmed"] = float64(pcConfirmed)
	out["popc.canceled"] = float64(pcCanceled)
	out["popc.popup_count"] = float64(pcPopupCount())
	ids := pcRegistryIDs()
	out["popc.open0"] = ids["popc#0.popup"]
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

type pcPage struct{}

func (pcPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，气泡出流到这里（placement/flip/shift）。
	return kit.Stack(doc.Page(pcPageMeta()), kit.PopupHost{})
}

func pcPageMeta() doc.Meta {
	return doc.Meta{
		ID: "popconfirm", Title: "Popconfirm 气泡确认框",
		What: []string{
			"气泡确认框（对齐 antd Popconfirm 6.5.1：图标 + title + description + 取消/确认 + placement 12 向）",
			"几何官方读数：容器复用 Popover（内距 12、圆角 8）；图标块 fontSize+marginXS（22/16）×fontHeight（22/20）、色 colorWarning；description 间距 marginXXS=4；按钮高 controlHeightSM（24/21）、圆角 4、内边距 7、间距 marginXS（8/4）；箭头 16×16、距触发区 12",
			"气泡走 F4 PopupHost 出流：12 向 placement + 视口 flip/shift；按钮命中在气泡内容内路由",
			"内容控件：ContentWidget/IconWidget Widget 槽；异步关闭/promise 加载态、align/pointAtCenter、locale 多语言保留",
		},
		Demos: []doc.Demo{
			{Title: pcBasic, Note: "官方 basic：点击展开 → 确认/取消。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcBasic) }},
			{Title: pcPlace, Note: "官方 placement：12 个方向。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcPlace) }},
			{Title: pcIcon, Note: "官方 icon：自定义图标（红色 QuestionCircleOutlined）。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcIcon) }},
			{Title: pcContent, Note: "内容控件：ContentWidget/IconWidget Widget 槽。", Build: func(ctx kit.BuildContext) kit.Widget { return pcRow(pcContent) }},
		},
		API: popconfirmAPITable(),
	}
}

func pcOne(f pcFixture) kit.Widget {
	return kit.TrackedRect(f.ID, kit.Popconfirm(f.Props))
}

func pcRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range pcFixtures() {
		if f.Demo == demo {
			items = append(items, pcOne(f))
		}
	}
	if demo == pcPlace && len(items) == 14 {
		row := func(from, to int) kit.Widget { return kit.RowSpacing(64, items[from:to]...) }
		return kit.ColumnSpacing(24,
			row(0, 3),
			// 左向组右移，避免贴左缘真实翻转（翻转本身由 popc#14/popc#15 专项验证）。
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
	specPath := filepath.Join("examples", "kit", "popconfirm", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/popconfirm/testdata/spec_golden/popconfirm_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/popconfirm/testdata/spec_golden/popconfirm_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunPopconfirm(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(pcPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-popconfirm", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popconfirm — 3 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, pcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm: window:", err)
		os.Exit(1)
	}
	pcWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-pc-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "popconfirm: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-popconfirm", "ok": true, "demos": 3, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunPopconfirm(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-popconfirm-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit popconfirm — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, pcPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "popconfirm fp: run:", err)
		os.Exit(1)
	}
}
