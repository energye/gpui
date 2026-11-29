//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// FloatButton 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// tooltip(F4 DIFF-001)/draggable 第三方(DIFF-002)/classNames(C11 DIFF-003)/
// href(DIFF-004)/htmlType(DIFF-005)/BackTop target(DIFF-006)/菜单动效(DIFF-007) 挂账。
//
//	go run ./examples/kit/float-button [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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

// 官方 demo h3 标题 verbatim（读数卡名）。
const (
	fbBasic = "基本"
	fbType  = "类型"
	fbShape = "形状"
	fbCont  = "内容"
	fbBadge = "徽标数"
	fbGroup = "按钮组"
	fbMenu  = "菜单模式"
	fbPlace = "弹出位置"
	fbCtrl  = "受控模式"
	fbBack  = "回到顶部"
)

var (
	fbClickCount int
	fbOpenCount  int
	fbWin        *kit.Window
)

func fbRebuild() {
	if fbWin != nil {
		fbWin.Rebuild()
	}
}

type fbFixture struct {
	ID    string
	Demo  string
	Props kit.FloatButtonProps
}

func fbFixtures() []fbFixture {
	def := kit.DefaultFloatButtonProps()

	// 基本
	f0 := def
	f0.TrackID = "fb#0"
	f0.Tooltip = "float button tooltip"
	f0.OnClick = func() { fbClickCount++ }

	// 类型 primary
	f1 := def
	f1.Type = kit.FloatButtonTypePrimary
	f1.Icon = "QuestionCircleOutlined"
	f1.TrackID = "fb#1"

	// 形状 square
	f2 := def
	f2.Shape = kit.FloatButtonShapeSquare
	f2.Type = kit.FloatButtonTypePrimary
	f2.Icon = "CustomerServiceOutlined"
	f2.TrackID = "fb#2"

	// 内容（square + content）
	f3 := def
	f3.Shape = kit.FloatButtonShapeSquare
	f3.Icon = "FileTextOutlined"
	f3.Content = "HELP INFO"
	f3.TrackID = "fb#3"

	// 徽标点（dot，官方 badge 独立实例）
	f4 := def
	f4.Badge = &kit.FloatButtonBadge{Dot: true}
	f4.TrackID = "fb#4"

	// 徽标数（count 5）
	f5 := def
	f5.Badge = &kit.FloatButtonBadge{Count: 5}
	f5.TrackID = "fb#5"

	// 类型 default（官方 type 第二实例）
	f6 := def
	f6.Icon = "QuestionCircleOutlined"
	f6.TrackID = "fb#6"

	// 形状 circle primary（官方 shape 第二实例）
	f7 := def
	f7.Shape = kit.FloatButtonShapeCircle
	f7.Type = kit.FloatButtonTypePrimary
	f7.Icon = "CustomerServiceOutlined"
	f7.TrackID = "fb#7"

	// 内容：纯 content（无 icon）
	f8 := def
	f8.Shape = kit.FloatButtonShapeSquare
	f8.Content = "HELP INFO"
	f8.TrackID = "fb#8"

	// 内容：icon + HELP
	f9 := def
	f9.Shape = kit.FloatButtonShapeSquare
	f9.Icon = "FileTextOutlined"
	f9.Content = "HELP"
	f9.TrackID = "fb#9"

	// 徽标组子件：count 5 自定义蓝 / count 12 icon / count 123 overflow 999
	f10 := def
	f10.Badge = &kit.FloatButtonBadge{Count: 5, Color: "#1677ff"}
	f10.TrackID = "fb#10"

	f11 := def
	f11.Icon = "QuestionCircleOutlined"
	f11.Badge = &kit.FloatButtonBadge{Count: 12}
	f11.TrackID = "fb#11"

	f12 := def
	f12.Badge = &kit.FloatButtonBadge{Count: 123, OverflowCount: 999}
	f12.TrackID = "fb#12"

	return []fbFixture{
		{ID: "fb#0", Demo: fbBasic, Props: f0},
		{ID: "fb#1", Demo: fbType, Props: f1},
		{ID: "fb#2", Demo: fbShape, Props: f2},
		{ID: "fb#3", Demo: fbCont, Props: f3},
		{ID: "fb#4", Demo: fbBadge, Props: f4},
		{ID: "fb#5", Demo: fbBadge, Props: f5},
		{ID: "fb#6", Demo: fbType, Props: f6},
		{ID: "fb#7", Demo: fbShape, Props: f7},
		{ID: "fb#8", Demo: fbCont, Props: f8},
		{ID: "fb#9", Demo: fbCont, Props: f9},
		{ID: "fb#10", Demo: fbBadge, Props: f10},
		{ID: "fb#11", Demo: fbBadge, Props: f11},
		{ID: "fb#12", Demo: fbBadge, Props: f12},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range fbFixtures() {
		id := fmt.Sprintf("fb#%d.", i)
		r := kit.ResolveFloatButton(tokens, f.Props)
		out[id+"size"] = r.Size
		out[id+"icon_size"] = r.IconSize
		out[id+"radius"] = r.Radius
		out[id+"inset_end"] = r.InsetEnd
		out[id+"inset_block"] = r.InsetBlock
		out[id+"pad_y"] = r.PadY
		out[id+"content_font"] = r.ContentFont
		out[id+"type"] = string(f.Props.Type)
		out[id+"shape"] = string(f.Props.Shape)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"bg"] = kit.ColorRGBA(r.Bg)
		out[id+"fg"] = kit.ColorRGBA(r.Fg)
		hasBadge := f.Props.Badge != nil
		out[id+"has_badge"] = hasBadge
		if hasBadge {
			out[id+"badge_dot"] = f.Props.Badge.Dot
			out[id+"badge_count"] = float64(f.Props.Badge.Count)
			out[id+"badge_color"] = f.Props.Badge.Color
			out[id+"badge_custom"] = f.Props.Badge.Color != ""
			out[id+"overflow_count"] = float64(f.Props.Badge.OverflowCount)
		}
	}
	out["fb.click_count"] = float64(fbClickCount)
	out["fb.open_count"] = float64(fbOpenCount)
	btd := kit.DefaultFloatButtonBackTopProps()
	out["fb.bt.vis.low"] = kit.FloatButtonBackTopVisible(btd, 0)
	out["fb.bt.vis.high"] = kit.FloatButtonBackTopVisible(btd, 500)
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

type fbPage struct{}

func (fbPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(fbPageMeta()) }

func fbPageMeta() doc.Meta {
	return doc.Meta{
		ID: "float-button", Title: "FloatButton 悬浮按钮",
		What: []string{
			"悬浮按钮（对齐 antd FloatButton 6.5.1：type/shape/content/icon/badge/disabled + Group + BackTop）",
			"几何官方 mergeToken verbatim：floatButtonSize=controlHeightLG=40、iconSize=fontSizeIcon×1.5=18、inset=marginLG/marginXXL=24/48、circle 圆角=size/2、square=borderRadius=6",
			"实例模式：圆/方底 + icon + content + badge 全 paint 面读活态零重建；Group 菜单模式 click/hover 展开",
			"未实现：tooltip 浮层(F4)/draggable 第三方/classNames(C11)/href/htmlType/BackTop target 滚动宿主",
		},
		Demos: []doc.Demo{
			{Title: fbBasic, Note: "官方 basic：默认圆形按钮。", Build: func(ctx kit.BuildContext) kit.Widget { return fbRow(fbBasic) }},
			{Title: fbType, Note: "官方 type：default/primary。", Build: func(ctx kit.BuildContext) kit.Widget { return fbRow(fbType) }},
			{Title: fbShape, Note: "官方 shape：circle/square。", Build: func(ctx kit.BuildContext) kit.Widget { return fbRow(fbShape) }},
			{Title: fbCont, Note: "官方 content：square + 文字内容。", Build: func(ctx kit.BuildContext) kit.Widget { return fbRow(fbCont) }},
			{Title: fbBadge, Note: "官方 badge：dot + 两组 count（custom color/overflow/BackTop）。", Build: func(ctx kit.BuildContext) kit.Widget { return fbBadgeCard() }},
			{Title: fbGroup, Note: "官方 group：circle(3)/square(4) 普通组（含 BackTop）。", Build: func(ctx kit.BuildContext) kit.Widget { return fbGroupCard() }},
			{Title: fbMenu, Note: "官方 group-menu：click/hover primary 组（closed）。", Build: func(ctx kit.BuildContext) kit.Widget { return fbMenuCard() }},
			{Title: fbPlace, Note: "官方 placement：四向组（2 子件 + 方向 icon）。", Build: func(ctx kit.BuildContext) kit.Widget { return fbPlaceCard() }},
			{Title: fbCtrl, Note: "官方 controlled：circle/square 两组 open（3 子件）。", Build: func(ctx kit.BuildContext) kit.Widget { return fbCtrlCard() }},
			{Title: fbBack, Note: "官方 back-top：回到顶部按钮。", Build: func(ctx kit.BuildContext) kit.Widget { return fbBackCard() }},
		},
		API: floatButtonAPITable(),
	}
}

func fbRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range fbFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.FloatButton(f.Props)))
	}
	return kit.RowSpacing(24, items...)
}

