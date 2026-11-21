//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Icon 示例窗（唯一用户层代码）：应用创建 + doc 标准窗 + 组件使用（fixtures
// 单源摆盘）+ 审计接线（uitest 通用入口）。验收文件 = spec.json（唯一），
// 目录只含应用/代码/spec.json（V1：无图片、无产物落盘；审计报告走临时目录）。
//
// 窗组成：说明卡 + 官方 5 demo 卡（basic/two-tone/custom/iconfont/scriptUrl，
// iconfont 网络源以离线 Register 等价=DIFF-001）+ 图标目录扩展卡（848 全量
// 注册表，官方 icon 总览页形态，IconCard 五态交互）+ 功能 API 表。
//
//	go run ./examples/kit/icon                       # 人工看窗
//	go run ./examples/kit/icon -spec-auto            # headless 审计（JSON）
//	go run ./examples/kit/icon --audit               # 真窗全自动审计
//	go run ./examples/kit/icon -fp baseline|check    # 数值指纹基线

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

const (
	windowW, windowH = 1200, 800
	cardW, cardH     = 184.0, 96.0
	cols             = 6
)

// ---- 卡片标题（与官方 index.zh-CN.md demo 卡同源，stale 即红） ----

const (
	cardBasic     = "基本用法"
	cardTwoTone   = "多色图标"
	cardCustom    = "自定义图标"
	cardIconfont  = "使用 iconfont.cn"
	cardScriptURL = "使用 iconfont.cn 的多个资源"
	cardCatalog   = "图标目录"
)

// ---- 实例定位（fixtures 单源，窗渲染与审计共用） ----

type iconFixture struct {
	ID    string // "icon#<全局序>"（TrackedRect 登记名）
	Card  string
	Props kit.IconProps
}

// iconFixtures lists the 20 official-demo instances in build order
// (官方5 demo 逐例镜像；iconfont/scriptUrl 网络源=离线 Register 等价)。
func iconFixtures() []iconFixture {
	all := []iconFixture{
		// ---- 基本用法（demo/basic.tsx） ----
		{Card: cardBasic, Props: ic("home", "outlined")},
		{Card: cardBasic, Props: ic("setting", "filled")},
		{Card: cardBasic, Props: ic("smile", "outlined")},
		{Card: cardBasic, Props: icSpin("sync")},
		{Card: cardBasic, Props: icRotate("smile", 180)},
		{Card: cardBasic, Props: ic("loading", "outlined")},
		// ---- 多色图标（demo/two-tone.tsx） ----
		{Card: cardTwoTone, Props: ic("smile", "twotone")},
		{Card: cardTwoTone, Props: icTwoTone("heart", "#eb2f96")},
		{Card: cardTwoTone, Props: icTwoTone("check-circle", "#52c41a")},
		// ---- 自定义图标（demo/custom.tsx） ----
		{Card: cardCustom, Props: icCustomColor("custom-heart", "#ff69b4")},
		{Card: cardCustom, Props: icCustomSize("custom-panda", 32)},
		{Card: cardCustom, Props: icCustom("home")},
		{Card: cardCustom, Props: ic("home", "outlined")},
		// ---- 使用 iconfont.cn（demo/iconfont.tsx，离线源 DIFF-001） ----
		{Card: cardIconfont, Props: iconFont("f1-s1", "icon-tuichu")},
		{Card: cardIconfont, Props: icColor(iconFont("f1-s1", "icon-facebook"), "#1877F2")},
		{Card: cardIconfont, Props: iconFont("f1-s1", "icon-twitter")},
		// ---- 使用 iconfont.cn 的多个资源（demo/scriptUrl.tsx，后源覆盖） ----
		{Card: cardScriptURL, Props: iconFont("f1-s1", "icon-javascript")},
		{Card: cardScriptURL, Props: iconFont("f1-s1", "icon-java")},
		{Card: cardScriptURL, Props: iconFont("f1-s2", "icon-shoppingcart")},
		{Card: cardScriptURL, Props: iconFont("f1-s2", "icon-python")},
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("icon#%d", i)
	}
	return all
}

type catalogFixture struct {
	ID      string // "card#<全局序>"
	Group   string
	Name    string
	Variant string
	Label   string
}

