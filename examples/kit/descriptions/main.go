//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Descriptions 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// responsive 断点列数（DIFF）/component-token（F6）/style-class（C11）/
// _semantic（工具）挂账；jsx 式 items 同 items 面不入窗（重复面）。
//
//	go run ./examples/kit/descriptions [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	descBasic          = "基本"
	descBorder         = "带边框的"
	descVertical       = "垂直"
	descVerticalBorder = "垂直带边框的"
	descSize           = "自定义尺寸"
	descStyle          = "自定义 label & wrapper 样式"
	descResponsive     = "响应式列数"
	descSpan           = "span filled / 响应式 span"
	descLabelStyle     = "item labelStyle"
)

type descFixture struct {
	ID    string
	Demo  string
	Props kit.DescriptionsProps
}

func descItems() []kit.DescriptionsItem {
	return []kit.DescriptionsItem{
		{Label: "UserName", Content: "Zhou Maomao"},
		{Label: "Telephone", Content: "1810000000"},
		{Label: "Live", Content: "Hangzhou, Zhejiang"},
		{Label: "Remark", Content: "empty"},
		{Label: "Address", Content: "No. 18, Wantang Road, Xihu District, Hangzhou, Zhejiang, China", Span: 2},
	}
}

func descFixtures() []descFixture {
	red := theme.Hex("#e6f4ff")
	green := theme.Hex("#f6ffed")
	fx := []descFixture{
		{Demo: descBasic, Props: kit.DescriptionsProps{Title: "User Info", Items: descItems()}},
		{Demo: descBorder, Props: kit.DescriptionsProps{Title: "User Info", Bordered: true, Items: descItems()}},
		{Demo: descVertical, Props: kit.DescriptionsProps{Title: "User Info", Layout: kit.DescriptionsLayoutVertical, Items: descItems()}},
		{Demo: descVerticalBorder, Props: kit.DescriptionsProps{Title: "User Info", Layout: kit.DescriptionsLayoutVertical, Bordered: true, Items: descItems()}},
		{Demo: descSize, Props: kit.DescriptionsProps{Title: "Custom Size (medium)", Bordered: true, Size: kit.DescriptionsSizeMedium, Items: descItems()}},
		{Demo: descSize, Props: kit.DescriptionsProps{Title: "Custom Size (small)", Size: kit.DescriptionsSizeSmall, Items: descItems()}},
		{Demo: descStyle, Props: kit.DescriptionsProps{Title: "Custom Styles", Bordered: true,
			Styles: kit.DescriptionsStyles{LabelBg: &red, ContentBg: &green}, Items: descItems()}},
		{Demo: descResponsive, Props: kit.DescriptionsProps{Title: "Responsive xs", ColumnMap: descColumnMap(), Screens: kit.ScreensOf(500), Items: descItems()}},
		{Demo: descResponsive, Props: kit.DescriptionsProps{Title: "Responsive lg", ColumnMap: descColumnMap(), Screens: kit.ScreensOf(1100), Items: descItems()}},
		{Demo: descSpan, Props: kit.DescriptionsProps{Title: "span filled", Bordered: true, Items: descSpanItems()}},
		{Demo: descSpan, Props: kit.DescriptionsProps{Title: "responsive span", Bordered: true, Screens: kit.ScreensOf(1100), Items: descSpanMapItems()}},
		{Demo: descLabelStyle, Props: kit.DescriptionsProps{Title: "item labelStyle", Bordered: true, Items: descLabelStyleItems()}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("desc#%d", i)
	}
	return fx
}

func descSpanItems() []kit.DescriptionsItem {
	return []kit.DescriptionsItem{
		{Label: "Normal", Content: "1"},
		{Label: "Filled", Content: "fills rest"},
		{Label: "Next", Content: "3"},
	}
}

func descSpanMapItems() []kit.DescriptionsItem {
	return []kit.DescriptionsItem{
		{Label: "Responsive", Content: "xs1/lg2", SpanMap: map[string]int{"xs": 1, "lg": 2}},
		{Label: "Normal", Content: "2"},
		{Label: "Tail", Content: "3"},
	}
}

func descLabelStyleItems() []kit.DescriptionsItem {
	bg := theme.Hex("#fff1f0")
	col := theme.Hex("#cf1322")
	return []kit.DescriptionsItem{
		{Label: "Warning", Content: "red label", LabelStyle: &kit.DescriptionsItemLabelStyle{Bg: &bg, Color: &col}},
		{Label: "Normal", Content: "default label"},
	}
}

func descColumnMap() map[string]int {
	return map[string]int{"xs": 1, "sm": 2, "md": 3, "lg": 4}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range descFixtures() {
		r := kit.ResolveDescriptions(tokens, f.Props)
		out[fmt.Sprintf("desc#%d.title_font_size", i)] = r.TitleFontSize
		out[fmt.Sprintf("desc#%d.title_margin_bottom", i)] = r.TitleMarginBottom
		out[fmt.Sprintf("desc#%d.item_padding_bottom", i)] = r.ItemPaddingBottom
		out[fmt.Sprintf("desc#%d.item_padding_end", i)] = r.ItemPaddingEnd
		out[fmt.Sprintf("desc#%d.cell_pad_v", i)] = r.CellPadV
		out[fmt.Sprintf("desc#%d.cell_pad_h", i)] = r.CellPadH
		out[fmt.Sprintf("desc#%d.label_bg", i)] = r.LabelBg
		lc := r.LabelColor
		if r.Bordered {
			lc = r.BorderedLabelColor
		}
		out[fmt.Sprintf("desc#%d.label_color", i)] = lc
		out[fmt.Sprintf("desc#%d.content_color", i)] = r.ContentColor
		out[fmt.Sprintf("desc#%d.colon", i)] = r.Colon
		out[fmt.Sprintf("desc#%d.bordered", i)] = r.Bordered
		out[fmt.Sprintf("desc#%d.vertical", i)] = r.Vertical
		out[fmt.Sprintf("desc#%d.column", i)] = kit.DescriptionsColumn(f.Props)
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

type descriptionsPage struct{}

func (descriptionsPage) Build(ctx kit.BuildContext) kit.Widget {
	return doc.Page(descriptionsPageMeta())
}

func descriptionsPageMeta() doc.Meta {
	return doc.Meta{
		ID: "descriptions", Title: "Descriptions 描述列表",
		What: []string{
			"描述列表（对齐 antd Descriptions 6.5.1：column/span/bordered/vertical/colon/size 三档/extra）",
			"label colorFillAlter 底+colorTextTertiary；bordered 网格 colorSplit 边框+label 列 colorTextSecondary；colon : 后缀 marginInline 2/8",
			"titleMarginBottom=fontSizeSM×lineHeightSM；itemPadding padding=16；size medium 8/small 4",
			"响应式列数：ColumnMap 按 Screens 断点解析（xs=1 / lg=4）；component-token（F6）/style-class（C11）/_semantic（工具）待接",
		},
		Demos: []doc.Demo{
			{Title: descBasic, Note: "官方 basic：column 3 默认 5 项。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descBasic) }},
			{Title: descBorder, Note: "官方 border：bordered 网格。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descBorder) }},
			{Title: descVertical, Note: "官方 vertical：上下布局。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descVertical) }},
			{Title: descVerticalBorder, Note: "官方 vertical-border：上下布局网格。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descVerticalBorder) }},
			{Title: descSize, Note: "官方 size：medium/small 两态。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descSize) }},
			{Title: descStyle, Note: "官方 style：labelStyle/contentStyle 类型化等价。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descStyle) }},
			{Title: descResponsive, Note: "官方 responsive：xs 500 视口 column=1，lg 1100 视口 column=4。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descResponsive) }},
			{Title: descSpan, Note: "官方 span：filled 填满当前行剩余列；span 对象按断点取值（lg=2）。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descSpan) }},
			{Title: descLabelStyle, Note: "官方 item.labelStyle：单项 label 红字/红底覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return descCol(descLabelStyle) }},
		},
		API: descriptionsAPITable(),
	}
}

func descCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range descFixtures() {
		if f.Demo != demo {
			continue
		}
		r := kit.ResolveDescriptions(uitest.ThemeTokens("default"), f.Props)
		column := kit.DescriptionsColumn(f.Props)
		n := len(f.Props.Items)
		lines := (n + column - 1) / column
		h := 0
		if f.Props.Title != "" {
			h += int(r.TitleFontSize*1.5) + int(r.TitleMarginBottom)
		}
		if r.Vertical {
			h += lines * 2 * (int(r.FontSize*1.57) + int(r.ItemPaddingBottom))
		} else {
			h += lines * (int(r.FontSize*1.57) + int(r.ItemPaddingBottom))
		}
		if r.Bordered {
			h += lines * int(r.CellPadV*2)
		}
		h += int(r.LineWidth) * 2
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(600, float64(h), kit.Descriptions(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "descriptions", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/descriptions/testdata/spec_golden/descriptions_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/descriptions/testdata/spec_golden/descriptions_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunDescriptions(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(descriptionsPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-descriptions", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit descriptions — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, descriptionsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "descriptions: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-desc-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "descriptions: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-descriptions", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunDescriptions(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-desc-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit descriptions — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, descriptionsPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "descriptions fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "descriptions fp: run:", err)
		os.Exit(1)
	}
}
