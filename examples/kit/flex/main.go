//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Flex 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// component 自定义元素(DIFF-001)/inline(DIFF-002) 挂账。
//
//	go run ./examples/kit/flex [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	fxBasic = "基本布局"
	fxAlign = "对齐方式"
	fxGap   = "设置间隙"
	fxWrap  = "自动换行"
)

// fxBox builds one colored 54-high block (25% width approximated as fixed).
func fxBox(w float64, c theme.Color) kit.Widget {
	return kit.SizedBox(w, 54, kit.DecoratedBox(kit.PrimDecorSpec{Bg: c, Radius: 4}, nil))
}

func fxDemo(props kit.FlexProps, boxW float64, n int, t theme.Tokens) kit.Widget {
	var kids []kit.Widget
	for i := 0; i < n; i++ {
		c := t.ColorPrimary
		if i%2 == 1 {
			c = t.ColorPrimaryHover
		}
		kids = append(kids, fxBox(boxW, c))
	}
	return kit.Flex(props, kids...)
}

type fxFixture struct {
	ID    string
	Demo  string
	Props kit.FlexProps
	BoxW  float64
	N     int
}

func fxFixtures() []fxFixture {
	def := kit.DefaultFlexProps()

	f0 := def
	f0.TrackID = "fx#0"

	f1 := def
	f1.TrackID = "fx#1"
	f1.Justify = kit.FlexJustifyCenter
	f1.JustifySet = true
	f1.Align = kit.FlexAlignCenter
	f1.AlignSet = true

	f2 := def
	f2.TrackID = "fx#2"
	f2.Gap = kit.FlexGapSmall

	f3 := def
	f3.TrackID = "fx#3"
	f3.Wrap = true
	f3.Width = 720

	return []fxFixture{
		{ID: "fx#0", Demo: fxBasic, Props: f0, BoxW: 288, N: 4},
		{ID: "fx#1", Demo: fxAlign, Props: f1, BoxW: 120, N: 3},
		{ID: "fx#2", Demo: fxGap, Props: f2, BoxW: 100, N: 4},
		{ID: "fx#3", Demo: fxWrap, Props: f3, BoxW: 160, N: 6},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range fxFixtures() {
		id := fmt.Sprintf("fx#%d.", i)
		out[id+"vertical"] = kit.FlexIsVertical(f.Props)
		out[id+"wrap"] = f.Props.Wrap
		out[id+"justify"] = int(f.Props.Justify)
		out[id+"align"] = int(f.Props.Align)
		out[id+"gap"] = kit.ResolveFlexGap(f.Props, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
		out[id+"box_w"] = f.BoxW
	}
	out["fx.gap_small"] = kit.ResolveFlexGap(kit.FlexProps{Gap: kit.FlexGapSmall}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
	out["fx.gap_medium"] = kit.ResolveFlexGap(kit.FlexProps{Gap: kit.FlexGapMedium}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
	out["fx.gap_large"] = kit.ResolveFlexGap(kit.FlexProps{Gap: kit.FlexGapLarge}, tokens.PaddingXS, tokens.Padding, tokens.PaddingLG)
	// 自动换行：720 宽 + 160 盒 + 16 间距 → 每行 4 个。
	wrapW, boxW, gapW := 720.0, 160.0, 16.0
	out["fx.wrap_cols"] = float64(int((wrapW + gapW) / (boxW + gapW)))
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

type fxPage struct{}

func (fxPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(fxPageMeta()) }

func fxPageMeta() doc.Meta {
	return doc.Meta{
		ID: "flex", Title: "Flex 弹性布局",
		What: []string{
			"弹性布局（对齐 antd Flex 6.5.1：主轴分布 justify + 交叉轴对齐 align + 换行 wrap + 间隙 gap）",
			"gap 官方 token（small=paddingXS=8、medium=padding=16、large=paddingLG=24）；justify/wrap 由引擎 ui/rendering/flex.go 提供",
			"实例模式：纯布局容器，children 走 FlexBox（justify center/end/space-between/around/evenly + wrap 多行）",
			"未实现：component 自定义元素类型(DIFF-001)/inline(DIFF-002)",
		},
		Demos: []doc.Demo{
			{Title: fxBasic, Note: "官方 basic：四个 25% 宽等高块。", Build: func(ctx kit.BuildContext) kit.Widget { return fxRow(fxBasic, ctx) }},
			{Title: fxAlign, Note: "官方 align：居中 + 交叉轴居中。", Build: func(ctx kit.BuildContext) kit.Widget { return fxRow(fxAlign, ctx) }},
			{Title: fxGap, Note: "官方 gap：small 间隙（8）。", Build: func(ctx kit.BuildContext) kit.Widget { return fxRow(fxGap, ctx) }},
			{Title: fxWrap, Note: "官方 wrap：720 宽内每行 4 块自动换行。", Build: func(ctx kit.BuildContext) kit.Widget { return fxRow(fxWrap, ctx) }},
		},
		API: flexAPITable(),
	}
}

func fxRow(demo string, ctx kit.BuildContext) kit.Widget {
	var items []kit.Widget
	t := ctx.Theme()
	for _, f := range fxFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, fxDemo(f.Props, f.BoxW, f.N, t)))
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
	specPath := filepath.Join("examples", "kit", "flex", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/flex/testdata/spec_golden/flex_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/flex/testdata/spec_golden/flex_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunFlex(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(fxPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-flex", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit flex — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, fxPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "flex: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-fx-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "flex: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-flex", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunFlex(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-flex-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit flex — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, fxPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "flex fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "flex fp: run:", err)
		os.Exit(1)
	}
}
