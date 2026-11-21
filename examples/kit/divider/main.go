//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Divider 示例窗（唯一用户层代码）：应用创建 + doc 标准窗 + 组件使用（fixtures
// 单源摆盘）+ 审计接线（uitest 通用入口）。验收文件 = spec.json（唯一），
// 目录只含应用/代码/spec.json（V1：无图片、无产物落盘；审计报告走临时目录）。
//
//	go run ./examples/kit/divider                       # 人工看窗
//	go run ./examples/kit/divider -spec-auto            # headless 审计（JSON）
//	go run ./examples/kit/divider -audit                # 真窗全自动审计

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"encoding/json"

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

// ---- 卡片/实例定位（fixtures 单源，窗渲染与审计共用） ----

const (
	cardHorizontal   = "水平分割线"
	cardWithText     = "带文字的分割线"
	cardSize         = "设置分割线的间距大小"
	cardPlain        = "分割文字使用正文样式"
	cardVertical     = "垂直分割线"
	cardCustomize    = "样式自定义"
	cardVariant      = "变体"
	cardStyleClass   = "自定义语义结构的样式和类"
	cardComponentTok = "组件 Token"
)

type dividerFixture struct {
	ID    string // "divider#<全局序>"（TrackedRect 登记名）
	Card  string
	Props kit.DividerProps
}

