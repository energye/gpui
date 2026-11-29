//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Typography 示例窗（唯一用户层代码）：应用创建 + doc 标准窗 + 组件使用（fixtures
// 单源摆盘）+ 审计接线（uitest 通用入口）。验收文件 = spec.json（唯一），
// 目录只含应用/代码/spec.json（V1：无图片、无产物落盘；审计报告走临时目录）。
//
//	go run ./examples/kit/typography                       # 人工看窗
//	go run ./examples/kit/typography -spec-auto            # headless 审计（JSON）
//	go run ./examples/kit/typography -audit                # 真窗全自动审计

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

// 段落类实例的版心宽（卡内容宽；官方 demo 段落自然换行宽）。
const contentW = 720.0

// ---- 卡片标题（与官方 index.zh-CN.md demo 卡同源，stale 即红） ----

const (
	cardBasic    = "基本"
	cardTitle    = "标题组件"
	cardText     = "文本与超链接组件"
	cardEditable = "可编辑"
	cardCopyable = "可复制"
	cardEllipsis = "省略号"
	cardCtl      = "受控省略展开/收起"
	cardMiddle   = "省略中间"
	cardSuffix   = "后缀"
	cardTable    = "表格"
	cardRich     = "富文本子节点"
)

// ---- 实例定位（fixtures 单源，窗渲染与审计共用） ----

type typographyFixture struct {
	ID    string // "typography#<全局序>"（TrackedRect 登记名）
	Card  string
	Props kit.TypographyProps
}

// antd 官方 demo 原文（basic 段落，与 demo/basic.tsx 逐句对应）。
const (
	basicIntroEn = "In the process of internal desktop applications development, many different design specs and implementations would be involved, which might cause designers and developers difficulties and duplication and reduce the efficiency of development."
	basicStrong  = "uniform the user interface specs for internal background projects, lower the unnecessary cost of design differences and implementation and liberate the resources of design and front-end development"
	basicAims    = "After massive project practice and summaries, Ant Design, a design language for background applications, is refined by Ant UED Team, which aims to " + basicStrong + "."
	basicSupply  = "We supply a series of design principles, practical patterns and high quality design resources (Sketch and Axure), to help people create their product prototypes beautifully and efficiently."
	basicIntroCn = "蚂蚁的企业级产品是一个庞大且复杂的体系。这类产品不仅量级巨大且功能复杂，而且变动和并发频繁，常常需要设计与开发能够快速的做出响应。同时这类产品中有存在很多类似的页面以及组件，可以通过抽象得到一些稳定且高复用性的内容。"
	basicAntCn   = "随着商业化的趋势，越来越多的企业级产品对更好的用户体验有了进一步的要求。带着这样的一个终极目标，我们（蚂蚁集团体验技术部）经过大量的项目实践和总结，逐步打磨出一个服务于企业级产品的设计体系 Ant Design。基于『确定』和『自然』的设计价值观，通过模块化的解决方案，降低冗余的生产成本，让设计者专注于更好的用户体验。"
	basicResCn   = "我们提供完善的设计原则、最佳实践和设计资源文件（Sketch 和Axure），来帮助业务快速设计出高质量的产品原型。"

	ellipsisLong = "Ant Design, a design language for background applications, is refined by Ant UED Team."

	// 可编辑官方原文（demo/editable.tsx）。
	editBasic   = "This is an editable text."
	editLimited = "This is an editable text with limited length."
	editH1      = "h1. Ant Design"
	editLong    = "This is a loooooooooooooooooooooooooooooooong editable text with suffix."
	editCustom  = "Custom Edit icon and replace tooltip text."
	editTrigger = "Text or icon as trigger - click to start editing."
	editEnter   = "Editable text with a custom enter icon in edit field."
	editNoEnter = "Editable text with no enter icon in edit field."
	editHide    = "Hide Edit tooltip."

	// 可复制官方剩余文本（custom icon/tooltips、async 为 C11-B 不入窗）。
	copyCustom  = "Custom Copy icon and replace tooltips text."
	copyHide    = "Hide Copy tooltips."
	copyRequest = "Request copy text."

	// 中间省略官方原文（demo/ellipsis-middle.tsx）：尾部 12 字符保留为 suffix。
	middleFull = "In the process of internal desktop applications development, many different design specs and implementations would be involved, which might cause designers and developers difficulties and duplication and reduce the efficiency of development."
	middleTail = "development."

	// 后缀卡官方原文（demo/suffix.tsx 莎士比亚独白）。
	suffixArticle = "To be, or not to be, that is the question: Whether it is nobler in the mind to suffer. The slings and arrows of outrageous fortune Or to take arms against a sea of troubles, And by opposing end them? To die: to sleep; No more; and by a sleep to say we end The heart-ache and the thousand natural shocks That flesh is heir to, 'tis a consummation Devoutly to be wish'd. To die, to sleep To sleep- perchance to dream: ay, there's the rub! For in that sleep of death what dreams may come When we have shuffled off this mortal coil, Must give us pause. There 's the respect That makes calamity of so long life"
	suffixTail    = "--William Shakespeare"
)

