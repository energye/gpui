//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// App 示例窗：doc 标准窗 + App.useApp() 等价控制器（message/notification/modal）。
// antd 名 App 与 kit 运行时类型 App 冲突 → 组件名 AppShell（语义等价 antd <App>）。
//
//	go run ./examples/kit/app [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	cpBasic  = "基本用法"
	cpConfig = "Hooks 配置"
)

// appFixtures returns the two demo wrappers bound to per-demo controllers.
func appFixtures() (*kit.AppController, *kit.AppController) {
	return &kit.AppController{}, &kit.AppController{}
}

func appBasicCard() kit.Widget {
	ctrl := &kit.AppController{}
	page := appPage(ctrl, []appBtn{
		{"Open message", func() { ctrl.Success("Success!") }},
		{"Open modal", func() { ctrl.Warning("This is a warning message", "some messages...some messages...") }},
		{"Open notification", func() { ctrl.Info("Notification topLeft", "Hello, Ant Design!!") }},
	})
	return kit.TrackedRect("app-basic", kit.AppShell(kit.AppProps{
		Child: page, Width: 360, Height: 220, Controller: ctrl, TrackID: "app-basic",
	}))
}

func appConfigCard() kit.Widget {
	ctrl := &kit.AppController{}
	page := appPage(ctrl, []appBtn{
		{"Message for only one", func() { ctrl.Success("Success!") }},
		{"Notification for bottomLeft", func() { ctrl.Info("Notification", "Hello, Ant Design!!") }},
	})
	return kit.TrackedRect("app-config", kit.AppShell(kit.AppProps{
		Child: page, Width: 360, Height: 220, Controller: ctrl, TrackID: "app-config",
		MessageMax: 1, MessageMaxSet: true,
		NotificationPlacement: kit.NoticeQueuePlacementBottomLeft, NotificationPlacementSet: true,
	}))
}

type appBtn struct {
	label string
	tap   func()
}

func appPage(ctrl *kit.AppController, btns []appBtn) kit.Widget {
	var kids []kit.Widget
	for _, b := range btns {
		tap := b.tap
		kids = append(kids, kit.Button(kit.ButtonProps{
			Title: b.label, Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid,
			OnTap: tap,
		}))
	}
	return kit.Padding(kit.EdgeInsetsAll(12), kit.ColumnSpacing(8, kids...))
}

// namespacedFacts drives the App controller headlessly and reports counts.
func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ctx := kit.DefaultScopeCtx().WithTheme(tokens)

	c0 := &kit.AppController{}
	in0 := kit.BuildApp(ctx, kit.AppProps{Controller: c0, Width: 360, Height: 220})
	c0.Success("Success!")
	out["app.basic.msg"] = float64(in0.MessageCount())
	c0.Warning("This is a warning message", "some messages")
	out["app.basic.modal"] = float64(in0.ModalCount())
	c0.Info("Notification", "Hello")
	out["app.basic.notif"] = float64(in0.NotificationCount())

	c1 := &kit.AppController{}
	in1 := kit.BuildApp(ctx, kit.AppProps{Controller: c1, Width: 360, Height: 220,
		MessageMax: 1, MessageMaxSet: true,
		NotificationPlacement: kit.NoticeQueuePlacementBottomLeft, NotificationPlacementSet: true})
	c1.Success("a")
	c1.Success("b") // maxCount=1 caps the stack
	out["app.config.msg"] = float64(in1.MessageCount())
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

type appPageMeta0 struct{}

func (appPageMeta0) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(appPageMeta()) }

func appPageMeta() doc.Meta {
	return doc.Meta{
		ID: "app", Title: "App 应用外壳",
		What: []string{
			"应用级外壳（对齐 antd App 6.5.1：包住子内容 + 提供 useApp() → message/notification/modal）",
			"App 自身无独立几何（wrapper）；三个通知类实例限定在 App 子树内，复用已实现 Message/Notification/Modal",
			"App.useApp() 等价 = AppController（子树按钮回调触发）；message 顶部居中、notification 角位、modal 居中",
			"未实现：component=false/自定义元素、ConfigProvider 级联、useApp 静态全局（见 spec differences）",
		},
		Demos: []doc.Demo{
			{Title: cpBasic, Note: "官方 basic：三个按钮分别弹 message/modal/notification（App.useApp）。", Build: func(ctx kit.BuildContext) kit.Widget { return appBasicCard() }},
			{Title: cpConfig, Note: "官方 config：App message={{maxCount:1}} notification={{placement:'bottomLeft'}}。", Build: func(ctx kit.BuildContext) kit.Widget { return appConfigCard() }},
		},
		API: appAPITable(),
	}
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "app", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/app/testdata/spec_golden/app_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/app/testdata/spec_golden/app_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunApp(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(appPageMeta0{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-app", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit app — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, appPageMeta0{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "app: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-app-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "app: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F6-app", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunApp(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-app-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit app — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, appPageMeta0{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "app fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "app fp: run:", err)
		os.Exit(1)
	}
}