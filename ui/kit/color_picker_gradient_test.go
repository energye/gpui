//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

// K15：触发框几何 = 色块（controlHeightSM/XS/LG 按档）+ 2*paddingXXS；
// compact 档 21+8=29（官方 compact 读数 29/22/36，default 32/24/40）。
func TestColorPickerTriggerSizePerTheme(t *testing.T) {
	cases := []struct {
		name string
		tok  theme.Tokens
		want [3]float64 // small, medium, large
		blk  [3]float64
	}{
		{"default", theme.DefaultTokens(), [3]float64{24, 32, 40}, [3]float64{16, 24, 32}},
		{"dark", theme.DarkTokens(), [3]float64{24, 32, 40}, [3]float64{16, 24, 32}},
		{"compact", theme.CompactTokens(), [3]float64{22, 29, 36}, [3]float64{14, 21, 28}},
		{"dark-compact", theme.DarkCompactTokens(), [3]float64{22, 29, 36}, [3]float64{14, 21, 28}},
	}
	sizes := [3]InputSize{InputSizeSmall, InputSizeMedium, InputSizeLarge}
	for _, c := range cases {
		for i, sz := range sizes {
			p := DefaultColorPickerProps()
			p.Size = sz
			r := ResolveColorPicker(c.tok, p)
			if r.Height != c.want[i] {
				t.Errorf("%s size=%v height=%g want %g", c.name, sz, r.Height, c.want[i])
			}
			if r.TriggerBlock != c.blk[i] {
				t.Errorf("%s size=%v block=%g want %g", c.name, sz, r.TriggerBlock, c.blk[i])
			}
		}
	}
}

// 触发框宽自适应（官方 inline-flex）：无色块外文本时 = 色块 + 2*paddingXXS；
// showText 时 = 色块 + marginXS + 文本 + marginInlineEnd。
func TestColorPickerTriggerAutoWidth(t *testing.T) {
	ctx := DefaultScopeCtx()
	def := DefaultColorPickerProps()
	def.TrackID = "t-cp-w0"
	in := BuildColorPicker(ctx, def)
	if w := in.width(); w != 32 {
		t.Fatalf("no-text trigger width = %g want 32", w)
	}
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-w1"
	p.ShowText = true
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	in = BuildColorPicker(ctx, p)
	txt := in.triggerText()
	w := in.width()
	pad := ctx.Theme.PaddingXXS
	minW := pad + in.r.TriggerBlock + ctx.Theme.MarginXS + measureLabel(ctx, txt, in.r.FontSize, in.r.TextColor) + ctx.Theme.MarginXS - (ctx.Theme.PaddingXXS - ctx.Theme.LineWidth)
	if txt == "" || w < 32 || w < minW-0.01 {
		t.Fatalf("showText width = %g (text %q) want >= %g", w, txt, minW)
	}
	if w > 0 && w < pad+in.r.TriggerBlock {
		t.Fatalf("width %g narrower than block+pad", w)
	}
}

// 面板高度：默认 298（含 24+8 输入行）；渐变模式多一行 stop 色条 +16 = 314；
// 渐变预设行 +32 = 346；disabledAlpha 少一行滑块 = 282。
func TestColorPickerPanelHeightGradient(t *testing.T) {
	r := ResolveColorPicker(theme.DefaultTokens(), DefaultColorPickerProps())
	if h := ColorPickerPanelHeight(r, DefaultColorPickerProps()); h != 298 {
		t.Fatalf("default panel h = %g want 298", h)
	}
	red, _ := ParseColorModelColor("#ff0000")
	blue, _ := ParseColorModelColor("#0000ff")
	g := DefaultColorPickerProps()
	g.Gradient = true
	g.GradientStops = []ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}}
	if h := ColorPickerPanelHeight(r, g); h != 314 {
		t.Fatalf("gradient panel h = %g want 314", h)
	}
	g.GradientPresets = [][]ColorModelStop{{{Color: red, Percent: 0}, {Color: blue, Percent: 100}}}
	if h := ColorPickerPanelHeight(r, g); h != 346 {
		t.Fatalf("gradient+presets panel h = %g want 346", h)
	}
	da := DefaultColorPickerProps()
	da.DisabledAlpha = true
	if h := ColorPickerPanelHeight(r, da); h != 282 {
		t.Fatalf("disabledAlpha panel h = %g want 282", h)
	}
}

