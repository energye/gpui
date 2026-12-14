//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Avatar 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// src 图像形态组件能力已建（SrcBuf+RenderImage），窗演示挂账（禁图纪律
// 不产生图片资产）；badge 组合窗另案；fallback/dynamic 的 src 触发待图像通道。
//
//	go run ./examples/kit/avatar [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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

var avMaxOpen bool

const windowW, windowH = 1200, 800

const (
	cardBasic      = "基本"
	cardType       = "类型"
	cardDynamic    = "自动调整字符大小"
	cardResponsive = "响应式尺寸"
	cardGroup      = "Avatar.Group"
	cardCompToken  = "组件 Token"
)

type avatarFixture struct {
	ID    string
	Card  string
	Props kit.AvatarProps
}

func avatarFixtures() []avatarFixture {
	var all []avatarFixture
	add := func(card string, p kit.AvatarProps) {
		all = append(all, avatarFixture{Card: card, Props: p})
	}
	// 基本（官方 basic 10 例：5 尺寸档 × circle/square，icon user）
	for _, shape := range []string{"circle", "square"} {
		add(cardBasic, kit.AvatarProps{Icon: "user", Shape: shape, SizeNum: 64})
		add(cardBasic, kit.AvatarProps{Icon: "user", Shape: shape, Size: "large"})
		add(cardBasic, kit.AvatarProps{Icon: "user", Shape: shape})
		add(cardBasic, kit.AvatarProps{Icon: "user", Shape: shape, Size: "small"})
		add(cardBasic, kit.AvatarProps{Icon: "user", Shape: shape, SizeNum: 14})
	}
	// 类型（官方 type：icon/text/size40/styles 覆盖；src 2 例挂账 DIFF-006）
	add(cardType, kit.AvatarProps{Icon: "user"})
	add(cardType, kit.AvatarProps{Children: "U"})
	add(cardType, kit.AvatarProps{Children: "USER", SizeNum: 40})
	typeBg := theme.Hex("#fde3cf")
	typeColor := theme.Hex("#f56a00")
	add(cardType, kit.AvatarProps{Children: "U", Styles: kit.AvatarStyles{Bg: &typeBg, Color: &typeColor}})
	typeBg2 := theme.Hex("#87d068")
	add(cardType, kit.AvatarProps{Icon: "user", Styles: kit.AvatarStyles{Bg: &typeBg2}})
	// 自动调整字符大小（官方 dynamic：large gap4 U bg#f56a00；Button 它件不入窗）
	dynBg := theme.Hex("#f56a00")
	add(cardDynamic, kit.AvatarProps{Children: "U", Size: "large", Gap: 4, Styles: kit.AvatarStyles{Bg: &dynBg}})
	// 响应式尺寸（官方 size={xs:24,...,xl:80} 断点对象；Screens 由视口宽度算）
	respSize := kit.ScreenSizeMap{"xs": 24, "sm": 24, "md": 32, "lg": 40, "xl": 80}
	add(cardResponsive, kit.AvatarProps{Icon: "ant-design", SizeMap: respSize, Screens: kit.ScreensOf(1280)}) // xl=80
	add(cardResponsive, kit.AvatarProps{Icon: "ant-design", SizeMap: respSize, Screens: kit.ScreensOf(500)})  // xs=24
	// 组件 Token（自定义尺寸，ConfigProvider 待 F6）
	add(cardCompToken, kit.AvatarProps{Icon: "user", SizeNum: 64})
	add(cardCompToken, kit.AvatarProps{Children: "U", SizeNum: 48})

	for i := range all {
		all[i].ID = fmt.Sprintf("avatar#%d", i)
	}
	return all
}

func groupFixtures() []struct {
	ID    string
	Props kit.AvatarGroupProps
} {
	av := func(icon string) kit.AvatarProps { return kit.AvatarProps{Icon: icon} }
	all := []struct {
		ID    string
		Props kit.AvatarGroupProps
	}{
		{ID: "agroup#0", Props: kit.AvatarGroupProps{Avatars: []kit.AvatarProps{av("user"), av("team"), av("contacts")}}},
		{ID: "agroup#1", Props: kit.AvatarGroupProps{Avatars: []kit.AvatarProps{av("user"), av("team"), av("contacts"), av("solution"), av("audit")}, MaxCount: 3, MaxPopoverTrigger: "click", OnMaxPopoverChange: func(open bool) { avMaxOpen = open }}},
	}
	return all
}

