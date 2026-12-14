//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Anchor 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// classNames/styles/getContainer(DIFF-003) 挂账；滚动联动/affix/replace/target 已接。
//
//	go run ./examples/kit/anchor [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	anBasic  = "基本"
	anHoriz  = "横向 Anchor"
	anScroll = "滚动联动"
)

var (
	anClickHref   string
	anChangeHref  string
	anChangeCount int
)

func anItems() []kit.AnchorItem {
	return []kit.AnchorItem{
		{Key: "1", Href: "#part-1", Title: "Part 1"},
		{Key: "2", Href: "#part-2", Title: "Part 2"},
		{Key: "3", Href: "#part-3", Title: "Part 3"},
	}
}

type anFixture struct {
	ID    string
	Demo  string
	Props kit.AnchorProps
}

func anFixtures() []anFixture {
	def := kit.DefaultAnchorProps()

	f0 := def
	f0.TrackID = "an#0"
	f0.Items = anItems()
	f0.OnClick = func(href string) { anClickHref = href }
	f0.OnChange = func(href string) { anChangeCount++; anChangeHref = href }

	f1 := def
	f1.TrackID = "an#1"
	f1.Direction = "horizontal"
	f1.AffixSet = true
	f1.Affix = false
	f1.Items = anItems()
	f1.OnClick = func(href string) { anClickHref = href }
	f1.OnChange = func(href string) { anChangeCount++; anChangeHref = href }

	f2 := def
	f2.TrackID = "an#2"
	f2.AffixSet = true
	f2.Affix = true
	f2.Width = 680
	f2.Items = anItems()
	f2.OnChange = func(href string) { anChangeCount++; anChangeHref = href }

	return []anFixture{
		{ID: "an#0", Demo: anBasic, Props: f0},
		{ID: "an#1", Demo: anHoriz, Props: f1},
		{ID: "an#2", Demo: anScroll, Props: f2},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	r := kit.ResolveAnchor(tokens)
	for i, f := range anFixtures() {
		id := fmt.Sprintf("an#%d.", i)
		inst := kit.BuildAnchor(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		out[id+"links"] = float64(inst.LinkCount())
		out[id+"active"] = inst.ActiveLink()
		out[id+"direction"] = f.Props.Direction
		out[id+"row_h"] = r.LinkPadBlock*2 + r.FontSize*tokens.LineHeight
		out[id+"pad_block"] = r.LinkPadBlock
		out[id+"pad_inline"] = r.LinkPadInline
		out[id+"line_w"] = r.LineWidth
		out[id+"line_color"] = r.LineColor
		out[id+"secondary_pad"] = r.SecondaryPadBlock
		out[id+"title_margin"] = r.TitleMarginBlock
	}
	out["an.clicked_second"] = anClickHref == "#part-2"
	out["an.changed_second"] = anChangeHref == "#part-2"
	out["an.change_count"] = float64(anChangeCount)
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

type anPage struct{}

func (anPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(anPageMeta()) }

func anPageMeta() doc.Meta {
	return doc.Meta{
		ID: "anchor", Title: "Anchor 锚点",
		What: []string{
			"锚点导航（对齐 antd Anchor 6.5.1：链接列表 + 当前高亮 + 点击 + 水平/垂直）",
			"官方几何：容器左线 lineWidthBold=2（colorSplit）、链接内距 4/16、行高 30（compact 28）、标题 14/22（12/20）、嵌套链接上下内距 paddingXXS/2=2、组标题下边距 fontSize/14×3=3；竖直 ink 2px 主色 / 水平底线 1px",
			"初始无高亮（官方行为），点击链接触发 onClick/onChange；滚动联动高亮挂账",
			"已实现滚动联动高亮（窗口滚动监听 + TrackedRect 目标；点击滚动到目标）、affix 吸顶、replace/target typed 导航回调；未实现：classNames/styles/getContainer(DIFF-003)/嵌套缩进精确值(DIFF-004)",
		},
		Demos: []doc.Demo{
			{Title: anBasic, Note: "官方 basic：3 个锚点链接（竖直）。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anBasic) }},
			{Title: anHoriz, Note: "官方 horizontal：横向锚点。", Build: func(ctx kit.BuildContext) kit.Widget { return anRow(anHoriz) }},
			{Title: anScroll, Note: "滚动联动：点击锚点滚动到目标区块，滚动时高亮跟随。", Build: func(ctx kit.BuildContext) kit.Widget { return anScrollCard() }},
		},
		API: anchorAPITable(),
	}
}

func anScrollCard() kit.Widget {
	anchor := kit.TrackedRect("an#2", kit.Anchor(anFixtures()[2].Props))
	sections := []kit.Widget{}
	t := theme.DefaultTokens()
	for i := 1; i <= 3; i++ {
		sections = append(sections, kit.TrackedRect(fmt.Sprintf("part-%d", i),
			kit.SizedBox(680, 220, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorFillAlter, Radius: 8},
				kit.Padding(kit.EdgeInsetsAll(16), kit.Text(fmt.Sprintf("Part %d section", i), kit.TextSize(16)))))))
	}
	return kit.ColumnSpacing(16, append([]kit.Widget{anchor}, sections...)...)
}

func anRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range anFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Anchor(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "anchor", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/anchor/testdata/spec_golden/anchor_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/anchor/testdata/spec_golden/anchor_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAnchor(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(anPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-anchor", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit anchor — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, anPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "anchor: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-an-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "anchor: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-anchor", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAnchor(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-anchor-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit anchor — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, anPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "anchor fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "anchor fp: run:", err)
		os.Exit(1)
	}
}
