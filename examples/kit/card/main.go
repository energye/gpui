//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Card 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// loading（Skeleton F5）/tabs（Tabs F5）/cover 图像（禁图资产）/Meta avatar
// （组合窗另案）C12 挂账。
//
//	go run ./examples/kit/card [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	cardBasic      = "典型卡片"
	cardBorderless = "无边框"
	cardSimple     = "简洁卡片"
	cardFlexible   = "更灵活的内容展示"
	cardInColumn   = "栅格卡片"
	cardGrid       = "网格型内嵌卡片"
	cardInner      = "内部卡片"
	cardMetaDemo   = "支持更多内容配置"
	cardStyleClass = "自定义语义结构的样式和类"
	cardCompToken  = "组件 Token"
	cardTabs       = "带页签"
)

type cardFixture struct {
	ID    string
	Card  string
	Props kit.CardProps
}

var demoExtraCount int
var demoCardTabKey string

func cardFixtures() []cardFixture {
	var all []cardFixture
	add := func(card string, p kit.CardProps) { all = append(all, cardFixture{Card: card, Props: p}) }
	add(cardBasic, kit.CardProps{Title: "Card title", Children: "Card content"})
	add(cardBasic, kit.CardProps{Title: "Card title", Extra: "More", TrackID: "card#1", ExtraHref: "https://ant.design",
		OnExtraClick: func() { demoExtraCount++ }, Children: "Card content", Actions: []string{"setting", "edit", "ellipsis"}})
	add(cardBasic, kit.CardProps{Title: "Hoverable", Hoverable: true, Children: "Card content"})
	add(cardBorderless, kit.CardProps{Title: "Card title", Variant: "borderless", Children: "Card content"})
	add(cardSimple, kit.CardProps{Children: "Card content"})
	add(cardFlexible, kit.CardProps{Title: "Card title", Children: "Flexible content body"})
	add(cardInColumn, kit.CardProps{Title: "Card title", Children: "Card content"})
	add(cardInner, kit.CardProps{Title: "Inner card", Type: "inner", Children: "Inner content"})
	add(cardMetaDemo, kit.CardProps{Meta: &kit.CardMetaProps{Title: "Meta title", Description: "Meta description"}})
	hdrBg := theme.Hex("#f9f0ff")
	add(cardStyleClass, kit.CardProps{Title: "Card title", Children: "Content", Styles: kit.CardStyles{HeaderBg: &hdrBg}})
	bd := theme.Hex("#1677ff")
	add(cardCompToken, kit.CardProps{Title: "Card title", Children: "Content", Styles: kit.CardStyles{BorderColor: &bd}})
	add(cardBasic, kit.CardProps{Title: "Card title", Loading: true, W: 300})
	add(cardTabs, kit.CardProps{W: 300, TabList: []kit.CardTabItem{
		{Key: "1", Tab: "Tab 1"}, {Key: "2", Tab: "Tab 2"}, {Key: "3", Tab: "Tab 3"},
	}, DefaultActiveTabKey: "1", OnTabChange: func(key string) { demoCardTabKey = key }})
	for i := range all {
		all[i].ID = fmt.Sprintf("card#%d", i)
	}
	return all
}