// 官方原文派生值（运行时派生，非 const）。
var (
	ellipsisPara6 = strings.Repeat(ellipsisLong+" ", 6)
	middleStart   = middleFull[:len(middleFull)-12]
)

// typoCtlExpanded 是受控省略卡的受控指针（初值 false = 收起；
// 受控翻转走宿主控制动词，窗内摆初始态）。
var typoCtlExpanded = false

// 真窗交互证据（audit fact 通道）：操作符/链接点击计数由回调写入，
// realController.Facts() 透出给断言层。demoWin 为宿主接线句柄
// （剪贴板末端写入——组件层不依赖 Window，宿主组合层接线）。
var (
	demoCopyCount     int
	demoLinkCount     int
	demoClipboardLast string
	demoWin           *kit.Window
)

// typographyFixtures lists every rendered instance in build order
// (官方 demo 逐卡逐例镜像；debug 例与 icon/tooltip 定制例不入窗，见 spec differences).
func typographyFixtures() []typographyFixture {
	all := []typographyFixture{
		// ---- 基本（demo/basic.tsx）：标题/段落/装饰/链接走读 ----
		{Card: cardBasic, Props: tpTitle(1, "Introduction")},
		{Card: cardBasic, Props: tpPara(basicIntroEn)},
		{Card: cardBasic, Props: tpPara(basicAims)},
		{Card: cardBasic, Props: tpTextStrong(basicStrong)},
		{Card: cardBasic, Props: tpTitle(2, "Guidelines and Resources")},
		{Card: cardBasic, Props: tpPara(basicSupply)},
		{Card: cardBasic, Props: tpTextCode("Sketch")},
		{Card: cardBasic, Props: tpTextKeyboard("Esc")},
		{Card: cardBasic, Props: tpLink("Principles")},
		{Card: cardBasic, Props: tpTitle(1, "介绍")},
		{Card: cardBasic, Props: tpPara(basicIntroCn)},
		{Card: cardBasic, Props: tpPara(basicAntCn)},
		{Card: cardBasic, Props: tpTextMark("『确定』和『自然』")},
		{Card: cardBasic, Props: tpTextStrong("更好的用户体验")},
		{Card: cardBasic, Props: tpTitle(2, "设计资源")},
		{Card: cardBasic, Props: tpPara(basicResCn)},
		// ---- 标题组件（demo/title.tsx）：h1..h5 五档 ----
		{Card: cardTitle, Props: tpTitle(1, "h1. Ant Design")},
		{Card: cardTitle, Props: tpTitle(2, "h2. Ant Design")},
		{Card: cardTitle, Props: tpTitle(3, "h3. Ant Design")},
		{Card: cardTitle, Props: tpTitle(4, "h4. Ant Design")},
		{Card: cardTitle, Props: tpTitle(5, "h5. Ant Design")},
		// ---- 文本与超链接组件（demo/text.tsx）：语义色+装饰 14 例 ----
		{Card: cardText, Props: tpText("Ant Design (default)")},
		{Card: cardText, Props: tpTextType(kit.TypographyTypeSecondary, "Ant Design (secondary)")},
		{Card: cardText, Props: tpTextType(kit.TypographyTypeSuccess, "Ant Design (success)")},
		{Card: cardText, Props: tpTextType(kit.TypographyTypeWarning, "Ant Design (warning)")},
		{Card: cardText, Props: tpTextType(kit.TypographyTypeDanger, "Ant Design (danger)")},
		{Card: cardText, Props: tpTextDisabled("Ant Design (disabled)")},
		{Card: cardText, Props: tpTextMark("Ant Design (mark)")},
		{Card: cardText, Props: tpTextCode("Ant Design (code)")},
		{Card: cardText, Props: tpTextKeyboard("Ant Design (keyboard)")},
		{Card: cardText, Props: tpTextUnderline("Ant Design (underline)")},
		{Card: cardText, Props: tpTextDelete("Ant Design (delete)")},
		{Card: cardText, Props: tpTextStrong("Ant Design (strong)")},
		{Card: cardText, Props: tpTextItalic("Ant Design (italic)")},
		{Card: cardText, Props: tpLink("Ant Design (Link)")},
		// ---- 可编辑（demo/editable.tsx 子集：icon/tooltip/triggerType/enterIcon
		//      定制不入窗 = DIFF；状态机经 headless 逻辑车道断言） ----
		{Card: cardEditable, Props: tpParaEditable(editBasic)},
		{Card: cardEditable, Props: tpParaEditableMax(editLimited, 50)},
		{Card: cardEditable, Props: tpTitleEditable(1, editH1)},
		// ---- 可复制（demo/copyable.tsx 子集） ----
		{Card: cardCopyable, Props: tpParaCopyable("This is a copyable text.")},
		{Card: cardCopyable, Props: tpParaCopyText("Replace copy text.", "Hello, Ant Design!")},
		{Card: cardCopyable, Props: tpParaCopyStart("Copy action at the start.")},
		{Card: cardCopyable, Props: tpTextCopyPayload("text to be copied")},
		// ---- 省略号（demo/ellipsis.tsx；Switch 开关为其它组件不入窗，
		//      静态演示两档省略） ----
		{Card: cardEllipsis, Props: tpParaEllipsis(ellipsisPara6, 1)},
		{Card: cardEllipsis, Props: tpParaEllipsisMore(ellipsisPara6, 2)},
		{Card: cardEllipsis, Props: tpTextEllipsis(ellipsisLong, 200)},
		{Card: cardEllipsis, Props: tpTextCodeEllipsis(ellipsisLong, 200)},
		// ---- 受控省略展开/收起（demo/ellipsis-controlled.tsx：rows2 +
		//      collapsible 受控 + copyable；Switch/Slider 不入窗） ----
		{Card: cardCtl, Props: tpParaCtlEllipsis(strings.Repeat(ellipsisLong, 20), &typoCtlExpanded)},
		// ---- 省略中间（demo/ellipsis-middle.tsx：start+尾部 suffix 保留） ----
		{Card: cardMiddle, Props: tpTextSuffix(middleStart, middleTail)},
		{Card: cardBasic, Props: tpLink("Patterns")},
		// ---- 后缀（demo/suffix.tsx） ----
		{Card: cardSuffix, Props: tpParaSuffix(suffixArticle, suffixTail)},
		// ---- 表格（demo/table.tsx：标题是 Typography，单元格是普通文本） ----
		{Card: cardTable, Props: tpTitle(4, "Typography with Table")},
		// ---- 官方 editable 剩余实例（文本对齐；custom icon/tooltip/
		//      triggerType/enterIcon 定制为 C11-B 不入窗） ----
		{Card: cardEditable, Props: tpParaEditable(editLong)},
		{Card: cardEditable, Props: tpParaEditable(editCustom)},
		{Card: cardEditable, Props: tpParaEditable(editTrigger)},
		{Card: cardEditable, Props: tpParaEditable(editEnter)},
		{Card: cardEditable, Props: tpParaEditable(editNoEnter)},
		{Card: cardEditable, Props: tpParaEditable(editHide)},
		{Card: cardEditable, Props: tpTitleEditable(2, "h2. Ant Design")},
		{Card: cardEditable, Props: tpTitleEditable(3, "h3. Ant Design")},
		{Card: cardEditable, Props: tpTitleEditable(4, "h4. Ant Design")},
		{Card: cardEditable, Props: tpTitleEditable(5, "h5. Ant Design")},
		// ---- 官方 copyable 剩余实例（custom icon/tooltips/async 为 C11-B） ----
		{Card: cardCopyable, Props: tpParaCopyable(copyCustom)},
		{Card: cardCopyable, Props: tpParaCopyable(copyHide)},
		{Card: cardCopyable, Props: tpParaCopyable(copyRequest)},
		// ---- 官方 basic 嵌套子文本（strong/code/link 的独立实例；容器 ul/
		//      blockquote/pre 为 Typography 富子节点能力缺口，另行登记） ----
		{Card: cardBasic, Props: tpLink("Resource Download")},
		{Card: cardBasic, Props: tpLink("设计原则")},
		{Card: cardBasic, Props: tpLink("设计模式")},
		{Card: cardBasic, Props: tpLink("设计资源")},
		{Card: cardBasic, Props: tpTextCode("Axure")},
		{Card: cardBasic, Props: tpPara("Press Esc to exit...")},
		{Card: cardBasic, Props: tpPara("按Esc键退出阅读……")},
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("typography#%d", i)
	}
	return all
}