// dividerFixtures lists every rendered instance in build order.
func dividerFixtures() []dividerFixture {
	green := theme.Hex("#7cb305")
	bg := theme.RGBA(0, 255, 0, 0.05)
	h60 := 60.0
	blue := theme.Hex("#1677ff")
	w2 := 2.0
	w5 := 5.0
	opacity := 0.85
	smallOpacity := 0.6
	smallBg := theme.Hex("#fafafa")
	smallBorder := theme.Hex("#d9d9d9")
	all := []dividerFixture{
		{Card: cardHorizontal, Props: kit.DefaultDividerProps()},
		{Card: cardHorizontal, Props: kit.DividerProps{Variant: kit.DividerDashed}},
		{Card: cardWithText, Props: kit.DividerProps{Children: "Text"}},
		{Card: cardWithText, Props: kit.DividerProps{Children: "Left Text", TitlePlacement: kit.DividerTitleStart}},
		{Card: cardWithText, Props: kit.DividerProps{Children: "Right Text", TitlePlacement: kit.DividerTitleEnd}},
		{Card: cardWithText, Props: kit.DividerProps{Children: "Left Text margin with 0", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Content: kit.DividerStyleOverride{ContentMargin: marginPtr(0)}}}},
		{Card: cardWithText, Props: kit.DividerProps{Children: "Right Text margin with 50px", TitlePlacement: kit.DividerTitleEnd,
			Styles: kit.DividerStyles{Content: kit.DividerStyleOverride{ContentMargin: marginPtr(50)}}}},
		{Card: cardSize, Props: kit.DividerProps{Size: kit.DividerSizeSmall}},
		{Card: cardSize, Props: kit.DividerProps{Size: kit.DividerSizeMedium}},
		{Card: cardSize, Props: kit.DividerProps{Size: kit.DividerSizeLarge}},
		{Card: cardPlain, Props: kit.DividerProps{Children: "Text", Plain: true}},
		{Card: cardPlain, Props: kit.DividerProps{Children: "Left Text", Plain: true, TitlePlacement: kit.DividerTitleStart}},
		{Card: cardPlain, Props: kit.DividerProps{Children: "Right Text", Plain: true, TitlePlacement: kit.DividerTitleEnd}},
		{Card: cardVertical, Props: kit.DividerProps{Orientation: kit.DividerVertical}},
		{Card: cardVertical, Props: kit.DividerProps{Vertical: true, VerticalSet: true}},
		{Card: cardCustomize, Props: kit.DividerProps{Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{
			LineColor: &green, LineWidth: &w2}}}},
		{Card: cardCustomize, Props: kit.DividerProps{Variant: kit.DividerDashed,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}},
		{Card: cardCustomize, Props: kit.DividerProps{Children: "Text", Variant: kit.DividerDashed,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}},
		{Card: cardCustomize, Props: kit.DividerProps{Orientation: kit.DividerVertical,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green, Height: &h60}}}},
		{Card: cardCustomize, Props: kit.DividerProps{Orientation: kit.DividerVertical, Variant: kit.DividerDashed,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green, Height: &h60}}}},
		{Card: cardCustomize, Props: kit.DividerProps{Children: "Text", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{Background: &bg}}}},
		{Card: cardVariant, Props: kit.DividerProps{Children: "Solid",
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue}}}},
		{Card: cardVariant, Props: kit.DividerProps{Children: "Dotted", Variant: kit.DividerDotted,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue}}}},
		{Card: cardVariant, Props: kit.DividerProps{Children: "Dashed", Variant: kit.DividerDashed, Dashed: true,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue}}}},
		{Card: cardStyleClass, Props: kit.DividerProps{Children: "styles content color",
			Styles: kit.DividerStyles{Content: kit.DividerStyleOverride{ContentColor: &blue}}}},
		{Card: cardStyleClass, Props: kit.DividerProps{Children: "styles rail opacity", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Rail: kit.DividerStyleOverride{Opacity: &smallOpacity}}}},
		{Card: cardStyleClass, Props: kit.DividerProps{Children: "styles Object",
			Styles: kit.DividerStyles{
				Root:    kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w2, LineStyle: variantPtr(kit.DividerDashed)},
				Content: kit.DividerStyleOverride{ContentColor: &blue},
				Rail:    kit.DividerStyleOverride{Opacity: &opacity},
			}}},
		{Card: cardStyleClass, Props: kit.DividerProps{Children: "styles Function", Size: kit.DividerSizeSmall,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{
				Background: &smallBg, LineColor: &smallBorder, Opacity: &smallOpacity}}}},
		{Card: cardComponentTok, Props: kit.DividerProps{Children: "Text",
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w5}}}},
		{Card: cardComponentTok, Props: kit.DividerProps{Children: "Left Text", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w5}}}},
		{Card: cardComponentTok, Props: kit.DividerProps{Children: "Right Text", TitlePlacement: kit.DividerTitleEnd,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w5}}}},
		{Card: cardComponentTok, Props: kit.DividerProps{Children: "Left Text margin with 0", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w5},
				Content: kit.DividerStyleOverride{ContentMargin: marginPtr(0)}}}},
		{Card: cardComponentTok, Props: kit.DividerProps{Children: "Right Text margin with 50px", TitlePlacement: kit.DividerTitleEnd,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &blue, LineWidth: &w5},
				Content: kit.DividerStyleOverride{ContentMargin: marginPtr(50)}}}},
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("divider#%d", i)
	}
	return all
}

type DividerInstance struct {
	ID    string
	Props kit.DividerProps
}

func fixtureInstances(card string) []DividerInstance {
	var out []DividerInstance
	for _, f := range dividerFixtures() {
		if f.Card == card {
			out = append(out, DividerInstance{ID: f.ID, Props: f.Props})
		}
	}
	return out
}

func marginPtr(v float64) *float64 { return &v }

func variantPtr(v kit.DividerVariant) *kit.DividerVariant { return &v }

// ---- 组件公开 API 读数（审计 Facts 面） ----