func fbChild(icon string, badge *kit.FloatButtonBadge) kit.Widget {
	p := kit.DefaultFloatButtonProps()
	p.Icon = icon
	p.Badge = badge
	return kit.FloatButton(p)
}

func fbBackTopChild() kit.Widget {
	return kit.FloatButtonBackTop(kit.FloatButtonBackTopProps{VisibilityHeight: 0})
}

func fbNormalGroup(shape kit.FloatButtonShape, id string, children ...kit.Widget) kit.Widget {
	g := kit.DefaultFloatButtonGroupProps()
	g.Shape = shape
	g.TrackID = id
	g.Children = children
	return kit.TrackedRect(id, kit.FloatButtonGroup(g))
}

func fbPropsByID(id string) kit.FloatButtonProps {
	for _, f := range fbFixtures() {
		if f.ID == id {
			return f.Props
		}
	}
	return kit.DefaultFloatButtonProps()
}

// fbBadgeCard mirrors official badge.tsx: dot standalone + two normal groups
// (count5 custom blue/default; count12/question + count123 overflow999 + BackTop).
func fbBadgeCard() kit.Widget {
	dot := kit.TrackedRect("fb#4", kit.FloatButton(fbPropsByID("fb#4")))
	g1 := fbNormalGroup(kit.FloatButtonShapeCircle, "grp-badge-1",
		kit.TrackedRect("fb#10", kit.FloatButton(fbPropsByID("fb#10"))),
		kit.TrackedRect("fb#5", kit.FloatButton(fbPropsByID("fb#5"))),
	)
	g2 := fbNormalGroup(kit.FloatButtonShapeCircle, "grp-badge-2",
		kit.TrackedRect("fb#11", kit.FloatButton(fbPropsByID("fb#11"))),
		kit.TrackedRect("fb#12", kit.FloatButton(fbPropsByID("fb#12"))),
		fbBackTopChild(),
	)
	return kit.RowSpacing(40, dot, g1, g2)
}

