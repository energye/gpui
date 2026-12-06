//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Empty 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 自定义图走 SrcBuf 内存缓冲（程序生成，禁图纪律）；styles.filter/footer Button
// 组件窗边界/ConfigProvider renderEmpty（CP 面）挂账；_semantic 工具 demo 不入窗。
//
//	go run ./examples/kit/empty [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	emptyBasic      = "基本"
	emptyDesc       = "无描述"
	emptySimple     = "选择图片" // 官方 simple demo 中文标题
	emptyCustomize  = "自定义"
	emptyStyleClass = "自定义样式"
)

type emptyFixture struct {
	ID    string
	Demo  string
	Props kit.EmptyProps
}

// gradientBuf 程序生成渐变缓冲（禁图资产：运行时构造，非文件/非外源 URL）。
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

func emptyFixtures() []emptyFixture {
	h60 := 60.0
	rad8 := 8.0
	bg := theme.Hex("#f5f5f5")
	dc := theme.Hex("#1890ff")
	fm16 := 16.0
	gray := 1.0
	hue := 180.0
	fx := []emptyFixture{
		{Demo: emptyBasic, Props: kit.EmptyProps{}},
		{Demo: emptyDesc, Props: kit.EmptyProps{DescriptionSet: true}},
		{Demo: emptySimple, Props: kit.EmptyProps{Image: kit.EmptyImageSimple}},
		{Demo: emptyCustomize, Props: kit.EmptyProps{
			SrcBuf:      gradientBuf(184, 60, 0.25, 0.55, 1, 0.75, 0.25, 0.55), // 官方外源 URL → 内存 ImageBuf 等价
			Description: "Customize Description",
			Styles:      kit.EmptyStyles{ImageHeight: &h60},
			Footer:      kit.Text("Create Now"),
		}},
		{Demo: emptyStyleClass, Props: kit.EmptyProps{
			Image:       kit.EmptyImageSimple,
			Description: "No Data",
			Styles: kit.EmptyStyles{
				RootBg:           &bg,
				RootRadius:       &rad8,
				ImageGrayscale:   &gray,
				DescriptionColor: &dc,
				FooterMarginTop:  &fm16,
			},
			Footer: kit.Text("Create Now"),
		}},
		{Demo: emptyStyleClass, Props: kit.EmptyProps{
			Image:       kit.EmptyImageSimple,
			Description: "Hue Rotate",
			Styles:      kit.EmptyStyles{ImageHueRotate: &hue},
		}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("empty#%d", i)
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	lang := "zh-CN"
	for i, f := range emptyFixtures() {
		r := kit.ResolveEmpty(tokens, f.Props, lang)
		out[fmt.Sprintf("empty#%d.variant", i)] = r.Variant
		out[fmt.Sprintf("empty#%d.img_h", i)] = r.ImgH
		out[fmt.Sprintf("empty#%d.img_w", i)] = r.ImgW
		out[fmt.Sprintf("empty#%d.margin_block", i)] = r.MarginBlock
		out[fmt.Sprintf("empty#%d.margin_inline", i)] = r.MarginInline
		out[fmt.Sprintf("empty#%d.img_margin_bottom", i)] = r.ImageMarginBottom
		out[fmt.Sprintf("empty#%d.footer_margin_top", i)] = r.FooterMarginTop
		out[fmt.Sprintf("empty#%d.img_opacity", i)] = r.ImgOpacity
		out[fmt.Sprintf("empty#%d.has_src", i)] = f.Props.SrcBuf != nil
		if f.Props.Styles.ImageGrayscale != nil {
			out[fmt.Sprintf("empty#%d.grayscale", i)] = *f.Props.Styles.ImageGrayscale
		}
		if f.Props.Styles.ImageHueRotate != nil {
			out[fmt.Sprintf("empty#%d.hue_rotate", i)] = *f.Props.Styles.ImageHueRotate
		}
		out[fmt.Sprintf("empty#%d.has_desc", i)] = r.HasDescription
		out[fmt.Sprintf("empty#%d.desc_text", i)] = r.DescText
		out[fmt.Sprintf("empty#%d.desc_color", i)] = r.DescColor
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

type emptyPage struct{}

func (emptyPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(emptyPageMeta()) }

func emptyPageMeta() doc.Meta {
	return doc.Meta{
		ID: "empty", Title: "Empty 空状态",
		What: []string{
			"空状态占位（对齐 antd Empty 6.5.1：内置 PRESENTED_IMAGE_DEFAULT/SIMPLE 矢量插图）",
			"description 显式无描述/locale 默认文案；-normal 变体（simple 图：marginBlock 40 + 图高 40）",
			"customize 图片：官方 URL → SrcBuf 内存 ImageBuf 等价（程序生成图案，禁图资产）；styles 类型化（root bg/radius、image height、description color、footer marginTop）",
			"声明差异：styles.filter（C11）/footer Button（组件窗边界）/ConfigProvider renderEmpty（CP 面）",
		},
		Demos: []doc.Demo{
			{Title: emptyBasic, Note: "官方 basic：默认插图+locale 描述。", Build: func(ctx kit.BuildContext) kit.Widget { return emptyCol(emptyBasic) }},
			{Title: emptyDesc, Note: "官方 description：description={false} 无描述区。", Build: func(ctx kit.BuildContext) kit.Widget { return emptyCol(emptyDesc) }},
			{Title: emptySimple, Note: "官方 simple：PRESENTED_IMAGE_SIMPLE → -normal 变体。", Build: func(ctx kit.BuildContext) kit.Widget { return emptyCol(emptySimple) }},
			{Title: emptyCustomize, Note: "官方 customize：自定义图/描述/footer（URL 挂账）。", Build: func(ctx kit.BuildContext) kit.Widget { return emptyCol(emptyCustomize) }},
			{Title: emptyStyleClass, Note: "官方 style-class：styles 类型化覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return emptyCol(emptyStyleClass) }},
		},
		API: emptyAPITable(),
	}
}

func emptyCol(demo string) kit.Widget {
	var items []kit.Widget
	for i, f := range emptyFixtures() {
		if f.Demo != demo {
			continue
		}
		r := kit.ResolveEmpty(uitest.ThemeTokens("default"), f.Props, "zh-CN")
		h := r.ImgH + r.ImageMarginBottom
		if r.HasDescription {
			h += 22 // lineHeight 22
		}
		if f.Props.Footer != nil {
			h += r.FooterMarginTop + 22
		}
		h += r.MarginBlock * 2
		id := fmt.Sprintf("empty#%d", i)
		items = append(items, kit.TrackedRect(id, kit.SizedBox(300, h, kit.Empty(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "empty", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/empty/testdata/spec_golden/empty_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/empty/testdata/spec_golden/empty_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunEmpty(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(emptyPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-empty", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit empty — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, emptyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "empty: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-empty-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "empty: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-empty", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunEmpty(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-empty-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit empty — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, emptyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "empty fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "empty fp: run:", err)
		os.Exit(1)
	}
}