// catalogFixtures lists all 848 registry icons in official category order
// (官方 icon 总览页目录；categories.go 分组数据)。
func catalogFixtures() []catalogFixture {
	var out []catalogFixture
	for _, g := range catalogGroups() {
		for _, ic := range g.icons {
			label := ic.name
			if len(label) > 22 {
				label = label[:21] + "…"
			}
			out = append(out, catalogFixture{Group: g.name, Name: ic.name, Variant: ic.theme, Label: label})
		}
	}
	for i := range out {
		out[i].ID = fmt.Sprintf("card#%d", i)
	}
	return out
}

// ---- props 速记（每例一组，与官方 demo 参数逐项对应） ----

func ic(name, variant string) kit.IconProps {
	p := kit.DefaultIconProps(name)
	p.Variant = variant
	return p
}
func icSpin(name string) kit.IconProps {
	p := ic(name, "outlined")
	p.Spin = true
	return p
}
func icRotate(name string, deg float64) kit.IconProps {
	p := ic(name, "outlined")
	p.Rotate = deg
	return p
}
func icTwoTone(name, primary string) kit.IconProps {
	p := ic(name, "twotone")
	p.TwoTonePrimary, p.TwoToneSet = primary, true
	return p
}
func icColor(p kit.IconProps, color string) kit.IconProps {
	p.Color, p.ColorSet = color, true
	return p
}
func icCustomColor(key, color string) kit.IconProps {
	p := kit.DefaultIconProps(key)
	p.CustomPainter, p.CustomPainterID = key, key
	return icColor(p, color)
}
func icCustomSize(key string, size float64) kit.IconProps {
	p := kit.DefaultIconProps(key)
	p.CustomPainter, p.CustomPainterID = key, key
	p.Size, p.SizeSet = size, true
	return p
}
func icCustom(painterKey string) kit.IconProps {
	p := kit.DefaultIconProps("home")
	p.Variant = "outlined"
	p.CustomPainter, p.CustomPainterID = painterKey, painterKey
	return p
}

// 真窗交互证据（audit fact 通道）：目录卡点击计数/末次名由 OnClick 写入。
var (
	demoCardClicks int
	demoCardLast   string
)

// iconFont 离线 iconfont 族（官方 createFromIconfontCN 等价，DIFF-001）：
// 多源注册，后源覆盖同名类型（scriptUrl[] 序语义）。
func iconFont(sourceID, typeName string) kit.IconProps {
	fam := kit.CreateFromIconfont(kit.IconfontOptions{Sources: []string{"f1-s1", "f1-s2"}})
	switch typeName {
	case "icon-tuichu":
		fam.Register("f1-s1", "icon-tuichu", "iconfont-tuichu")
	case "icon-facebook":
		fam.Register("f1-s1", "icon-facebook", "iconfont-facebook")
	case "icon-twitter":
		fam.Register("f1-s1", "icon-twitter", "iconfont-twitter")
	case "icon-javascript":
		fam.Register("f1-s1", "icon-javascript", "iconfont-javascript")
	case "icon-java":
		fam.Register("f1-s1", "icon-java", "iconfont-java")
	case "icon-shoppingcart":
		fam.Register("f1-s1", "icon-shoppingcart", "iconfont-shoppingcart-f1")
		fam.Register("f1-s2", "icon-shoppingcart", "iconfont-shoppingcart-f2")
	case "icon-python":
		fam.Register("f1-s2", "icon-python", "iconfont-python-f2")
	}
	return fam.NewIcon(typeName)
}