func newGradientPicker(stops []ColorModelStop) (*ColorPickerInstance, *[]ColorModelStop) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-grad-edit"
	p.Gradient = true
	p.GradientStops = stops
	var got []ColorModelStop
	p.OnChangeGradient = func(s []ColorModelStop) { got = append([]ColorModelStop(nil), s...) }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	return in, &got
}

// 点色条新增 stop：50% 处插入中间色，active 指向新 stop。
func TestColorPickerGradientAddStop(t *testing.T) {
	red, _ := ParseColorModelColor("#ff0000")
	blue, _ := ParseColorModelColor("#0000ff")
	in, got := newGradientPicker([]ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}})
	_, ty, _, th := in.gradTrack()
	in.onPanelTapAt(in.stopX(50), ty+th/2)
	if n := len(in.props.GradientStops); n != 3 {
		t.Fatalf("stops after add = %d want 3", n)
	}
	mid := in.props.GradientStops[1]
	if mid.Percent != 50 {
		t.Fatalf("added stop percent = %g want 50", mid.Percent)
	}
	if mid.Color.R != 128 || mid.Color.G != 0 || mid.Color.BL != 128 {
		t.Fatalf("added stop color = (%d,%d,%d) want (128,0,128)", mid.Color.R, mid.Color.G, mid.Color.BL)
	}
	if in.activeStop != 1 {
		t.Fatalf("active stop = %d want 1", in.activeStop)
	}
	want := "linear-gradient(90deg, rgb(255, 0, 0) 0%, rgb(128, 0, 128) 50%, rgb(0, 0, 255) 100%)"
	if css := in.GradientText(); css != want {
		t.Fatalf("css = %q want %q", css, want)
	}
	if len(*got) != 3 {
		t.Fatalf("OnChangeGradient fired with %d stops", len(*got))
	}
}

// 拖动手柄改变位置：0% → 50%，排序后 active 跟随移动的 stop。
func TestColorPickerGradientDragStop(t *testing.T) {
	red, _ := ParseColorModelColor("#ff0000")
	blue, _ := ParseColorModelColor("#0000ff")
	in, _ := newGradientPicker([]ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}})
	_, ty, _, th := in.gradTrack()
	y := ty + th/2
	from := in.stopX(0)
	to := in.stopX(50)
	in.gradDelta(to-from, 0)
	in.gradDragMove(to, y)
	in.gradDragEnd()
	if in.props.GradientStops[0].Percent != 50 {
		t.Fatalf("dragged stop percent = %g want 50", in.props.GradientStops[0].Percent)
	}
	if in.activeStop != 0 {
		t.Fatalf("active stop = %d want 0", in.activeStop)
	}
	want := "linear-gradient(90deg, rgb(255, 0, 0) 50%, rgb(0, 0, 255) 100%)"
	if css := in.GradientText(); css != want {
		t.Fatalf("css = %q want %q", css, want)
	}
}

// 拖出 130px 删除 stop（官方 rc-slider REMOVE_DIST），最少保留两段。
func TestColorPickerGradientDragOutDelete(t *testing.T) {
	red, _ := ParseColorModelColor("#ff0000")
	green, _ := ParseColorModelColor("#00ff00")
	blue, _ := ParseColorModelColor("#0000ff")
	in, _ := newGradientPicker([]ColorModelStop{
		{Color: red, Percent: 0}, {Color: green, Percent: 50}, {Color: blue, Percent: 100},
	})
	_, ty, _, th := in.gradTrack()
	from := in.stopX(50)
	toY := ty + th/2 + 150
	in.gradDelta(0, toY-(ty+th/2))
	in.gradDragMove(from, toY)
	in.gradDragEnd()
	if n := len(in.props.GradientStops); n != 2 {
		t.Fatalf("stops after drag-out = %d want 2", n)
	}
	want := "linear-gradient(90deg, rgb(255, 0, 0) 0%, rgb(0, 0, 255) 100%)"
	if css := in.GradientText(); css != want {
		t.Fatalf("css = %q want %q", css, want)
	}
	// 只有两段时拖出不删除。
	in2, _ := newGradientPicker([]ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}})
	_, ty2, _, th2 := in2.gradTrack()
	in2.gradDelta(0, 150)
	in2.gradDragMove(in2.stopX(0), ty2+th2/2+150)
	in2.gradDragEnd()
	if n := len(in2.props.GradientStops); n != 2 {
		t.Fatalf("min-2 guard stops = %d want 2", n)
	}
}