// ---- props 速记（每例一组，与官方 demo 参数逐项对应） ----

func tpText(s string) kit.TypographyProps { p := kit.DefaultTypographyProps(); p.Value = s; return p }
func tpTitle(level int, s string) kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Kind = kit.TypographyTitle
	p.Level = level
	p.Value = s
	return p
}
func tpPara(s string) kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Kind = kit.TypographyParagraph
	p.Value = s
	p.MaxWidth = contentW
	return p
}
func tpLink(s string) kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Kind = kit.TypographyLink
	p.Value = s
	p.OnClick = func() { demoLinkCount++ }
	return p
}

func tpTextType(t kit.TypographyType, s string) kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Type = t
	p.Value = s
	return p
}
func tpTextStrong(s string) kit.TypographyProps   { p := tpText(s); p.Strong = true; return p }
func tpTextItalic(s string) kit.TypographyProps   { p := tpText(s); p.Italic = true; return p }
func tpTextMark(s string) kit.TypographyProps     { p := tpText(s); p.Mark = true; return p }
func tpTextCode(s string) kit.TypographyProps     { p := tpText(s); p.Code = true; return p }
func tpTextKeyboard(s string) kit.TypographyProps { p := tpText(s); p.Keyboard = true; return p }
func tpTextUnderline(s string) kit.TypographyProps {
	p := tpText(s)
	p.Underline = true
	return p
}
func tpTextDelete(s string) kit.TypographyProps { p := tpText(s); p.Delete = true; return p }
func tpTextDisabled(s string) kit.TypographyProps {
	p := tpText(s)
	p.Disabled = true
	return p
}