// registerCustomSVGs 注册官方 custom demo 的 heart/panda SVG（真源路径）。
func registerCustomSVGs() {
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-heart", W: 1024, H: 1024,
		Paths: []kit.PrimCustomSVGPath{{
			D: "M923 283.6c-13.4-31.1-32.6-58.9-56.9-82.8-24.3-23.8-52.5-42.4-84-55.5-32.5-13.5-66.9-20.3-102.4-20.3-49.3 0-97.4 13.5-139.2 39-10 6.1-19.5 12.8-28.5 20.1-9-7.3-18.5-14-28.5-20.1-41.8-25.5-89.9-39-139.2-39-35.5 0-69.9 6.8-102.4 20.3-31.4 13-59.7 31.7-84 55.5-24.4 23.9-43.5 51.7-56.9 82.8-13.9 32.3-21 66.6-21 101.9 0 33.3 6.8 68 20.3 103.3 11.3 29.5 27.5 60.1 48.2 91 32.8 48.9 77.9 99.9 133.9 151.6 92.8 85.7 184.7 144.9 188.6 147.3l23.7 15.2c10.5 6.7 24 6.7 34.5 0l23.7-15.2c3.9-2.5 95.7-61.6 188.6-147.3 56-51.7 101.1-102.7 133.9-151.6 20.7-30.9 37-61.5 48.2-91 13.5-35.3 20.3-70 20.3-103.3 0.1-35.3-7-69.6-20.9-101.9z",
		}},
	})
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-panda", W: 1024, H: 1024,
		Paths: []kit.PrimCustomSVGPath{
			{D: "M99.096 315.634s-82.58-64.032-82.58-132.13c0-66.064 33.032-165.162 148.646-148.646 83.37 11.91 99.096 165.162 99.096 165.162l-165.162 115.614z", Fill: "#6B676E"},
			{D: "M924.906 315.634s82.58-64.032 82.58-132.13c0-66.064-33.032-165.162-148.646-148.646-83.37 11.91-99.096 165.162-99.096 165.162l165.162 115.614z", Fill: "#6B676E"},
			{D: "M1024 561.548c0 264.526-229.23 429.42-512.002 429.42S0 826.076 0 561.548 283.96 66.064 512.002 66.064 1024 297.022 1024 561.548z", Fill: "#FFEBD2"},
			{D: "M330.324 842.126c0 82.096 81.34 148.646 181.678 148.646s181.678-66.55 181.678-148.646H330.324z", Fill: "#E9D7C3"},
			{D: "M644.13 611.098C594.582 528.516 561.55 512 512.002 512c-49.548 0-82.58 16.516-132.13 99.096-42.488 70.814-78.73 211.264-49.548 247.742 66.064 82.58 165.162 33.032 181.678 33.032 16.516 0 115.614 49.548 181.678-33.032 29.18-36.476-7.064-176.93-49.55-247.74z", Fill: "#FFFFFF"},
			{D: "M611.098 495.484c0-45.608 36.974-82.58 82.58-82.58 49.548 0 198.194 99.098 198.194 165.162s-79.934 144.904-148.646 99.096c-49.548-33.032-132.128-148.646-132.128-181.678z", Fill: "#6B676E"},
			{D: "M412.904 495.484c0-45.608-36.974-82.58-82.58-82.58-49.548 0-198.194 99.098-198.194 165.162s79.934 144.904 148.646 99.096c49.548-33.032 132.128-148.646 132.128-181.678z", Fill: "#6B676E"},
			{D: "M512.002 726.622c-30.06 0-115.614 5.668-115.614 33.032 0 49.638 105.484 85.24 115.614 82.58 10.128 2.66 115.614-32.944 115.614-82.58-0.002-27.366-85.556-33.032-115.614-33.032z", Fill: "#464655"},
			{D: "M330.324 495.484m-33.032 0a33.032 33.032 0 1 0 66.064 0 33.032 33.032 0 1 0-66.064 0Z", Fill: "#464655"},
			{D: "M693.678 495.484m-33.032 0a33.032 33.032 0 1 0 66.064 0 33.032 33.032 0 1 0-66.064 0Z", Fill: "#464655"},
		},
	})
}

// ---- 组件公开 API 读数（审计 Facts 面） ----

func iconFacts(tokens theme.Tokens, p kit.IconProps) map[string]any {
	ctx := kit.ScopeCtxWithTheme(kit.DefaultScopeCtx(), tokens)
	spec := kit.ResolveIconSpec(ctx, p)
	res := kit.ResolveIcon(tokens, p)
	secondaryDerived := false
	if res.TwoTone && !res.HasSecond {
		sec := kit.IconSecondaryForMain(res.Main)
		secondaryDerived = sec.A > 0 && sec != res.Main
	} else if res.HasSecond {
		secondaryDerived = true
	}
	return map[string]any{
		"known":              spec.Known,
		"size":               spec.Size,
		"angle":              spec.Rotate,
		"spin":               spec.Spin,
		"spin_phase_advance": spec.Spin && kit.IconPhaseAfter(0, 0.25) > 0,
		"two_tone":           spec.TwoTone,
		"color":              spec.Color,
		"secondary_derived":  secondaryDerived,
		"custom_painter":     spec.CustomKey != "",
		"painter_key":        spec.CustomKey,
	}
}

