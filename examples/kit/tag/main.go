//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Tag 示例窗（唯一用户层代码）：应用创建 + doc 标准窗 + 组件使用（fixtures
// 单源摆盘）+ 审计接线（uitest 通用入口）。验收文件 = spec.json（唯一）。
//
// 窗组成：说明卡 + 官方 11 demo 卡（draggable 依赖拖拽排序能力未建=C12 挂账
// 不入窗；control/animation 的 Input 添加部分待 F3 回填，关闭/动画真实可交互）
// + 功能 API 表。
//
//	go run ./examples/kit/tag                       # 人工看窗
//	go run ./examples/kit/tag -spec-auto            # headless 审计（JSON）
//	go run ./examples/kit/tag --audit               # 真窗全自动审计
//	go run ./examples/kit/tag -fp baseline|check    # 数值指纹基线
//	go run ./examples/kit/tag -theme dark # 主题车道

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

// ---- 卡片标题（与官方 index.zh-CN.md demo 卡同源，stale 即红） ----

const (
	cardBasic      = "基本"
	cardColorful   = "多彩标签"
	cardStatus     = "预设状态的标签"
	cardIcon       = "图标按钮"
	cardCheckable  = "可选择标签"
	cardControl    = "动态添加和删除"
	cardDisabled   = "禁用标签"
	cardCustomize  = "自定义关闭按钮"
	cardAnimation  = "添加动画"
	cardCompToken  = "组件 Token"
	cardStyleClass = "自定义语义结构的样式和类"
)

// ---- 实例定位（fixtures 单源，窗渲染与审计共用） ----

type tagFixture struct {
	ID    string // "tag#<全局序>"
	Card  string
	Props kit.TagProps
}

type chkFixture struct {
	ID    string // "chk#<序>"
	Card  string
	Props kit.CheckableTagProps
}

var (
	tagPresets  = []string{"magenta", "red", "volcano", "orange", "gold", "lime", "green", "cyan", "blue", "geekblue", "purple"}
	tagCustoms  = []string{"#f50", "#2db7f5", "#87d068", "#108ee9"}
	tagVariants = []kit.TagVariant{kit.TagFilled, kit.TagSolid, kit.TagOutlined}
	tagStatuses = []struct {
		status string
		icon   string
		spin   bool
	}{
		{"success", "check-circle", false},
		{"processing", "sync", true},
		{"warning", "exclamation-circle", false},
		{"error", "close-circle", false},
		{"default", "clock-circle", false},
	}
)

// 真窗交互证据（audit fact 通道）
var (
	demoClosed      = map[string]bool{}
	demoCloseCount  int
	demoLinkCount   int
	demoCheckCount  int
	demoYes         = true
	demoIconChecked = [4]bool{true, false, false, false}
	demoSingle      = []string{"Books"}
	demoMulti       = []string{"Movies", "Music"}
	demoGroupLast   string
	demoWin         *kit.Window // 宿主接线句柄（受控翻指针后 Rebuild 刷 props）
)

// rebuildDemo 受控翻指针后刷新 props 流（宿主控制动词）。
func rebuildDemo() {
	if demoWin != nil {
		demoWin.Rebuild()
	}
}