func tpParaEditable(s string) kit.TypographyProps {
	p := tpPara(s)
	p.Editable = kit.TypographyEditable{On: true}
	return p
}
func tpParaEditableMax(s string, max int) kit.TypographyProps {
	p := tpParaEditable(s)
	p.Editable.MaxLength = max
	return p
}
func tpTitleEditable(level int, s string) kit.TypographyProps {
	p := tpTitle(level, s)
	p.Editable = kit.TypographyEditable{On: true}
	return p
}

func tpParaCopyable(s string) kit.TypographyProps {
	p := tpPara(s)
	p.Copyable = kit.TypographyCopyable{On: true, OnCopy: func(text string) {
		demoCopyCount++
		// 可感知末端（C13）：宿主剪贴板真写入
		if demoWin != nil {
			if cb := demoWin.Clipboard(); cb != nil {
				if err := cb.Set("text/plain", text); err == nil {
					demoClipboardLast = text
				}
			}
		}
	}}
	return p
}
func tpParaCopyText(s, payload string) kit.TypographyProps {
	p := tpPara(s)
	p.Copyable = kit.TypographyCopyable{On: true, Text: payload}
	return p
}
func tpParaCopyStart(s string) kit.TypographyProps {
	p := tpPara(s)
	p.Copyable = kit.TypographyCopyable{On: true}
	p.ActionsPlacement = kit.TypographyActionsStart
	return p
}
func tpTextCopyPayload(payload string) kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Copyable = kit.TypographyCopyable{On: true, Text: payload}
	return p
}

