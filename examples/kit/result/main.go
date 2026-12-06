//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Result 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// _semantic（工具）/component-token（F6）/style-class（C11 classNames）挂账；
// extra Button 形态待 F2（静态文本保语义面）。
//
//	go run ./examples/kit/result [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	// 官方 demo h3 标题（demo md title，英文主体）。
	resultSuccess    = "Success"
	resultErrorDemo  = "Error" // 官方读数面 antd-style 依赖不入 styletruth
	resultInfo       = "Info"
	resultWarning    = "Warning"
	result403        = "403"
	result404        = "404"
	result500        = "500"
	resultCustomIcon = "自定义 icon"
	resultToken      = "组件 Token"
)

type resultFixture struct {
	ID    string
	Demo  string
	Props kit.ResultProps
}

func resultFixtures() []resultFixture {
	fx := []resultFixture{
		{Demo: resultSuccess, Props: kit.ResultProps{
			Status:   kit.ResultStatusSuccess,
			Title:    "Successfully Purchased Cloud Server ECS!",
			SubTitle: "Order number: 2017182818828182881 Cloud server configuration takes 1-5 minutes, please wait.",
			Extra:    kit.RowSpacing(8, kit.Text("Go Console"), kit.Text("Buy Again")),
		}},
		{Demo: resultErrorDemo, Props: kit.ResultProps{
			Status:   kit.ResultStatusError,
			Title:    "Submission Failed",
			SubTitle: "Please check and modify the following information before resubmitting.",
			Extra:    kit.RowSpacing(8, kit.Text("Go Console"), kit.Text("Buy Again")),
		}},
		{Demo: resultInfo, Props: kit.ResultProps{
			Status: kit.ResultStatusInfo,
			Title:  "Your operation has been executed",
			Extra:  kit.Text("Go Console"),
		}},
		{Demo: resultWarning, Props: kit.ResultProps{
			Status: kit.ResultStatusWarning,
			Title:  "There are some problems with your operation.",
			Extra:  kit.Text("Go Console"),
		}},
		{Demo: result404, Props: kit.ResultProps{
			Status:   kit.ResultStatus404,
			Title:    "404",
			SubTitle: "Sorry, the page you visited does not exist.",
			Extra:    kit.Text("Back Home"),
		}},
		{Demo: result403, Props: kit.ResultProps{
			Status:   kit.ResultStatus403,
			Title:    "403",
			SubTitle: "Sorry, you are not authorized to access this page.",
			Extra:    kit.Text("Back Home"),
		}},
		{Demo: result500, Props: kit.ResultProps{
			Status:   kit.ResultStatus500,
			Title:    "500",
			SubTitle: "Sorry, something went wrong.",
			Extra:    kit.Text("Back Home"),
		}},
		{Demo: resultCustomIcon, Props: kit.ResultProps{
			Status: kit.ResultStatusInfo,
			Icon:   "smile",
			Title:  "Great, we have done all the operations!",
			Extra:  kit.Text("Next"),
		}},
	}
	tf, sf, ifs, em := 30.0, 16.0, 48.0, 8.0
	fx = append(fx, resultFixture{Demo: resultToken, Props: kit.ResultProps{
		Status:   kit.ResultStatusSuccess,
		Title:    "Custom Token Result",
		SubTitle: "titleFontSize=30 / subtitleFontSize=16 / iconFontSize=48 / extraMargin=8",
		Extra:    kit.Text("Go Console"),
		Styles: kit.ResultStyles{
			TitleFontSize: &tf, SubTitleFontSize: &sf, IconFontSize: &ifs, ExtraMarginTop: &em,
		},
	}})
	for i := range fx {
		fx[i].ID = fmt.Sprintf("result#%d", i)
	}
	return fx
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range resultFixtures() {
		r := kit.ResolveResult(tokens, f.Props)
		out[fmt.Sprintf("result#%d.status", i)] = r.Status
		out[fmt.Sprintf("result#%d.kind", i)] = r.Kind
		out[fmt.Sprintf("result#%d.icon_name", i)] = r.IconName
		out[fmt.Sprintf("result#%d.icon_color", i)] = r.IconColor
		out[fmt.Sprintf("result#%d.title_color", i)] = r.TitleColor
		out[fmt.Sprintf("result#%d.title_font", i)] = r.TitleFontSize
		out[fmt.Sprintf("result#%d.subtitle_font", i)] = r.SubTitleFontSize
		out[fmt.Sprintf("result#%d.icon_font", i)] = r.IconFontSize
		out[fmt.Sprintf("result#%d.extra_margin", i)] = r.ExtraMarginTop
		out[fmt.Sprintf("result#%d.icon_font_size", i)] = r.IconFontSize
		out[fmt.Sprintf("result#%d.title_font_size", i)] = r.TitleFontSize
		out[fmt.Sprintf("result#%d.title_line_height", i)] = r.TitleLineHeight
		out[fmt.Sprintf("result#%d.subtitle_font_size", i)] = r.SubTitleFontSize
		out[fmt.Sprintf("result#%d.root_pad_v", i)] = r.RootPadV
		out[fmt.Sprintf("result#%d.root_pad_h", i)] = r.RootPadH
		out[fmt.Sprintf("result#%d.body_pad_h", i)] = r.BodyPadH
		out[fmt.Sprintf("result#%d.extra_margin_top", i)] = r.ExtraMarginTop
		out[fmt.Sprintf("result#%d.image_w", i)] = r.ImageW
		out[fmt.Sprintf("result#%d.image_h", i)] = r.ImageH
		out[fmt.Sprintf("result#%d.has_title", i)] = r.HasTitle
		out[fmt.Sprintf("result#%d.has_subtitle", i)] = r.HasSubTitle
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

type resultPage struct{}

func (resultPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(resultPageMeta()) }

func resultPageMeta() doc.Meta {
	return doc.Meta{
		ID: "result", Title: "Result 结果页",
		What: []string{
			"结果反馈页（对齐 antd Result 6.5.1：success/error/info/warning 四态 icon + 404/403/500 插画）",
			"iconFontSize=fontSizeHeading3×3=72；title fontSizeHeading3=24 + lineHeightHeading3；body colorFillAlter",
			"404/500/403 内置插画矢量直绘（官方 tsx verbatim 提取，实色产品插画）",
			"未实现：extra Button（F2）/component-token（F6）/style-class classNames（C11）/_semantic（工具）",
		},
		Demos: []doc.Demo{
			{Title: resultSuccess, Note: "官方 success：CheckCircleFilled + extra。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultSuccess) }},
			{Title: resultErrorDemo, Note: "官方 error：CloseCircleFilled + extra。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultErrorDemo) }},
			{Title: resultInfo, Note: "官方 info：默认 status。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultInfo) }},
			{Title: resultWarning, Note: "官方 warning：ExclamationCircleFilled。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultWarning) }},
			{Title: result404, Note: "官方 404：内置插画 250 宽等比。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(result404) }},
			{Title: result403, Note: "官方 403：内置插画。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(result403) }},
			{Title: result500, Note: "官方 500：内置插画。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(result500) }},
			{Title: resultCustomIcon, Note: "官方 customIcon：icon 覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultCustomIcon) }},
			{Title: resultToken, Note: "官方 componentToken：Title/Subtitle/Icon 字号与 extra 间距经 ResultStyles 等价覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return resultCol(resultToken) }},
		},
		API: resultAPITable(),
	}
}

func resultCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range resultFixtures() {
		if f.Demo != demo {
			continue
		}
		// 只定宽度：高度由组件自然布局决定（示例不再硬编码高度——此前算术与组件
		// 折叠语义脱节，是 result 高度对账 Δ 的来源之一）。
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(600, 0, kit.Result(f.Props))))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "result", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/result/testdata/spec_golden/result_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/result/testdata/spec_golden/result_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunResult(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(resultPage{}, uitest.ThemeTokens(*themeName), windowW, 12000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-result", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit result — 8 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, resultPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "result: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-result-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "result: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-result", "ok": true, "demos": 8, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunResult(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-result-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit result — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, resultPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "result fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "result fp: run:", err)
		os.Exit(1)
	}
}