func tagFixtures() []tagFixture {
	var all []tagFixture
	add := func(card string, p kit.TagProps) {
		all = append(all, tagFixture{Card: card, Props: p})
	}
	closeHook := func(id string) func() bool {
		return func() bool {
			demoCloseCount++
			demoClosed[id] = true
			return false
		}
	}
	// ---- 基本（demo/basic.tsx 6 例） ----
	add(cardBasic, kit.TagProps{Children: "Tag 1"})
	add(cardBasic, kit.TagProps{Children: "Link", Href: "https://ant.design", OnLinkClick: func() { demoLinkCount++ }})
	add(cardBasic, kit.TagProps{Children: "Prevent Default", Closable: true, OnClose: func() bool { demoCloseCount++; return true }})
	add(cardBasic, kit.TagProps{Children: "Tag 2", Closable: true, CloseIcon: "close-circle", OnClose: closeHook("basic-tag2")})
	add(cardBasic, kit.TagProps{Children: "Tag 3", Closable: true, CloseIcon: "delete", OnClose: closeHook("basic-tag3")})
	add(cardBasic, kit.TagProps{Children: "Tag 4"})
	// ---- 多彩标签（11 预设×3 变体 + 4 自定义×3 变体 = 45） ----
	for _, v := range tagVariants {
		for _, c := range tagPresets {
			add(cardColorful, kit.TagProps{Children: c, Color: c, Variant: v})
		}
	}
	for _, v := range tagVariants {
		for _, c := range tagCustoms {
			add(cardColorful, kit.TagProps{Children: c, Color: c, Variant: v})
		}
	}
	// ---- 预设状态（5 状态×3 变体 = 15，processing spin） ----
	for _, v := range tagVariants {
		for _, s := range tagStatuses {
			add(cardStatus, kit.TagProps{Children: s.status, Color: s.status, Variant: v, Icon: s.icon, IconSpin: s.spin})
		}
	}
	// ---- 图标按钮（4 品牌 + 2 自定义 SVG） ----
	add(cardIcon, kit.TagProps{Children: "Twitter", Icon: "twitter", Color: "#55acee"})
	add(cardIcon, kit.TagProps{Children: "Youtube", Icon: "youtube", Color: "#cd201f"})
	add(cardIcon, kit.TagProps{Children: "Facebook", Icon: "facebook", Color: "#3b5999"})
	add(cardIcon, kit.TagProps{Children: "LinkedIn", Icon: "linkedin", Color: "#55acee"})
	add(cardIcon, kit.TagProps{Children: "Star", Icon: "custom-star", Color: "#faad14"})
	add(cardIcon, kit.TagProps{Children: "Heart", Icon: "custom-heart-tag", Color: "#eb2f96"})
	// ---- 动态添加和删除（3 可关闭；Input 添加待 F3 回填） ----
	add(cardControl, kit.TagProps{Children: "Unremovable"})
	add(cardControl, kit.TagProps{Children: "Tag 2", Closable: true, OnClose: closeHook("control-tag2")})
	add(cardControl, kit.TagProps{Children: "Tag 3", Closable: true, OnClose: closeHook("control-tag3")})
	// ---- 禁用标签（6 tag + checkable/group 另计） ----
	add(cardDisabled, kit.TagProps{Children: "Basic Tag", Disabled: true})
	add(cardDisabled, kit.TagProps{Children: "Link Tag", Disabled: true, Href: "https://ant.design", OnLinkClick: func() { demoLinkCount++ }})
	add(cardDisabled, kit.TagProps{Children: "Href Tag", Disabled: true, Href: "https://ant.design"})
	add(cardDisabled, kit.TagProps{Children: "Icon Tag", Disabled: true, Color: "success", Icon: "check-circle"})
	add(cardDisabled, kit.TagProps{Children: "Closable Tag", Disabled: true, Closable: true, OnClose: closeHook("disabled-tag")})
	add(cardDisabled, kit.TagProps{Children: "Solid Tag", Disabled: true, Color: "blue", Variant: kit.TagSolid})
	// ---- 自定义关闭按钮（文本 + 图标） ----
	add(cardCustomize, kit.TagProps{Children: "Tag1", Closable: true, CloseIcon: "Close", OnClose: closeHook("customize-text")})
	add(cardCustomize, kit.TagProps{Children: "Tag2", Closable: true, CloseIcon: "close-circle", OnClose: closeHook("customize-icon")})
	// ---- 添加动画（入场 MotionEntrance + 关闭退出动画） ----
	add(cardAnimation, kit.TagProps{Children: "Tag 1", Closable: true, MotionEntrance: true, OnClose: closeHook("anim-tag1")})
	add(cardAnimation, kit.TagProps{Children: "Tag 2", Closable: true, MotionEntrance: true, OnClose: closeHook("anim-tag2")})
	add(cardAnimation, kit.TagProps{Children: "Tag 3", Closable: true, MotionEntrance: true, OnClose: closeHook("anim-tag3")})
	// ---- 组件 Token（Styles 等价映射，ConfigProvider 注入待 F6） ----
	tokenBg := theme.Hex("#f9f0ff")
	tokenColor := theme.Hex("#4b34d3")
	add(cardCompToken, kit.TagProps{Children: "Link", Href: "https://ant.design", Styles: kit.TagStyles{RootBg: &tokenBg, ContentColor: &tokenColor}})
	add(cardCompToken, kit.TagProps{Children: "Filled", Variant: kit.TagFilled, Styles: kit.TagStyles{RootBg: &tokenBg, ContentColor: &tokenColor}})
	add(cardCompToken, kit.TagProps{Children: "Outlined", Variant: kit.TagOutlined, Styles: kit.TagStyles{RootBg: &tokenBg, ContentColor: &tokenColor}})
	add(cardCompToken, kit.TagProps{Children: "Solid", Variant: kit.TagSolid, Styles: kit.TagStyles{RootBg: &tokenBg, ContentColor: &tokenColor}})
	// ---- 自定义语义结构的样式和类（styles 类型化等价；classNames C11 DIFF） ----
	scBg := theme.Hex("#e6f7ff")
	scIcon := theme.Hex("#52c41a")
	scContent := theme.Hex("#262626")
	add(cardStyleClass, kit.TagProps{Children: "styles root", Icon: "smile", Styles: kit.TagStyles{RootBg: &scBg}})
	add(cardStyleClass, kit.TagProps{Children: "styles icon", Icon: "smile", Styles: kit.TagStyles{IconColor: &scIcon}})
	add(cardStyleClass, kit.TagProps{Children: "styles content", Styles: kit.TagStyles{ContentColor: &scContent}})
	add(cardStyleClass, kit.TagProps{Children: "styles all", Icon: "smile", Closable: true, Styles: kit.TagStyles{RootBg: &scBg, IconColor: &scIcon, ContentColor: &scContent}})

	for i := range all {
		all[i].ID = fmt.Sprintf("tag#%d", i)
		if all[i].Props.Closable {
			all[i].Props.TrackID = fmt.Sprintf("close#%d", i)
		}
	}
	return all
}

