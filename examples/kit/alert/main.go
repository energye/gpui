//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Alert 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// banner/loop-banner（DIFF-005）/error-boundary（DIFF-006）/
// component-token（F6）/style-class（C11）/_semantic（工具）挂账；
// smooth-closed：关闭做 max-height/opacity 收起，结束后 AfterClose。
//
//	go run ./examples/kit/alert [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	alertBasic  = "基本"
	alertDesc   = "含有辅助性文字介绍"
	alertIcon   = "图标"
	alertFilled = "无边框"
	alertCustom = "自定义标题/图标与对齐"
	alertBanner = "横幅"
)

var (
	alertCloseCount      int
	alertAfterCloseCount int
)

type alertFixture struct {
	ID    string
	Demo  string
	Props kit.AlertProps
}

func alertFixtures() []alertFixture {
	fx := []alertFixture{
		{Demo: alertBasic, Props: kit.AlertProps{Title: "Success Text", Type: kit.AlertTypeSuccess}},
		{Demo: alertBasic, Props: kit.AlertProps{Title: "Info Text", Type: kit.AlertTypeInfo}},
		{Demo: alertBasic, Props: kit.AlertProps{Title: "Warning Text", Type: kit.AlertTypeWarning}},
		{Demo: alertBasic, Props: kit.AlertProps{Title: "Error Text", Type: kit.AlertTypeError}},
		{Demo: alertDesc, Props: kit.AlertProps{Title: "Success Text", Type: kit.AlertTypeSuccess,
			Description: "Success Description Success Description Success Description"}},
		{Demo: alertDesc, Props: kit.AlertProps{Title: "Info Text", Type: kit.AlertTypeInfo,
			Description: "Info Description Info Description Info Description Info Description"}},
		{Demo: alertDesc, Props: kit.AlertProps{Title: "Warning Text", Type: kit.AlertTypeWarning,
			Description: "Warning Description Warning Description Warning Description Warning Description"}},
		{Demo: alertDesc, Props: kit.AlertProps{Title: "Error Text", Type: kit.AlertTypeError,
			Description: "Error Description Error Description Error Description Error Description"}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Success Tips", Type: kit.AlertTypeSuccess, ShowIcon: true}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Informational Notes", Type: kit.AlertTypeInfo, ShowIcon: true}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Warning", Type: kit.AlertTypeWarning, ShowIcon: true}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Error", Type: kit.AlertTypeError, ShowIcon: true}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Success Text", Type: kit.AlertTypeSuccess, ShowIcon: true,
			Description: "Detailed description and advice about successful copywriting."}},
		{Demo: alertFilled, Props: kit.AlertProps{Title: "Info Text", Type: kit.AlertTypeInfo, Variant: kit.AlertVariantFilled}},
		{Demo: alertBanner, Props: kit.AlertProps{Title: "Warning text", Banner: true}},
		{Demo: alertBanner, Props: kit.AlertProps{Title: "Very long warning text warning text text text text text text text", Banner: true, Closable: true}},
		{Demo: alertBanner, Props: kit.AlertProps{Title: "Warning text without icon", Banner: true, ShowIcon: false, ShowIconSet: true}},
		{Demo: alertBanner, Props: kit.AlertProps{Title: "Error text", Type: kit.AlertTypeError, Banner: true}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("alert#%d", i)
	}
	return fx
}

// closableFixtures 真窗交互面（closable demo：点击关闭计数）。
func closableFixtures() []alertFixture {
	fx := []alertFixture{
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Closable Alert", Type: kit.AlertTypeInfo,
			ShowIcon: true, Closable: true, TrackID: "alert-close#0",
			OnClose: func() { alertCloseCount++ }, AfterClose: func() { alertAfterCloseCount++ }}},
		{Demo: alertIcon, Props: kit.AlertProps{Title: "Close Text Alert", Type: kit.AlertTypeWarning,
			Closable: true, CloseText: "Close Now", TrackID: "alert-close#1",
			OnClose: func() { alertCloseCount++ }, AfterClose: func() { alertAfterCloseCount++ }}},
	}
	for i := range fx {
		fx[i].ID = fmt.Sprintf("alert-close#%d", i)
	}
	return fx
}