func dividerFacts(tokens theme.Tokens, props kit.DividerProps) map[string]any {
	res := kit.ResolveDivider(tokens, props)
	fs := 14.0
	if tokens.FontSize > 0 {
		fs = tokens.FontSize
	}
	em := fs
	total := res.RailStartFlex + res.RailEndFlex
	railRatio := func(start bool) float64 {
		if total == 0 {
			return 0
		}
		if start {
			return float64(res.RailStartFlex) / float64(total)
		}
		return float64(res.RailEndFlex) / float64(total)
	}
	pattern := "solid"
	switch res.Variant {
	case kit.DividerDashed:
		pattern = "dashed"
	case kit.DividerDotted:
		pattern = "dotted"
	}
	return map[string]any{
		"root.margin_block":      res.MarginBlock,
		"line.color":             res.LineColor,
		"line.thickness":         res.LineWidth,
		"line.pattern":           pattern,
		"rail_start.width_ratio": railRatio(true),
		"rail_end.width_ratio":   railRatio(false),
		"vertical.height_em":     res.VerticalHeight / em,
		"vertical.offset_em":     res.VerticalOffset / em,
		"vertical.margin_inline": res.VerticalMarginInline,
		"vertical.height":        res.VerticalHeight,
		"title.fontSize":         res.TitleFontSize,
		"title.weight":           float64(res.TitleWeight),
		"title.color":            res.TitleColor,
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range dividerFixtures() {
		for k, v := range dividerFacts(tokens, f.Props) {
			out[fmt.Sprintf("divider#%d.%s", i, k)] = v
		}
	}
	return out
}

// ---- 审计 Controller（uitest 消费面） ----

// headless 控制器：Facts 走组件公开 API，无注入。
type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

// real 控制器：活窗注入 + 滚动真值。
type realController struct{ win *kit.Window }

func (c realController) Facts() map[string]any               { return namespacedFacts(theme.DefaultTokens()) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

// ---- 窗与 meta（应用创建 + 组件使用） ----

type dividerPage struct{}

func (dividerPage) Build(ctx kit.BuildContext) kit.Widget {
	return doc.Page(dividerMeta())
}

func dividerMeta() doc.Meta {
	return doc.Meta{
		ID:    "divider",
		Title: "Divider 分割线",
		What: []string{
			"区分内容，对文字/段落/章节做视觉切分（对齐 antd Divider）",
			"水平/垂直两种方向；solid/dashed/dotted 三种变体",
			"带文字（titlePlacement center/start/end）、plain 正文样式、size 三档间距",
			"styles 语义化自定义（classNames 为 web CSS 钩子，桌面等价经类型化 styles，DIFF-012）；组件 Token 经 ConfigProvider 定制（桌面走 Styles 等价映射，token 注入待 F6）",
			"未实现：children 富节点（桌面文本等价，见 spec DIFF-001）、RTL 真窗镜像断言待接线",
		},
		Demos: []doc.Demo{
			{Title: cardHorizontal, Note: "默认为水平分割线，可在中间加入文字。", Build: func(ctx kit.BuildContext) kit.Widget {
				t := ctx.Theme()
				fx := fixtureInstances(cardHorizontal)
				return kit.ColumnSpacing(8,
					paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
					kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
					paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
					kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
					paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
				)
			}},
			{Title: cardWithText, Note: "分割线中带有文字，可以用 titlePlacement 指定文字位置。", Build: func(ctx kit.BuildContext) kit.Widget {
				return withTextDemo(ctx.Theme())
			}},
			{Title: cardSize, Note: "间距的大小。", Build: func(ctx kit.BuildContext) kit.Widget {
				return sizeDemo(ctx.Theme())
			}},
			{Title: cardPlain, Note: "使用 plain 可以设置为更轻量的分割文字样式。", Build: func(ctx kit.BuildContext) kit.Widget {
				return plainDemo(ctx.Theme())
			}},
			{Title: cardVertical, Note: "使用 orientation=\"vertical\" 或者 vertical 设置为行内的垂直分割线。", Build: func(ctx kit.BuildContext) kit.Widget {
				return verticalDemo(ctx.Theme())
			}},
			{Title: cardCustomize, Note: "测试一些 style 修改样式的行为。", Build: func(ctx kit.BuildContext) kit.Widget {
				return customizeDemo(ctx.Theme())
			}},
			{Title: cardVariant, Note: "分隔线默认为 solid（实线）变体。您可以将其更改为 dashed（虚线）或 dotted（点线）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return variantDemo(ctx.Theme())
			}},
			{Title: cardStyleClass, Note: "通过 styles 传入对象/函数可以自定义分割线的语义化结构样式（classNames 为 web CSS 钩子，桌面语义等价经类型化 styles，DIFF-012）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return styleClassDemo(ctx.Theme())
			}},
			{Title: cardComponentTok, Note: "通过 ConfigProvider 定制组件 Token（margin/lineWidth/colorSplit/textPaddingInline/orientationMargin）；桌面以 Styles 等价映射渲染，token 注入待 F6。", Build: func(ctx kit.BuildContext) kit.Widget {
				return componentTokenDemo(ctx.Theme())
			}},
		},
		API: []doc.APIRow{
			{Name: "children", Type: "ReactNode→string", Default: "-", Desc: "分割线内文字（桌面文本等价，DIFF-001）"},
			{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "语义化结构 class，对象形式（6.0.0）"},
			{Name: "dashed", Type: "boolean", Default: "false", Desc: "是否虚线（variant 糖）"},
			{Name: "orientation", Type: "horizontal | vertical", Default: "horizontal", Desc: "水平或垂直"},
			{Name: "orientationMargin", Type: "string | number", Default: "-", Desc: "已废弃（styles.content.margin 替代）"},
			{Name: "plain", Type: "boolean", Default: "false", Desc: "文字显示为正文样式（4.2.0）"},
			{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "语义化结构行内 style（6.0.0）"},
			{Name: "size", Type: "small | medium | large", Default: "-", Desc: "间距大小，仅水平（5.25.0）"},
			{Name: "titlePlacement", Type: "start | end | center", Default: "center", Desc: "分割线标题位置"},
			{Name: "type", Type: "horizontal | vertical", Default: "horizontal", Desc: "已废弃（orientation 优先）"},
			{Name: "variant", Type: "dashed | dotted | solid", Default: "solid", Desc: "虚线/点线/实线（5.20.0）"},
			{Name: "vertical", Type: "boolean", Default: "false", Desc: "垂直，与 orientation 同配以 orientation 优先"},
		},
	}
}

