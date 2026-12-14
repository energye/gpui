//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// BorderBeam 示例窗：doc 标准窗 + 6 官方非 debug 展示卡（hover 依赖 CSS :hover
// 指针态，无白名单件通道 → 挂 DIFF）+ 审计接线。
// 指纹车道跑 reduced-motion（光带隐藏）以得稳定基线；audit 跑动画用 G-17 逐帧差。
//
//	go run ./examples/kit/border-beam [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	bbBasic    = "基本用法"
	bbCustom   = "自定义容器"
	bbGradient = "渐变色"
	bbDuration = "动画时长"
	bbSize     = "尺寸"
	bbLineW    = "线宽"
)

var bbCtl = map[string]*kit.BorderBeamController{}

func bbProps(id string) kit.BorderBeamProps {
	p := kit.DefaultBorderBeamProps()
	p.TrackID = "bb-" + id
	c := &kit.BorderBeamController{}
	bbCtl[id] = c
	p.Controller = c
	return p
}

// bbCard builds a plain decorated container (white bg, 1px border, radius LG) with
// a title + secondary body — the child BorderBeam decorates. Whitelist pieces only.
func bbCard(ctx kit.BuildContext, title, body string, width float64, pad float64) kit.Widget {
	seed := ctx.Theme()
	return kit.DecoratedBox(kit.PrimDecorSpec{
		FixedW: width, Bg: seed.ColorBgContainer, Border: seed.ColorSplit, BorderWidth: 1, Radius: seed.RadiusLG,
	}, kit.Padding(kit.EdgeInsetsAll(pad), kit.ColumnSpacing(8,
		kit.Text(title, kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorText), kit.TextWeight(600)),
		kit.Text(body, kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorTextSecondary)),
	)))
}

func bbBeam(ctx kit.BuildContext, id, title, body string, width float64, tune func(*kit.BorderBeamProps)) kit.Widget {
	seed := ctx.Theme()
	p := bbProps(id)
	p.Child = bbCard(ctx, title, body, width, 24)
	p.Radius = seed.RadiusLG
	if tune != nil {
		tune(&p)
	}
	return kit.TrackedRect("bb-"+id, kit.BorderBeam(p))
}

type bbDemoDef struct {
	ID, Title, Note string
	Build           func(ctx kit.BuildContext) kit.Widget
}

func bbDemos() []bbDemoDef {
	return []bbDemoDef{
		{ID: "basic", Title: bbBasic, Note: "官方 basic：默认流光沿卡片边框跑圈（width 360）。", Build: func(ctx kit.BuildContext) kit.Widget {
			return bbBeam(ctx, "basic", "Workspace overview", "Review task status, deployment health, and recent automation activity in one panel.", 360, nil)
		}},
		{ID: "custom-container", Title: bbCustom, Note: "官方 custom-container：装饰自定义容器（420, #fff, 1px #f0f0f0, radius 8）。", Build: func(ctx kit.BuildContext) kit.Widget {
			return bbBeam(ctx, "custom-container", "Custom container", "Review task status, deployment health, and recent automation activity in one custom container.", 420, nil)
		}},
		{ID: "customized-color", Title: bbGradient, Note: "官方 customized-color：渐变停靠点（percent 0~100）；窗内静态展示 3 组预设。", Build: func(ctx kit.BuildContext) kit.Widget {
			presets := []struct {
				id, name, body string
				stops          []kit.BorderBeamStop
			}{
				{"gradient-ocean", "Ocean", "A calm blue-green accent for data views and cloud tooling.",
					[]kit.BorderBeamStop{{Color: "#1677ff", Percent: 0}, {Color: "#36cfc9", Percent: 52}, {Color: "#95de64", Percent: 100}}},
				{"gradient-sunset", "Sunset", "A warm highlight for upgrade prompts and featured cards.",
					[]kit.BorderBeamStop{{Color: "#ff7a45", Percent: 0}, {Color: "#ff4d4f", Percent: 49}, {Color: "#ff85c0", Percent: 100}}},
				{"gradient-aurora", "Aurora", "A vivid cool-toned beam suited for AI assistants and copilots.",
					[]kit.BorderBeamStop{{Color: "#7c3aed", Percent: 0}, {Color: "#06b6d4", Percent: 57}, {Color: "#67e8f9", Percent: 100}}},
			}
			var cards []kit.Widget
			for _, pst := range presets {
				p := pst
				cards = append(cards, bbBeam(ctx, p.id, p.name, p.body, 480, func(bp *kit.BorderBeamProps) { bp.Gradient = p.stops }))
			}
			return kit.ColumnSpacing(16, cards...)
		}},
		{ID: "duration", Title: bbDuration, Note: "官方 duration：3s / 6s / 12s 三档动画时长。", Build: func(ctx kit.BuildContext) kit.Widget {
			type d struct {
				sec float64
				id  string
				nm  string
			}
			ds := []d{{3, "duration-3", "Fast"}, {6, "duration-6", "Default"}, {12, "duration-12", "Slow"}}
			var cards []kit.Widget
			for _, x := range ds {
				v := x
				cards = append(cards, bbBeam(ctx, v.id, v.nm, fmt.Sprintf("%.0fs loop.", v.sec), 220, func(bp *kit.BorderBeamProps) { bp.Duration = v.sec }))
			}
			return kit.RowSpacing(16, cards...)
		}},
		{ID: "size", Title: bbSize, Note: "官方 size：100 / 56 / 160 三档可见段长度。", Build: func(ctx kit.BuildContext) kit.Widget {
			type s struct {
				px float64
				id string
				nm string
			}
			ss := []s{{100, "size-100", "Default"}, {56, "size-56", "Compact"}, {160, "size-160", "Extended"}}
			var cards []kit.Widget
			for _, x := range ss {
				v := x
				cards = append(cards, bbBeam(ctx, v.id, v.nm, fmt.Sprintf("%.0fpx visible segment.", v.px), 360, func(bp *kit.BorderBeamProps) { bp.Size = v.px }))
			}
			return kit.ColumnSpacing(16, cards...)
		}},
		{ID: "line-width", Title: bbLineW, Note: "官方 line-width：lineWidth=2 与容器 border 2px 对齐。", Build: func(ctx kit.BuildContext) kit.Widget {
			p := bbProps("line-width")
			seed := ctx.Theme()
			p.Child = kit.DecoratedBox(kit.PrimDecorSpec{
				FixedW: 360, Bg: seed.ColorBgContainer, Border: seed.ColorSplit, BorderWidth: 2, Radius: seed.RadiusLG,
			}, kit.Padding(kit.EdgeInsetsAll(24), kit.ColumnSpacing(8,
				kit.Text("Custom line width", kit.TextSize(seed.FontSize), kit.TextColor(seed.ColorText), kit.TextWeight(600)),
				kit.Text("Set lineWidth to match the border width of this container.", kit.TextSize(seed.FontSizeSM), kit.TextColor(seed.ColorTextSecondary)),
			)))
			p.LineWidth = 2
			p.Radius = seed.RadiusLG
			return kit.TrackedRect("bb-line-width", kit.BorderBeam(p))
		}},
	}
}

