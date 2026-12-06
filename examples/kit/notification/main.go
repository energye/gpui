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

// contentW is the doc page content width (window − 2×24 padding).
const contentW = windowW - 48

const (
	ntActions = "自定义按钮"
	ntIcon    = "带有图标的通知提醒框"
)

const (
	ntTitleBtn  = "Notification Title"
	ntDescBtn   = "A function will be be called after the notification is closed (automatically after the \"duration\" time of manually)."
	ntTitleIcon = "Notification Title"
	ntDescIcon  = "This is the content of the notification. This is the content of the notification. This is the content of the notification."
)

type ntFixture struct {
	ID    string
	Demo  string
	Props kit.NotificationProps
}

func ntFixtures() []ntFixture {
	def := kit.DefaultNotificationProps()

	f0 := def
	f0.Title = ntTitleBtn
	f0.Description = ntDescBtn
	f0.Duration = 4.5
	f0.DurationSet = true
	f0.Actions = []kit.NoticeQueueAction{
		{Label: "Destroy All"},
		{Label: "Confirm", Primary: true},
	}

	f1 := def
	f1.Type = kit.NoticeQueueNotificationSuccess
	f1.Title = ntTitleIcon
	f1.Description = ntDescIcon

	return []ntFixture{
		{ID: "nt#0", Demo: ntActions, Props: f0},
		{ID: "nt#1", Demo: ntIcon, Props: f1},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ch := kit.ResolveNotificationChrome(tokens)
	ctx := kit.DefaultScopeCtx().WithTheme(tokens)
	for i, f := range ntFixtures() {
		id := fmt.Sprintf("nt#%d.", i)
		host := kit.BuildNotificationHost(ctx, kit.DefaultNoticeQueueProps())
		host.OpenCard(f.Props)
		heights := host.CardHeights()
		out[id+"width"] = host.CanvasWidth()
		out[id+"card_h"] = heights[0]
		out[id+"pad_v"] = ch.PadV
		out[id+"pad_h"] = ch.PadH
		out[id+"radius"] = ch.Radius
		out[id+"title_font"] = ch.TitleFont
		out[id+"title_line"] = ch.TitleLine
		out[id+"desc_font"] = ch.DescFont
		out[id+"desc_line"] = ch.DescLine
		out[id+"section_gap"] = ch.SectionGap
		out[id+"icon"] = ch.IconSize
		out[id+"icon_gap"] = ch.IconGap
		out[id+"close"] = ch.CloseSize
		out[id+"stack_gap"] = host.StackGap()
		out[id+"action_h"] = ch.ActionH
		out[id+"action_pad"] = ch.ActionPad
		out[id+"action_radius"] = ch.ActionR
		out[id+"action_gap"] = ch.ActionGap
		out[id+"count"] = float64(host.Count())
		out[id+"type"] = string(f.Props.Type)
		out[id+"actions"] = float64(len(f.Props.Actions))
		out[id+"closable"] = true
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
			"几何官方 style verbatim：卡宽 384、内距 20/24（compact 16/16）、标题 16/24、描述 14/22、图标 24 + 间距 12、关闭 22（compact 19.25）、操作小按钮 24（内距 7/圆角 4/间距 8）",
			"声明式 NotificationHost 渲染角落通知卡；控制动词走 Core.OpenCard（G2 队列语义）；新版在顶",
			"未实现：静态方法(DIFF-001 G2)/thenable-destroy/classNames/动效/自定义图标组件",
		},
		Demos: []doc.Demo{
			{Title: ntActions, Note: "官方 with-btn：标题 + 长描述 + 两个操作按钮。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntActions) }},
			{Title: ntIcon, Note: "官方 with-icon：成功图标通知。", Build: func(ctx kit.BuildContext) kit.Widget { return ntCard(ntIcon) }},
		},
		API: notificationAPITable(),
	}
}

func ntCard(demo string) kit.Widget {
	for _, f := range ntFixtures() {
		if f.Demo != demo {
			continue
		}
		props := kit.DefaultNoticeQueueProps()
		props.OverlayBand = "notification:" + f.ID
		host := kit.TrackedRect(f.ID, kit.NotificationStack(props, []kit.NotificationProps{f.Props}))
		return kit.Row(kit.SizedBox(contentW-384, 1, nil), host)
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
		Title: "gpui kit notification — 2 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-notification", "ok": true, "demos": 2, "spec": "v2"})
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
