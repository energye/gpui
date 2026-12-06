//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Upload 示例窗：doc 标准窗 + fixtures 单源 + 审计接线（9 官方 demo 卡）。
// 禁图资产（缩略图色块占位）/web 宿主注入（Picker/PasteProvider）/拖拽排序裁剪 挂账；
// 触发/移除/预览/maxCount/accept/拖拽/头像隐藏触发 全部真窗用例。
//
//	go run ./examples/kit/upload [-spec-auto|--audit|-fp baseline|check] [-theme ...] [-dir rtl]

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
	upBasic  = "点击上传"
	upFiled  = "已上传的文件列表"
	upMax    = "限制数量"
	upDrag   = "拖拽上传"
	upWall   = "照片墙"
	upCircle = "圆形照片墙"
	upAvatar = "用户头像"
	upIcons  = "自定义显示 icon"
	upAccept = "只上传 png 图片"
	upSort   = "拖拽排序"
)

var upSortLive string

type upFixture struct {
	ID    string
	Demo  string
	Props kit.UploadProps
}

// upLive is the live observation面（callbacks 回写，audit facts 读）。
type upLive struct {
	count    int
	changes  int
	added    string
	preview  string
	removed  string
	beforeN  int
}

var upLives [12]upLive

func localFiles(names ...string) []kit.UploadLocalFile {
	out := make([]kit.UploadLocalFile, 0, len(names))
	for _, n := range names {
		out = append(out, kit.UploadLocalFile{Name: n})
	}
	return out
}

func pickerOf(names ...string) kit.UploadFilePicker {
	return func() ([]kit.UploadLocalFile, bool) { return localFiles(names...), true }
}

func wireLive(i int, p *kit.UploadProps) {
	p.OnChange = func(ev kit.UploadChangeParam) {
		upLives[i].count = len(ev.FileList)
		upLives[i].changes++
		upLives[i].added = ev.File.Name
	}
	p.OnPreview = func(f kit.UploadFile) { upLives[i].preview = f.Name }
	p.OnRemove = func(f kit.UploadFile) bool {
		upLives[i].removed = f.Name
		return true
	}
}