// fbGroupCard mirrors official group.tsx: circle 3 children + square 4 children (incl BackTop).
func fbGroupCard() kit.Widget {
	circle := fbNormalGroup(kit.FloatButtonShapeCircle, "grp-circle",
		fbChild("QuestionCircleOutlined", nil),
		fbChild("", nil),
		fbBackTopChild(),
	)
	square := fbNormalGroup(kit.FloatButtonShapeSquare, "grp-square",
		fbChild("QuestionCircleOutlined", nil),
		fbChild("", nil),
		fbChild("SyncOutlined", nil),
		fbBackTopChild(),
	)
	return kit.RowSpacing(40, circle, square)
}

func fbMenuGroup(trigger kit.FloatButtonGroupTrigger, id string) kit.Widget {
	g := kit.DefaultFloatButtonGroupProps()
	g.Trigger = trigger
	g.Type = kit.FloatButtonTypePrimary
	g.Icon = "CustomerServiceOutlined"
	g.TrackID = id
	g.OnOpenChange = func(bool) { fbOpenCount++ }
	g.Children = []kit.Widget{fbChild("", nil), fbChild("CommentOutlined", nil)}
	return kit.TrackedRect(id, kit.FloatButtonGroup(g))
}

// fbMenuCard mirrors official group-menu.tsx: click + hover primary groups.
func fbMenuCard() kit.Widget {
	return kit.RowSpacing(40,
		fbMenuGroup(kit.FloatButtonTriggerClick, "grp-menu-click"),
		fbMenuGroup(kit.FloatButtonTriggerHover, "grp-menu-hover"),
	)
}