func chkFixtures() []chkFixture {
	all := []chkFixture{
		// 图标按钮卡：4 个带图标 checkable（官方 checked [true,false,false,false]）
		{Card: cardIcon, Props: kit.CheckableTagProps{Children: "Twitter", Icon: "twitter", Checked: demoIconChecked[0], OnChange: func(v bool) { demoIconChecked[0] = v; demoCheckCount++; rebuildDemo() }}},
		{Card: cardIcon, Props: kit.CheckableTagProps{Children: "Youtube", Icon: "youtube", Checked: demoIconChecked[1], OnChange: func(v bool) { demoIconChecked[1] = v; demoCheckCount++; rebuildDemo() }}},
		{Card: cardIcon, Props: kit.CheckableTagProps{Children: "Facebook", Icon: "facebook", Checked: demoIconChecked[2], OnChange: func(v bool) { demoIconChecked[2] = v; demoCheckCount++; rebuildDemo() }}},
		{Card: cardIcon, Props: kit.CheckableTagProps{Children: "LinkedIn", Icon: "linkedin", Checked: demoIconChecked[3], OnChange: func(v bool) { demoIconChecked[3] = v; demoCheckCount++; rebuildDemo() }}},
		// 可选择标签卡：完全受控 Yes
		{Card: cardCheckable, Props: kit.CheckableTagProps{Children: "Yes", Checked: demoYes, OnChange: func(v bool) { demoYes = v; demoCheckCount++; rebuildDemo() }}},
		// 禁用标签卡：disabled checkable ×2
		{Card: cardDisabled, Props: kit.CheckableTagProps{Children: "Disabled", Disabled: true, Checked: false, OnChange: func(v bool) { demoCheckCount++ }}},
		{Card: cardDisabled, Props: kit.CheckableTagProps{Children: "Disabled Checked", Disabled: true, Checked: true, OnChange: func(v bool) { demoCheckCount++ }}},
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("chk#%d", i)
	}
	return all
}

var groupOptions = []kit.CheckableTagOption{
	{Value: "Movies", Label: "Movies"},
	{Value: "Books", Label: "Books"},
	{Value: "Music", Label: "Music"},
	{Value: "Sports", Label: "Sports"},
}

// ---- props 速记与自定义 SVG（官方 icon demo StarIcon/HeartIcon 真源路径） ----

func registerCustomSVGs() {
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-star", W: 24, H: 24,
		Paths: []kit.PrimCustomSVGPath{{D: "M12 2l2.9 6.3 6.9.8-5.1 4.7 1.4 6.8L12 17.2 5.9 20.6l1.4-6.8L2.2 9.1l6.9-.8z"}},
	})
	kit.PrimRegisterCustomSVG(kit.PrimCustomSVGEntry{
		Key: "custom-heart-tag", W: 24, H: 24,
		Paths: []kit.PrimCustomSVGPath{{D: "M12 20.7l-1.4-1.3C5.4 14.8 2 11.7 2 8a5 5 0 0 1 10-1.7A5 5 0 0 1 22 8c0 3.7-3.4 6.8-8.6 11.4L12 20.7z"}},
	})
}