func upFixtures() []upFixture {
	// 点击上传
	basic := kit.DefaultUploadProps()
	basic.AriaLabel = "up#0"
	basic.Picker = pickerOf("picked.txt")

	// 已上传的文件列表：uploading 50 / done / error
	filed := kit.DefaultUploadProps()
	filed.AriaLabel = "up#1"
	filed.Picker = pickerOf("new.png")
	filed.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "xxx.png", Status: kit.UploadStatusUploading, Percent: 50},
		{UID: "2", Name: "yyy.png", Status: kit.UploadStatusDone, Percent: 100},
		{UID: "3", Name: "zzz.png", Status: kit.UploadStatusError},
	}

	// 限制数量：Max 1 / Max 3（picture 列表）
	max1 := kit.DefaultUploadProps()
	max1.AriaLabel = "up#2"
	max1.ListType = kit.UploadListPicture
	max1.MaxCount = 1
	max1.TriggerLabel = "Upload (Max: 1)"
	max1.Picker = pickerOf("a.png", "b.png")

	max3 := kit.DefaultUploadProps()
	max3.AriaLabel = "up#3"
	max3.ListType = kit.UploadListPicture
	max3.MaxCount = 3
	max3.Multiple = true
	max3.TriggerLabel = "Upload (Max: 3)"
	max3.Picker = pickerOf("a.png")

	// 拖拽上传
	drag := kit.DefaultUploadDraggerProps()
	drag.AriaLabel = "up#4"
	drag.Multiple = true
	drag.Picker = pickerOf("drop.txt")

	// 照片墙：4 done + 1 uploading + 1 error
	wall := kit.DefaultUploadProps()
	wall.AriaLabel = "up#5"
	wall.ListType = kit.UploadListPictureCard
	wall.Picker = pickerOf("image.png")
	wall.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "image.png", Status: kit.UploadStatusDone},
		{UID: "2", Name: "image.png", Status: kit.UploadStatusDone},
		{UID: "3", Name: "image.png", Status: kit.UploadStatusDone},
		{UID: "4", Name: "image.png", Status: kit.UploadStatusDone},
		{UID: "5", Name: "image.png", Status: kit.UploadStatusUploading, Percent: 50},
		{UID: "6", Name: "image.png", Status: kit.UploadStatusError},
	}

	// 圆形照片墙
	circle := kit.DefaultUploadProps()
	circle.AriaLabel = "up#6"
	circle.ListType = kit.UploadListPictureCircle
	circle.Picker = pickerOf("image.png")
	circle.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "image.png", Status: kit.UploadStatusDone},
		{UID: "2", Name: "image.png", Status: kit.UploadStatusUploading, Percent: 50},
		{UID: "3", Name: "image.png", Status: kit.UploadStatusError},
	}

	// 用户头像：空 + 已有图（MaxCount 1 → 有图时隐藏触发）
	avatarEmpty := kit.DefaultUploadProps()
	avatarEmpty.AriaLabel = "up#7"
	avatarEmpty.ListType = kit.UploadListPictureCircle
	avatarEmpty.MaxCount = 1
	avatarEmpty.Picker = pickerOf("avatar.png")

	avatarFilled := kit.DefaultUploadProps()
	avatarFilled.AriaLabel = "up#8"
	avatarFilled.ListType = kit.UploadListPictureCircle
	avatarFilled.MaxCount = 1
	avatarFilled.Picker = pickerOf("avatar.png")
	avatarFilled.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "image.png", Status: kit.UploadStatusDone},
	}

	// 自定义显示 icon：pdf / word / excel / 图片 / error
	icons := kit.DefaultUploadProps()
	icons.AriaLabel = "up#9"
	icons.ListType = kit.UploadListPictureCard
	icons.Picker = pickerOf("image.png")
	icons.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "pdf.pdf", Status: kit.UploadStatusDone},
		{UID: "2", Name: "doc.doc", Status: kit.UploadStatusDone},
		{UID: "3", Name: "sheet.xlsx", Status: kit.UploadStatusDone},
		{UID: "4", Name: "image.png", Status: kit.UploadStatusError},
		{UID: "5", Name: "pack.zip", Status: kit.UploadStatusDone},
	}

	// 只上传 png 图片：picker 返回 pdf+png，Accept 过滤只留 png
	accept := kit.DefaultUploadProps()
	accept.AriaLabel = "up#10"
	accept.TriggerLabel = "Upload png only"
	accept.Accept = ".png"
	accept.Picker = pickerOf("bad.pdf", "ok.png")

	// 拖拽排序：三行文本列表可拖拽重排。
	sortp := kit.DefaultUploadProps()
	sortp.AriaLabel = "up#11"
	sortp.DragSorting = true
	sortp.Picker = pickerOf("new.txt")
	sortp.DefaultFileList = []kit.UploadFile{
		{UID: "1", Name: "a.txt", Status: kit.UploadStatusDone},
		{UID: "2", Name: "b.txt", Status: kit.UploadStatusDone},
		{UID: "3", Name: "c.txt", Status: kit.UploadStatusDone},
	}
	sortp.OnReorder = func(from, to int) { upSortLive = fmt.Sprintf("%d>%d", from, to) }

	props := []kit.UploadProps{
		basic, filed, max1, max3, drag, wall, circle, avatarEmpty, avatarFilled, icons, accept, sortp,
	}
	for i := range props {
		wireLive(i, &props[i])
	}
	demos := []string{
		upBasic, upFiled, upMax, upMax, upDrag, upWall, upCircle, upAvatar, upAvatar, upIcons, upAccept, upSort,
	}
	out := make([]upFixture, 0, len(props))
	for i := range props {
		out = append(out, upFixture{ID: fmt.Sprintf("up#%d", i), Demo: demos[i], Props: props[i]})
	}
	return out
}

