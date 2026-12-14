//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Space 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// classNames/styles(DIFF-001) 挂账；Space.Compact 方向/size/block 已接，Space.Addon 平台声明。
//
//	go run ./examples/kit/space [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	spBasic    = "基本用法"
	spSize     = "间距大小"
	spVertical = "垂直间距"
	spSep      = "分隔符"
)

func spItems(t theme.Tokens) []kit.Widget {
	return []kit.Widget{
		kit.SizedBox(60, 40, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimary, Radius: 4}, nil)),
		kit.SizedBox(60, 40, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimaryHover, Radius: 4}, nil)),
		kit.SizedBox(60, 40, kit.DecoratedBox(kit.PrimDecorSpec{Bg: t.ColorPrimaryBorder, Radius: 4}, nil)),
	}
}

type spFixture struct {
	ID    string
	Demo  string
	Props kit.SpaceProps
}

func spFixtures() []spFixture {
	def := kit.DefaultSpaceProps()

	f0 := def
	f0.TrackID = "sp#0"

	f1 := def
	f1.TrackID = "sp#1"
	f1.Size = kit.SpaceSizeLarge

	f2 := def
	f2.TrackID = "sp#2"
	f2.Orientation = "vertical"
	f2.Size = kit.SpaceSizeMiddle

	f3 := def
	f3.TrackID = "sp#3"
	f3.Separator = kit.Text("|", kit.TextColor(theme.DefaultTokens().ColorTextTertiary))

	return []spFixture{
		{ID: "sp#0", Demo: spBasic, Props: f0},
		{ID: "sp#1", Demo: spSize, Props: f1},
		{ID: "sp#2", Demo: spVertical, Props: f2},
		{ID: "sp#3", Demo: spSep, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range spFixtures() {
		id := fmt.Sprintf("sp#%d.", i)
		out[id+"vertical"] = kit.SpaceIsVertical(f.Props)
		out[id+"gap"] = kit.ResolveSpaceGap(f.Props, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
		out[id+"has_separator"] = f.Props.Separator != nil
		out[id+"count"] = 3.0
	}
	out["sp.gap_small"] = kit.ResolveSpaceGap(kit.SpaceProps{Size: kit.SpaceSizeSmall}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
	out["sp.gap_middle"] = kit.ResolveSpaceGap(kit.SpaceProps{Size: kit.SpaceSizeMiddle}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
	out["sp.gap_large"] = kit.ResolveSpaceGap(kit.SpaceProps{Size: kit.SpaceSizeLarge}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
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

type spPage struct{}

func (spPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(spPageMeta()) }

func spPageMeta() doc.Meta {
	return doc.Meta{
		ID: "space", Title: "Space 间距",
		What: []string{
			"间距容器（对齐 antd Space 6.5.1：预设 gap + 分隔符 + 垂直/换行/对齐）",
			"几何官方 token（small=paddingXS=8、middle=padding=16、large=paddingLG=24）；布局复用引擎 Flex",
			"实例模式：children 之间插入分隔符，走 Flex 布局（gap/vertical/wrap/align/block 透传）",
			"已实现：Space.Compact direction/orientation/size/vertical/block；未实现：classNames/styles(DIFF-001)",
		},
		Demos: []doc.Demo{
			{Title: spBasic, Note: "官方 base：默认 small 间距（8）三块。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spBasic, ctx) }},
			{Title: spSize, Note: "官方 size：large 间距（24）。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spSize, ctx) }},
			{Title: spVertical, Note: "官方 vertical：垂直排列，middle 间距（16）。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spVertical, ctx) }},
			{Title: spSep, Note: "官方 separator：竖线分隔符。", Build: func(ctx kit.BuildContext) kit.Widget { return spRow(spSep, ctx) }},
		},
		API: spaceAPITable(),
	}
}

func spRow(demo string, ctx kit.BuildContext) kit.Widget {
	var items []kit.Widget
	t := ctx.Theme()
	for _, f := range spFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Space(f.Props, spItems(t)...)))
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
	specPath := filepath.Join("examples", "kit", "space", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/space/testdata/spec_golden/space_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/space/testdata/spec_golden/space_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSpace(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(spPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-space", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit space — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, spPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "space: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sp-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "space: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-space", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSpace(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-space-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit space — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, spPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "space fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "space fp: run:", err)
		os.Exit(1)
	}
}
