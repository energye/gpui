//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Layout 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 响应式 breakpoint 已接；classNames/styles(DIFF-002) 为 C11；自定义 trigger/零宽(DIFF-003) 本轮接。
//
//	go run ./examples/kit/layout [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	lyBasic      = "基本结构"
	lySide       = "侧边布局"
	lyResponsive = "响应式收拢"
	lyTrigger    = "自定义触发器/零宽"
)

var lyCollapseCount int

type lyFixture struct {
	ID       string
	Demo     string
	Props    kit.LayoutProps
	Sider    kit.SiderProps
	UseSider bool
}

func lyFixtures() []lyFixture {
	def := kit.DefaultLayoutProps()
	sd := kit.DefaultSiderProps()
	sd.Collapsible = true
	sd.TrackID = "ly#1.sider"
	sd.OnCollapse = func(bool) { lyCollapseCount++ }

	sd2 := kit.DefaultSiderProps()
	sd2.Collapsible = true
	sd2.Breakpoint = "md"
	sd2.Screens = kit.ScreensOf(700)
	sd2.TrackID = "ly#2.sider"

	f0 := lyFixture{ID: "ly#0", Demo: lyBasic, Props: def}
	f1 := lyFixture{ID: "ly#1", Demo: lySide, Props: kit.LayoutProps{HasSider: true}, Sider: sd, UseSider: true}
	f2 := lyFixture{ID: "ly#2", Demo: lyResponsive, Props: kit.LayoutProps{HasSider: true}, Sider: sd2, UseSider: true}

	sd3 := kit.DefaultSiderProps()
	sd3.Collapsible = true
	sd3.TrackID = "ly#3.sider"
	sd3.TriggerWidget = kit.TrackedRect("ly#3.trigger-node", kit.Text("MENU", kit.TextSize(12), kit.TextColor(theme.Hex("#ffffff"))))
	f3 := lyFixture{ID: "ly#3", Demo: lyTrigger, Props: kit.LayoutProps{HasSider: true}, Sider: sd3, UseSider: true}

	sd4 := kit.DefaultSiderProps()
	sd4.Collapsible = true
	sd4.CollapsedWidth = 0
	sd4.Breakpoint = "lg"
	sd4.Screens = kit.ScreensOf(500)
	sd4.TrackID = "ly#4.sider"
	f4 := lyFixture{ID: "ly#4", Demo: lyTrigger, Props: kit.LayoutProps{HasSider: true}, Sider: sd4, UseSider: true}
	return []lyFixture{f0, f1, f2, f3, f4}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	r := kit.ResolveLayout(tokens)
	for i, f := range lyFixtures() {
		id := fmt.Sprintf("ly#%d.", i)
		out[id+"has_sider"] = f.UseSider
		out[id+"header_h"] = r.HeaderHeight
		out[id+"header_pad"] = r.HeaderPadding
		out[id+"footer_v"] = r.FooterPadV
		out[id+"footer_h"] = r.FooterPadH
		out[id+"content_pad"] = 0.0
		out[id+"body_bg"] = r.BodyBg
		out[id+"header_bg"] = r.HeaderBg
		out[id+"sider_bg"] = r.SiderBg
		out[id+"trigger_h"] = r.TriggerHeight
		out[id+"trigger_bg"] = r.TriggerBg
		out[id+"sider_width"] = kit.DefaultSiderProps().Width
		out[id+"sider_collapsed_width"] = kit.DefaultSiderProps().CollapsedWidth
		out[id+"sider_theme"] = kit.SiderTheme(f.Sider)
		out[id+"sider_collapsed"] = false
		out[id+"trigger_custom"] = f.Sider.TriggerWidget != nil
		out[id+"zero_width"] = false
		if f.UseSider {
			fp := f.Sider
			fp.TrackID = "" // facts 实例不登记 trigger 锚，避免覆盖真树节点
			inst := kit.BuildSider(kit.DefaultScopeCtx().WithTheme(tokens), fp)
			out[id+"sider_collapsed"] = inst.Collapsed()
			out[id+"sider_live_width"] = inst.Width()
			out[id+"zero_width"] = inst.ZeroWidth()
			tr := inst.TriggerRect()
			out[id+"trigger_x"] = tr.Min.X
			out[id+"trigger_y"] = tr.Min.Y
			out[id+"trigger_w"] = tr.Max.X - tr.Min.X
			out[id+"trigger_h"] = tr.Max.Y - tr.Min.Y
		}
	}
	out["ly.collapse_count"] = float64(lyCollapseCount)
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

type lyPage struct{}

func (lyPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(lyPageMeta()) }

func lyPageMeta() doc.Meta {
	return doc.Meta{
		ID: "layout", Title: "Layout 布局",
		What: []string{
			"布局骨架（对齐 antd Layout 6.5.1：Layout/Header/Sider/Content/Footer）",
			"几何官方 prepareComponentToken verbatim：headerHeight=controlHeight×2（64/56）、headerPadding 0 paddingInline（50/43.75）、headerBg/siderBg=#001529、bodyBg/footerBg=colorBgLayout（#f5f5f5 / dark #000）、footerPadding controlHeightSM paddingInline（24·50 / 21·43.75）、triggerHeight=controlHeightLG+marginXXS×2（48/43）、triggerBg=#002140",
			"Sider 宽 200/收起 80，可收起时底部触发条点击切换；Layout 含 Sider 时横向排",
			"响应式 breakpoint：Sider Breakpoint+Screens（md 断点 700px 视口自动收拢 80）；自定义 trigger/零宽 trigger（collapsedWidth=0，浮动 40×40）；classNames/styles(DIFF-002) 保留 C11",
		},
		Demos: []doc.Demo{
			{Title: lyBasic, Note: "官方 basic：Header/Content/Footer 骨架。", Build: func(ctx kit.BuildContext) kit.Widget { return lyRow(lyBasic) }},
			{Title: lySide, Note: "官方 side：Sider + 内层 Header/Content/Footer。", Build: func(ctx kit.BuildContext) kit.Widget { return lyRow(lySide) }},
			{Title: lyResponsive, Note: "官方 responsive：md 断点 + 700px 视口→Sider 自动收拢至 80。", Build: func(ctx kit.BuildContext) kit.Widget { return lyRow(lyResponsive) }},
			{Title: lyTrigger, Note: "官方 custom-trigger + responsive(0)：自定义 trigger 节点 / collapsedWidth=0 零宽浮动 trigger。", Build: func(ctx kit.BuildContext) kit.Widget { return lyCol(lyTrigger) }},
		},
		API: layoutAPITable(),
	}
}

func lyText(s string, c theme.Color) kit.Widget {
	return kit.Text(s, kit.TextColor(c))
}

func lyDemo(f lyFixture) kit.Widget {
	t := theme.DefaultTokens()
	content := kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorBgContainer},
		kit.Padding(kit.EdgeInsetsAll(16), kit.SizedBox(0, 120, lyText("Content", t.ColorText))))
	header := kit.Header(kit.HeaderProps{}, lyText("Header", theme.Hex("#ffffff")))
	footer := kit.Footer(kit.FooterProps{}, lyText("Footer", t.ColorTextSecondary))
	if !f.UseSider {
		return kit.Layout(f.Props, header, content, footer)
	}
	sider := kit.Sider(f.Sider, kit.Padding(kit.EdgeInsetsAll(12), lyText("Sider", theme.Hex("#ffffff"))))
	if f.Sider.CollapsedWidth == 0 {
		// 零宽 trigger 需要浮在内容之上：用透明 Content 承载，避免内层 Layout
		// 的 body 底色盖住 Sider 外的浮动 trigger（官方 z-index 等价）。
		body := kit.Padding(kit.EdgeInsets{Left: 40}, kit.ColumnSpacing(12, header, content, footer))
		return kit.Layout(f.Props, sider, kit.Content(kit.ContentProps{}, body))
	}
	inner := kit.Layout(kit.LayoutProps{}, header, content, footer)
	return kit.Layout(f.Props, sider, inner)
}

func lyRow(demo string) kit.Widget {
	return lyCol(demo)
}

func lyCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range lyFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, lyDemo(f)))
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
	specPath := filepath.Join("examples", "kit", "layout", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/layout/testdata/spec_golden/layout_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/layout/testdata/spec_golden/layout_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunLayout(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(lyPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-layout", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit layout — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, lyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "layout: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ly-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "layout: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-layout", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunLayout(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-layout-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit layout — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, lyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "layout fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "layout fp: run:", err)
		os.Exit(1)
	}
}
