//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Watermark 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// portal/inherit 传导(DIFF-001)/onRemove DOM 观察(DIFF-002)/zIndex 叠序(DIFF-003) 挂账。
//
//	go run ./examples/kit/watermark [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	"github.com/energye/gpui/render"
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
	wmBasic  = "基本"
	wmMulti  = "多行水印"
	wmImage  = "图片水印"
	wmCustom = "自定义配置"
	wmZIndex = "zIndex 负值"
)

// wmGradientBuf builds an in-memory image (禁图资产纪律：程序生成，无外源 URL).
func wmGradientBuf(w, h int) *render.ImageBuf {
	buf, err := render.NewImageBuf(w, h, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	data := buf.Data()
	stride := buf.Stride()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w-1)
			off := y*stride + x*4
			data[off] = byte((0.2 + 0.7*t) * 255)
			data[off+1] = byte((0.5 - 0.3*t) * 255)
			data[off+2] = byte((0.9 - 0.4*t) * 255)
			data[off+3] = 255
		}
	}
	return buf
}

// wmPanel is the covered content area (白名单容器：中性段底+边框).
func wmPanel(seed theme.Tokens, h float64) kit.Widget {
	return kit.DecoratedBox(kit.PrimDecorSpec{
		Bg: seed.ColorFillAlter, Border: seed.ColorBorderSecondary, BorderWidth: 1,
	}, kit.SizedBox(400, h, nil))
}

type wmFixture struct {
	ID    string
	Demo  string
	Props kit.WatermarkProps
}

func wmFixtures(seed theme.Tokens) []wmFixture {
	def := kit.DefaultWatermarkProps()

	f0 := def
	f0.TrackID = "wm#0"
	f0.Content = "Ant Design"
	f0.Child = wmPanel(seed, 200)
	f0.ChildW, f0.ChildH = 400, 200

	f1 := def
	f1.TrackID = "wm#1"
	f1.ContentLines = []kit.WatermarkText{
		{Text: "Ant Design"},
		{Text: "Happy Working", Font: kit.WatermarkFont{FontSize: 12}},
	}
	f1.Child = wmPanel(seed, 200)
	f1.ChildW, f1.ChildH = 400, 200

	f2 := def
	f2.TrackID = "wm#2"
	f2.Image = wmGradientBuf(130, 30)
	f2.Width, f2.Height = 130, 30
	f2.Child = wmPanel(seed, 160)
	f2.ChildW, f2.ChildH = 400, 160

	// 自定义配置：字色/字号/粗细/对齐 + 旋转/间距/偏移全显式（含零值安全场景）。
	mark := theme.RGBA(0.85, 0.1, 0.1, 0.5)
	f3 := def
	f3.TrackID = "wm#3"
	f3.Content = "Custom Mark"
	f3.Font = kit.WatermarkFont{Color: &mark, FontSize: 20, FontWeight: "bold", TextAlign: "left"}
	f3.Rotate, f3.RotateSet = -45, true
	f3.Gap, f3.GapSet = [2]float64{80, 80}, true
	f3.Offset, f3.OffsetSet = [2]float64{30, 20}, true
	f3.Child = wmPanel(seed, 200)
	f3.ChildW, f3.ChildH = 400, 200

	// zIndex 负值：印层沉到不透明内容块之下（官方 z-index<0 的桌面等价）。
	f4 := def
	f4.TrackID = "wm#4"
	f4.Content = "Under Mark"
	f4.ZIndex, f4.ZIndexSet = -1, true
	f4.Child = wmPanel(seed, 160)
	f4.ChildW, f4.ChildH = 400, 160

	return []wmFixture{
		{ID: "wm#0", Demo: wmBasic, Props: f0},
		{ID: "wm#1", Demo: wmMulti, Props: f1},
		{ID: "wm#2", Demo: wmImage, Props: f2},
		{ID: "wm#3", Demo: wmCustom, Props: f3},
		{ID: "wm#4", Demo: wmZIndex, Props: f4},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range wmFixtures(tokens) {
		id := fmt.Sprintf("wm#%d.", i)
		inst := kit.BuildWatermark(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		w, h := inst.MarkSize()
		tw, th := inst.TileSize()
		gx, gy := inst.Gap()
		ox, oy := inst.Offset()
		out[id+"marks"] = inst.MarkCount()
		out[id+"mark_w"] = w
		out[id+"mark_h"] = h
		out[id+"tile_w"] = tw
		out[id+"tile_h"] = th
		out[id+"rotate"] = inst.Rotate()
		out[id+"gap_x"] = gx
		out[id+"gap_y"] = gy
		out[id+"off_x"] = ox
		out[id+"off_y"] = oy
		out[id+"lines"] = inst.LineCount()
		out[id+"has_image"] = inst.HasImage()
		out[id+"zindex"] = inst.ZIndex()
		out[id+"mark_below"] = inst.MarkBelow()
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

type wmPage struct{}

func (wmPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(wmPageMeta(ctx)) }

func wmPageMeta(ctx kit.BuildContext) doc.Meta {
	return doc.Meta{
		ID: "watermark", Title: "Watermark 水印",
		What: []string{
			"水印装饰层（对齐 antd Watermark 6.5.1：单行/多行/图片印，rotate/-22、gap 100/100、offset=gap/2）",
			"印平铺数学官方 useClips verbatim（旋转包围盒 + 一页三枚交错 + backgroundSize 向下取整）",
			"印层叠在内容之上但不吃命中（HitTransparent，等价 pointer-events:none）；每行按 textAlign 锚在印中线",
			"zIndex：负值印层沉到内容之下（官方 z-index<0 的桌面等价；正/零保持内容之上）",
			"未实现：portal/inherit 传导(DIFF-001)/onRemove DOM 观察(DIFF-002 平台机制)",
		},
		Demos: []doc.Demo{
			{Title: wmBasic, Note: "官方 basic：单行 content「Ant Design」。", Build: func(ctx kit.BuildContext) kit.Widget { return wmRow(ctx, wmBasic) }},
			{Title: wmMulti, Note: "官方 multi-line：两行 + per-line font。", Build: func(ctx kit.BuildContext) kit.Widget { return wmRow(ctx, wmMulti) }},
			{Title: wmImage, Note: "官方 image：图片印 130×30（内存缓冲等价）。", Build: func(ctx kit.BuildContext) kit.Widget { return wmRow(ctx, wmImage) }},
			{Title: wmCustom, Note: "官方 custom：字色/字号/粗细/对齐 + rotate/gap/offset。", Build: func(ctx kit.BuildContext) kit.Widget { return wmRow(ctx, wmCustom) }},
			{Title: wmZIndex, Note: "zIndex=-1：印层沉到不透明内容块之下（不可见）。", Build: func(ctx kit.BuildContext) kit.Widget { return wmRow(ctx, wmZIndex) }},
		},
		API: watermarkAPITable(),
	}
}

func wmRow(ctx kit.BuildContext, demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range wmFixtures(ctx.Theme()) {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Watermark(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "watermark", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/watermark/testdata/spec_golden/watermark_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/watermark/testdata/spec_golden/watermark_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunWatermark(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(wmPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-watermark", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit watermark — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, wmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "watermark: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-wm-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "watermark: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F5-watermark", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunWatermark(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-watermark-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit watermark — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, wmPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "watermark fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "watermark fp: run:", err)
		os.Exit(1)
	}
}
