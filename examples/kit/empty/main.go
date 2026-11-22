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
// 外源 image URL（customize）/styles.filter（grayscale）/footer Button（F2）/
// ConfigProvider renderEmpty（F6）挂账；_semantic 工具 demo 不入窗。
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

func emptyFixtures() []emptyFixture {
	h60 := 60.0
	rad8 := 8.0
	bg := theme.Hex("#f5f5f5")
	dc := theme.Hex("#1890ff")
	fm16 := 16.0
	fx := []emptyFixture{
		{Demo: emptyBasic, Props: kit.EmptyProps{}},
		{Demo: emptyDesc, Props: kit.EmptyProps{DescriptionSet: true}},
		{Demo: emptySimple, Props: kit.EmptyProps{Image: kit.EmptyImageSimple}},
		{Demo: emptyCustomize, Props: kit.EmptyProps{
			Image:       kit.EmptyImageSimple, // 官方外源 URL 挂账 DIFF-003，自定义图面用内置矢量等价
			Description: "Customize Description",
			Styles:      kit.EmptyStyles{ImageHeight: &h60},
			Footer:      kit.Text("Create Now"), // Button 形态待 F2（DIFF-005），语义面保真
		}},
		{Demo: emptyStyleClass, Props: kit.EmptyProps{
			Image:       kit.EmptyImageSimple,
			Description: "No Data",
			Styles: kit.EmptyStyles{
				RootBg:           &bg,
				RootRadius:       &rad8,
				DescriptionColor: &dc,
				FooterMarginTop:  &fm16,
			},
			Footer: kit.Text("Create Now"),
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
			"styles 类型化（root bg/radius、image height、description color、footer marginTop）",
			"未实现：外源 image URL（禁图资产 DIFF-003）/styles.filter（DIFF-004）/footer Button（F2）/ConfigProvider renderEmpty（F6）",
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
