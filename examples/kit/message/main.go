//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Message 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 静态方法(DIFF-001)/thenable(DIFF-002)/classNames(DIFF-003)/动效(DIFF-004) 挂账。
//
//	go run ./examples/kit/message [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	msgOther   = "其他提示类型"
	msgLoading = "加载中"
)

var msgClickCount int

type msgStack struct {
	ID       string
	Demo     string
	Messages []kit.MessageProps
}

func msgFixtures() []msgStack {
	return []msgStack{
		{ID: "msg#0", Demo: msgOther, Messages: []kit.MessageProps{
			{Content: "This is a success message", Type: kit.NoticeQueueMessageSuccess, Duration: 3, DurationSet: true},
			{Content: "This is an error message", Type: kit.NoticeQueueMessageError, Duration: 3, DurationSet: true},
			{Content: "This is a warning message", Type: kit.NoticeQueueMessageWarning, Duration: 3, DurationSet: true},
		}},
		{ID: "msg#1", Demo: msgLoading, Messages: []kit.MessageProps{
			{Content: "Action in progress..", Type: kit.NoticeQueueMessageLoading, Duration: 0, DurationSet: true,
				OnClick: func() { msgClickCount++ }},
		}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	ch := kit.ResolveMessageChrome(tokens)
	ctx := kit.DefaultScopeCtx().WithTheme(tokens)
	for i, f := range msgFixtures() {
		id := fmt.Sprintf("msg#%d.", i)
		host := kit.BuildMessageHost(ctx, kit.DefaultNoticeQueueProps())
		types := make([]string, 0, len(f.Messages))
		for _, m := range f.Messages {
			host.OpenToast(m)
			types = append(types, string(m.Type))
		}
		out[id+"count"] = float64(host.Count())
		out[id+"row_h"] = host.RowHeight()
		out[id+"stack_gap"] = host.StackGap()
		out[id+"pad_v"] = ch.PadV
		out[id+"pad_h"] = ch.PadH
		out[id+"icon"] = ch.IconSize
		out[id+"gap"] = ch.Gap
		out[id+"radius"] = ch.Radius
		out[id+"font"] = ch.FontSize
		out[id+"line"] = ch.LineH
		out[id+"types"] = strings.Join(types, ",")
		for j, w := range host.Widths() {
			out[fmt.Sprintf("%sw%d", id, j)] = w
		}
	}
	out["msg.click_count"] = float64(msgClickCount)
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

type msgPage struct{}

func (msgPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(msgPageMeta()) }

func msgPageMeta() doc.Meta {
	return doc.Meta{
		ID: "message", Title: "Message 全局提示",
		What: []string{
			"全局提示（对齐 antd Message 6.5.1：success/error/info/warning/loading + duration 自动关闭 + 新版在顶）",
			"几何官方 style verbatim：宽 max-content、高 controlHeightLG（40/35）、内距 (40−22)/2=9 / paddingSM=12（compact 7.5/8）、图标 fontSizeLG(16/14)+marginXS 间距、相邻间距 margin（16/8）、圆角 8",
			"声明式 MessageHost 渲染顶部居中 toast 列表；控制动词走 Core.MessageSuccess/OpenMessage（G2 队列语义）；onOk/关闭只回调",
			"未实现：静态方法(DIFF-001 G2)/thenable/classNames/动效（loading 旋转）",
		},
		Demos: []doc.Demo{
			{Title: msgOther, Note: "官方 other：成功 + 失败 + 警告三条堆叠。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgOther) }},
			{Title: msgLoading, Note: "官方 loading：持续显示的行动提示。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgLoading) }},
		},
		API: messageAPITable(),
	}
}

func msgCard(demo string) kit.Widget {
	for _, f := range msgFixtures() {
		if f.Demo != demo {
			continue
		}
		props := kit.DefaultNoticeQueueProps()
		props.OverlayBand = "message:" + f.ID
		return kit.TrackedRect(f.ID, kit.MessageStack(props, f.Messages))
	}
	return kit.SizedBox(0, 0, nil)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "message", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/message/testdata/spec_golden/message_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/message/testdata/spec_golden/message_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMessage(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(msgPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-message", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit message — 2 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, msgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "message: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-msg-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "message: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-message", "ok": true, "demos": 2, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMessage(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-message-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit message — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, msgPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "message fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "message fp: run:", err)
		os.Exit(1)
	}
}
