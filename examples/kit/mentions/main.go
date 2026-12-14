//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Mentions 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// 官方回调（onFocus/onBlur/onPopupScroll）、filterOption/validateSearch/notFoundContent/
// loading（异步加载）已实现；autoSize 自适应/多前缀数组已接；classNames(C11-B) 挂账。
//
//	go run ./examples/kit/mentions [-spec-auto|--audit|-fp baseline|check] [-theme ...]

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
	menBasic   = "基本使用"
	menPrefix  = "自定义前缀"
	menMulti   = "多行"
	menClear   = "带移除图标"
	menDis     = "禁用"
	menPlace   = "弹出位置"
	menSize    = "尺寸"
	menStatus  = "状态"
	menVariant = "形态变体"
	menAsync   = "异步加载"
)

var (
	menWin          *kit.Window
	menLive0        bool
	menLive0Text    string
	menLive1Text    string
	menLive5Text    string
	menFocusFired   bool
	menBlurFired    bool
	menAsyncLoading bool
	menAsyncUsers   int
)

func menOptions(labels ...string) []kit.SelectOption {
	out := make([]kit.SelectOption, len(labels))
	for i, l := range labels {
		out[i] = kit.SelectOption{Label: l, Value: l}
	}
	return out
}

type menFixture struct {
	ID    string
	Demo  string
	Props kit.MentionsProps
}

func menFixtures() []menFixture {
	def := kit.DefaultMentionsProps()

	f0 := def
	f0.TrackID = "men#0"
	f0.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f0.OnOpenChange = func(o bool) { menLive0 = o }
	f0.OnChange = func(s string) { menLive0Text = s }
	f0.OnFocus = func() { menFocusFired = true }
	f0.OnBlur = func() { menBlurFired = true }

	f1 := def
	f1.TrackID = "men#1"
	f1.Options = menOptions("1", "2", "3")
	f1.Prefixes = []string{"@", "#"}
	f1.OnChange = func(s string) { menLive1Text = s }

	f2 := def
	f2.TrackID = "men#2"
	f2.Options = menOptions("a", "b", "c")
	f2.Rows = 4
	f2.AutoSize = true
	f2.MinRows, f2.MaxRows = 2, 6
	f2.DefaultValue = "1\n2\n3\n4"

	f3 := def
	f3.TrackID = "men#3"
	f3.Options = menOptions("x", "y", "z")
	f3.AllowClear = true
	f3.DefaultValue = "x"

	f4 := def
	f4.TrackID = "men#4"
	f4.Options = menOptions("a", "b", "c")
	f4.Disabled = true

	// 只读（官方 readonly）：可聚焦但不可编辑、不出 @ 建议。
	f5 := def
	f5.TrackID = "men#5"
	f5.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f5.ReadOnly = true
	f5.Placeholder = "this is readOnly Mentions"
	f5.OnChange = func(s string) { menLive5Text = s }

	// 弹出位置（官方 placement）：placement=top → 弹层在触发框上方。
	f6 := def
	f6.TrackID = "men#6"
	f6.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f6.Placement = "top"
	f6.Placeholder = "placement top"

	// 尺寸（官方 size）：large / 默认 medium / small 三档。
	f7 := def
	f7.TrackID = "men#7"
	f7.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f7.Size = kit.InputSizeLarge
	f7.Placeholder = "large size"
	f8 := def
	f8.TrackID = "men#8"
	f8.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f8.Placeholder = "default size"
	f9 := def
	f9.TrackID = "men#9"
	f9.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f9.Size = kit.InputSizeSmall
	f9.Placeholder = "small size"

	// 状态（官方 status）：error / warning。
	f10 := def
	f10.TrackID = "men#10"
	f10.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f10.Status = kit.InputStatusError
	f10.DefaultValue = "@afc163"
	f11 := def
	f11.TrackID = "men#11"
	f11.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f11.Status = kit.InputStatusWarning
	f11.DefaultValue = "@afc163"

	// 形态变体（官方 variant）：outlined / filled / borderless / underlined。
	f12 := def
	f12.TrackID = "men#12"
	f12.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f12.Placeholder = "Outlined"
	f13 := def
	f13.TrackID = "men#13"
	f13.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f13.Placeholder = "Filled"
	f13.Variant = kit.InputVariantFilled
	f13.VariantSet = true
	f14 := def
	f14.TrackID = "men#14"
	f14.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f14.Placeholder = "Borderless"
	f14.Variant = kit.InputVariantBorderless
	f14.VariantSet = true
	f15 := def
	f15.TrackID = "men#15"
	f15.Options = menOptions("afc163", "zombieJ", "yesmeck")
	f15.Placeholder = "Underlined"
	f15.Variant = kit.InputVariantUnderlined
	f15.VariantSet = true

	return []menFixture{
		{ID: "men#0", Demo: menBasic, Props: f0},
		{ID: "men#1", Demo: menPrefix, Props: f1},
		{ID: "men#2", Demo: menMulti, Props: f2},
		{ID: "men#3", Demo: menClear, Props: f3},
		{ID: "men#4", Demo: menDis, Props: f4},
		{ID: "men#5", Demo: menDis, Props: f5},
		{ID: "men#6", Demo: menPlace, Props: f6},
		{ID: "men#7", Demo: menSize, Props: f7},
		{ID: "men#8", Demo: menSize, Props: f8},
		{ID: "men#9", Demo: menSize, Props: f9},
		{ID: "men#10", Demo: menStatus, Props: f10},
		{ID: "men#11", Demo: menStatus, Props: f11},
		{ID: "men#12", Demo: menVariant, Props: f12},
		{ID: "men#13", Demo: menVariant, Props: f13},
		{ID: "men#14", Demo: menVariant, Props: f14},
		{ID: "men#15", Demo: menVariant, Props: f15},
	}
}