func tpParaEllipsis(s string, rows int) kit.TypographyProps {
	p := tpPara(s)
	p.Ellipsis = kit.TypographyEllipsis{On: true, Rows: rows}
	return p
}
func tpParaEllipsisExpandable(s string, rows int) kit.TypographyProps {
	p := tpParaEllipsis(s, rows)
	p.Ellipsis.Expandable = true
	return p
}

// tpParaEllipsisMore mirrors the official ellipsis demo's
// `{ rows: 2, expandable: true, symbol: 'more' }` instance.
func tpParaEllipsisMore(s string, rows int) kit.TypographyProps {
	p := tpParaEllipsisExpandable(s, rows)
	p.Ellipsis.Symbol = "more"
	return p
}
func tpTextEllipsis(s string, w float64) kit.TypographyProps {
	p := tpText(s)
	p.MaxWidth = w
	p.Ellipsis = kit.TypographyEllipsis{On: true, Rows: 1}
	return p
}
func tpTextCodeEllipsis(s string, w float64) kit.TypographyProps {
	p := tpTextEllipsis(s, w)
	p.Code = true
	return p
}
func tpParaCtlEllipsis(s string, ctl *bool) kit.TypographyProps {
	p := tpParaEllipsis(s, 2)
	p.Ellipsis.Expandable = true
	p.Ellipsis.Collapsible = true
	p.Ellipsis.ExpandedCtl = ctl
	p.Ellipsis.OnExpand = func(v bool) { *ctl = v } // 操作符点击→宿主翻指针（受控语义）
	p.Copyable = kit.TypographyCopyable{On: true}
	return p
}
func tpTextSuffix(s, suffix string) kit.TypographyProps {
	p := tpText(s)
	p.MaxWidth = contentW
	p.Ellipsis = kit.TypographyEllipsis{On: true, Rows: 1, Suffix: suffix}
	return p
}
func tpTextMiddle(s string) kit.TypographyProps {
	p := tpText(s)
	p.MaxWidth = contentW
	p.Ellipsis = kit.TypographyEllipsis{On: true, Rows: 1, Middle: true}
	return p
}
func tpParaSuffix(s, suffix string) kit.TypographyProps {
	p := tpParaEllipsisExpandable(suffixArticle, 1)
	p.Value = s
	p.Ellipsis.Suffix = suffix
	return p
}

// ---- 组件公开 API 读数（审计 Facts 面） ----