// allowClear：点触发框右端清除图标清空值且不开面板；点其它位置正常开合。
func TestColorPickerAllowClear(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-clear"
	p.Width = 120
	p.ShowText = true
	p.AllowClear = true
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	var cleared bool
	p.OnClear = func() { cleared = true }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	cx, cy, cw, ch := in.clearHitRect()
	in.onTapAt(cx+cw/2, cy+ch/2)
	if !cleared {
		t.Fatal("clear icon click did not fire OnClear")
	}
	if in.hasVal {
		t.Fatal("clear icon click did not clear the value")
	}
	if in.open {
		t.Fatal("clear icon click must not toggle the panel")
	}
	// 点色块区仍开面板。
	in2 := BuildColorPicker(DefaultScopeCtx(), p)
	in2.onTapAt(8, in2.r.Height/2)
	if !in2.open || !in2.hasVal {
		t.Fatalf("swatch click should open panel and keep value (open=%v has=%v)", in2.open, in2.hasVal)
	}
}

// 非受控：宿主重建（updateProps 回原始 props）不覆盖用户编辑；受控
// （GradientStopsSet）则以 props 为准。
func TestColorPickerGradientOwnership(t *testing.T) {
	red, _ := ParseColorModelColor("#ff0000")
	blue, _ := ParseColorModelColor("#0000ff")
	orig := []ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}}
	in, _ := newGradientPicker(orig)
	_, ty, _, th := in.gradTrack()
	in.onPanelTapAt(in.stopX(50), ty+th/2)
	if len(in.props.GradientStops) != 3 {
		t.Fatalf("setup stops = %d", len(in.props.GradientStops))
	}
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-grad-edit"
	p.Gradient = true
	p.GradientStops = orig
	in.updateProps(p)
	if n := len(in.props.GradientStops); n != 3 {
		t.Fatalf("uncontrolled rebuild reset stops to %d want 3", n)
	}
	ctrl := append([]ColorModelStop(nil), orig...)
	ctrl[1] = ColorModelStop{Color: red, Percent: 100}
	pc := p
	pc.GradientStops = ctrl
	pc.GradientStopsSet = true
	in.updateProps(pc)
	if in.props.GradientStops[1].Color.R != 255 || in.props.GradientStops[1].Color.BL != 0 {
		t.Fatalf("controlled adopt failed: %+v", in.props.GradientStops)
	}
}

// 官方 mode 数组：Segmented 切换单色/渐变；切到渐变时面板多一行色条（+16）。
func TestColorPickerModeSwitch(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-mode"
	p.ModeOptions = []string{ColorPickerModeSingle, ColorPickerModeGradient}
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	in := BuildColorPicker(DefaultScopeCtx(), p)
	if in.gradientMode() {
		t.Fatal("默认应为单色")
	}
	h1 := in.panelHeight()
	in.open = true
	in.refresh()
	var grad, single cpSegment
	for _, s := range in.segmentRects() {
		if s.Mode == ColorPickerModeGradient {
			grad = s
		}
		if s.Mode == ColorPickerModeSingle {
			single = s
		}
	}
	if grad.W <= 0 || single.W <= 0 {
		t.Fatalf("segments missing: %+v", in.segmentRects())
	}
	in.onPanelTapAt(grad.X+2, grad.Y+2)
	if !in.gradientMode() {
		t.Fatal("点渐变色未切换到渐变")
	}
	if h2 := in.panelHeight(); h2 != h1+16 {
		t.Fatalf("渐变面板高 %g want %g", h2, h1+16)
	}
	in.onPanelTapAt(in.segmentRects()[0].X+2, 10)
	if in.gradientMode() {
		t.Fatal("点单色未切回单色")
	}
	if in.panelHeight() != h1 {
		t.Fatalf("单色面板高 %g want %g", in.panelHeight(), h1)
	}
}

