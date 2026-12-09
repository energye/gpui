//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Slider 示例窗：doc 标准窗 + fixtures 单源 + 审计接线。
// tooltip 浮层（DIFF-001 F4）/range 双值（DIFF-003）/vertical（DIFF-004）/
// marks（DIFF-005）/reverse·draggableTrack·editable（DIFF-006）挂账。
//
//	go run ./examples/kit/slider [-spec-auto|--audit|-fp baseline|check|restyle] [-theme ...]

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
	slBasic     = "基本"
	slEvent     = "事件"
	slTip       = "控制 ToolTip 的显示"
	slHandle    = "禁用指定滑块"
	slVertical  = "垂直"
	slMarks     = "刻度标记"
	slTipFmt    = "自定义 Tooltip"
	slReverse   = "反向"
	slDraggable = "范围可拖拽"
	slEditable  = "动态增减节点"
)

// 官方 mark demo 的刻度（值→文案 verbatim）。
var slMarkSet = map[float64]string{0: "0°C", 26: "26°C", 37: "37°C", 100: "100°C"}

var slWidth = 320.0

var (
	slChanges  []float64 // sl#0 onChange 序列
	slAfters   []float64 // sl#0 onAfterChange 序列
	slTipCount int       // sl#2 onChange 计数
	slDisabled = false   // 禁用卡联动开关（官方 Switch 跨组件不入窗——B-case 直接对失效件断言）
	slLive0    float64
	slLiveTip  float64
	slLiveRev  float64
	slLiveR16  []float64 // sl#16 draggableTrack live range
	slLiveR17  []float64 // sl#17 editable live range
	slWin      *kit.Window
)

func slRebuild() {
	if slWin != nil {
		slWin.Rebuild()
	}
}

type slFixture struct {
	ID    string
	Demo  string
	Props kit.SliderProps
}

