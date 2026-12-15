//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// ConfigProvider 示例窗（组件真窗·探针）：ConfigProvider 无自有外观，用「探针内容」
// 读取被注入的 ctx（theme/size/direction/locale/disabled/variant）并以基础 Text/色块
// 呈现，守一窗一种白名单。官方 wave/holderRender 另挂 DIFF（web ripple / 依赖 message·modal）。
// 组合验证窗（ConfigProvider×消费者）另建。
//
//	go run ./examples/kit/config-provider [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	cpLocale    = "国际化"
	cpDirection = "方向"
	cpSize      = "组件尺寸"
	cpTheme     = "主题"
	cpDisabled  = "禁用"
	cpVariant   = "全局外观"
)

// cpSeen captures ctx values read by a probe inside a ConfigProvider subtree.
type cpSeen struct {
	locale, size, dir, variant string
	disabled                   bool
	primary, bgc               theme.Color
	seen                       bool
}

var cpSeenMap = map[string]*cpSeen{}

func fmtBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// cpProbe reads the injected ctx via the public BuildContext and renders it with
// whitelist pieces (Text + a DecoratedBox color swatch). Observation, not behavior.
func cpProbe(id string) kit.Widget {
	s := &cpSeen{}
	cpSeenMap[id] = s
	return kit.Stateless(func(ctx kit.BuildContext) kit.Widget {
		sc := ctx.ScopeCtx()
		th := ctx.Theme()
		s.locale = ctx.Locale()
		s.size = string(ctx.Size())
		s.dir = string(ctx.Dir())
		s.disabled = ctx.Disabled()
		s.variant = string(sc.Variant)
		s.primary = th.ColorPrimary
		s.bgc = th.ColorBgContainer
		s.seen = true
		swatch := kit.DecoratedBox(kit.PrimDecorSpec{
			FixedW: 120, FixedH: 40, Bg: th.ColorPrimary, Border: th.ColorSplit, BorderWidth: 1, Radius: th.RadiusLG,
		}, kit.SizedBox(120, 40, nil))
		return kit.Padding(kit.EdgeInsetsAll(12), kit.ColumnSpacing(6,
			kit.Text("locale = "+s.locale, kit.TextSize(th.FontSizeSM), kit.TextColor(th.ColorText)),
			kit.Text("size="+s.size+"  dir="+s.dir+"  disabled="+fmtBool(s.disabled)+"  variant="+s.variant,
				kit.TextSize(th.FontSizeSM), kit.TextColor(th.ColorTextSecondary)),
			swatch,
		))
	})
}

type cpDemoDef struct {
	ID, Title, Note string
	Build           func(ctx kit.BuildContext) kit.Widget
}

func cpDemos() []cpDemoDef {
	return []cpDemoDef{
		// 消费者实测卡置顶：禁用按钮须在首屏内（disabled-no-op 需基线稳定、免滚动）。
		{ID: "cc-disabled", Title: ccDisabledTitle, Note: "真 Button 在 componentDisabled 下点击零变化（真窗 disabled-no-op）。", Build: func(ctx kit.BuildContext) kit.Widget { return ccDisabledDemo() }},
		{ID: "locale", Title: cpLocale, Note: "官方 locale：注入 en-US，子树 locale 跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			return kit.TrackedRect("cp-locale", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("locale"), Locale: "en-US", LocaleSet: true}))
		}},
		{ID: "direction", Title: cpDirection, Note: "官方 direction：注入 rtl，子树方向跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			return kit.TrackedRect("cp-direction", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("direction"), Direction: kit.Direction("rtl"), DirectionSet: true}))
		}},
		{ID: "size", Title: cpSize, Note: "官方 componentSize：注入 large，子树尺寸档跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			return kit.TrackedRect("cp-size", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("size"), Size: kit.SizeType("large"), SizeSet: true}))
		}},
		{ID: "theme", Title: cpTheme, Note: "官方 theme：注入暗色 Tokens，子树主题/文字/色块跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			dark := theme.DarkTokens()
			return kit.TrackedRect("cp-theme", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("theme"), Theme: &dark}))
		}},
		{ID: "disabled", Title: cpDisabled, Note: "componentDisabled：注入禁用，子树 disabled 跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			d := true
			return kit.TrackedRect("cp-disabled", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("disabled"), ComponentDisabled: &d}))
		}},
		{ID: "variant", Title: cpVariant, Note: "variant：注入 filled，子树输入外观档跟随。", Build: func(ctx kit.BuildContext) kit.Widget {
			return kit.TrackedRect("cp-variant", kit.ConfigProvider(kit.ConfigProviderProps{Child: cpProbe("variant"), Variant: kit.ScopeVariantType("filled"), VariantSet: true}))
		}},
		// —— 消费者实测（ConfigProvider×真组件）：真窗断言 ctx 消费者端到端 ——
		{ID: "cc-size", Title: ccSizeTitle, Note: "真组件在 componentSize=large/small 下的触发框高度档（真窗几何断言，default 主题）。", Build: func(ctx kit.BuildContext) kit.Widget { return ccSizeDemo() }},
		{ID: "cc-variant", Title: ccVariantTitle, Note: "真 Select 在 variant=filled 下底色=colorFillAlter（真窗色占比断言，default 主题）。", Build: func(ctx kit.BuildContext) kit.Widget { return ccVariantDemo() }},
		{ID: "cc-locale", Title: ccLocaleTitle, Note: "真 Transfer/List 在 locale=en-US 下文案（真窗文本断言）。", Build: func(ctx kit.BuildContext) kit.Widget { return ccLocaleDemo() }},
	}
}

