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
	"strings"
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
	mdWidth = "自定义模态的宽度"
)

// 官方 basic 内容为三段 <p>Some contents...</p>（面板高由内容驱动 218/190）。
const mdBody = "Some contents...\nSome contents...\nSome contents..."

var (
	mdOkCount     int
	mdCancelCount int
)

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
	f0.Content = mdBody
	f0.Width = 520
	f0.WidthSet = true
	f0.OnOk = func() { mdOkCount++ }
	f0.OnCancel = func() { mdCancelCount++ }

	f1 := def
	f1.TrackID = "md#1"
	f1.Open = true
	f1.OpenSet = true
	f1.Title = "Modal 1000px width"
	f1.Content = mdBody
	f1.Width = 1000
	f1.WidthSet = true
	f1.Centered = true
	f1.OnOk = func() { mdOkCount++ }
	f1.OnCancel = func() { mdCancelCount++ }

	return []mdFixture{
		{ID: "md#0", Demo: mdBasic, Props: f0},
		{ID: "md#1", Demo: mdWidth, Props: f1},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ch := kit.ResolveModalChrome(tokens)
	for i, f := range mdFixtures() {
		id := fmt.Sprintf("md#%d.", i)
		inst := kit.BuildModal(kit.DefaultScopeCtx().WithTheme(tokens), f.Props)
		lay := inst.Layout()
		out[id+"width"] = f.Props.Width
		out[id+"centered"] = f.Props.Centered
		out[id+"mask"] = f.Props.Mask
		out[id+"is_open"] = inst.IsOpen()
		out[id+"panel_x"] = lay.X
		out[id+"panel_y"] = lay.Y
		out[id+"panel_w"] = lay.W
		out[id+"panel_h"] = lay.H
		out[id+"pad_top"] = lay.PadTop
		out[id+"pad_left"] = lay.PadLeft
		out[id+"header_h"] = lay.Header.Max.Y - lay.Header.Min.Y
		out[id+"title_font"] = ch.HeaderFontSize
		out[id+"footer_h"] = lay.Footer.Max.Y - lay.Footer.Min.Y
		out[id+"btn_h"] = ch.ButtonHeight
		out[id+"btn_pad"] = ch.ButtonPadH
		out[id+"btn_radius"] = ch.ButtonRadius
		out[id+"btn_gap"] = ch.ButtonGap
		out[id+"close_size"] = ch.CloseSize
		out[id+"ok_primary"] = f.Props.OkType == "primary"
		out[id+"lines"] = float64(len(strings.Split(f.Props.Content, "\n")))
	}
	out["md.ok_count"] = float64(mdOkCount)
	out["md.cancel_count"] = float64(mdCancelCount)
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
			"对话框（对齐 antd Modal 6.5.1：遮罩 + 内容驱动面板 + title/body/footer）",
			"几何：面板宽 520、圆角 8、内容内距 20/24、header 24(标题 16/24)+8、footer 32(按钮高 32/内距 15/圆角 6/间距 8)",
			"面板高由内容决定（三段正文 → 218；compact → 190）；onOk/onCancel/遮罩/Esc 只回调，开合由使用方控制",
			"未实现：confirm 静态方法(G1 宿主)/web 专属 portal/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: mdBasic, Note: "官方 basic：标题 + 三段正文 + 页脚。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdBasic) }},
			{Title: mdWidth, Note: "官方 width：宽 1000 + 垂直居中。", Build: func(ctx kit.BuildContext) kit.Widget { return mdRow(mdWidth) }},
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
		Title: "gpui kit modal — 2 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-modal", "ok": true, "demos": 2, "spec": "v2"})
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
