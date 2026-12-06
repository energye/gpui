//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Button×Empty/Result 组合验证窗（组合窗独立类别）：官方 Empty customize 的
// footer Button 与 Result Error 的 extra Buttons 在真实组合下可点击、命中不
// 外溢；单件组件窗按一窗一种纪律不引 Button，本窗补齐组合面。
//
//	go run ./examples/kit/composition-empty-result [-spec-auto|--audit|-fp baseline|check]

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
	cperEmpty  = "Empty×Button（官方 customize）"
	cperResult = "Result×Button（官方 error extra）"
)

var (
	cperEmptyClicks int
	cperGoClicks    int
	cperHomeClicks  int
)

func cperEmptyDemo() kit.Widget {
	btn := kit.DefaultButtonProps()
	btn.Title = "Create Now"
	btn.TrackID = "cper-empty-btn"
	btn.OnTap = func() { cperEmptyClicks++ }

	h60 := 60.0
	empty := kit.Empty(kit.EmptyProps{
		Image:       kit.EmptyImageSimple,
		Description: "Customize Description",
		Styles:      kit.EmptyStyles{ImageHeight: &h60},
		Footer:      kit.TrackedRect("cper-empty-btn", kit.Button(btn)),
	})
	return kit.TrackedRect("cper-empty", kit.SizedBox(420, 0, empty))
}

func cperResultDemo() kit.Widget {
	goBtn := kit.DefaultButtonProps()
	goBtn.Title = "Go Back"
	goBtn.Color = kit.ButtonColorDefault
	goBtn.Variant = kit.ButtonVariantOutlined
	goBtn.TrackID = "cper-result-go"
	goBtn.OnTap = func() { cperGoClicks++ }

	homeBtn := kit.DefaultButtonProps()
	homeBtn.Title = "Back Home"
	homeBtn.TrackID = "cper-result-home"
	homeBtn.OnTap = func() { cperHomeClicks++ }

	result := kit.Result(kit.ResultProps{
		Status:   kit.ResultStatusError,
		Title:    "Submission Failed",
		SubTitle: "Please check and modify the following information before resubmitting.",
		Extra: kit.RowSpacing(8,
			kit.TrackedRect("cper-result-go", kit.Button(goBtn)),
			kit.TrackedRect("cper-result-home", kit.Button(homeBtn)),
		),
	})
	return kit.TrackedRect("cper-result", kit.SizedBox(640, 0, result))
}

type cperPage struct{}

func (cperPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(cperMeta()) }

func cperMeta() doc.Meta {
	return doc.Meta{
		ID: "composition-empty-result", Title: "Button×Empty/Result 组合验证",
		What: []string{
			"组合验证窗（独立类别）：验证 Empty footer Button 与 Result extra Buttons 在真实布局中可点击、命中不外溢",
			"官方 Empty customize：footer 放 Button（单件窗按一窗一种纪律不引他组件，本窗补组合面）",
			"官方 Result error：extra 区两个 Button（默认/主按钮）组合排版与点击",
			"契约：按钮命中只触发自身 OnTap，不穿透到 Empty/Result 本体",
		},
		Demos: []doc.Demo{
			{Title: cperEmpty, Note: "Empty footer Button：点击 Create Now 计数 +1。", Build: func(ctx kit.BuildContext) kit.Widget { return cperEmptyDemo() }},
			{Title: cperResult, Note: "Result extra Buttons：Go Back / Back Home 分别命中。", Build: func(ctx kit.BuildContext) kit.Widget { return cperResultDemo() }},
		},
		API: []doc.APIRow{
			{Name: "组合契约：Empty footer Button", Type: "行为", Default: "-", Desc: "Empty footer 槽承载 Button，按钮独立命中且不改变 Empty 状态"},
			{Name: "组合契约：Result extra Buttons", Type: "行为", Default: "-", Desc: "Result extra 槽内多个 Button 组合排位，间距 marginXS=8"},
			{Name: "组合契约：点击不外溢", Type: "行为", Default: "-", Desc: "按钮点击只触发自身 OnTap，不穿透到父组件"},
		},
	}
}

type cperHeadless struct{ tokens theme.Tokens }

func cperFacts() map[string]any {
	return map[string]any{
		"cper.empty.has_footer":   true,
		"cper.empty.clicks":       float64(cperEmptyClicks),
		"cper.result.extra_count": 2.0,
		"cper.result.go_clicks":   float64(cperGoClicks),
		"cper.result.home_clicks": float64(cperHomeClicks),
	}
}

func (c cperHeadless) Facts() map[string]any            { return cperFacts() }
func (c cperHeadless) ScrollY() float64                 { return 0 }
func (c cperHeadless) InjectPointer(input.PointerEvent) {}
func (c cperHeadless) InjectKey(input.KeyEvent)         {}

type cperReal struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c cperReal) Facts() map[string]any               { return cperFacts() }
func (c cperReal) ScrollY() float64                    { return c.win.PageScrollY() }
func (c cperReal) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c cperReal) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "composition-empty-result", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/composition-empty-result/testdata/spec_golden/composition_empty_result_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/composition-empty-result/testdata/spec_golden/composition_empty_result_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			cfg := kit.AppConfig{Name: "kit-composition-empty-result-fp", Theme: uitest.ThemeTokens(*themeName)}
			app := kit.NewApp(cfg)
			defer app.Close()
			win, err := app.NewWindow(kit.WindowOptions{Title: "gpui composition empty/result — fingerprint", Width: windowW, Height: windowH, Decorations: true, Resizable: false}, cperPage{})
			if err != nil {
				fmt.Fprintln(os.Stderr, "composition-empty-result fp: window:", err)
				os.Exit(1)
			}
			go func() { os.Exit(fingerprint.Lane(win, *fpMode, fpPath)) }()
			if err := app.Run(); err != nil {
				fmt.Fprintln(os.Stderr, "composition-empty-result fp: run:", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(cperHeadless{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(cperPage{}, uitest.ThemeTokens(*themeName), windowW, 4000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-composition-empty-result", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit composition — Button×Empty/Result", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, cperPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "composition-empty-result: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-cper-audit"); err == nil {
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
			rep, err := uitest.RunReal(win, cperReal{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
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
		fmt.Fprintln(os.Stderr, "composition-empty-result: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "composition-empty-result", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}