// twoToneGlobalProbe 逻辑探针：官方 setTwoToneColor/getTwoToneColor 往返
// （直赋语义，空串清空）。瞬时置位即复位（registry 互斥锁保护；像素用例
// 只打显式色实例，不受全局瞬时态影响）。
func twoToneGlobalProbe() string {
	kit.SetTwoToneColorGlobal("#eb2f96")
	v := kit.GetTwoToneColorGlobal()
	kit.SetTwoToneColorGlobal("")
	return v
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range iconFixtures() {
		for k, v := range iconFacts(tokens, f.Props) {
			out[fmt.Sprintf("icon#%d.%s", i, k)] = v
		}
	}
	for i, c := range catalogFixtures() {
		out[fmt.Sprintf("card#%d.name", i)] = c.Name
		out[fmt.Sprintf("card#%d.variant", i)] = c.Variant
	}
	out["demo.two_tone_global_probe"] = theme.Hex(twoToneGlobalProbe()) // 类型化 Color（expect "#…" 解析为 Color 对账）
	out["demo.two_tone_global"] = kit.GetTwoToneColorGlobal()
	return out
}

// ---- 审计 Controller（uitest 消费面） ----

// headless 控制器：Facts 走组件公开 API，无注入。
type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any {
	out := namespacedFacts(c.tokens)
	out["demo.card_clicks"] = 0.0
	out["demo.card_last"] = ""
	return out
}
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

// real 控制器：活窗注入 + 滚动真值 + 交互证据。
type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any {
	out := namespacedFacts(c.tokens)
	out["demo.card_clicks"] = float64(demoCardClicks)
	out["demo.card_last"] = demoCardLast
	return out
}
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

// ---- 窗与 meta（应用创建 + 组件使用） ----

type iconPage struct{ static bool } // static=fp 基线变体（spin 冻结，相位确定性）

func (pg iconPage) Build(ctx kit.BuildContext) kit.Widget {
	return doc.Page(iconMeta(pg.static))
}

func fixtureInstances(card string) []iconFixture {
	var out []iconFixture
	for _, f := range iconFixtures() {
		if f.Card == card {
			out = append(out, f)
		}
	}
	return out
}

func iconMeta(static bool) doc.Meta {
	return doc.Meta{
		ID:    "icon",
		Title: "Icon 图标",
		What: []string{
			"语义化的矢量图形（对齐 antd Icon / @ant-design/icons 6.x）",
			"三种主题：outlined/filled/twotone；spin 旋转动画（1s/圈 linear）、rotate 静态角度、size/color 类型化直出",
			"自定义图标 component（离线 SVG 注册）；createFromIconfontCN 离线多源（后源覆盖同名，DIFF-001 网络加载平台边界）",
			"双色默认主色=theme colorPrimary，次要色=generate(primary)[0] 派生；setTwoToneColor 全局链",
			"图标目录：842 目录图标（全量注册表 848，CopyrightCircle/DollarCircle 不入目录；官方 icon 总览页形态，IconCard 五态交互）",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic：HomeOutlined / SettingFilled / SmileOutlined / SyncOutlined spin / SmileOutlined rotate=180 / LoadingOutlined。", Build: func(ctx kit.BuildContext) kit.Widget {
				return demoRow(cardBasic, static)
			}},
			{Title: cardTwoTone, Note: "官方 two-tone：SmileTwoTone 默认色 / HeartTwoTone #eb2f96 / CheckCircleTwoTone #52c41a。", Build: func(ctx kit.BuildContext) kit.Widget {
				return demoRow(cardTwoTone, static)
			}},
			{Title: cardCustom, Note: "官方 custom：自定义 HeartIcon(hotpink) / PandaIcon(32px) / component=HomeOutlined / HomeOutlined。", Build: func(ctx kit.BuildContext) kit.Widget {
				return demoRow(cardCustom, static)
			}},
			{Title: cardIconfont, Note: "官方 iconfont：createFromIconfontCN 单源 type 解析（离线 Register 等价，DIFF-001）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return demoRow(cardIconfont, static)
			}},
			{Title: cardScriptURL, Note: "官方 scriptUrl：多源注册，后源覆盖同名类型（javascript/java/shoppingcart/python）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return demoRow(cardScriptURL, static)
			}},
			{Title: cardCatalog, Note: "842 目录图标（注册表 848，官方分类顺序，IconCard 五态交互，滚动查看）。", Build: catalogBuild},
		},
		API: iconAPITable(),
	}
}