func fbPlaceCard() kit.Widget {
	var items []kit.Widget
	specs := []struct {
		pl   kit.FloatButtonGroupPlacement
		icon string
	}{
		{kit.FloatButtonPlaceTop, "UpOutlined"},
		{kit.FloatButtonPlaceBottom, "DownOutlined"},
		{kit.FloatButtonPlaceLeft, "LeftOutlined"},
		{kit.FloatButtonPlaceRight, "RightOutlined"},
	}
	for _, s := range specs {
		g := kit.DefaultFloatButtonGroupProps()
		g.Trigger = kit.FloatButtonTriggerClick
		g.Placement = s.pl
		g.Icon = s.icon
		g.TrackID = "grp-place-" + string(s.pl)
		g.Children = []kit.Widget{fbChild("", nil), fbChild("CommentOutlined", nil)}
		items = append(items, kit.TrackedRect(g.TrackID, kit.FloatButtonGroup(g)))
	}
	return kit.RowSpacing(24, items...)
}

func fbCtrlCard() kit.Widget {
	group := func(shape kit.FloatButtonShape, id string) kit.Widget {
		g := kit.DefaultFloatButtonGroupProps()
		g.Trigger = kit.FloatButtonTriggerClick
		g.Open = true
		g.OpenSet = true
		g.Shape = shape
		g.Icon = "CustomerServiceOutlined"
		g.TrackID = id
		g.Children = []kit.Widget{fbChild("", nil), fbChild("", nil), fbChild("CommentOutlined", nil)}
		return kit.TrackedRect(id, kit.FloatButtonGroup(g))
	}
	return kit.RowSpacing(40,
		group(kit.FloatButtonShapeCircle, "grp-ctrl-circle"),
		group(kit.FloatButtonShapeSquare, "grp-ctrl-square"),
	)
}

func fbBackCard() kit.Widget {
	b := kit.DefaultFloatButtonBackTopProps()
	b.VisibilityHeight = 0 // 静态展示显示按钮；真可见性逻辑由 facts/单测验证
	b.TrackID = "bt#0"
	b.OnClick = func() { fbClickCount++ }
	return kit.TrackedRect("bt#0", kit.FloatButtonBackTop(b))
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "float-button", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/float-button/testdata/spec_golden/float_button_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/float-button/testdata/spec_golden/float_button_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunFloatButton(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(fbPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-float-button", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit float-button — 11 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, fbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "float-button: window:", err)
		os.Exit(1)
	}
	fbWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-fb-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "float-button: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-float-button", "ok": true, "demos": 11, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunFloatButton(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-float-button-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit float-button — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, fbPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "float-button fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "float-button fp: run:", err)
		os.Exit(1)
	}
}