func slFixtures() []slFixture {
	return []slFixture{
		// 基本：官方 basic 单值件 + range 双值件（[20,50]）。
		{ID: "sl#0", Demo: slBasic, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			DefaultValue:  30,
			OnChange:      func(v float64) { slChanges = append(slChanges, v); slLive0 = v },
			OnAfterChange: func(v float64) { slAfters = append(slAfters, v) }}},
		// 事件：官方 event（onChange/onChangeComplete；step 10 吸附件）。
		{ID: "sl#1", Demo: slEvent, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 10,
			DefaultValue: 30, OnChange: func(float64) {}}},
		// 控制 ToolTip 的显示：官方 show-tooltip（值气泡走 F4 PopupHost）。
		{ID: "sl#2", Demo: slTip, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			DefaultValue: 30,
			OnChange:     func(v float64) { slTipCount++; slLiveTip = v }}},
		// 禁用指定滑块：官方 disabled-handle（单值失效件）。
		{ID: "sl#3", Demo: slHandle, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			DefaultValue: 30, Disabled: true}},
		// 垂直：官方 vertical（min 在底端；orientation 优先）。
		{ID: "sl#4", Demo: slVertical, Props: kit.SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
			Vertical: true, DefaultValue: 70, OnChange: func(float64) {}}},
		{ID: "sl#5", Demo: slVertical, Props: kit.SliderProps{Width: 160, Min: 0, Max: 100, Step: 10,
			Orientation: "vertical", DefaultValue: 40, Dots: true, OnChange: func(float64) {}}},
		// range 双值：官方 basic range（[20,50]）+ step 10 双值。
		{ID: "sl#6", Demo: slBasic, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Range: true, DefaultRangeValue: []float64{20, 50},
			OnRangeChange: func([]float64) {}}},
		{ID: "sl#7", Demo: slEvent, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 10,
			Range: true, DefaultRangeValue: []float64{20, 50}, OnRangeChange: func([]float64) {}}},
		// 刻度标记：官方 mark（included=true 单值/双值、included=false、step=null）。
		{ID: "sl#8", Demo: slMarks, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Marks: slMarkSet, DefaultValue: 37, OnChange: func(float64) {}}},
		{ID: "sl#9", Demo: slMarks, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Marks: slMarkSet, Range: true, DefaultRangeValue: []float64{26, 37}, OnRangeChange: func([]float64) {}}},
		{ID: "sl#10", Demo: slMarks, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100,
			Marks: slMarkSet, Included: false, IncludedSet: true, DefaultValue: 37, OnChange: func(float64) {}}},
		{ID: "sl#11", Demo: slMarks, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100,
			Marks: slMarkSet, DefaultValue: 37, OnChange: func(float64) {}}}, // step=null + marks 吸附
		// 自定义 tooltip：formatter 常显（lockOpen）+ formatter:null 关闭。
		{ID: "sl#12", Demo: slTipFmt, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			TrackID: "sl#12", DefaultValue: 30,
			Tooltip: kit.SliderTooltipProps{Open: true, OpenSet: true, FormatterSet: true,
				AutoAdjustOverflow: false, AutoAdjustOverflowSet: true,
				Formatter: func(v float64) string { return fmt.Sprintf("%.0f%%", v) }}}},
		{ID: "sl#13", Demo: slTipFmt, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			DefaultValue: 30, Tooltip: kit.SliderTooltipProps{FormatterSet: true}}},
		// 反向：官方 reverse（单值+双值）。
		{ID: "sl#14", Demo: slReverse, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			DefaultValue: 30, Reverse: true, OnChange: func(v float64) { slLiveRev = v }}},
		{ID: "sl#15", Demo: slReverse, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Range: true, DefaultRangeValue: []float64{20, 50}, Reverse: true, OnRangeChange: func([]float64) {}}},
		// 范围可拖拽：官方 draggableTrack（整段平移）。
		{ID: "sl#16", Demo: slDraggable, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Range: true, DefaultRangeValue: []float64{20, 50},
			RangeOpts: kit.RangeOptions{DraggableTrack: true}, OnRangeChange: func(v []float64) { slLiveR16 = v }}},
		// 动态增减节点：官方 editable（minCount 1/maxCount 5，初始 2 节点）。
		{ID: "sl#17", Demo: slEditable, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			TrackID: "sl#17", Range: true, DefaultRangeValue: []float64{20, 80},
			RangeOpts:     kit.RangeOptions{Editable: true, MinCount: 1, MaxCount: 5},
			OnRangeChange: func(v []float64) { slLiveR17 = v }}},
		// 逐 handle 失效：官方 disabled-handle（3 handle、中间失效、draggableTrack）。
		{ID: "sl#18", Demo: slDraggable, Props: kit.SliderProps{Width: slWidth, Min: 0, Max: 100, Step: 1,
			Range: true, DefaultRangeValue: []float64{20, 50, 80},
			DisabledHandles: []bool{false, true, false},
			RangeOpts:       kit.RangeOptions{DraggableTrack: true, MinCount: 2, MaxCount: 5},
			OnRangeChange:   func([]float64) {}}},
	}
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	for i, f := range slFixtures() {
		r := kit.ResolveSlider(tokens, f.Props)
		id := fmt.Sprintf("sl#%d.", i)
		out[id+"handle_size"] = r.HandleSize
		out[id+"handle_size_hover"] = r.HandleSizeHover
		out[id+"rail_size"] = r.RailSize
		out[id+"dot_size"] = r.DotSize
		out[id+"root_h"] = r.RootH
		out[id+"handle_line_width"] = r.HandleLineWidth
		out[id+"width"] = r.Width
		out[id+"rail_bg"] = r.RailBg
		out[id+"track_bg"] = r.TrackBg
		out[id+"handle_color"] = r.HandleColor
		out[id+"handle_disabled"] = kit.ColorRGBA(r.HandleDisabledC)
		out[id+"track_disabled"] = r.TrackBgDisabled
		out[id+"disabled"] = f.Props.Disabled
		out[id+"step"] = f.Props.Step
		out[id+"default_value"] = f.Props.DefaultValue
		min, max := kit.SliderRange(f.Props)
		out[id+"handle_x"] = r.SliderHandleX(f.Props.DefaultValue, min, max)
		out[id+"is_range"] = f.Props.Range
		out[id+"range_value"] = fmtFloats(kit.SliderRangeValues(f.Props))
		out[id+"marks"] = float64(len(f.Props.Marks))
		out[id+"included"] = f.Props.IncludedEnabled()
		out[id+"tooltip_enabled"] = !(f.Props.Tooltip.FormatterSet && f.Props.Tooltip.Formatter == nil) && !f.Props.Disabled
		out[id+"tooltip_auto_adjust"] = kit.SliderTooltipAutoAdjust(f.Props.Tooltip)
		out[id+"reverse"] = f.Props.Reverse
		out[id+"draggable"] = f.Props.DraggableTrack()
		out[id+"editable"] = f.Props.EditableEnabled()
		if f.Props.Range {
			out[id+"handles"] = float64(len(kit.SliderRangeValues(f.Props)))
		} else {
			out[id+"handles"] = 1.0
		}
		out[id+"disabled_handles"] = float64(countTrue(f.Props.DisabledHandles))
	}
	out["sl#0.value"] = slLive0
	out["sl#14.value"] = slLiveRev
	out["sl#16.live_range"] = fmtFloats(slLiveR16)
	out["sl#17.live_range"] = fmtFloats(slLiveR17)
	if len(slLiveR16) == 2 {
		out["sl#16.span"] = slLiveR16[1] - slLiveR16[0]
		out["sl#16.moved"] = slLiveR16[0] > 20+1e-9 && slLiveR16[1] > 50+1e-9
	} else {
		out["sl#16.span"] = -1.0
		out["sl#16.moved"] = false
	}
	out["sl#17.handles_live"] = float64(len(slLiveR17))
	out["sl#2.value"] = slLiveTip
	out["sl.changes"] = fmtFloats(slChanges)
	out["sl.change_count"] = float64(len(slChanges))
	out["sl.after_count"] = float64(len(slAfters))
	out["sl.tip_count"] = float64(slTipCount)
	return out
}