func typoFacts(tokens theme.Tokens, props kit.TypographyProps) map[string]any {
	res := kit.ResolveTypography(tokens, props, props.Disabled)
	decor := "none"
	hasU := res.Decoration&kit.TypographyDecorationUnderline != 0
	hasD := res.Decoration&kit.TypographyDecorationLineThrough != 0
	switch {
	case hasU && hasD:
		decor = "underline+line-through"
	case hasU:
		decor = "underline"
	case hasD:
		decor = "line-through"
	}
	rows := 0
	if props.Ellipsis.On {
		rows = props.Ellipsis.Rows
	}
	return map[string]any{
		"kind":          string(props.Kind),
		"type":          string(props.Type),
		"level":         float64(props.Level),
		"font_size":     res.FontSize,
		"line_height":   res.LineMult,
		"weight":        float64(res.Weight),
		"color":         res.Color,
		"decoration":    decor,
		"mark_bg":       res.MarkBg,
		"chip_radius":   res.ChipRadius,
		"chip_bg":       res.ChipBg,
		"operator_gap":  res.OperatorGap,
		"expand_copy":   res.ExpandCopy,
		"ellipsis_rows": float64(rows),
		"ellipsis_mid":  props.Ellipsis.Middle,
		"suffix":        props.Ellipsis.Suffix,
		"max_width":     props.MaxWidth,
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range typographyFixtures() {
		for k, v := range typoFacts(tokens, f.Props) {
			out[fmt.Sprintf("typography#%d.%s", i, k)] = v
		}
	}
	return out
}

// ---- 审计 Controller（uitest 消费面） ----

// headless 控制器：Facts 走组件公开 API，无注入。
type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

// real 控制器：活窗注入 + 滚动真值。
type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any {
	out := namespacedFacts(c.tokens)
	out["demo.copy_count"] = float64(demoCopyCount)
	out["demo.clipboard_last"] = demoClipboardLast
	out["demo.link_count"] = float64(demoLinkCount)
	if typoCtlExpanded {
		out["demo.ctl_expanded"] = 1.0
	} else {
		out["demo.ctl_expanded"] = 0.0
	}
	return out
}
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

// ---- 窗与 meta（应用创建 + 组件使用） ----

type typographyPage struct{}

func (typographyPage) Build(ctx kit.BuildContext) kit.Widget {
	return doc.Page(typographyMeta())
}

// fixtureInstances collects the fixtures of one card in order.
func fixtureInstances(card string) []typographyFixture {
	var out []typographyFixture
	for _, f := range typographyFixtures() {
		if f.Card == card {
			out = append(out, f)
		}
	}
	return out
}

func typographyMeta() doc.Meta {
	return doc.Meta{
		ID:    "typography",
		Title: "Typography 排版",
		What: []string{
			"文本的基本格式展示与段落排版（对齐 antd Typography）",
			"四种形态：Text/Title/Paragraph/Link；语义色 type + 装饰 strong/italic/mark/code/keyboard/underline/delete",
			"省略：单行/多行 rows、可展开 expandable、后缀 suffix、中间省略；可复制 copyable、可编辑 editable 状态机",
			"未实现：内嵌混排（官方 Paragraph 内嵌 Text，桌面逐行摆盘）、copy/edit/expand 操作符 chrome（状态机经逻辑车道断言）、icon/tooltip 定制、blockquote/pre/ul、italic 渲染面（DIFF）",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic 走读：标题、段落、加粗、代码、键盘、链接、标记（Divider/blockquote/pre 为其它元素不入窗）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardBasic)
			}},
			{Title: cardTitle, Note: "展示不同级别的标题。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardTitle)
			}},
			{Title: cardText, Note: "展示文本与超链接组件（语义色+装饰 14 例）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardText)
			}},
			{Title: cardEditable, Note: "一段可编辑的文本（操作符 chrome 未实现，状态机走逻辑车道）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardEditable)
			}},
			{Title: cardCopyable, Note: "一段可复制的文本。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardCopyable)
			}},
			{Title: cardEllipsis, Note: "自动省略ellipsis（官方 Switch 演示开关不入窗，静态摆两档）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardEllipsis)
			}},
			{Title: cardCtl, Note: "受控省略展开/收起（rows=2 collapsible + copyable）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardCtl)
			}},
			{Title: cardMiddle, Note: "省略中间（start + 尾部 suffix 保留）与 head+tail 中间裁切。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardMiddle)
			}},
			{Title: cardSuffix, Note: "省略带后缀（rows=1 + expandable + suffix）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return instanceColumn(cardSuffix)
			}},
			{Title: cardTable, Note: "官方 table demo：标题是 Typography，单元格是普通文本。", Build: func(ctx kit.BuildContext) kit.Widget {
				return kit.ColumnSpacing(12, instanceColumn(cardTable), typographyTable())
			}},
			{Title: cardRich, Note: "富子节点（children）：段落内联混排（strong/code/mark/keyboard）+ 块级 ul/blockquote/pre（桌面组合等价）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return typographyRichCard()
			}},
		},
		API: typographyAPITable(),
	}
}