func gridFixtures() []struct {
	ID    string
	Props kit.CardGridProps
} {
	return []struct {
		ID    string
		Props kit.CardGridProps
	}{
		{ID: "cgrid#0", Props: kit.CardGridProps{Children: "Content1"}},
		{ID: "cgrid#1", Props: kit.CardGridProps{Children: "Content 2"}},
		{ID: "cgrid#2", Props: kit.CardGridProps{Children: "Content 3", Hoverable: true}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range cardFixtures() {
		r := kit.ResolveCard(tokens, f.Props)
		out[fmt.Sprintf("card#%d.header_height", i)] = r.HeaderHeight
		out[fmt.Sprintf("card#%d.header_font_size", i)] = r.HeaderFontSize
		out[fmt.Sprintf("card#%d.body_padding", i)] = r.BodyPadding
		out[fmt.Sprintf("card#%d.radius", i)] = r.Radius
		out[fmt.Sprintf("card#%d.show_border", i)] = r.ShowBorder
		out[fmt.Sprintf("card#%d.bg", i)] = r.Bg
		out[fmt.Sprintf("card#%d.border", i)] = r.BorderColor
		out[fmt.Sprintf("card#%d.variant", i)] = r.Variant
		out[fmt.Sprintf("card#%d.type", i)] = r.Type
		out[fmt.Sprintf("card#%d.inner_head_bg", i)] = r.InnerHeadBg
		out[fmt.Sprintf("card#%d.meta_title_weight", i)] = r.MetaTitleWeight
		out[fmt.Sprintf("card#%d.loading", i)] = f.Props.Loading
		out[fmt.Sprintf("card#%d.tab_count", i)] = float64(len(f.Props.TabList))
		out["card.tab_key"] = demoCardTabKey
	}
	for i, g := range gridFixtures() {
		r := kit.ResolveCardGrid(tokens, g.Props)
		out[fmt.Sprintf("cgrid#%d.padding", i)] = r.Padding
		out[fmt.Sprintf("cgrid#%d.hoverable", i)] = r.Hoverable
	}
	out["demo.extra_count"] = float64(demoExtraCount)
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

type cardPage struct{}

func (cardPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(cardPageMeta()) }

func cardPageMeta() doc.Meta {
	return doc.Meta{
		ID: "card", Title: "Card 卡片",
		What: []string{
			"通用卡片容器（对齐 antd Card 6.5.1：Card + Card.Grid + Card.Meta）",
			"title/extra/actions/head-body结构 × outlined/borderless × medium/small × hoverable 阴影",
			"inner 内部卡片（head bg colorFillAlter）；Meta title/description；Grid 网格单元",
			"未实现：loading（Skeleton F5）/tabs（Tabs F5）/cover 图像（禁图资产）/Meta avatar（组合窗另案）",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic：标题/extra/actions/hoverable。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardBasic) }},
			{Title: cardBorderless, Note: "官方 border-less：无边框。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardBorderless) }},
			{Title: cardSimple, Note: "官方 simple：仅 body。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardSimple) }},
			{Title: cardFlexible, Note: "官方 flexible-content：灵活内容。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardFlexible) }},
			{Title: cardInColumn, Note: "官方 in-column：栅格中卡片。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardInColumn) }},
			{Title: cardGrid, Note: "官方 grid-card：网格内嵌（3 单元）。", Build: func(ctx kit.BuildContext) kit.Widget { return gridRow() }},
			{Title: cardInner, Note: "官方 inner：内部卡片。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardInner) }},
			{Title: cardMetaDemo, Note: "官方 meta：Meta title/description。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardMetaDemo) }},
			{Title: cardStyleClass, Note: "官方 style-class：styles 类型化。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardStyleClass) }},
			{Title: cardCompToken, Note: "官方 component-token：Styles 等价。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardCompToken) }},
			{Title: cardTabs, Note: "官方带页签卡片：tabList 薄适配 Tabs bar（defaultActiveKey/onTabChange）。", Build: func(ctx kit.BuildContext) kit.Widget { return cardCol(cardTabs) }},
		},
		API: cardAPITable(),
	}
}

func cardCol(card string) kit.Widget {
	var items []kit.Widget
	for _, f := range cardFixtures() {
		if f.Card == card {
			h := 170.0 // head+body 默认
			if len(f.Props.Actions) > 0 {
				h = 230 // head+body+actions
			}
			if f.Props.Meta != nil {
				h = 150
			}
			if f.Props.Title == "" {
				h = 110 // 仅 body
			}
			if f.Props.Type == "inner" {
				h = 200
			}
			if f.Props.Loading {
				h = 240
			}
			if len(f.Props.TabList) > 0 {
				h = 200
			}
			f.Props.W, f.Props.H = 300, h
			items = append(items, kit.TrackedRect(f.ID, kit.SizedBox(300, h, kit.Card(f.Props))))
		}
	}
	return kit.ColumnSpacing(12, items...)
}

func gridRow() kit.Widget {
	var items []kit.Widget
	for _, g := range gridFixtures() {
		items = append(items, kit.TrackedRect(g.ID, kit.SizedBox(200, 0, kit.CardGrid(g.Props))))
	}
	return kit.RowSpacing(0, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "card", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/card/testdata/spec_golden/card_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/card/testdata/spec_golden/card_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunCard(*fpMode, fpPath, *themeName)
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
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check|restyle")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(cardPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-card", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit card — 10 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, cardPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "card: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-card-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "card: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-card", "ok": true, "demos": 10, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunCard(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-card-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit card — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, cardPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "card fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "card fp: run:", err)
		os.Exit(1)
	}
}