// ---- 组件公开 API 读数（审计 Facts 面） ----

func tagFacts(tokens theme.Tokens, p kit.TagProps) map[string]any {
	r := kit.ResolveTag(tokens, p)
	return map[string]any{
		"variant":        string(r.Variant),
		"color_kind":     r.ColorKind,
		"bg":             r.Bg,
		"border":         r.BorderColor,
		"text":           r.TextColor,
		"icon_color":     r.IconColor,
		"show_border":    r.ShowBorder,
		"font_size":      r.FontSize,
		"line_height_px": r.LineHeightPx,
		"padding_inline": r.PaddingInline,
		"icon_size":      r.IconSize,
		"radius":         r.Radius,
		"disabled":       r.Disabled,
		"closable":       r.Closable,
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range tagFixtures() {
		for k, v := range tagFacts(tokens, f.Props) {
			out[fmt.Sprintf("tag#%d.%s", i, k)] = v
		}
	}
	for i, f := range chkFixtures() {
		r := kit.ResolveCheckableTag(tokens, f.Props, false, false)
		out[fmt.Sprintf("chk#%d.checked", i)] = r.Checked
		out[fmt.Sprintf("chk#%d.bg", i)] = r.Bg
		out[fmt.Sprintf("chk#%d.text", i)] = r.TextColor
	}
	for i, opt := range groupOptions {
		out[fmt.Sprintf("gopt-single#%d.checked", i)] = kit.GroupChecked(demoSingle, opt.Value)
		out[fmt.Sprintf("gopt-multi#%d.checked", i)] = kit.GroupChecked(demoMulti, opt.Value)
	}
	out["demo.close_count"] = float64(demoCloseCount)
	out["demo.link_count"] = float64(demoLinkCount)
	out["demo.check_count"] = float64(demoCheckCount)
	out["demo.group_last"] = demoGroupLast
	for id, closed := range demoClosed {
		out["demo.closed."+id] = closed
	}
	return out
}

// ---- 审计 Controller ----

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

// ---- 窗与 meta ----

type tagPage struct{}

func (tagPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(tagMeta()) }

func tagMeta() doc.Meta {
	return doc.Meta{
		ID:    "tag",
		Title: "Tag 标签",
		What: []string{
			"进行标记和分类的小标签（对齐 antd Tag 6.5.1：Tag / CheckableTag / CheckableTagGroup）",
			"三变体 filled/solid/outlined × 颜色 default/11 预设/4 状态/自定义（HSL l=0.95 底）",
			"可关闭 closable（closeIcon 图标/文本，onClose preventDefault 链，退出动画）；禁用 disabled",
			"CheckableTag 完全受控；CheckableTagGroup 单选/多选 × 受控/非受控",
			"未实现：拖拽排序（依赖拖拽能力，C12 挂账）；动态添加的 Input 部分（待 F3）；ConfigProvider token 注入（待 F6，Styles 等价演示）",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic：Tag/Link/preventDefault 关闭/自定义 closeIcon。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardBasic)
			}},
			{Title: cardColorful, Note: "官方 colorful：11 预设色 + 4 自定义色 × filled/solid/outlined。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagWrap(cardColorful)
			}},
			{Title: cardStatus, Note: "官方 status：success/processing(spin)/warning/error/default × 三变体。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagWrap(cardStatus)
			}},
			{Title: cardIcon, Note: "官方 icon：品牌图标标签 + 自定义 SVG + 带图标 CheckableTag。", Build: func(ctx kit.BuildContext) kit.Widget {
				return kit.ColumnSpacing(8, tagRow(cardIcon), chkRow(cardIcon))
			}},
			{Title: cardCheckable, Note: "官方 checkable：完全受控 CheckableTag + 单选/多选 Group（Form 包装不入窗）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return kit.ColumnSpacing(8,
					chkRow(cardCheckable),
					kit.TrackedRect("group-single", kit.CheckableTagGroup(kit.CheckableTagGroupProps{
						Options: groupOptions, Value: demoSingle, ValueSet: true, TrackID: "gopt-single",
						OnChange: func(v []string) {
							demoSingle = v
							demoGroupLast = strings.Join(v, ",")
							demoCheckCount++
							rebuildDemo()
						},
					})),
					kit.TrackedRect("group-multi", kit.CheckableTagGroup(kit.CheckableTagGroupProps{
						Options: groupOptions, Multiple: true, Value: demoMulti, ValueSet: true, TrackID: "gopt-multi",
						OnChange: func(v []string) { demoMulti = v; demoGroupLast = strings.Join(v, ","); demoCheckCount++; rebuildDemo() },
					})),
				)
			}},
			{Title: cardControl, Note: "官方 control：可关闭删除（Input 动态添加待 F3 回填）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardControl)
			}},
			{Title: cardDisabled, Note: "官方 disabled：禁用 tag/checkable/group（message 提示以回调计数证据）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return kit.ColumnSpacing(8, tagWrap(cardDisabled), chkRow(cardDisabled),
					kit.TrackedRect("group-disabled", kit.CheckableTagGroup(kit.CheckableTagGroupProps{
						Options: groupOptions, Multiple: true, Value: []string{"Books"}, ValueSet: true, Disabled: true, TrackID: "gopt-disabled",
					})))
			}},
			{Title: cardCustomize, Note: "官方 customize：closeIcon 文本/图标自定义。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardCustomize)
			}},
			{Title: cardAnimation, Note: "官方 animation：入场 scale/opacity（mount）+ 关闭退出动画（点击可验）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardAnimation)
			}},
			{Title: cardCompToken, Note: "官方 component-token：defaultBg/defaultColor 覆盖（Styles 等价，ConfigProvider 待 F6）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardCompToken)
			}},
			{Title: cardStyleClass, Note: "官方 style-class：styles root/icon/content 类型化等价（classNames C11 DIFF）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return tagRow(cardStyleClass)
			}},
		},
		API: tagAPITable(),
	}
}