// instanceColumn lays out one card's fixtures as tracked instances.
func instanceColumn(card string) kit.Widget {
	fx := fixtureInstances(card)
	items := make([]kit.Widget, 0, len(fx))
	for _, f := range fx {
		items = append(items, kit.TrackedRect(f.ID, kit.Typography(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

// ---- 入口 ----

// typographyTable mirrors the official table.tsx: a plain-text table under a
// Typography Title (cells are base Text, not Typography widgets).
func typographyTable() kit.Widget {
	cell := func(id, s string, strong bool) kit.Widget {
		var txt kit.Widget
		if strong {
			txt = kit.Text(s, kit.TextWeight(600))
		} else {
			txt = kit.Text(s)
		}
		return kit.TrackedRect(id, kit.Padding(kit.EdgeInsets{Right: 28}, txt))
	}
	row := func(prefix, a, b, c string, strong bool) kit.Widget {
		return kit.RowSpacing(0,
			cell("typo-table-"+prefix+"-plan", a, strong),
			cell("typo-table-"+prefix+"-price", b, strong),
			cell("typo-table-"+prefix+"-features", c, strong),
		)
	}
	return kit.ColumnSpacing(8,
		row("head", "Plan", "Price", "Features", true),
		row("basic", "Basic", "Free", "1GB Storage, Basic Support", false),
		row("pro", "Pro", "$9.99/month", "100GB Storage, Priority Support", false),
		row("enterprise", "Enterprise", "Contact us", "Unlimited Storage, 24/7 Support", false),
	)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit verification (JSON verdict on stdout)")
	auditReal := flag.Bool("audit", false, "real-window audit: injections+scroll+frames on the live window (report JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane (DEV_MODE §10.1 回归基线): \"baseline\"=capture, \"check\"=numeric diff")
	themeName := flag.String("theme", "default", "theme lane: default|dark|compact|dark-compact (G-08 四象限×三主题)")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "typography", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/typography/testdata/spec_golden/typography_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/typography/testdata/spec_golden/typography_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunTypo(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if os.Getenv("GPUI_PROBE_PLAIN") == "1" {
		cfg := kit.AppConfig{Name: "typography-probe-plain"}
		app := kit.NewApp(cfg)
		defer app.Close()
		win, err := app.NewWindow(kit.WindowOptions{Title: "plain probe", Width: 400, Height: 300},
			kit.SizedBox(400, 300, kit.DecoratedBox(kit.PrimDecorSpec{Bg: theme.Hex("#1677ff")}, nil)))
		if err != nil {
			fmt.Println("window:", err)
			return
		}
		go func() {
			time.Sleep(3 * time.Second)
			st := win.FrameStats()
			fmt.Printf("[plain-probe] frames=%d presents=%d schedules=%d\n", st.Frames, st.Presents, st.Schedules)
			app.Quit()
		}()
		if err := app.Run(); err != nil {
			fmt.Println("run:", err)
		}
		return
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(typographyPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-typography", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit typography — 10 official demos + API 表",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   true,
	}, typographyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "typography: window:", err)
		os.Exit(1)
	}

	demoWin = win // 宿主接线句柄（剪贴板末端）

	if os.Getenv("GPUI_PROBE") == "1" {
		go func() {
			time.Sleep(3 * time.Second)
			st := win.FrameStats()
			root := win.RootNode() != nil
			fmt.Fprintf(os.Stderr, "[probe] frames=%d presents=%d schedules=%d root=%v scrollY=%.1f\n",
				st.Frames, st.Presents, st.Schedules, root, win.PageScrollY())
			app.Quit()
		}()
	}

	reportPath := ""
	if *auditReal {
		// 审计报告只走临时目录（示例目录不留任何产物；报告随 stdout 全量打印）
		if d, err := os.MkdirTemp("", "gpui-typography-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
	}
	if *auditReal {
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
		fmt.Fprintln(os.Stderr, "typography: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-typography", "ok": true, "demos": 10, "spec": "v2"})
	fmt.Println(string(raw))
}

// ---- 指纹基线车道（DEV_MODE §10.1，通用 Lane 见 uitest/fingerprint） ----

func fpRunTypo(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-typography-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit typography — fingerprint",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   false,
	}, typographyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "typography fp: window:", err)
		os.Exit(1)
	}
	go func() {
		os.Exit(fingerprint.Lane(win, mode, fpPath))
	}()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "typography fp: run:", err)
		os.Exit(1)
	}
}

// tpRichPara builds a rich inline paragraph (children equivalence): a mix of
// plain text + strong/code/keyboard/mark segments laid out as one paragraph.
func tpRichPara() kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Kind = kit.TypographyParagraph
	p.MaxWidth = contentW
	p.Segments = []kit.TypographySegment{
		{Text: "After massive project practice, Ant Design aims to "},
		{Text: "uniform the user interface specs", Strong: true},
		{Text: ", with "},
		{Text: "Sketch", Code: true},
		{Text: " and "},
		{Text: "Axure", Code: true},
		{Text: ". Press "},
		{Text: "Esc", Keyboard: true},
		{Text: " to exit. "},
		{Text: "确定", Mark: true},
		{Text: " and "},
		{Text: "更好的用户体验", Strong: true},
		{Text: "."},
	}
	return p
}

