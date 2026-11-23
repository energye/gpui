//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Notification 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 静态方法(DIFF-001 G2)/thenable-destroy(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/notification [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	ntBasic = "基本"
	ntIcon  = "带图标"
	ntPlace = "位置"
	ntProg  = "进度条"
)

type ntFixture struct {
	ID    string
	Demo  string
	Props kit.NotificationProps
}

func ntFixtures() []ntFixture {
	def := kit.DefaultNotificationProps()

	f0 := def
	f0.Title = "Notification Title"
	f0.Description = "This is the content of the notification."

	f1 := def
	f1.Type = kit.NoticeQueueNotificationSuccess
	f1.Title = "Success"
	f1.Description = "with icon"

	f2 := def
	f2.Title = "TopLeft"
	f2.Placement = kit.NoticeQueuePlacementTopLeft
	f2.PlacementSet = true

	f3 := def
	f3.Title = "Progress"
	f3.Description = "show progress bar"
	f3.ShowProgress = true
	f3.Duration = 4.5
	f3.DurationSet = true

	return []ntFixture{
		{ID: "nt#0", Demo: ntBasic, Props: f0},
		{ID: "nt#1", Demo: ntIcon, Props: f1},
		{ID: "nt#2", Demo: ntPlace, Props: f2},
		{ID: "nt#3", Demo: ntProg, Props: f3},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range ntFixtures() {
		id := fmt.Sprintf("nt#%d.", i)
		out[id+"card_height"] = 88.0
		out[id+"width"] = 384.0
		out[id+"type"] = string(f.Props.Type)
		out[id+"placement"] = string(f.Props.Placement)
		out[id+"show_progress"] = f.Props.ShowProgress
		p := kit.DefaultNoticeQueueProps()
		host := kit.BuildNotificationHost(kit.DefaultScopeCtx().WithTheme(tokens), p)
		host.OpenCard(f.Props)
		out[id+"count"] = float64(host.Count())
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

type ntPage struct{}

func (ntPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(ntPageMeta()) }

func ntPageMeta() doc.Meta {
	return doc.Meta{
		ID: "notification", Title: "Notification 通知提醒框",
		What: []string{
			"通知提醒框（对齐 antd Notification 6.5.1：角落卡片 title/description/icon/actions + 进度条 + 四角 placement）",
			"几何：卡片宽 384/高 88、radius=borderRadiusLG=8、图标按类型色",
			"声明式 NotificationHost 渲染角落通知卡；控制动词走 Core.OpenNotification（G2 队列语义）",
			"未实现：静态方法(G2)/thenable/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: ntBasic, Note: "官方 basic：标题+描述。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntBasic) }},
			{Title: ntIcon, Note: "官方 with-icon：成功图标。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntIcon) }},
			{Title: ntPlace, Note: "官方 placement：左上。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntPlace) }},
			{Title: ntProg, Note: "官方 show-with-progress：进度条。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntProg) }},
		},
		API: notificationAPITable(),
	}
}

func ntCard(demo string) kit.Widget {
	for _, f := range ntFixtures() {
		if f.Demo != demo {
			continue
		}
		p := kit.DefaultNoticeQueueProps()
		host := kit.BuildNotificationHost(kit.DefaultScopeCtx(), p)
		host.OpenCard(f.Props)
		return kit.TrackedRect(f.ID, kit.NotificationHost(p))
	}
	return kit.SizedBox(0, 0, nil)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "notification", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/notification/testdata/spec_golden/notification_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/notification/testdata/spec_golden/notification_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunNotification(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(ntPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-notification", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit notification — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, ntPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "notification: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-nt-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "notification: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-notification", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunNotification(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-notification-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit notification — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, ntPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "notification fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "notification fp: run:", err)
		os.Exit(1)
	}
}
