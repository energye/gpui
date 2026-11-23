//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Modal 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// confirm 静态(DIFF-001)/web 专属(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/modal [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	mdBasic = "基本"
	mdWidth = "自定义宽度"
	mdCenter = "垂直居中"
	mdMask  = "无遮罩"
)

var mdOkCount int

type mdFixture struct {
	ID    string
	Demo  string
	Props kit.ModalProps
}

func mdFixtures() []mdFixture {
	def := kit.DefaultModalProps()

	f0 := def
	f0.TrackID = "md#0"
	f0.Open = true
	f0.OpenSet = true
	f0.Title = "Basic Modal"
	f0.Content = "Some contents..."
	f0.Width = 520
	f0.WidthSet = true
	f0.OnOk = func() { mdOkCount++ }

	f1 := def
	f1.TrackID = "md#1"
	f1.Open = true
	f1.OpenSet = true
	f1.Title = "Width Modal"
	f1.Width = 800
	f1.WidthSet = true

	f2 := def
	f2.TrackID = "md#2"
	f2.Open = true
	f2.OpenSet = true
	f2.Title = "Centered"
	f2.Centered = true

	f3 := def
	f3.TrackID = "md#3"
	f3.Open = true
	f3.OpenSet = true
	f3.Title = "No Mask"
	f3.Mask = false
	f3.MaskSet = true

	return []mdFixture{
		{ID: "md#0", Demo: mdBasic, Props: f0},
		{ID: "md#1", Demo: mdWidth, Props: f1},
		{ID: "md#2", Demo: mdCenter, Props: f2},
		{ID: "md#3", Demo: mdMask, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range mdFixtures() {
		id := fmt.Sprintf("md#%d.", i)
		out[id+"width"] = f.Props.Width
		out[id+"centered"] = f.Props.Centered
		out[id+"mask"] = f.Props.Mask
		inst := kit.BuildModal(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		pr := inst.PanelRect()
		out[id+"panel_w"] = pr.W
		out[id+"panel_h"] = pr.H
		out[id+"is_open"] = inst.IsOpen()
	}
	out["md.ok_count"] = float64(mdOkCount)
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

type mdPage struct{}

func (mdPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(mdPageMeta()) }

func mdPageMeta() doc.Meta {
	return doc.Meta{
		ID: "modal", Title: "Modal 对话框",
		What: []string{
			"对话框（对齐 antd Modal 6.5.1：遮罩 + 面板 + title/content/footer 按钮）",
			"几何复用 G1 ComputeModalHostPanel：width=520、radius=borderRadiusLG=8、mask=colorBgMask、按钮高 32",
			"实例模式：全屏遮罩 + 面板（ok/cancel/mask 点击分区）；Build 注册 modal 浮层计数（K4）",
			"未实现：confirm 静态方法(G1 宿主)/web 专属 portal/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: mdBasic, Note: "官方 basic：title+content+页脚。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdBasic) }},
			{Title: mdWidth, Note: "官方 width：宽 800。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdWidth) }},
			{Title: mdCenter, Note: "官方 centered：垂直居中。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdCenter) }},
			{Title: mdMask, Note: "官方 mask=false：无遮罩。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdMask) }},
		},
		API: modalAPITable(),
	}
}

func mdRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range mdFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Modal(f.Props)))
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
	specPath := filepath.Join("examples", "kit", "modal", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/modal/testdata/spec_golden/modal_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/modal/testdata/spec_golden/modal_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunModal(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(mdPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-modal", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit modal — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, mdPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "modal: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-md-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "modal: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-modal", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunModal(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-modal-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit modal — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, mdPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "modal fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "modal fp: run:", err)
		os.Exit(1)
	}
}