// demoRow 摆一个官方 demo 卡的 tracked 实例（官方 Space 横排）。
func demoRow(card string, static bool) kit.Widget {
	fx := fixtureInstances(card)
	items := make([]kit.Widget, 0, len(fx))
	for _, f := range fx {
		p := f.Props
		if static {
			p.Spin = false // fp 基线确定性（spin 动效由 G-17 审计逐帧差断言）
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Icon(p)))
	}
	return kit.RowSpacing(10, items...)
}

// catalogBuild 目录卡摆盘（分组标题 + 6 列网格，fixtures 单源 ID）。
func catalogBuild(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	fx := catalogFixtures()
	var sections []kit.Widget
	group := ""
	var row []kit.Widget
	flush := func() {
		if len(row) > 0 {
			sections = append(sections, kit.RowSpacing(8, row...))
			row = nil
		}
	}
	for i, c := range fx {
		if c.Group != group {
			flush()
			group = c.Group
			sections = append(sections, kit.Text(group, kit.TextSize(13), kit.TextColor(t.ColorTextHeading)))
		}
		row = append(row, kit.TrackedRect(c.ID, kit.IconCard(kit.IconCardProps{
			Name:    c.Name,
			Variant: c.Variant,
			Label:   c.Label,
			Size:    32,
			CardW:   cardW,
			CardH:   cardH,
			OnClick: func(name string) {
				demoCardClicks++
				demoCardLast = name
			},
		})))
		if len(row) == cols || i == len(fx)-1 {
			flush()
		}
	}
	flush()
	return kit.ColumnSpacing(8, sections...)
}

// ---- 入口 ----

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit verification (JSON verdict on stdout)")
	auditReal := flag.Bool("audit", false, "real-window audit: injections+scroll+frames on the live window (report JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane (DEV_MODE §10.1 回归基线): \"baseline\"=capture, \"check\"=numeric diff")
	themeName := flag.String("theme", "default", "theme lane: default|dark|compact|dark-compact (G-08 四象限×三主题)")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "icon", "spec.json")

	registerCustomSVGs()

	if *fpMode != "" {
		fpPath := "examples/kit/icon/testdata/spec_golden/icon_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/icon/testdata/spec_golden/icon_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunIcon(*fpMode, fpPath, *themeName)
			return
		case "restyle":
			// 官方↔我方计算样式对账（官方 JSON 由 spectools styletruth 产出）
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

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(iconPage{}, uitest.ThemeTokens(*themeName), windowW, windowH)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-icon", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit icon — 5 official demos + 842 catalog + API 表",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   true,
	}, iconPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "icon: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		// 审计报告只走临时目录（示例目录不留任何产物；报告随 stdout 全量打印）
		if d, err := os.MkdirTemp("", "gpui-icon-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "icon: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-icon", "ok": true, "demos": 5, "registry": kit.PrimAntdIconCount(), "spec": "v2"})
	fmt.Println(string(raw))
}

// ---- 指纹基线车道（DEV_MODE §10.1，通用 Lane 见 uitest/fingerprint） ----

func fpRunIcon(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-icon-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit icon — fingerprint",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   false,
	}, iconPage{static: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "icon fp: window:", err)
		os.Exit(1)
	}
	go func() {
		os.Exit(fingerprint.Lane(win, mode, fpPath))
	}()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "icon fp: run:", err)
		os.Exit(1)
	}
}
