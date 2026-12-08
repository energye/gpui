//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Timeline 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// horizontal orientation/titleSpan（DIFF-004）/component-token（F6）/
// style-class（C11）/_semantic（工具）挂账；reverse 为 prop 翻转面（facts）。
//
//	go run ./examples/kit/timeline [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	tlBasic      = "基本用法"
	tlAlternate  = "交替展现"
	tlCustom     = "自定义时间轴点"
	tlEnd        = "另一侧时间轴点"
	tlPending    = "等待及排序"
	tlHorizontal = "水平方向"
	tlTitleSpan  = "标题跨度"
	tlPlacement  = "自定义位置"
)

type tlFixture struct {
	ID    string
	Demo  string
	Props kit.TimelineProps
}

func tlFixtures() []tlFixture {
	fx := []tlFixture{
		{Demo: tlBasic, Props: kit.TimelineProps{Items: []kit.TimelineItem{
			{Content: "Create a services site 2015-09-01"},
			{Content: "Solve initial network problems 2015-09-01"},
			{Content: "Technical testing 2015-09-01"},
			{Content: "Network problems being resolved 2015-09-01"},
		}}},
		{Demo: tlAlternate, Props: kit.TimelineProps{Mode: kit.TimelineModeAlternate, Items: []kit.TimelineItem{
			{Content: "Create a services site 2015-09-01", Label: "2015-09-01"},
			{Color: kit.TimelineColorGreen, Content: "Solve initial network problems 2015-09-01", Label: "2015-09-01"},
			{Color: kit.TimelineColorRed, Content: "Network problems being resolved 2015-09-01", Label: "2015-09-01"},
			{Content: "Technical testing 2015-09-01", Label: "2015-09-01"},
		}}},
		{Demo: tlCustom, Props: kit.TimelineProps{Items: []kit.TimelineItem{
			{Content: "Create a services site 2015-09-01"},
			{Color: kit.TimelineColorRed, Dot: "clock-circle", Content: "Solve initial network problems 2015-09-01"},
			{Content: "Technical testing 2015-09-01"},
		}}},
		{Demo: tlEnd, Props: kit.TimelineProps{Mode: kit.TimelineModeEnd, Items: []kit.TimelineItem{
			{Content: "Create a services site 2015-09-01"},
			{Content: "Solve initial network problems 2015-09-01"},
			{Content: "Technical testing 2015-09-01"},
		}}},
		{Demo: tlPending, Props: kit.TimelineProps{Pending: "Recording...", Items: []kit.TimelineItem{
			{Content: "Create a services site 2015-09-01"},
			{Content: "Solve initial network problems 2015-09-01"},
			{Content: "Technical testing 2015-09-01"},
		}}},
		{Demo: tlHorizontal, Props: kit.TimelineProps{TrackID: "tl-horizontal", Orientation: "horizontal", Width: 560, Items: []kit.TimelineItem{
			{Content: "Init"}, {Content: "Start"}, {Content: "Pending"}, {Content: "Complete"},
		}}},
		{Demo: tlTitleSpan, Props: kit.TimelineProps{TrackID: "tl-title-span", TitleSpan: 100, Width: 600, Items: []kit.TimelineItem{
			{Title: "05:10", Content: "Create a services"},
			{Title: "09:03", Content: "Solve initial network problems"},
			{Content: "Technical testing"},
			{Title: "11:28", Content: "Network problems being solved"},
		}}},
		{Demo: tlPlacement, Props: kit.TimelineProps{TrackID: "tl-placement", Mode: kit.TimelineModeAlternate, Items: []kit.TimelineItem{
			{Content: "Explicit end", Label: "2026-12-01", Placement: "end"},
			{Content: "Explicit start", Label: "2026-12-02", Position: "start"},
			{Content: "Parity odd", Label: "2026-12-03"},
		}}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("tl#%d", i)
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range tlFixtures() {
		r := kit.ResolveTimeline(tokens, f.Props)
		out[fmt.Sprintf("tl#%d.dot_size", i)] = r.DotSize
		out[fmt.Sprintf("tl#%d.tail_width", i)] = r.TailWidth
		out[fmt.Sprintf("tl#%d.tail_color", i)] = r.TailColor
		out[fmt.Sprintf("tl#%d.item_padding_bottom", i)] = r.ItemPaddingBottom
		out[fmt.Sprintf("tl#%d.content_font_size", i)] = r.ContentFontSize
		out[fmt.Sprintf("tl#%d.content_color", i)] = r.ContentColor
		mode := f.Props.Mode
		if mode == "" {
			mode = kit.TimelineModeStart
		}
		out[fmt.Sprintf("tl#%d.mode", i)] = mode
		out[fmt.Sprintf("tl#%d.pending", i)] = f.Props.Pending != ""
		out[fmt.Sprintf("tl#%d.items", i)] = len(f.Props.Items)
		orientation := f.Props.Orientation
		if orientation == "" {
			orientation = "vertical"
		}
		out[fmt.Sprintf("tl#%d.orientation", i)] = orientation
		out[fmt.Sprintf("tl#%d.title_span", i)] = f.Props.TitleSpan
		p0, p1 := "", ""
		if len(f.Props.Items) > 0 {
			p0 = kit.TimelineItemPlacement(f.Props, f.Props.Items[0], 0)
		}
		if len(f.Props.Items) > 1 {
			p1 = kit.TimelineItemPlacement(f.Props, f.Props.Items[1], 1)
		}
		out[fmt.Sprintf("tl#%d.placement_0", i)] = p0
		out[fmt.Sprintf("tl#%d.placement_1", i)] = p1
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

type timelinePage struct{}

func (timelinePage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(timelinePageMeta()) }

func timelinePageMeta() doc.Meta {
	return doc.Meta{
		ID: "timeline", Title: "Timeline 时间轴",
		What: []string{
			"垂直时间轴（对齐 antd Timeline 6.5.1：start/alternate/end 三 mode + pending + reverse）",
			"dot itemHeadSize=10 圆点四态色（blue/red/green/gray）+ 自定义图标 dot；tail lineWidthBold colorSplit",
			"itemPaddingBottom=padding×1.25=20；pending 节点 loading spin 图标",
			"未实现：horizontal orientation/titleSpan（DIFF-004）/component-token（F6）/style-class（C11）",
		},
		Demos: []doc.Demo{
			{Title: tlBasic, Note: "官方 basic：start 四项。", Build: func(ctx kit.BuildContext) kit.Widget { return tlCol(tlBasic) }},
			{Title: tlAlternate, Note: "官方 alternate：奇偶交错+label+三色。", Build: func(ctx kit.BuildContext) kit.Widget { return tlCol(tlAlternate) }},
			{Title: tlCustom, Note: "官方 custom：自定义图标 dot+红。", Build: func(ctx kit.BuildContext) kit.Widget { return tlCol(tlCustom) }},
			{Title: tlEnd, Note: "官方 end：镜像布局。", Build: func(ctx kit.BuildContext) kit.Widget { return tlCol(tlEnd) }},
			{Title: tlPending, Note: "官方 pending：幽灵节点 spin。", Build: func(ctx kit.BuildContext) kit.Widget { return tlCol(tlPending) }},
		},
		API: timelineAPITable(),
	}
}

func tlCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range tlFixtures() {
		if f.Demo != demo {
			continue
		}
		// 只定宽；高度交给组件（官方 item minHeight 48 主导）。
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(500, 0, kit.Timeline(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "timeline", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/timeline/testdata/spec_golden/timeline_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/timeline/testdata/spec_golden/timeline_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTimeline(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(timelinePage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-timeline", Theme: uitest.ThemeTokens(*themeName)}
	if *auditReal {
		// 动效窗审计：pending/loading spinner 旋转相位会扰动帧断言，审计车道 reduced-motion 冻结。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit timeline — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, timelinePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "timeline: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tl-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "timeline: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-timeline", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTimeline(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tl-fp", Theme: uitest.ThemeTokens(themeName)}
	cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true} // 指纹车道 reduced-motion 冻结 spinner
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit timeline — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, timelinePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "timeline fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "timeline fp: run:", err)
		os.Exit(1)
	}
}
