//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Image 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// src 走 SrcBuf 内存缓冲（程序生成图案——禁图资产纪律，无外源 URL 无文件）；
// preview 全家桶挂账 F4（Modal/浮层）；fallback/placeholder/尺寸面入窗。
//
//	go run ./examples/kit/image [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	imageBasic       = "基本用法"
	imageFallback    = "容错处理"
	imagePlaceholder = "渐进加载"
	imageCustom      = "自定义尺寸"
	imagePreview     = "预览"
)

// gradientBuf 程序生成一张横向渐变缓冲（禁图资产：运行时构造非文件）。
func gradientBuf(w, h int, r1, g1, b1, r2, g2, b2 float64) *render.ImageBuf {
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
			data[off] = byte((r1 + (r2-r1)*t) * 255)
			data[off+1] = byte((g1 + (g2-g1)*t) * 255)
			data[off+2] = byte((b1 + (b2-b1)*t) * 255)
			data[off+3] = 255
		}
	}
	return buf
}

func grayBuf(w, h int) *render.ImageBuf {
	buf, err := render.NewImageBuf(w, h, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	data := buf.Data()
	stride := buf.Stride()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := y*stride + x*4
			data[off], data[off+1], data[off+2], data[off+3] = 240, 240, 240, 255
		}
	}
	return buf
}

var imgPreviewOpen bool

type imageFixture struct {
	ID    string
	Demo  string
	Props kit.ImageProps
}