func namespacedFacts(tokens theme.Tokens, win *kit.Window) map[string]any {
	out := map[string]any{}
	for i, f := range menFixtures() {
		id := fmt.Sprintf("men#%d.", i)
		out[id+"prefix"] = kit.MentionsPrefix(f.Props)
		out[id+"prefix_count"] = float64(len(kit.MentionsPrefixes(f.Props)))
		out[id+"split"] = kit.MentionsSplit(f.Props)
		out[id+"rows"] = float64(f.Props.Rows)
		out[id+"size"] = string(f.Props.Size)
		out[id+"disabled"] = f.Props.Disabled
		out[id+"readonly"] = f.Props.ReadOnly
		out[id+"placement"] = f.Props.Placement
		out[id+"status"] = string(f.Props.Status)
		out[id+"variant"] = string(kit.InputResolveVariant(kit.InputProps{Variant: f.Props.Variant, VariantSet: f.Props.VariantSet}))
		out[id+"allow_clear"] = f.Props.AllowClear
		out[id+"option_count"] = float64(len(f.Props.Options))
		r := kit.ResolveSelect(tokens, kit.SelectProps{Size: f.Props.Size, Variant: f.Props.Variant, VariantSet: f.Props.VariantSet, Status: f.Props.Status})
		out[id+"height"] = r.Height
		if inst := kit.BuildMentions(kit.DefaultScopeCtx().WithTheme(tokens), f.Props); inst != nil {
			out[id+"is_open"] = inst.IsOpen()
			out[id+"mentions_height"] = inst.Height()
			out[id+"auto_size"] = f.Props.AutoSize
		}
	}
	out["men#0.is_open"] = menLive0
	out["men#0.text"] = menLive0Text
	out["men#1.text"] = menLive1Text
	out["men#5.text"] = menLive5Text
	out["men.focus_fired"] = menFocusFired
	out["men.blur_fired"] = menBlurFired
	out["men.async_loading"] = menAsyncLoading
	out["men.async_users"] = float64(menAsyncUsers)
	if win != nil {
		if reg := win.Popups(); reg != nil {
			out["men.popup_count"] = float64(reg.Len())
			if es := reg.Entries(); len(es) > 0 {
				out["men.popup.h"] = es[0].Height
			}
		}
	}
	return out
}

// ---- 异步加载（官方 async）：宿主 onSearch 触发模拟请求（帧计时 600ms 完成，
// 无网络/图片资产），loading 期间组件显示真实转圈加载行。 ----

var menAsyncCandidates = []string{"afc163", "zombieJ", "yesmeck", "chris", "lucy"}

type menAsyncDemo struct{}

func (menAsyncDemo) CreateState() kit.State { return &menAsyncState{} }

type menAsyncState struct {
	kit.StateBase
	win     *kit.Window
	tk      *menAsyncTicker
	query   string
	loading bool
	users   []string
	pending bool
	elapsed float64
}

type menAsyncTicker struct{ s *menAsyncState }

func (t *menAsyncTicker) Tick(dt float64) bool {
	s := t.s
	if !s.pending {
		return false
	}
	s.elapsed += dt
	if s.elapsed < 0.6 {
		return true
	}
	s.pending = false
	s.loading = false
	s.users = menAsyncMatch(s.query)
	menAsyncLoading = false
	menAsyncUsers = len(s.users)
	if s.win != nil {
		s.win.RemoveTicker(t)
	}
	s.SetState(func() {})
	return false
}

func menAsyncMatch(q string) []string {
	if q == "" {
		return nil
	}
	lq := strings.ToLower(q)
	var out []string
	for _, u := range menAsyncCandidates {
		if strings.Contains(strings.ToLower(u), lq) {
			out = append(out, u)
		}
	}
	return out
}