func paragraph(t theme.Tokens, s string) kit.Widget {
	return kit.Text(s, kit.TextSize(14), kit.TextColor(t.ColorText))
}

func codeBlock(t theme.Tokens, code string) kit.Widget {
	return kit.DecoratedBox(kit.PrimDecorSpec{
		Bg:          t.ColorFillTertiary,
		Border:      t.ColorBorderSecondary,
		BorderWidth: 1,
		Radius:      4,
	}, kit.Padding(kit.EdgeInsetsSymmetric(6, 4),
		kit.Text(code, kit.TextSize(11), kit.TextFamily("monospace"), kit.TextColor(t.ColorTextSecondary)),
	))
}

func withTextDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardWithText)
	return kit.ColumnSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
		kit.TrackedRect(fx[3].ID, kit.Divider(fx[3].Props)),
		kit.TrackedRect(fx[4].ID, kit.Divider(fx[4].Props)),
	)
}

func sizeDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardSize)
	return kit.ColumnSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
	)
}

func plainDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardPlain)
	return kit.ColumnSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
	)
}

func verticalDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardVertical)
	return kit.RowSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
	)
}

func customizeDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardCustomize)
	return kit.ColumnSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
		kit.RowSpacing(8,
			kit.TrackedRect(fx[3].ID, kit.Divider(fx[3].Props)),
			kit.TrackedRect(fx[4].ID, kit.Divider(fx[4].Props)),
		),
		kit.TrackedRect(fx[5].ID, kit.Divider(fx[5].Props)),
	)
}

func variantDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardVariant)
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	)
}

func styleClassDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardStyleClass)
	return kit.ColumnSpacing(8,
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
		kit.TrackedRect(fx[3].ID, kit.Divider(fx[3].Props)),
	)
}

