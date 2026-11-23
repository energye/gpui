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
	msgSuccess = "成功提示"
	msgError   = "错误提示"
	msgWarning = "警告提示"
	msgLoading = "加载提示"
)

type msgFixture struct {
	ID    string
	Demo  string
	Type  kit.NoticeQueueMessageType
	Content string
}

func msgFixtures() []msgFixture {
	return []msgFixture{
		{ID: "msg#0", Demo: msgSuccess, Type: kit.NoticeQueueMessageSuccess, Content: "This is a success message"},
		{ID: "msg#1", Demo: msgError, Type: kit.NoticeQueueMessageError, Content: "This is an error message"},
		{ID: "msg#2", Demo: msgWarning, Type: kit.NoticeQueueMessageWarning, Content: "This is a warning message"},
		{ID: "msg#3", Demo: msgLoading, Type: kit.NoticeQueueMessageLoading, Content: "Loading..."},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range msgFixtures() {
		id := fmt.Sprintf("msg#%d.", i)
		out[id+"type"] = string(f.Type)
		out[id+"row_h"] = 40.0
		// 每卡一个 host，打开一条消息。
		p := kit.DefaultNoticeQueueProps()
		host := kit.BuildMessageHost(kit.DefaultScopeCtx().WithTheme(tokens), p)
		host.OpenToast(kit.MessageProps{Content: f.Content, Type: f.Type})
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

type msgPage struct{}

func (msgPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(msgPageMeta()) }

func msgPageMeta() doc.Meta {
	return doc.Meta{
		ID: "message", Title: "Message 全局提示",
		What: []string{
			"全局提示（对齐 antd Message 6.5.1：success/error/info/warning/loading + duration 自动关闭 + 堆叠）",
			"几何：toast 高 40、宽 360、radius=borderRadiusLG=8、图标按类型色",
			"声明式 MessageHost 渲染顶部居中 toast 列表；控制动词走 Core.MessageSuccess/OpenMessage（G2 队列语义）",
			"未实现：静态方法(DIFF-001 G2)/thenable/classNames/动效",
		},
		Demos: []doc.Demo{
			{Title: msgSuccess, Note: "官方 info：成功提示。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgSuccess) }},
			{Title: msgError, Note: "官方 other：错误提示。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgError) }},
			{Title: msgWarning, Note: "官方 other：警告提示。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgWarning) }},
			{Title: msgLoading, Note: "官方 loading：加载提示。", Build: func(ctx kit.BuildContext) kit.Widget { return msgCard(msgLoading) }},
		},
		API: messageAPITable(),
	}
}

func msgCard(demo string) kit.Widget {
	for _, f := range msgFixtures() {
		if f.Demo != demo {
			continue
		}
		p := kit.DefaultNoticeQueueProps()
		host := kit.BuildMessageHost(kit.DefaultScopeCtx(), p)
		host.OpenToast(kit.MessageProps{Content: f.Content, Type: f.Type})
		return kit.TrackedRect(f.ID, kit.MessageHost(p))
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
		Title: "gpui kit message — 4 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F4-message", "ok": true, "demos": 4, "spec": "v2"})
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
