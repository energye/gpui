//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// QRCode 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// download 宿主导出（DIFF-001）/Popover 容器（DIFF-002 F4）/classNames（DIFF-003 C11）/
// HTTP icon 禁图（DIFF-004）/SVG 序列化（DIFF-005）挂账。
//
//	go run ./examples/kit/qr-code [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	"github.com/energye/gpui/render"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
	"github.com/energye/gpui/uitest/fingerprint"
)

const windowW, windowH = 1200, 800

// 官方 demo h3 标题 verbatim（读数卡名）。
const (
	qrBase       = "基本使用"
	qrIcon       = "带 Icon 的例子"
	qrStatus     = "不同的状态"
	qrCustomStat = "自定义状态渲染器"
	qrType       = "自定义渲染类型"
	qrCustomSize = "自定义尺寸"
	qrCustomCol  = "自定义颜色"
	qrErrLevel   = "纠错比例"
	qrBorderless = "高级用法"
	qrStyleClass = "自定义语义结构的样式和类"
)

var (
	qrRefreshCount int  // expired 刷新点击计数
	qrWin          *kit.Window
	qrIconBuf      *render.ImageBuf
	qrIconBufOnce  bool
)

func qrRebuild() {
	if qrWin != nil {
		qrWin.Rebuild()
	}
}

// qrMakeIconBuf 程序生成中心图标缓冲（禁图资产：纯色圆角色块，无位图文件）。
func qrMakeIconBuf() *render.ImageBuf {
	if qrIconBufOnce {
		return qrIconBuf
	}
	qrIconBufOnce = true
	buf, err := render.NewImageBuf(40, 40, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	// 渐变底（左上 #1677ff → 右下 #722ed1），四角留白模拟 logo。
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			t := float64(x+y) / 78.0
			r := uint8(0x16 + t*(0x72-0x16))
			g := uint8(0x77 + t*(0x2e-0x77))
			b := uint8(0xff + t*(0xd1-0xff))
			_ = buf.SetPixelBytes(x, y, []byte{r, g, b, 255})
		}
	}
	qrIconBuf = buf
	return buf
}

type qrFixture struct {
	ID    string
	Demo  string
	Props kit.QRCodeProps
}