func tagInstances(card string) []tagFixture {
	var out []tagFixture
	for _, f := range tagFixtures() {
		if f.Card == card {
			out = append(out, f)
		}
	}
	return out
}

func tagRow(card string) kit.Widget {
	fx := tagInstances(card)
	items := make([]kit.Widget, 0, len(fx))
	for _, f := range fx {
		items = append(items, kit.TrackedRect(f.ID, kit.Tag(f.Props)))
	}
	return kit.RowSpacing(8, items...)
}

// tagWrap 多行摆盘（官方 Flex wrap；引擎 flex wrap 未建，按 6 列分行）。
func tagWrap(card string) kit.Widget {
	fx := tagInstances(card)
	var rows []kit.Widget
	for i := 0; i < len(fx); i += 6 {
		end := i + 6
		if end > len(fx) {
			end = len(fx)
		}
		items := make([]kit.Widget, 0, end-i)
		for _, f := range fx[i:end] {
			items = append(items, kit.TrackedRect(f.ID, kit.Tag(f.Props)))
		}
		rows = append(rows, kit.RowSpacing(8, items...))
	}
	return kit.ColumnSpacing(8, rows...)
}

func chkRow(card string) kit.Widget {
	var items []kit.Widget
	for _, f := range chkFixtures() {
		if f.Card == card {
			items = append(items, kit.TrackedRect(f.ID, kit.CheckableTag(f.Props)))
		}
	}
	return kit.RowSpacing(8, items...)
}

// ---- 入口 ----

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit verification (JSON verdict on stdout)")
	auditReal := flag.Bool("audit", false, "real-window audit (report JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane: default|dark|compact|dark-compact")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "tag", "spec.json")

	registerCustomSVGs()

	if *fpMode != "" {
		fpPath := "examples/kit/tag/testdata/spec_golden/tag_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/tag/testdata/spec_golden/tag_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTag(*fpMode, fpPath, *themeName)
			return
		case "restyle":
			off := os.Getenv("GPUI_OFFICIAL_JSON")
			if off == "" {
				fmt.Fprintln(os.Stderr, "-fp restyle: GPUI_OFFICIAL_JSON=<path> required")
				os.Exit(2)
			}
			fpRestyle(off)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(tagPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-tag", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit tag — 11 official demos + API 表",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   true,
	}, tagPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tag: window:", err)
		os.Exit(1)
	}

	demoWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-tag-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "tag: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-tag", "ok": true, "demos": 11, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunTag(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-tag-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit tag — fingerprint",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   false,
	}, tagPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tag fp: window:", err)
		os.Exit(1)
	}
	go func() {
		os.Exit(fingerprint.Lane(win, mode, fpPath))
	}()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tag fp: run:", err)
		os.Exit(1)
	}
}