func (s *menAsyncState) Build(ctx kit.BuildContext) kit.Widget {
	if s.win == nil {
		s.win = ctx.Window()
	}
	if s.tk == nil {
		s.tk = &menAsyncTicker{s: s}
	}
	p := kit.DefaultMentionsProps()
	p.TrackID = "men#16"
	p.Width = 360
	p.Loading = s.loading
	p.Placeholder = "input @ to search users"
	if len(s.users) > 0 {
		p.Options = menOptions(s.users...)
	}
	p.OnSearch = func(text, prefix string) {
		s.query = text
		if text == "" {
			s.loading = false
			s.pending = false
			s.users = nil
			menAsyncLoading = false
			menAsyncUsers = 0
			if s.win != nil && s.tk != nil {
				s.win.RemoveTicker(s.tk)
			}
			s.SetState(func() {})
			return
		}
		s.loading = true
		s.pending = true
		s.elapsed = 0
		s.users = nil
		menAsyncLoading = true
		menAsyncUsers = 0
		if s.win != nil && s.tk != nil {
			s.win.AddTicker(s.tk)
		}
		s.SetState(func() {})
	}
	return kit.TrackedRect("men#16", kit.Mentions(p))
}

func (s *menAsyncState) Dispose() {
	if s.win != nil && s.tk != nil {
		s.win.RemoveTicker(s.tk)
	}
}

type headlessController struct{ tokens theme.Tokens }

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens, nil) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens, c.win) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type menPage struct{}

func (menPage) Build(ctx kit.BuildContext) kit.Widget {
	return kit.Stack(doc.Page(menPageMeta()), kit.PopupHost{})
}

func menPageMeta() doc.Meta {
	return doc.Meta{
		ID: "mentions", Title: "Mentions 提及",
		What: []string{
			"提及（对齐 antd Mentions 6.5.1：多行输入 + @ 触发建议下拉）",
			"几何官方 prepareComponentToken verbatim：dropdownHeight=250、controlItemWidth=100、itemPaddingVertical=(controlHeight-fontHeight)/2",
			"实例模式：多行输入内核 textinput.Box + @ 触发建议下拉叠层；选后拼接 prefix+name+split",
			"弹层出流 PopupHost（placement/flip）+ 虚拟滚动 + notFound（Empty SIMPLE）+ async loading 行",
			"回调：onSearch/onSelect/onClear/onFocus/onBlur/onPopupScroll；filterOption/validateSearch 可定制",
			"差异：classNames/styles(C11-B)、autoSize 自适应高度（真内容行数/换行测量）、prefix 数组（string[] 触发）、IME 宿主",
		},
		Demos: []doc.Demo{
			{Title: menBasic, Note: "官方 basic：@ 提及。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menBasic) }},
			{Title: menSize, Note: "官方 size：large / 默认 medium / small。", Build: func(ctx kit.BuildContext) kit.Widget { return menCol(menSize) }},
			{Title: menStatus, Note: "官方 status：error / warning。", Build: func(ctx kit.BuildContext) kit.Widget { return menCol(menStatus) }},
			{Title: menVariant, Note: "官方 variant：outlined/filled/borderless/underlined。", Build: func(ctx kit.BuildContext) kit.Widget { return menCol(menVariant) }},
			{Title: menAsync, Note: "官方 async：onSearch 异步返回建议，loading 期间显示加载行。", Build: func(ctx kit.BuildContext) kit.Widget { return menAsyncDemo{} }},
			{Title: menPrefix, Note: "官方 prefix：自定义 # 前缀。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menPrefix) }},
			{Title: menMulti, Note: "官方 autoSize：多行。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menMulti) }},
			{Title: menClear, Note: "官方 allowClear：清除。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menClear) }},
			{Title: menDis, Note: "官方 disabled/readonly：禁用 / 只读。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menDis) }},
			{Title: menPlace, Note: "官方 placement：弹层在触发框上方。", Build: func(ctx kit.BuildContext) kit.Widget { return menRow(menPlace) }},
		},
		API: mentionsAPITable(),
	}
}

func menRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range menFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Mentions(f.Props)))
	}
	return kit.RowSpacing(16, items...)
}

func menCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range menFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Mentions(f.Props)))
	}
	return kit.ColumnSpacing(12, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "mentions", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/mentions/testdata/spec_golden/mentions_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/mentions/testdata/spec_golden/mentions_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMentions(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}

	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(menPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-mentions", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit mentions — 10 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, menPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mentions: window:", err)
		os.Exit(1)
	}
	menWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-men-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "mentions: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F3-mentions", "ok": true, "demos": 10, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMentions(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-mentions-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit mentions — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, menPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "mentions fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "mentions fp: run:", err)
		os.Exit(1)
	}
}