func componentTokenDemo(t theme.Tokens) kit.Widget {
	fx := fixtureInstances(cardComponentTok)
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[0].ID, kit.Divider(fx[0].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[1].ID, kit.Divider(fx[1].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[2].ID, kit.Divider(fx[2].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[3].ID, kit.Divider(fx[3].Props)),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.TrackedRect(fx[4].ID, kit.Divider(fx[4].Props)),
	)
}

func themeFor(name string) theme.Tokens {
	switch name {
	case "dark":
		t := theme.DefaultTokens()
		t.ColorBgContainer = theme.Hex("#141414")
		t.ColorText = theme.RGBA(255, 255, 255, 0.85)
		t.ColorTextHeading = theme.RGBA(255, 255, 255, 0.92)
		t.ColorTextSecondary = theme.RGBA(255, 255, 255, 0.65)
		t.ColorTextTertiary = theme.RGBA(255, 255, 255, 0.45)
		t.ColorBorderSecondary = theme.RGBA(255, 255, 255, 0.12)
		t.ColorSplit = theme.RGBA(255, 255, 255, 0.12)
		t.ColorLink = theme.Hex("#69b1ff")
		t.ColorFillTertiary = theme.RGBA(255, 255, 255, 0.04)
		return t
	case "compact":
		t := theme.DefaultTokens()
		t.FontSize = 12
		t.FontSizeLG = 14
		t.Margin = 12
		t.MarginLG = 18
		t.MarginXS = 6
		return t
	default:
		return theme.DefaultTokens()
	}
}

// ---- 入口 ----

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit verification (JSON verdict on stdout)")
	auditReal := flag.Bool("audit", false, "real-window audit: injections+scroll+frames on the live window (report JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane (DEV_MODE §10.1 回归基线): \"baseline\"=capture, \"check\"=numeric diff vs testdata/spec_golden")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "divider", "spec.json")

	// 指纹基线车道：真窗帧缓冲内存读回 → 三数字表（色值网格/墨迹行带）→
	// 基线落盘或对账。全程无图片落盘（JSON only，§10.1）。
	if *fpMode != "" {
		const fpPath = "examples/kit/divider/testdata/spec_golden/divider_frame.json"
		switch *fpMode {
		case "baseline", "check":
			fpRun(*fpMode, fpPath)
			return
		case "restyle":
			// 官方↔我方计算样式对账（官方 JSON 由 browserbase 读数器产出）
			off := os.Getenv("GPUI_OFFICIAL_JSON")
			if off == "" {
				fmt.Fprintln(os.Stderr, "-fp restyle: GPUI_OFFICIAL_JSON=<path> required")
				os.Exit(2)
			}
			fpRestyle(off)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if os.Getenv("GPUI_PROBE_PLAIN") == "1" {
		cfg := kit.AppConfig{Name: "divider-probe-plain"}
		app := kit.NewApp(cfg)
		defer app.Close()
		win, err := app.NewWindow(kit.WindowOptions{Title: "plain probe", Width: 400, Height: 300},
			kit.SizedBox(400, 300, kit.DecoratedBox(kit.PrimDecorSpec{Bg: theme.Hex("#1677ff")}, nil)))
		if err != nil {
			fmt.Println("window:", err)
			return
		}
		go func() {
			time.Sleep(3 * time.Second)
			st := win.FrameStats()
			fmt.Printf("[plain-probe] frames=%d presents=%d schedules=%d\n", st.Frames, st.Presents, st.Schedules)
			app.Quit()
		}()
		if err := app.Run(); err != nil {
			fmt.Println("run:", err)
		}
		return
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: theme.DefaultTokens()},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTree(dividerPage{}, windowW, 6000)
			}, specPath, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-divider", Theme: themeFor(os.Getenv("THEME"))}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit divider — 9 official demos + API 表",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   true,
	}, dividerPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "divider: window:", err)
		os.Exit(1)
	}

	if os.Getenv("GPUI_PROBE") == "1" {
		go func() {
			time.Sleep(3 * time.Second)
			st := win.FrameStats()
			root := win.RootNode() != nil
			fmt.Fprintf(os.Stderr, "[probe] frames=%d presents=%d schedules=%d root=%v scrollY=%.1f\n",
				st.Frames, st.Presents, st.Schedules, root, win.PageScrollY())
			app.Quit()
		}()
	}

	reportPath := ""
	if *auditReal {
		// 审计报告只走临时目录（示例目录不留任何产物；报告随 stdout 全量打印）
		if d, err := os.MkdirTemp("", "gpui-divider-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
	}
	if *auditReal {
		go func() {
			for i := 0; i < 100; i++ {
				if win.RootNode() != nil && win.FrameStats().Frames >= 1 {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			rep, err := uitest.RunReal(win, realController{win: win}, specPath, reportPath)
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
		fmt.Fprintln(os.Stderr, "divider: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-divider", "ok": true, "demos": 9, "spec": "v2"})
	fmt.Println(string(raw))
}

// ---- 指纹基线车道（DEV_MODE §10.1） ----

// fpRun runs the fingerprint lane: real window → in-memory frame readback →
// three numeric tables → baseline write or numeric diff. 只走帧缓冲读回，
// 位图在管道内消化，落盘只有 JSON。
func fpRun(mode, fpPath string) {
	cfg := kit.AppConfig{Name: "kit-divider-fp"}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit divider — fingerprint",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   false,
	}, dividerPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "divider fp: window:", err)
		os.Exit(1)
	}
	var rep map[string]any
	go func() {
		defer app.Quit()
		// 等首帧落地（presents≥1，L0 首呈门禁同语义）
		ready := false
		for i := 0; i < 100; i++ {
			if win.RootNode() != nil && win.FrameStats().Presents >= 1 {
				ready = true
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if !ready {
			rep = map[string]any{"pass": false, "fail": "window never presented"}
			return
		}
		time.Sleep(300 * time.Millisecond) // settle（无动画，静置即稳）
		img, ok := win.SnapshotImage()
		if !ok {
			rep = map[string]any{"pass": false, "fail": "snapshot readback failed"}
			return
		}
		b := img.Bounds()
		corner := func(x, y int) [3]float64 {
			r, g, bl, _ := img.At(x, y).RGBA()
			return [3]float64{float64(r >> 8), float64(g >> 8), float64(bl >> 8)}
		}
		c1, c2 := corner(2, 2), corner(b.Dx()-3, 2)
		bg := [3]float64{(c1[0] + c2[0]) / 2, (c1[1] + c2[1]) / 2, (c1[2] + c2[2]) / 2}
		tbl := fingerprint.Extract(img, 16, bg, 24, 0.005)
		if mode == "baseline" {
			if err := fingerprint.WriteBaseline(fpPath, tbl); err != nil {
				rep = map[string]any{"pass": false, "fail": err.Error()}
				return
			}
			rep = map[string]any{"pass": true, "mode": "baseline", "path": fpPath,
				"ink_bands": len(tbl.InkBands), "grid_cells": tbl.Grid.Cells,
				"bg": fmt.Sprintf("#%02x%02x%02x", int(bg[0]), int(bg[1]), int(bg[2]))}
			return
		}
		base, err := fingerprint.LoadBaseline(fpPath)
		if err != nil {
			rep = map[string]any{"pass": false, "fail": "baseline missing: " + err.Error()}
			return
		}
		lines, red := fingerprint.Diff(base, tbl, 8, 3)
		rep = map[string]any{"pass": red == 0, "mode": "check", "red": red, "lines": lines}
	}()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "divider fp: run:", err)
		os.Exit(1)
	}
	raw, _ := json.Marshal(rep)
	fmt.Println(string(raw))
	if v, ok := rep["pass"].(bool); !ok || !v {
		os.Exit(1)
	}
}