// ---- facts ----

func avatarFacts(tokens theme.Tokens, p kit.AvatarProps) map[string]any {
	r := kit.ResolveAvatar(tokens, p)
	return map[string]any{
		"shape": r.Shape, "size": r.Size, "font_size": r.FontSize, "icon_size": r.IconSize,
		"radius": r.Radius, "bg": r.Bg, "text": r.TextColor, "mode": r.Mode, "gap": r.Gap,
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range avatarFixtures() {
		for k, v := range avatarFacts(tokens, f.Props) {
			out[fmt.Sprintf("avatar#%d.%s", i, k)] = v
		}
	}
	for i, g := range groupFixtures() {
		r := kit.ResolveAvatarGroup(tokens, g.Props)
		out[fmt.Sprintf("agroup#%d.overlapping", i)] = r.Overlapping
		out[fmt.Sprintf("agroup#%d.overflow", i)] = float64(r.Overflow)
		out[fmt.Sprintf("agroup#%d.border", i)] = r.BorderColor
	}
	out["avatar.max_open"] = avMaxOpen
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

// ---- 窗 ----

type avatarPage struct{}

func (avatarPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(avatarMeta()), kit.PopupHost{})
}

func avatarMeta() doc.Meta {
	return doc.Meta{
		ID:    "avatar",
		Title: "Avatar 头像",
		What: []string{
			"代表用户或事物的头像（对齐 antd Avatar 6.5.1：Avatar + Avatar.Group）",
			"shape circle/square × size large/medium/small/自定义数值 × icon/text 形态",
			"文本自适应缩放（容器-2×gap）；Group 重叠排列（-marginXS）+ maxCount +N",
			"Group maxPopover：+N 悬停展示折叠头像（Popover）；src 图像窗演示受禁图纪律不入窗，SrcBuf 能力已建；badge 组合窗另案",
		},
		Demos: []doc.Demo{
			{Title: cardBasic, Note: "官方 basic：circle/square × icon/text。", Build: func(ctx kit.BuildContext) kit.Widget { return avatarRow(cardBasic) }},
			{Title: cardType, Note: "官方 type：icon/text × large/small。", Build: func(ctx kit.BuildContext) kit.Widget { return avatarRow(cardType) }},
			{Title: cardDynamic, Note: "官方 dynamic：长文本自适应缩放。", Build: func(ctx kit.BuildContext) kit.Widget { return avatarRow(cardDynamic) }},
			{Title: cardResponsive, Note: "官方 responsive：三档尺寸。", Build: func(ctx kit.BuildContext) kit.Widget { return avatarRow(cardResponsive) }},
			{Title: cardGroup, Note: "官方 group：重叠 + maxCount +N（悬停 +N 展示折叠头像）。", Build: func(ctx kit.BuildContext) kit.Widget { return groupRow() }},
			{Title: cardCompToken, Note: "官方 component-token：自定义尺寸（ConfigProvider 待 F6）。", Build: func(ctx kit.BuildContext) kit.Widget { return avatarRow(cardCompToken) }},
		},
		API: avatarAPITable(),
	}
}

func avatarRow(card string) kit.Widget {
	var items []kit.Widget
	for _, f := range avatarFixtures() {
		if f.Card == card {
			items = append(items, kit.TrackedRect(f.ID, kit.Avatar(f.Props)))
		}
	}
	return kit.RowSpacing(12, items...)
}

func groupRow() kit.Widget {
	var items []kit.Widget
	for _, g := range groupFixtures() {
		g.Props.TrackID = g.ID
		items = append(items, kit.TrackedRect(g.ID, kit.AvatarGroup(g.Props)))
	}
	return kit.RowSpacing(24, items...)
}

// ---- 入口 ----

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "avatar", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/avatar/testdata/spec_golden/avatar_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/avatar/testdata/spec_golden/avatar_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunAvatar(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(avatarPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-avatar", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit avatar — 6 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, avatarPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "avatar: window:", err)
		os.Exit(1)
	}

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-avatar-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "avatar: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F1-avatar", "ok": true, "demos": 6, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunAvatar(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-avatar-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit avatar — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, avatarPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "avatar fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "avatar fp: run:", err)
		os.Exit(1)
	}
}