// typographyRichCard renders the rich-children demo: an inline mixed paragraph
// + block children (ul via TypographyList, blockquote via TypographyQuote,
// pre via TypographyCodeBlock) — desktop composition of <ul>/<blockquote>/<pre>.
func typographyRichCard() kit.Widget {
	para := kit.TrackedRect("typo-rich-para", kit.Typography(tpRichPara()))
	list := kit.TrackedRect("typo-rich-list", kit.TypographyList(
		kit.Typography(tpLink("Principles")),
		kit.Typography(tpLink("Patterns")),
		kit.Typography(tpLink("Resource Download")),
	))
	quote := kit.TrackedRect("typo-rich-quote", kit.TypographyQuote(
		kit.Typography(tpPara("AntV is Ant Group's data visualization solution, refined over years of practice."))))
	pre := kit.TrackedRect("typo-rich-pre", kit.TypographyCodeBlock("const x = 1;\nfunction demo() {\n  return x;\n}"))
	mark := kit.TrackedRect("typo-rich-mark", kit.Typography(tpRichMarkPara()))
	return kit.ColumnSpacing(12, para, list, quote, pre, mark)
}

// tpRichMarkPara is a focused inline mark chip (gold #ffe58f bg) so a real-window
// colorRatio can prove the per-run chrome actually paints on screen.
func tpRichMarkPara() kit.TypographyProps {
	p := kit.DefaultTypographyProps()
	p.Kind = kit.TypographyParagraph
	p.MaxWidth = 240
	p.Segments = []kit.TypographySegment{{Text: "确定和自然", Mark: true, Strong: true}}
	return p
}