func countTrue(bs []bool) int {
	n := 0
	for _, b := range bs {
		if b {
			n++
		}
	}
	return n
}

func fmtFloats(vs []float64) string {
	s := ""
	for i, v := range vs {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%g", v)
	}
	return s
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

type sliderPage struct{}

func (sliderPage) Build(ctx kit.BuildContext) kit.Widget {
	// F4：页面根叠全窗 PopupHost，tooltip 值气泡出流到这里。
	return kit.Stack(doc.Page(sliderPageMeta()), kit.PopupHost{})
}

func sliderPageMeta() doc.Meta {
	return doc.Meta{
		ID: "slider", Title: "Slider 滑动输入条",
		What: []string{
			"滑动输入条（对齐 antd Slider 6.5.1：单值/range 双值、horizontal/vertical、marks 刻度、tooltip 值气泡、dots）",
			"几何官方 prepareComponentToken verbatim：handleSize=controlHeightLG/4=10（hover 16）、railSize=4、dotSize=8、rootH=12、handleLineWidth=2（hover 2.5）",
			"实例模式：rail/track/handle/dots/marks 全 paint 面读活态零重建；range 双值/vertical 纵向/marks 刻度/tooltip 值气泡（F4 PopupHost）",
			"未实现：multiple 渐变轨道/icon-slider/input-number 联动（组合/其它线）",
		},
		Demos: []doc.Demo{
			{Title: slBasic, Note: "官方 basic：单值件 + range 双值件。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slBasic) }},
			{Title: slEvent, Note: "官方 event：step 10 吸附件。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slEvent) }},
			{Title: slTip, Note: "官方 show-tooltip：值气泡（F4 PopupHost，悬停/聚焦/拖动显示）。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slTip) }},
			{Title: slHandle, Note: "官方 disabled-handle：单值失效件。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slHandle) }},
			{Title: slVertical, Note: "官方 vertical：纵向轨道（orientation 优先），min 在底端。", Build: func(ctx kit.BuildContext) kit.Widget { return slCol(slVertical) }},
			{Title: slMarks, Note: "官方 mark：刻度标签（included 单/双值、included=false、step=null 吸附）。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slMarks) }},
			{Title: slTipFmt, Note: "官方 tip-formatter：tooltip formatter 常显 / formatter:null 关闭。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slTipFmt) }},
			{Title: slReverse, Note: "官方 reverse：反向坐标轴（单值 + 双值）。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slReverse) }},
			{Title: slDraggable, Note: "官方 draggableTrack/disabled-handle：整段拖拽 + 逐 handle 失效。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slDraggable) }},
			{Title: slEditable, Note: "官方 editable：双击轨道增节点/双击 handle 删节点（minCount 1/maxCount 5）。", Build: func(ctx kit.BuildContext) kit.Widget { return slRow(slEditable) }},
		},
		API: sliderAPITable(),
	}
}

func slCol(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range slFixtures() {
		if f.Demo != demo {
			continue
		}
		items = append(items, kit.TrackedRect(f.ID, kit.Slider(f.Props)))
	}
	return kit.RowSpacing(24, items...)
}

func slRow(demo string) kit.Widget {
	var items []kit.Widget
	for _, f := range slFixtures() {
		if f.Demo != demo {
			continue
		}
		// 不强制高度：marks 需要标签区，slider 自身 Size() 给出完整盒高。
		items = append(items, kit.TrackedRect(f.ID, kit.Slider(f.Props)))
	}
	return kit.ColumnSpacing(32, items...)
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check|restyle")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "slider", "spec.json")

	if *fpMode != "" {
		fpPath := "examples/kit/slider/testdata/spec_golden/slider_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/slider/testdata/spec_golden/slider_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunSlider(*fpMode, fpPath, *themeName)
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
				return kit.HeadlessTreeWithTheme(sliderPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}

	cfg := kit.AppConfig{Name: "kit-slider", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit slider — 4 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, sliderPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "slider: window:", err)
		os.Exit(1)
	}
	slWin = win

	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-sl-audit"); err == nil {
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
		fmt.Fprintln(os.Stderr, "slider: run:", err)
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
	raw, _ := json.Marshal(map[string]any{"ability": "F2-slider", "ok": true, "demos": 4, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunSlider(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-slider-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit slider — fingerprint", Width: windowW, Height: windowH,
		Decorations: true, Resizable: false,
	}, sliderPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "slider fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "slider fp: run:", err)
		os.Exit(1)
	}
}
