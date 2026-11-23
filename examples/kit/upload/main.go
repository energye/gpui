//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Upload 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 预览图(DIFF-001 禁图)/web 专属宿主(DIFF-002)/拖拽排序裁剪(DIFF-003)/locale(DIFF-004) 挂账。
//
//	go run ./examples/kit/upload [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	upText   = "文本列表"
	upCard   = "卡片列表"
	upMax    = "限制数量"
	upDis    = "禁用"
	upDrag   = "拖拽上传"
)

type upFixture struct {
	ID    string
	Demo  string
	Props kit.UploadProps
}

func upFixtures() []upFixture {
	textDef := kit.DefaultUploadProps()
	textDef.AriaLabel = "up#0"
	textDef.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "file-1.txt", Status: kit.UploadStatusDone, Percent: 100},
		{UID: "2", Name: "file-2.txt", Status: kit.UploadStatusUploading, Percent: 50},
	}

	cardDef := kit.DefaultUploadProps()
	cardDef.AriaLabel = "up#1"
	cardDef.ListType = kit.UploadListPictureCard
	cardDef.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "pic-1.png", Status: kit.UploadStatusDone},
	}

	maxDef := kit.DefaultUploadProps()
	maxDef.AriaLabel = "up#2"
	maxDef.MaxCount = 1
	maxDef.DefaultFileList = []kit.UploadFile{{UID: "1", Name: "only.txt", Status: kit.UploadStatusDone}}

	disDef := kit.DefaultUploadProps()
	disDef.AriaLabel = "up#3"
	disDef.Disabled = true

	dragDef := kit.DefaultUploadDraggerProps()
	dragDef.AriaLabel = "up#4"

	return []upFixture{
		{ID: "up#0", Demo: upText, Props: textDef},
		{ID: "up#1", Demo: upCard, Props: cardDef},
		{ID: "up#2", Demo: upMax, Props: maxDef},
		{ID: "up#3", Demo: upDis, Props: disDef},
		{ID: "up#4", Demo: upDrag, Props: dragDef},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range upFixtures() {
		id := fmt.Sprintf("up#%d.", i)
		r := kit.ResolveUploadPaint(tokens, f.Props)
		out[id+"row_height"] = r.RowHeight
		out[id+"card_size"] = r.CardSize
		out[id+"list_type"] = string(f.Props.ListType)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"max_count"] = float64(f.Props.MaxCount)
		out[id+"file_count"] = float64(len(f.Props.DefaultFileList))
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

type upPage struct{}

func (upPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(upPageMeta()) }

func upPageMeta() doc.Meta {
	return doc.Meta{
		ID: "upload", Title: "Upload 上传",
		What: []string{
			"上传（对齐 antd Upload 6.5.1：text/picture-card 文件列表 + 触发 + 移除 + 拖拽）",
			"几何复用 Input：rowHeight=controlHeight=32、cardSize=104、triggerIcon=fontSizeIcon×2",
			"实例模式：复用 G6 UploadInstance 文件语义 + 组件油漆（文件列表/触发按钮/拖拽区；禁图资产缩略图色块占位）",
			"未实现：预览图(禁图)/web 专属宿主/拖拽排序裁剪/locale",
		},
		Demos: []doc.Demo{
			{Title: upText, Note: "官方 fileList：文本文件列表。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upText) }},
			{Title: upCard, Note: "官方 picture-card：卡片列表。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upCard) }},
			{Title: upMax, Note: "官方 max-count：限制 1 个。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upMax) }},
			{Title: upDis, Note: "官方 disabled：禁用。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upDis) }},
			{Title: upDrag, Note: "官方 drag：拖拽上传区。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upDrag) }},
		},
		API: uploadAPITable(),
	}
}

func upRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range upFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Upload(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "upload", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/upload/testdata/spec_golden/upload_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/upload/testdata/spec_golden/upload_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunUpload(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(upPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-upload", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit upload — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, upPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "upload: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-up-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "upload: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-upload", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunUpload(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-upload-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit upload — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, upPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "upload fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "upload fp: run:", err)
		os.Exit(1)
	}
}