func joinStatuses(files []kit.UploadFile) string {
	out := ""
	for i, f := range files {
		if i > 0 {
			out += ","
		}
		s := string(f.Status)
		if s == "" {
			s = "none"
		}
		out += s
	}
	return out
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	out["up.sort_reorder"] = upSortLive
	for i, f := range upFixtures() {
		id := fmt.Sprintf("up#%d.", i)
		r := kit.ResolveUploadPaint(tokens, f.Props)
		out[id+"row_height"] = r.RowPitch
		out[id+"card_size"] = r.CardSize
		out[id+"list_type"] = string(f.Props.ListType)
		out[id+"upload_type"] = string(f.Props.Type)
		out[id+"max_count"] = float64(f.Props.MaxCount)
		out[id+"file_count"] = float64(len(f.Props.DefaultFileList))
		out[id+"statuses"] = joinStatuses(f.Props.DefaultFileList)
		out[id+"trigger_visible"] = kit.UploadTriggerVisible(len(f.Props.DefaultFileList), f.Props.MaxCount)
		l := upLives[i]
		out[id+"live_count"] = float64(l.count)
		out[id+"live_changes"] = float64(l.changes)
		out[id+"live_added"] = l.added
		out[id+"live_preview"] = l.preview
		out[id+"live_removed"] = l.removed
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

func (upPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，上传预览浮层出流到这里。
	return kit.Stack(doc.Page(upPageMeta()), kit.PopupHost{})
}

func upPageMeta() doc.Meta {
	return doc.Meta{
		ID: "upload", Title: "Upload 上传",
		What: []string{
			"上传（对齐 antd Upload 6.5.1：按钮触发 + text/picture/picture-card/picture-circle 列表 + 拖拽区）",
			"几何官方 DOM：触发按钮高 32（pad 16 + 图标 14 + 间距 8）、行距 30、照片墙单元 102（缩略 84、gap 8）、拖拽区高 187",
			"交互：触发选择（宿主 Picker 注入）/ 行与卡片预览与移除（悬停动作）/ maxCount 裁剪 / accept 过滤 / 头像有图隐藏触发",
			"已实现：拖拽排序（内置重排）；未实现：预览浮层（禁图色块占位）/web 宿主（拖入/Paste 事件）/裁剪/OSS 直传",
		},
		Demos: []doc.Demo{
			{Title: upBasic, Note: "官方 basic：按钮触发 + 文本列表。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upBasic) }},
			{Title: upFiled, Note: "官方 fileList：uploading/done/error 三态列表。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upFiled) }},
			{Title: upMax, Note: "官方 max-count：picture 列表 Max 1 / Max 3。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upMax) }},
			{Title: upDrag, Note: "官方 drag：拖拽区（点击同样可选文件）。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upDrag) }},
			{Title: upWall, Note: "官方 picture-card：照片墙（缩略色块占位）。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upWall) }},
			{Title: upCircle, Note: "官方 picture-circle：圆形照片墙。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upCircle) }},
			{Title: upAvatar, Note: "官方 avatar：有图时隐藏触发（Max 1）。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upAvatar) }},
			{Title: upIcons, Note: "官方 file-type：按扩展名渲染 file/picture 图标。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upIcons) }},
			{Title: upAccept, Note: "官方 accept：只接收 .png（picker 混入 pdf 被过滤）。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upAccept) }},
			{Title: upSort, Note: "官方 drag-sorting：文本列表拖拽重排（内置列表重排 + OnReorder）。", Build: func(ctx kit.BuildContext) kit.Widget { return upRow(upSort) }},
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
	dirName := flag.String("dir", "", "direction lane: rtl")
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
	if *dirName == "rtl" {
		cfg.Dir = kit.ScopeDirRTL
		os.Setenv("GPUI_AUDIT_DIR", "rtl")
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit upload — 9 official demos + API 表", Width: windowW, Height: windowH,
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-upload", "ok": true, "demos": 9, "spec": "v2"})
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