func qrFixtures() []qrFixture {
	base := kit.DefaultQRCodeProps()
	base.Value = "https://ant.design/"

	// 基本使用
	f0 := base
	f0.TrackID = "qr#0"

	// 带 Icon（errorLevel H + icon）
	f1 := base
	f1.TrackID = "qr#1"
	f1.ErrorLevel = kit.QRErrorLevelH
	f1.Icon = "icon"
	f1.IconBuf = qrMakeIconBuf()

	// 不同的状态：loading / expired / scanned
	f2 := base
	f2.TrackID = "qr#2"
	f2.Status = kit.QRCodeStatusLoading
	f3 := base
	f3.TrackID = "qr#3"
	f3.Status = kit.QRCodeStatusExpired
	f3.OnRefresh = func() { qrRefreshCount++ }
	f4 := base
	f4.TrackID = "qr#4"
	f4.Status = kit.QRCodeStatusScanned

	// 自定义渲染类型：svg 标签
	f5 := base
	f5.TrackID = "qr#5"
	f5.Type = kit.QRCodeTypeSVG
	f5.TypeSet = true

	// 自定义尺寸：200
	f6 := base
	f6.TrackID = "qr#6"
	f6.Size = 200
	f6.SizeSet = true

	// 自定义颜色
	f7 := base
	f7.TrackID = "qr#7"
	f7.Color = "#389e0d"
	f7.ColorSet = true

	// 纠错比例：L
	f8 := base
	f8.TrackID = "qr#8"
	f8.ErrorLevel = kit.QRErrorLevelL
	f8.BoostLevel = false
	f8.BoostLevelSet = true

	// 高级用法：borderless
	f9 := base
	f9.TrackID = "qr#9"
	f9.Bordered = false
	f9.BorderedSet = true

	// 自定义状态渲染器：expired 自定义内容
	f10 := base
	f10.TrackID = "qr#10"
	f10.Status = kit.QRCodeStatusExpired
	f10.OnRefresh = func() { qrRefreshCount++ }
	f10.StatusRender = func(info kit.QRCodeStatusInfo) kit.Widget {
		return kit.ColumnSpacing(4,
			kit.Text("已失效", kit.TextSize(14), kit.TextColor(theme.Hex("#cf1322"))),
			kit.Text(info.Refresh, kit.TextSize(12), kit.TextColor(theme.Hex("#1677ff"))))
	}

	// 自定义语义样式：root 边框/底色
	f11 := base
	f11.TrackID = "qr#11"
	bg := "#1890ff"
	f11.Styles = kit.QRCodeStyles{RootBg: &bg}

	return []qrFixture{
		{ID: "qr#0", Demo: qrBase, Props: f0},
		{ID: "qr#1", Demo: qrIcon, Props: f1},
		{ID: "qr#2", Demo: qrStatus, Props: f2},
		{ID: "qr#3", Demo: qrStatus, Props: f3},
		{ID: "qr#4", Demo: qrStatus, Props: f4},
		{ID: "qr#5", Demo: qrType, Props: f5},
		{ID: "qr#6", Demo: qrCustomSize, Props: f6},
		{ID: "qr#7", Demo: qrCustomCol, Props: f7},
		{ID: "qr#8", Demo: qrErrLevel, Props: f8},
		{ID: "qr#9", Demo: qrBorderless, Props: f9},
		{ID: "qr#10", Demo: qrCustomStat, Props: f10},
		{ID: "qr#11", Demo: qrStyleClass, Props: f11},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range qrFixtures() {
		id := fmt.Sprintf("qr#%d.", i)
		r := kit.ResolveQRCodeStyled(tokens, f.Props)
		size := kit.ResolveQRCodeSize(f.Props)
		lay := kit.ComputeQRCodeLayout(size, kit.QRCodePadSize(tokens, f.Props.Bordered), f.Props.Bordered, func() float64 {
			w, _ := kit.ResolveQRCodeIconSize(f.Props)
			return w
		}(), func() float64 {
			_, h := kit.ResolveQRCodeIconSize(f.Props)
			return h
		}(), f.Props.Icon != "")
		out[id+"size"] = size
		out[id+"pad"] = lay.Pad
		out[id+"radius"] = lay.Radius
		out[id+"line_width"] = kit.QRCodeLineWidth
		out[id+"bordered"] = f.Props.Bordered
		out[id+"content"] = lay.Content.W
		out[id+"icon_w"] = lay.Icon.W
		out[id+"has_icon"] = f.Props.Icon != ""
		out[id+"type"] = string(f.Props.Type)
		out[id+"status"] = string(f.Props.Status)
		out[id+"error_level"] = string(f.Props.ErrorLevel)
		out[id+"margin"] = float64(f.Props.MarginSize)
		out[id+"module_color"] = kit.ColorRGBA(r.Module)
		out[id+"root_bg"] = kit.ColorRGBA(r.RootBg)
		out[id+"border"] = kit.ColorRGBA(r.Border)
		out[id+"cover_bg"] = kit.ColorRGBA(r.CoverBg)
		// 编码后模块数 + 语义渲染类型（value 编码）
		if inst := kit.BuildQRCode(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"modules"] = float64(inst.Modules())
			out[id+"render_type"] = string(inst.RenderType())
		}
	}
	// 默认 props facts（QR-01）
	def := kit.DefaultQRCodeProps()
	out["qr.default_size"] = kit.ResolveQRCodeSize(def)
	out["qr.default_bordered"] = def.Bordered
	out["qr.default_error_level"] = string(def.ErrorLevel)
	out["qr.default_status"] = string(def.Status)
	// locale facts（en/zh）
	expEn, refEn, scEn := kit.ResolveQRCodeLocale("en-US")
	expZh, refZh, scZh := kit.ResolveQRCodeLocale("zh-CN")
	out["qr.locale.expired_en"] = expEn
	out["qr.locale.refresh_en"] = refEn
	out["qr.locale.scanned_en"] = scEn
	out["qr.locale.expired_zh"] = expZh
	out["qr.locale.refresh_zh"] = refZh
	out["qr.locale.scanned_zh"] = scZh
	// 刷新回调计数
	out["qr.refresh_count"] = float64(qrRefreshCount)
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

type qrPage struct{}

func (qrPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(qrPageMeta()) }

func qrPageMeta() doc.Meta {
	return doc.Meta{
		ID: "qr-code", Title: "QRCode 二维码",
		What: []string{
			"二维码（对齐 antd QRCode 6.5.1：value/size/color/bgColor/bordered/errorLevel/marginSize/icon/status/statusRender/type）",
			"几何官方 genQRCodeStyle verbatim：pad=paddingSM=12、radius=borderRadiusLG=8、border=colorSplit 1px、cover=colorBgContainer@0.96",
			"实例模式：base paint 面画根框+矩阵+icon excavate；cover 层 Stack 叠加（expired/scanned/loading + statusRender 自定义）",
			"未实现：download 宿主导出/Popover 容器(F4)/classNames(C11)/HTTP icon(禁图)/SVG 序列化",
		},
		Demos: []doc.Demo{
			{Title: qrBase, Note: "官方 base：默认 160 二维码。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrBase) }},
			{Title: qrIcon, Note: "官方 icon：errorLevel H + 中心图标（内存缓冲）。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrIcon) }},
			{Title: qrStatus, Note: "官方 status：loading/expired/scanned 三态 cover。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrStatus) }},
			{Title: qrCustomStat, Note: "官方 customStatusRender：自定义状态渲染器。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrCustomStat) }},
			{Title: qrType, Note: "官方 type：svg 标签（桌面同画矩阵 DIFF-005）。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrType) }},
			{Title: qrCustomSize, Note: "官方 customSize：size=200。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrCustomSize) }},
			{Title: qrCustomCol, Note: "官方 customColor：color 覆盖模块前景。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrCustomCol) }},
			{Title: qrErrLevel, Note: "官方 errorlevel：L 级（不 boost）。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrErrLevel) }},
			{Title: qrBorderless, Note: "官方 Popover：borderless 内容（Popover 容器挂 F4）。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrBorderless) }},
			{Title: qrStyleClass, Note: "官方 style-class：styles root 覆盖。", Build: func(ctx kit.BuildContext) kit.Widget { return qrRow(qrStyleClass) }},
		},
		API: qrCodeAPITable(),
	}
}

func qrRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range qrFixtures() {
		if f.Demo != demo {
			continue
		}
		e := kit.ResolveQRCodeSize(f.Props)
		items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(e, e, kit.QRCode(f.Props))))
	}
	return kit.RowSpacing(16, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "qr-code", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/qr-code/testdata/spec_golden/qr_code_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/qr-code/testdata/spec_golden/qr_code_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunQRCode(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(qrPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-qr-code", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit qr-code — 10 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, qrPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "qr-code: window:", err)
		os.Exit(1)
	}
	qrWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-qr-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "qr-code: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-qr-code", "ok": true, "demos": 10, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunQRCode(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-qr-code-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit qr-code — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, qrPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "qr-code fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "qr-code fp: run:", err)
		os.Exit(1)
	}
}
