//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Skeleton 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// Avatar/Paragraph/Button/Input/Image/Image 子组件面（DIFF-003）/
// children 混合（DIFF-004）挂账；active 脉冲动效 ticker 面（DIFF-005）。
//
//	go run ./examples/kit/skeleton [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	skelBasic   = "基本"
	skelCombo   = "组合"
	skelRound   = "圆角"
	skelActive  = "脉冲"
	skelElement = "子组件"
)

type skelFixture struct {
	ID    string
	Demo  string
	Props kit.SkeletonProps
}

func skelFixtures() []skelFixture {
	fx := []skelFixture{
		{Demo: skelBasic, Props: kit.DefaultSkeletonProps()},
		{Demo: skelCombo, Props: kit.SkeletonProps{Avatar: true, Title: true, Paragraph: true}},
		{Demo: skelCombo, Props: kit.SkeletonProps{Avatar: true, Paragraph: true, ParagraphSet: true, TitleSet: true}},
		{Demo: skelCombo, Props: kit.SkeletonProps{Avatar: true, ParagraphSet: true, TitleSet: true, Paragraph: false}},
		{Demo: skelRound, Props: kit.SkeletonProps{Round: true}},
		{Demo: skelActive, Props: kit.SkeletonProps{Active: true, Avatar: true, Title: true, Paragraph: true}},
		{Demo: skelElement, Props: kit.SkeletonProps{ParagraphWidths: []string{"100%", "120px", "61%"}}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("skel#%d", i)
	}
	return fx
}

func skelFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range skelFixtures() {
		r := kit.ResolveSkeleton(tokens, f.Props)
		out[fmt.Sprintf("skel#%d.title_height", i)] = r.TitleHeight
		out[fmt.Sprintf("skel#%d.block_radius", i)] = r.BlockRadius
		out[fmt.Sprintf("skel#%d.para_rows", i)] = float64(r.ParaRows)
		out[fmt.Sprintf("skel#%d.title_width_pct", i)] = r.TitleWidthPct
		out[fmt.Sprintf("skel#%d.para_last_pct", i)] = r.ParaLastPct
		out[fmt.Sprintf("skel#%d.has_avatar", i)] = r.HasAvatar
		out[fmt.Sprintf("skel#%d.gradient_from", i)] = r.GradientFrom
		out[fmt.Sprintf("skel#%d.para_widths", i)] = strings.Join(r.ParaWidths, ",")
	}
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return skelFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return skelFacts(c.tokens) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type skeletonPage struct{}

func (skeletonPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(skeletonPageMeta()) }

func skelCol(demo string) kit.Widget {
	if demo == skelElement {
		return kit.RowSpacing(16,
			kit.TrackedRect("skel-el-avatar", kit.SkeletonAvatar(kit.SkeletonElementProps{})),
			kit.TrackedRect("skel-el-button", kit.SkeletonButton(kit.SkeletonElementProps{})),
			kit.TrackedRect("skel-el-input", kit.SkeletonInput(kit.SkeletonElementProps{})),
			kit.TrackedRect("skel-el-image", kit.SkeletonImage(kit.SkeletonElementProps{})),
			kit.TrackedRect("skel-el-node", kit.SkeletonNode(kit.SkeletonElementProps{Child: kit.Text("N", kit.TextSize(20))})),
			kit.TrackedRect("skel-el-generic", kit.SkeletonElement(kit.SkeletonElementProps{Width: 40})),
			kit.TrackedRect("skel-el-para", kit.SizedBox(220, 0, kit.Skeleton(kit.SkeletonProps{ParagraphWidths: []string{"100%", "120px", "61%"}}))),
		)
	}
	var items []kit.Widget
	for _, f := range skelFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(220, 140, kit.Skeleton(f.Props))))
	}
	return kit.RowSpacing(16, items...)
}

func skeletonPageMeta() doc.Meta {
	return doc.Meta{
		ID: "skeleton", Title: "Skeleton 骨架屏",
		What: []string{
			"骨架屏（对齐 antd Skeleton 6.5.1：title+paragraph/avatar/round 组合）",
			"gradientFrom=colorFillContent gradientTo=colorFill；titleHeight=controlHeight/2=16",
			"官方 defaults：avatar+para title 50% / para only 38% / 末行 61%；rows 2/3",
			"子组件：Avatar/Button/Input/Image/Node/Element（尺寸/形状/block）；paragraph.width 支持数组；RTL 镜像",
		},
		Demos: []doc.Demo{
			{Title: skelBasic, Note: "官方 basic：title+paragraph 38%。", Build: func(ctx kit.BuildContext) kit.Widget { return skelCol(skelBasic) }},
			{Title: skelCombo, Note: "官方 complex：avatar 组合三态。", Build: func(ctx kit.BuildContext) kit.Widget { return skelCol(skelCombo) }},
			{Title: skelRound, Note: "官方 round：圆角。", Build: func(ctx kit.BuildContext) kit.Widget { return skelCol(skelRound) }},
			{Title: skelActive, Note: "官方 active：400% 背景 1.4s 脉冲（指纹车道 reduced-motion 冻结）。", Build: func(ctx kit.BuildContext) kit.Widget { return skelCol(skelActive) }},
			{Title: skelElement, Note: "官方 element：Avatar/Button/Input/Image/Node 子组件 + paragraph.width 数组。", Build: func(ctx kit.BuildContext) kit.Widget { return skelCol(skelElement) }},
		},
		API: skeletonAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "skeleton", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/skeleton/testdata/spec_golden/skeleton_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/skeleton/testdata/spec_golden/skeleton_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSkeleton(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(skeletonPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-skeleton", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit skeleton — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, skeletonPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "skeleton: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-skel-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "skeleton: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-skeleton", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSkeleton(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-skel-fp", Theme: uitest.ThemeTokens(themeName),
		Motion: kit.MotionConfig{Enabled: true, ReducedMotion: true}} // 动效窗：指纹车道 reduced-motion 冻结
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit skeleton — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, skeletonPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "skeleton fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "skeleton fp: run:", err)
		os.Exit(1)
	}
}