func customFixtures() []alertFixture {
	return []alertFixture{
		{ID: "alert-custom#0", Demo: alertCustom, Props: kit.AlertProps{
			Type: kit.AlertTypeSuccess, Title: "Custom icon",
			IconWidget: kit.Icon(kit.IconProps{Name: "smile", Variant: "outlined", Size: 14, SizeSet: true}),
		}},
		{ID: "alert-custom#1", Demo: alertCustom, Props: kit.AlertProps{
			Type: kit.AlertTypeInfo, Title: "Plain title ignored",
			TitleWidget: kit.Text("Rich Title", kit.TextWeight(600)),
		}},
		{ID: "alert-custom#2", Demo: alertCustom, Props: kit.AlertProps{
			Type: kit.AlertTypeWarning, ShowIcon: true, Closable: true,
			Title:       "Long alert title wraps when the container is narrow enough.",
			Description: "Alignment styles: root flex-start, icon/close margin-top.",
			Styles:      kit.AlertStyles{RootAlign: "flex-start", IconMarginTop: 4, CloseMarginTop: 5, ActionMarginTop: 2},
			Action:      kit.Text("Action"),
			CloseIcon:   kit.Icon(kit.IconProps{Name: "close-circle", Variant: "outlined", Size: 12, SizeSet: true}),
		}},
	}
}

func allFixtures() []alertFixture {
	return append(append(alertFixtures(), closableFixtures()...), customFixtures()...)
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for _, f := range allFixtures() {
		r := kit.ResolveAlert(tokens, f.Props)
		out[f.ID+".type"] = r.Type
		out[f.ID+".bg"] = r.Bg
		out[f.ID+".icon_color"] = r.IconColor
		out[f.ID+".border_color"] = r.BorderColor
		out[f.ID+".pad_v"] = r.PadV
		out[f.ID+".pad_h"] = r.PadH
		out[f.ID+".desc_pad_v"] = r.WithDescPadV
		out[f.ID+".desc_pad_h"] = r.WithDescPadH
		out[f.ID+".icon_size"] = r.IconSize
		out[f.ID+".desc_icon_size"] = r.DescIconSize
		out[f.ID+".has_desc"] = r.HasDescription
		out[f.ID+".closable"] = f.Props.Closable
		out[f.ID+".banner"] = f.Props.Banner
		out[f.ID+".radius"] = r.Radius
		out[f.ID+".show_icon"] = f.Props.ShowIcon || (f.Props.Banner && !f.Props.ShowIconSet)
	}
	out["alert.close_count"] = float64(alertCloseCount)
	out["alert.after_close_count"] = float64(alertAfterCloseCount)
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

type alertPage struct{}

func (alertPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(alertPageMeta()) }

func alertPageMeta() doc.Meta {
	return doc.Meta{
		ID: "alert", Title: "Alert 警告提示",
		What: []string{
			"警告提示（对齐 antd Alert 6.5.1：success/info/warning/error 四态 × outlined/filled）",
			"icon 四态 filled 图标 + 自定义；title/description 双段（with-description 大图标+fontSizeLG）",
			"closable 关闭交互（CloseOutlined/closeText；点击移除+OnClose）",
			"banner：无边框/圆角 0、默认 warning+图标；loop-banner 为第三方 Marquee 组合演示，不做组件 API；error-boundary/component-token 保留",
		},
		Demos: []doc.Demo{
			{Title: alertBasic, Note: "官方 basic：四态无图标。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertBasic) }},
			{Title: alertDesc, Note: "官方 description：四态带描述。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertDesc) }},
			{Title: alertIcon, Note: "官方 icon/closable：图标+关闭交互。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertIcon) }},
			{Title: alertFilled, Note: "官方 filled：填充变体。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertFilled) }},
			{Title: alertCustom, Note: "官方 custom-icon/custom-title-alignment：TitleWidget/IconWidget 槽 + root/icon/close/action 对齐 typed styles。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertCustom) }},
			{Title: alertBanner, Note: "官方 banner：无边框零圆角、默认 warning+图标、可关闭。", Build: func(ctx kit.BuildContext) kit.Widget { return alertCol(alertBanner) }},
		},
		API: alertAPITable(),
	}
}

func alertCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range allFixtures() {
		if f.Demo != demo {
			continue
		}
		// 只定宽；高度交给组件（官方块级 auto：标题 22 + padding 8×2 = 38）。
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(600, 0, kit.Alert(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "alert", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/alert/testdata/spec_golden/alert_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/alert/testdata/spec_golden/alert_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAlert(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(alertPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-alert", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit alert — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, alertPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "alert: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-alert-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "alert: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-alert", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAlert(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-alert-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit alert — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, alertPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "alert fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "alert fp: run:", err)
		os.Exit(1)
	}
}