func namespacedFacts() map[string]any {
	out := map[string]any{}
	for id, s := range cpSeenMap {
		out["cp."+id+".locale"] = s.locale
		out["cp."+id+".size"] = s.size
		out["cp."+id+".dir"] = s.dir
		out["cp."+id+".variant"] = s.variant
		dis := 0
		if s.disabled {
			dis = 1
		}
		out["cp."+id+".disabled"] = dis
		out["cp."+id+".primary"] = fmt.Sprintf("#%02x%02x%02x", int(s.primary.R*255+0.5), int(s.primary.G*255+0.5), int(s.primary.B*255+0.5))
		out["cp."+id+".bgc"] = fmt.Sprintf("#%02x%02x%02x", int(s.bgc.R*255+0.5), int(s.bgc.G*255+0.5), int(s.bgc.B*255+0.5))
		lum := 0.2126*s.bgc.R + 0.7152*s.bgc.G + 0.0722*s.bgc.B
		darkbg := 0
		if lum < 0.5 {
			darkbg = 1
		}
		out["cp."+id+".darkbg"] = darkbg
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

func (c realController) Facts() map[string]any {
	out := namespacedFacts()
	if c.win != nil {
		out["cp.popup_count"] = float64(c.win.Popups().Len())
	}
	return out
}
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type cpPage struct{}

func (cpPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(cpPageMeta(ctx)), kit.PopupHost{})
}

func cpPageMeta(ctx kit.BuildContext) doc.Meta {
	var cards []doc.Demo
	for _, d := range cpDemos() {
		dd := d
		cards = append(cards, doc.Demo{Title: dd.Title, Note: dd.Note, Build: func(ctx kit.BuildContext) kit.Widget { return dd.Build(ctx) }})
	}
	return doc.Meta{
		ID: "config-provider", Title: "ConfigProvider 全局化配置",
		What: []string{
			"全局化配置（对齐 antd ConfigProvider 6.5.1：为子树注入 theme / componentSize / direction / locale / componentDisabled / variant / 浮层容器 / renderEmpty / holderRender）",
			"ConfigProvider 无自有外观：本体只透传 children；效果经子树 ctx 继承（InheritedWidget 等价）下达。本窗用探针内容读取注入的 ctx 并以基础 Text/色块呈现（守一窗一种白名单）",
			"未做：自定义波纹 wave（web ripple，C11）；静态方法 holderRender（依赖 message·modal·notification G1/G2）；prefixCls/iconPrefixCls/csp（无 CSS/DOM，C11）",
		},
		Demos: cards,
		API:   configProviderAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "config-provider", "spec.json")
	if *fpMode != "" {
		fpPath := "examples/kit/config-provider/testdata/spec_golden/config_provider_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/config-provider/testdata/spec_golden/config_provider_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunConfigProvider(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(cpPage{}, uitest.ThemeTokens(*themeName), windowW, 4000)
			}, specPath, *themeName, os.Stdout))
	}
	cfg := kit.AppConfig{Name: "kit-config-provider", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit config-provider — 探针卡 + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, cpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "config-provider: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cp-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "config-provider: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F6-config-provider", "ok": true, "demos": len(cpDemos()), "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunConfigProvider(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-config-provider-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit config-provider — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, cpPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "config-provider fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "config-provider fp: run:", err)
		os.Exit(1)
	}
}