func boolToI(b bool) int {
	if b {
		return 1
	}
	return 0
}

func namespacedFacts() map[string]any {
	out := map[string]any{}
	for id, c := range bbCtl {
		out["bb."+id+".linew"] = c.LineWidth()
		out["bb."+id+".size"] = c.Size()
		out["bb."+id+".dur"] = c.Duration()
		out["bb."+id+".outset"] = c.Outset()
		out["bb."+id+".radius"] = c.Radius()
		out["bb."+id+".stops"] = c.Stops()
		out["bb."+id+".visible"] = c.Visible()
		out["bb."+id+".anim"] = c.Animating()
	}
	return out
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts() }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts() }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type bbPage struct{}

func (bbPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(bbPageMeta(ctx)) }

func bbPageMeta(ctx kit.BuildContext) doc.Meta {
	var cards []doc.Demo
	for _, d := range bbDemos() {
		dd := d
		cards = append(cards, doc.Demo{Title: dd.Title, Note: dd.Note, Build: func(ctx kit.BuildContext) kit.Widget { return dd.Build(ctx) }})
	}
	return doc.Meta{
		ID: "border-beam", Title: "BorderBeam 边框流光",
		What: []string{
			"边框流光（对齐 antd BorderBeam 6.5.1：装饰层叠加在被包裹容器边框上，渐变光带沿圆角边框环持续跑圈；pointer-events:none 不参与命中）",
			"几何/渐变官方 verbatim（duration=6/lineWidth=1px/size=100；默认 colorPrimary→colorPrimaryHover 70%→transparent；percent 0~100 映射到 0~70 可见段）",
			"reduced-motion（减弱动效）时隐藏光带（官方 prefers-reduced-motion 语义）；动效由框架 ticker 逐帧驱动",
			"未实现：hover 仅悬浮显示（依赖 CSS :hover 指针态，挂 DIFF-001）；classNames/styles（C11）；宿主圆角/边框 DOM 自动读取（gpui 无 DOM，显式 Radius；outset 支持负值外扩/px 字符串）",
		},
		Demos: cards,
		API:   borderBeamAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "border-beam", "spec.json")
	if *fpMode != "" {
		fpPath := "examples/kit/border-beam/testdata/spec_golden/border_beam_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/border-beam/testdata/spec_golden/border_beam_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunBorderBeam(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(bbPage{}, uitest.ThemeTokens(*themeName), windowW, 7000)
			}, specPath, *themeName, os.Stdout))
	}
	cfg := kit.AppConfig{Name: "kit-border-beam", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit border-beam — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, bbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "border-beam: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-bb-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "border-beam: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F6-border-beam", "ok": true, "demos": len(bbDemos()), "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunBorderBeam(mode, fpPath, themeName string) {
	// 指纹车道跑 reduced-motion：光带隐藏 → 帧稳定（动效窗基线策略）。
	cfg := kit.AppConfig{Name: "kit-border-beam-fp", Theme: uitest.ThemeTokens(themeName),
		Motion: kit.MotionConfig{Enabled: true, ReducedMotion: true}}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit border-beam — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, bbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "border-beam fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "border-beam fp: run:", err)
		os.Exit(1)
	}
}