// 面板颜色输入：hex/rgb/alpha 键入提交（Enter 通道）。
func TestColorPickerColorInputCommit(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-input"
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	var got ColorModelColor
	var n int
	p.OnChange = func(c ColorModelColor) { got, n = c, n+1 }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	hexIn := in.inputs[cpFieldHex]
	if hexIn == nil {
		t.Fatal("hex input missing")
	}
	hexIn.SetText("00FF00")
	in.commitInput(cpFieldHex)
	if in.value.R != 0 || in.value.G != 255 || in.value.BL != 0 {
		t.Fatalf("hex commit = (%d,%d,%d)", in.value.R, in.value.G, in.value.BL)
	}
	if n == 0 {
		t.Fatal("hex commit did not fire OnChange")
	}
	// rgb 格式：改 R=255 提交
	in.formatState = ColorPickerRgb
	in.refresh()
	if in.inputs[cpFieldR] == nil {
		t.Fatal("rgb inputs missing after format switch")
	}
	in.inputs[cpFieldR].SetText("255")
	in.commitInput(cpFieldR)
	// 当前色为 rgb(0,255,0)，只改 R → (255,255,0)
	if got.R != 255 || got.G != 255 || got.BL != 0 {
		t.Fatalf("rgb commit = (%d,%d,%d)", got.R, got.G, got.BL)
	}
	// alpha=50%
	in.formatState = ""
	in.refresh()
	if in.inputs[cpFieldAlpha] == nil {
		t.Fatal("alpha input missing")
	}
	in.inputs[cpFieldAlpha].SetText("50")
	in.commitInput(cpFieldAlpha)
	if math.Abs(in.value.A-0.5) > 0.011 {
		t.Fatalf("alpha commit = %g want 0.5", in.value.A)
	}
}

// format 选择：点击循环 HEX→HSB→RGB，回调 OnFormatChange。
func TestColorPickerFormatCycle(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-format"
	var got []ColorPickerFormat
	p.OnFormatChange = func(f ColorPickerFormat) { got = append(got, f) }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	if in.effectiveFormat() != ColorPickerHex {
		t.Fatalf("default format = %v", in.effectiveFormat())
	}
	fx, fy, _, _ := in.formatRect()
	in.onPanelTapAt(fx+2, fy+2)
	if !in.formatOpen {
		t.Fatal("format selector click should open dropdown")
	}
	opts := in.formatDropdownRects()
	in.onPanelTapAt(opts[1].X+2, opts[1].Y+2)
	if in.effectiveFormat() != ColorPickerHsb || in.formatOpen {
		t.Fatalf("after select = %v open=%v want hsb/closed", in.effectiveFormat(), in.formatOpen)
	}
	in.onPanelTapAt(fx+2, fy+2)
	opts = in.formatDropdownRects()
	in.onPanelTapAt(opts[2].X+2, opts[2].Y+2)
	if in.effectiveFormat() != ColorPickerRgb {
		t.Fatalf("after 2nd select = %v want rgb", in.effectiveFormat())
	}
	if len(got) != 2 || got[0] != ColorPickerHsb || got[1] != ColorPickerRgb {
		t.Fatalf("OnFormatChange = %v", got)
	}
}

// 渐变模式下的颜色输入：首次提交把单色值转成 stops（两段）。
func TestColorPickerGradientModeInput(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-grad-input"
	p.ModeOptions = []string{ColorPickerModeSingle, ColorPickerModeGradient}
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	var stops []ColorModelStop
	p.OnChangeGradient = func(s []ColorModelStop) { stops = s }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	in.setMode(ColorPickerModeGradient)
	if !in.gradientMode() {
		t.Fatal("mode switch failed")
	}
	in.inputs[cpFieldHex].SetText("000000")
	in.commitInput(cpFieldHex)
	if !in.props.Gradient || len(in.props.GradientStops) != 2 {
		t.Fatalf("gradient stops = %+v", in.props.GradientStops)
	}
	if len(stops) != 2 {
		t.Fatalf("OnChangeGradient = %+v", stops)
	}
	if in.props.GradientStops[0].Color.R != 0 || in.props.GradientStops[0].Color.G != 0 || in.props.GradientStops[0].Color.BL != 0 {
		t.Fatalf("active stop color = %+v", in.props.GradientStops[0].Color)
	}
}