func imageFixtures() []imageFixture {
	rad8 := 8.0
	fx := []imageFixture{
		{Demo: imageBasic, Props: kit.ImageProps{
			SrcBuf: gradientBuf(200, 135, 0.4, 0.6, 1, 0.1, 0.3, 0.7), Alt: "basic"}},
		{Demo: imageFallback, Props: kit.ImageProps{
			FallbackBuf: grayBuf(200, 135), Alt: "fallback"}},
		{Demo: imagePlaceholder, Props: kit.ImageProps{
			SrcBuf:      gradientBuf(200, 135, 0.9, 0.9, 0.9, 0.7, 0.7, 0.7),
			Alt:         "placeholder",
			Placeholder: kit.Text("加载中", kit.TextSize(14))}},
		{Demo: imagePlaceholder, Props: kit.ImageProps{
			Width: 200, Height: 200, Alt: "ink-loading",
			PlaceholderProgress: &kit.ImageProgressConfig{}}},
		{Demo: imagePlaceholder, Props: kit.ImageProps{
			Width: 200, Height: 200, Alt: "ink-text",
			PlaceholderProgress: &kit.ImageProgressConfig{Text: "loading..."}}},
		{Demo: imagePlaceholder, Props: kit.ImageProps{
			Width: 200, Height: 200, Alt: "ink-50",
			PlaceholderProgress: &kit.ImageProgressConfig{Percent: 50, PercentSet: true}}},
		{Demo: imagePlaceholder, Props: kit.ImageProps{
			Width: 200, Height: 200, Alt: "ink-75",
			PlaceholderProgress: &kit.ImageProgressConfig{Percent: 75, PercentSet: true, Text: "Generating 75%"}}},
		{Demo: imageCustom, Props: kit.ImageProps{
			SrcBuf: gradientBuf(120, 90, 1, 0.8, 0.2, 1, 0.3, 0.1),
			Width:  100, Height: 75, Alt: "custom"}},
		{Demo: imageCustom, Props: kit.ImageProps{
			SrcBuf: gradientBuf(120, 90, 0.2, 0.8, 0.4, 0.1, 0.5, 0.8),
			Styles: kit.ImageStyles{Radius: &rad8}, Alt: "radius"}},
		// 预览：单图点击打开浮层（mask+缩放/旋转/关闭工具栏）。
		{Demo: imagePreview, Props: kit.ImageProps{
			SrcBuf:  gradientBuf(200, 135, 0.4, 0.6, 1, 0.1, 0.3, 0.7),
			Alt:     "preview",
			Preview: true,
			PreviewCfg: kit.ImagePreviewConfig{
				ScaleStep: 0.5, MinScale: 1, MaxScale: 5,
				OnOpenChange: func(open bool) { imgPreviewOpen = open },
			}}},
		// PreviewGroup：三图前后切换 + 计数。
		{Demo: imagePreview, Props: kit.ImageProps{
			SrcBuf:       gradientBuf(200, 135, 0.4, 0.6, 1, 0.1, 0.3, 0.7),
			Alt:          "group",
			Preview:      true,
			PreviewItems: []*render.ImageBuf{
				gradientBuf(200, 135, 1, 0.8, 0.2, 1, 0.3, 0.1),
				gradientBuf(200, 135, 0.2, 0.8, 0.4, 0.1, 0.5, 0.8),
				gradientBuf(200, 135, 0.6, 0.2, 0.9, 0.2, 0.1, 0.6),
			},
			PreviewCfg: kit.ImagePreviewConfig{ScaleStep: 0.5, MinScale: 1, MaxScale: 5,
				OnOpenChange: func(open bool) { imgPreviewOpen = open }}}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("img#%d", i)
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	out["img.preview.open"] = imgPreviewOpen
	for i, f := range imageFixtures() {
		r := kit.ResolveImage(tokens, f.Props)
		out[fmt.Sprintf("img#%d.w", i)] = r.W
		out[fmt.Sprintf("img#%d.h", i)] = r.H
		out[fmt.Sprintf("img#%d.radius", i)] = r.Radius
		out[fmt.Sprintf("img#%d.has_image", i)] = r.HasImage
		out[fmt.Sprintf("img#%d.alt", i)] = f.Props.Alt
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

type imagePage struct{}

func (imagePage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，Image preview 浮层出流到这里。
	return kit.Stack(doc.Page(imagePageMeta()), kit.PopupHost{})
}

func imagePageMeta() doc.Meta {
	return doc.Meta{
		ID: "image", Title: "Image 图片",
		What: []string{
			"图片容器（对齐 antd Image 6.5.1 基础面：src 缓冲/fallback 回退链/placeholder 垫层/显式尺寸/alt）",
			"src 走 SrcBuf 内存缓冲（程序生成图案演示——禁图资产纪律，外源 URL 挂账）",
			"error→fallback 回退链（onError 语义）；placeholder 垫在图下层",
			"已实现：preview 浮层/PreviewGroup（F4 PopupHost 全窗出流）、渐进加载水彩墨水占位（inkFlow1/2/3 + 进度轨流光，reduced-motion 冻结）；未实现：外源 URL（图像通道）",
		},
		Demos: []doc.Demo{
			{Title: imageBasic, Note: "官方 basic：200 宽渐变缓冲。", Build: func(ctx kit.BuildContext) kit.Widget { return imageCol(imageBasic) }},
			{Title: imageFallback, Note: "官方 fallback：error→fallback 缓冲。", Build: func(ctx kit.BuildContext) kit.Widget { return imageCol(imageFallback) }},
			{Title: imagePlaceholder, Note: "官方 placeholder：垫层直出 + 水彩墨水加载（ink 全屏/自定义文案/50%/75% 进度）。", Build: func(ctx kit.BuildContext) kit.Widget { return imageCol(imagePlaceholder) }},
			{Title: imageCustom, Note: "官方基础：显式尺寸/圆角。", Build: func(ctx kit.BuildContext) kit.Widget { return imageCol(imageCustom) }},
			{Title: imagePreview, Note: "官方 preview/PreviewGroup：点击浮层预览（mask+缩放/旋转/关闭工具栏+多图前后切换/计数）。", Build: func(ctx kit.BuildContext) kit.Widget { return imageCol(imagePreview) }},
		},
		API: imageAPITable(),
	}
}

func imageCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range imageFixtures() {
		if f.Demo != demo {
			continue
		}
		r := kit.ResolveImage(uitest.ThemeTokens("default"), f.Props)
		w, h := r.W, r.H
		if w <= 0 {
			w, h = 200, 135
		}
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(w, h, kit.Image(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "image", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/image/testdata/spec_golden/image_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/image/testdata/spec_golden/image_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunImage(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(imagePage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-image", Theme: uitest.ThemeTokens(*themeName)}
	if *auditReal {
		// 动效窗审计：水彩墨水/流光相位会扰动帧断言，审计车道 reduced-motion 冻结。
		cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit image — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, imagePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "image: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-img-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "image: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-image", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunImage(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-image-fp", Theme: uitest.ThemeTokens(themeName)}
	cfg.Motion = kit.MotionConfig{Enabled: true, ReducedMotion: true} // 指纹车道冻结墨水相位
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit image — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, imagePage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "image fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "image fp: run:", err)
		os.Exit(1)
	}
}