// onChangeComplete：取色点击/渐变增删拖动结束各触发一次聚合值；输入提交不触发。
func TestColorPickerChangeComplete(t *testing.T) {
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-complete"
	p.ModeOptions = []string{ColorPickerModeSingle, ColorPickerModeGradient}
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	var vals []ColorModelValue
	p.OnChangeComplete = func(v ColorModelValue) { vals = append(vals, v) }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	// 单色取色块点击 → complete(单色)
	_, ty, _, th := in.gradTrack()
	_ = ty
	_ = th
	blockW := in.r.PanelWidth - 16
	in.onPanelTapAt(8+blockW/2, in.panelSatTop()+blockW/2)
	if len(vals) != 1 || vals[0].Gradient {
		t.Fatalf("single complete = %+v", vals)
	}
	// 切渐变 + 点色条新增 stop → complete(渐变 stops=2 派生)
	in.setMode(ColorPickerModeGradient)
	if !in.gradientMode() {
		t.Fatal("mode switch failed")
	}
	_, gy, _, gh := in.gradTrack()
	in.onPanelTapAt(in.stopX(50), gy+gh/2)
	// 单色值在渐变模式先派生两段显示，点条新增后为三段。
	if len(vals) != 2 || !vals[1].Gradient || len(vals[1].Stops) != 3 {
		t.Fatalf("gradient add complete = %+v", vals)
	}
	// 输入提交不触发 complete
	in.inputs[cpFieldHex].SetText("000000")
	in.commitInput(cpFieldHex)
	if len(vals) != 2 {
		t.Fatalf("input commit fired complete: %d", len(vals))
	}
}

// RTL：触发框/面板命中复用 LTR 几何（显示坐标镜像），镜像清除与色条新增。
func TestColorPickerRTLMirror(t *testing.T) {
	ctx := DefaultScopeCtx()
	ctx.Dir = ScopeDirRTL
	// 触发框清除图标镜像到左端。
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-rtl-trigger"
	p.Width = 120
	p.ShowText = true
	p.AllowClear = true
	p.DefaultValue, _ = ParseColorModelColor("#1677ff")
	p.DefaultSet = true
	var cleared bool
	p.OnClear = func() { cleared = true }
	in := BuildColorPicker(ctx, p)
	in.onTapAt(22, in.r.Height/2)
	if !cleared || in.hasVal || in.open {
		t.Fatalf("rtl trigger clear failed (cleared=%v has=%v open=%v)", cleared, in.hasVal, in.open)
	}
	// 面板渐变条镜像：屏幕左=轨道右端；点 171.5 → LTR 25% 处新增。
	g := DefaultColorPickerProps()
	g.TrackID = "t-cp-rtl-panel"
	g.Gradient = true
	g.GradientStops = []ColorModelStop{
		{Color: mustColor(t, "rgb(16, 142, 233)"), Percent: 0},
		{Color: mustColor(t, "rgb(128, 128, 128)"), Percent: 50},
		{Color: mustColor(t, "rgb(135, 208, 104)"), Percent: 100},
	}
	gi := BuildColorPicker(ctx, g)
	gi.open = true
	gi.refresh()
	_, gy, _, gh := gi.gradTrack()
	gi.onPanelTapAt(171.5, gy+gh/2)
	if len(gi.props.GradientStops) != 4 {
		t.Fatalf("rtl add stop count = %d want 4", len(gi.props.GradientStops))
	}
	if gi.props.GradientStops[1].Percent != 25 {
		t.Fatalf("rtl added percent = %g want 25", gi.props.GradientStops[1].Percent)
	}
}

func mustColor(t *testing.T, s string) ColorModelColor {
	t.Helper()
	c, ok := ParseColorModelColor(s)
	if !ok {
		t.Fatalf("parse color %q", s)
	}
	return c
}
