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
	"testing"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/theme"
)

// 官方 prepareComponentToken：handleSize=controlHeightLG/4=10、railSize=4
// Fixed、dotSize=8、handleLineWidth=lineWidth+1=2、railBg=colorFillTertiary、
// trackBg=colorPrimaryBorder、marginPart=(controlHeight-controlSize)/2=11。
func TestResolveSlider_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSlider(seed, DefaultSliderProps())
	if r.HandleSize != 10 || r.HandleSizeHover != 12 {
		t.Fatalf("handleSize = %v/%v want 10/12 (controlHeightSM/2)", r.HandleSize, r.HandleSizeHover)
	}
	if r.RailSize != 4 || r.DotSize != 8 || r.RootH != 12 {
		t.Fatalf("rail/dot/root = %v/%v/%v want 4/8/12", r.RailSize, r.DotSize, r.RootH)
	}
	if r.HandleLineWidth != 2 || r.HandleLineWidthHover != 2.5 {
		t.Fatalf("handle lineWidth = %v/%v want 2/2.5", r.HandleLineWidth, r.HandleLineWidthHover)
	}
	if r.RailBg != seed.ColorFillTertiary || r.TrackBg != seed.ColorPrimaryBorder {
		t.Fatalf("rail/track face mismatch")
	}
	if r.HandleColor != seed.ColorPrimaryBorder || r.HandleActiveCol != seed.ColorPrimary {
		t.Fatalf("handle face mismatch")
	}
	if r.DotBorderColor != seed.ColorBorderSecondary || r.DotActiveBorder != seed.ColorPrimaryBorder {
		t.Fatalf("dot face mismatch")
	}
	// disabled handle 实色化（colorTextDisabled onBackground container）。
	want := colorTextDisabledOnBackground(seed)
	if r.HandleDisabledC != want || r.HandleDisabledC.A != 1 {
		t.Fatalf("disabled handle = %v want onBackground 实色化", r.HandleDisabledC)
	}
	if r.TrackBgDisabled != seed.ColorBgContainerDisabled {
		t.Fatalf("track disabled mismatch")
	}
}

// 吸附语义：x→value 线性映射+step 取整+clamp。
func TestSliderSnap(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSlider(seed, SliderProps{Width: 200})
	// handle 中心对位：x=100（中心）→ 50；step 1。
	if got := r.SliderSnap(100, 0, 100, 1); got != 50 {
		t.Fatalf("center snap = %v want 50", got)
	}
	// step 10 吸附：x=45 → frac 0.2*100=20+ → 20。
	if got := r.SliderSnap(40, 0, 100, 10); got != 20 {
		t.Fatalf("step snap = %v want 20", got)
	}
	// 越界 clamp。
	if got := r.SliderSnap(-50, 0, 100, 1); got != 0 {
		t.Fatalf("clamp low = %v", got)
	}
	if got := r.SliderSnap(999, 0, 100, 1); got != 100 {
		t.Fatalf("clamp high = %v", got)
	}
	// min 偏移：10..60。
	r2 := ResolveSlider(seed, SliderProps{Width: 100})
	if got := r2.SliderSnap(50, 10, 60, 10); got != 40 {
		t.Fatalf("min offset snap = %v want 40", got)
	}
}

// handle 反算：value→x 双向一致（snap(handleX(v))==v）。
func TestSliderHandleXRoundTrip(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSlider(seed, SliderProps{Width: 200})
	for _, v := range []float64{0, 25, 50, 75, 100} {
		x := r.SliderHandleX(v, 0, 100) + r.HandleSize/2
		if got := r.SliderSnap(x, 0, 100, 1); got != v {
			t.Fatalf("roundtrip v=%v got %v (x=%v)", v, got, x)
		}
	}
}

// 官方语义：tap 吸附+onChange；drag 连续+onAfterChange 收尾一次；受控不落库。
func TestSliderInstance_Semantics(t *testing.T) {
	c := DefaultScopeCtx()
	var changes, afters []float64
	in := BuildSlider(c, SliderProps{Width: 200, Min: 0, Max: 100, Step: 10,
		OnChange:      func(v float64) { changes = append(changes, v) },
		OnAfterChange: func(v float64) { afters = append(afters, v) }})
	// tap 中心 → 50。
	in.onTapAt(100, 6)
	if in.Value() != 50 || len(changes) != 1 || changes[0] != 50 {
		t.Fatalf("tap = %v %v", in.Value(), changes)
	}
	// drag：70 → 90 连续。
	in.onDragMove(140, 6)
	if in.Value() != 70 || len(changes) != 2 {
		t.Fatalf("drag1 = %v %v", in.Value(), changes)
	}
	in.onDragMove(180, 6)
	if in.Value() != 90 || len(changes) != 3 {
		t.Fatalf("drag2 = %v %v", in.Value(), changes)
	}
	in.onDragEnd()
	if len(afters) != 1 || afters[0] != 90 {
		t.Fatalf("after change = %v", afters)
	}
	// 受控：只回调不落库。
	in2 := BuildSlider(c, SliderProps{Width: 200, Value: 10, ValueSet: true, Step: 1,
		OnChange: func(v float64) { changes = append(changes, v) }})
	in2.onTapAt(100, 6)
	if in2.Value() != 10 || changes[len(changes)-1] != 50 {
		t.Fatalf("controlled slider = %v %v (all=%v)", in2.Value(), changes[len(changes)-1], changes)
	}
	// disabled：无 region 不响应。
	in3 := BuildSlider(c, SliderProps{Width: 200, Disabled: true, OnChange: func(v float64) { changes = append(changes, v) }})
	if in3.region != nil {
		t.Fatalf("disabled slider must not build region")
	}
}

// 键盘步进：箭头 ±step、Page ±10step、Home/End 端点；keyboard=false 不消费。
func TestSlider_KeyboardStep(t *testing.T) {
	var changes []float64
	var afters []float64
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Min: 0, Max: 100, Step: 5, DefaultValue: 50,
		OnChange:      func(v float64) { changes = append(changes, v) },
		OnAfterChange: func(v float64) { afters = append(afters, v) }})
	if !in.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}) || in.Value() != 55 {
		t.Fatalf("right = %v", in.Value())
	}
	if !in.keyDown(focus.KeyEvent{KeyCode: 0xFF51, Pressed: true}) || in.Value() != 50 {
		t.Fatalf("left = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF55, Pressed: true}) // PageUp +50
	if in.Value() != 100 {
		t.Fatalf("pageup clamp = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF50, Pressed: true})
	if in.Value() != 0 {
		t.Fatalf("home = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF57, Pressed: true})
	if in.Value() != 100 {
		t.Fatalf("end = %v", in.Value())
	}
	if len(changes) != len(afters) {
		t.Fatalf("onChange %d vs onChangeComplete %d", len(changes), len(afters))
	}
	// keyboard=false 不消费。
	off := BuildSlider(DefaultScopeCtx(), SliderProps{Keyboard: false, KeyboardSet: true})
	if off.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}) {
		t.Fatal("keyboard=false must not consume")
	}
}

// 纵向：尺寸交换（宽=RootH、高=轨道长）、轴坐标从底端起算、orientation 优先。
func TestSlider_VerticalGeometry(t *testing.T) {
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Vertical: true})
	w, h := in.Size()
	if w != in.r.RootH || h != 200 {
		t.Fatalf("vertical size = %v×%v", w, h)
	}
	if got := in.axisPos(0, 50); got != 150 {
		t.Fatalf("vertical axis = %v want 150", got)
	}
	if !(SliderProps{Orientation: "vertical", Vertical: false}).IsVertical() {
		t.Fatal("orientation must take precedence")
	}
	if (SliderProps{Orientation: "horizontal", Vertical: true}).IsVertical() {
		t.Fatal("orientation horizontal must win")
	}
}

// range 双值：默认 [min,max]、归一排序、tap 移动最近 handle、拖拽锁定、升序保持。
func TestSlider_RangeDualValue(t *testing.T) {
	c := DefaultScopeCtx()
	var ranges [][]float64
	var after [][]float64
	in := BuildSlider(c, SliderProps{Width: 200, Min: 0, Max: 100, Step: 1, Range: true,
		DefaultRangeValue:  []float64{20, 50},
		OnRangeChange:      func(v []float64) { ranges = append(ranges, append([]float64{}, v...)) },
		OnRangeAfterChange: func(v []float64) { after = append(after, append([]float64{}, v...)) }})
	rv := in.RangeValues()
	if len(rv) != 2 || rv[0] != 20 || rv[1] != 50 {
		t.Fatalf("range init = %v want [20 50]", rv)
	}
	// 点击靠近低位 handle（x 对应 ~20）→ 移动 handle0。
	in.onTapAt(in.r.SliderHandleX(20, 0, 100)+in.r.HandleSize/2, 6)
	if got := in.RangeValues(); got[0] != 20 {
		t.Fatalf("tap near low = %v", got)
	}
	// 拖到高位（~80）→ 若锁 handle0 且越过 50 则交叉换位，值升序保持。
	in.onDragMove(in.r.SliderHandleX(80, 0, 100)+in.r.HandleSize/2, 6)
	got := in.RangeValues()
	if got[0] > got[1] {
		t.Fatalf("range must stay sorted, got %v", got)
	}
	in.onDragEnd()
	if len(after) != 1 || len(after[0]) != 2 {
		t.Fatalf("range onChangeComplete = %v", after)
	}
	// 受控不落库。
	in2 := BuildSlider(c, SliderProps{Width: 200, Range: true, RangeValue: []float64{10, 40}, RangeValueSet: true,
		OnRangeChange: func(v []float64) { ranges = append(ranges, v) }})
	in2.onTapAt(in.r.SliderHandleX(90, 0, 100)+in.r.HandleSize/2, 6)
	if got := in2.RangeValues(); got[0] != 10 || got[1] != 40 {
		t.Fatalf("controlled range must not commit, got %v", got)
	}
	// 缺省 range 初值 = [min,max]。
	in3 := BuildSlider(c, SliderProps{Width: 200, Range: true})
	if got := in3.RangeValues(); got[0] != 0 || got[1] != 100 {
		t.Fatalf("default range = %v want [0 100]", got)
	}
}

// marks：升序键、step=null 吸附到 mark 键、included=false 隐藏填充。
func TestSlider_Marks(t *testing.T) {
	c := DefaultScopeCtx()
	marks := map[float64]string{0: "0°C", 26: "26°C", 37: "37°C", 100: "100°C"}
	keys := SliderMarkValues(marks)
	if len(keys) != 4 || keys[0] != 0 || keys[1] != 26 || keys[2] != 37 || keys[3] != 100 {
		t.Fatalf("mark keys = %v", keys)
	}
	// step<=0 + marks：吸附到最近 mark（含 min/max）。
	in := BuildSlider(c, SliderProps{Width: 200, Min: 0, Max: 100, Marks: marks, DefaultValue: 37})
	if got := in.snapAxis(in.r.SliderHandleX(30, 0, 100) + in.r.HandleSize/2); got != 26 && got != 37 {
		t.Fatalf("mark snap = %v want 26/37", got)
	}
	if got := in.snapAxis(in.r.SliderHandleX(50, 0, 100) + in.r.HandleSize/2); got != 37 {
		t.Fatalf("mark snap mid = %v want 37", got)
	}
	// included 默认 true；显式 false 隐藏填充。
	if !(SliderProps{}).IncludedEnabled() {
		t.Fatal("included default must be true")
	}
	if (SliderProps{Included: false, IncludedSet: true}).IncludedEnabled() {
		t.Fatal("included=false must be honored")
	}
	off := BuildSlider(c, SliderProps{Width: 200, Marks: marks, Included: false, IncludedSet: true, DefaultValue: 37})
	if off.trackFillVisible() {
		t.Fatal("included=false + marks must hide track fill")
	}
	on := BuildSlider(c, SliderProps{Width: 200, Marks: marks, DefaultValue: 37})
	if !on.trackFillVisible() {
		t.Fatal("included default must show track fill")
	}
	// marks 标签区：box 高 = RootH + 标签区。
	if _, h := on.Size(); h <= on.r.RootH {
		t.Fatalf("marks box height = %v must exceed rootH %v", h, on.r.RootH)
	}
}

// tooltip：formatter 文案、formatter:null 关闭、lockOpen 常显。
func TestSlider_Tooltip(t *testing.T) {
	c := DefaultScopeCtx()
	in := BuildSlider(c, SliderProps{Width: 200, Min: 0, Max: 100, DefaultValue: 30,
		Tooltip: SliderTooltipProps{Formatter: func(v float64) string { return "30%" }, FormatterSet: true}})
	if !in.tooltipEnabled() {
		t.Fatal("tooltip must be enabled")
	}
	if got := SliderTooltipFormatter(in.props.Tooltip, 30); got != "30%" {
		t.Fatalf("formatter = %v", got)
	}
	// 默认数值文案。
	if got := SliderTooltipFormatter(SliderTooltipProps{}, 30); got != "30" {
		t.Fatalf("default formatter = %v want 30", got)
	}
	// formatter:null 关闭。
	off := BuildSlider(c, SliderProps{Width: 200, Tooltip: SliderTooltipProps{FormatterSet: true}})
	if off.tooltipEnabled() {
		t.Fatal("formatter:null must disable tooltip")
	}
	// lockOpen 常显（tipShouldShow 与 hover 无关）。
	lock := BuildSlider(c, SliderProps{Width: 200, Tooltip: SliderTooltipProps{Open: true, OpenSet: true}})
	if !lock.tipShouldShow() {
		t.Fatal("lockOpen must show tooltip")
	}
	plain := BuildSlider(c, SliderProps{Width: 200})
	if plain.tipShouldShow() {
		t.Fatal("idle tooltip must hide")
	}
}

// reverse：反向坐标轴（min 在右端；点击左端=最大值）。
func TestSlider_ReverseAxis(t *testing.T) {
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		DefaultValue: 30, Reverse: true, OnChange: func(float64) {}})
	// 左端 x=0 → axis=200（max 侧）→ 值 100。
	in.onTapAt(0, 6)
	if in.Value() != 100 {
		t.Fatalf("reverse left tap = %v want 100", in.Value())
	}
	// 右端 x=200 → axis=0（min 侧）→ 值 0。
	in.onTapAt(200, 6)
	if in.Value() != 0 {
		t.Fatalf("reverse right tap = %v want 0", in.Value())
	}
	// handle 中心轴坐标随 reverse 镜像（用全新实例，值仍为 30）。
	fresh := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		DefaultValue: 30, Reverse: true})
	off := fresh.r.SliderHandleX(30, 0, 100)
	// 轴坐标（从 min 端起）= off+H/2；点击该轴坐标应得回 30。
	if got := fresh.handleCenterAxis(0); got != off+fresh.r.HandleSize/2 {
		t.Fatalf("reverse handle axis = %v want %v", got, off+fresh.r.HandleSize/2)
	}
}

// draggableTrack：在段内按下拖动 → 两 handle 平移、跨度保持。
func TestSlider_DraggableTrack(t *testing.T) {
	var last []float64
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		Range: true, DefaultRangeValue: []float64{20, 50},
		RangeOpts:     RangeOptions{DraggableTrack: true},
		OnRangeChange: func(v []float64) { last = append([]float64{}, v...) }})
	xAt := func(v float64) float64 { return in.pxOf(in.r.SliderHandleX(v, 0, 100)) }
	in.onDragMove(xAt(35), 6) // 段内按下起拖（首帧 delta 0）
	in.onDragMove(xAt(50), 6) // 右移 15 → [35,65]
	got := in.RangeValues()
	if len(got) != 2 || got[0] != 35 || got[1] != 65 {
		t.Fatalf("draggable translate = %v want [35 65] (last=%v)", got, last)
	}
	in.onDragEnd()
	if len(last) == 0 || last[len(last)-1] != 65 {
		t.Fatalf("draggable onChange last = %v", last)
	}
}

// editable：双击空轨道加 handle、双击 handle 删；minCount/maxCount 限幅。
func TestSlider_Editable(t *testing.T) {
	var last []float64
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		Range: true, DefaultRangeValue: []float64{20, 80},
		RangeOpts:     RangeOptions{Editable: true, MinCount: 1, MaxCount: 5},
		OnRangeChange: func(v []float64) { last = append([]float64{}, v...) }})
	xAt := func(v float64) float64 { return in.pxOf(in.r.SliderHandleX(v, 0, 100)) }
	// 双击空轨道 → 加 50。
	in.onTapAt(xAt(50), 6)
	in.onTapAt(xAt(50), 6)
	if got := in.RangeValues(); len(got) != 3 || got[1] != 50 {
		t.Fatalf("editable add = %v want [20 50 80] (last=%v)", got, last)
	}
	// 双击 handle 50 → 删。
	in.onTapAt(xAt(50), 6)
	in.onTapAt(xAt(50), 6)
	if got := in.RangeValues(); len(got) != 2 {
		t.Fatalf("editable remove = %v want 2 handles", got)
	}
	// maxCount=2 时加被限。
	lim := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		Range: true, DefaultRangeValue: []float64{20, 80},
		RangeOpts: RangeOptions{Editable: true, MinCount: 1, MaxCount: 2}})
	lim.onTapAt(lim.pxOf(lim.r.SliderHandleX(50, 0, 100)), 6)
	lim.onTapAt(lim.pxOf(lim.r.SliderHandleX(50, 0, 100)), 6)
	if got := lim.RangeValues(); len(got) != 2 {
		t.Fatalf("maxCount=2 must block add, got %v", got)
	}
	// minCount=2 时删被限。
	minl := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Min: 0, Max: 100, Step: 1,
		Range: true, DefaultRangeValue: []float64{20, 80},
		RangeOpts: RangeOptions{Editable: true, MinCount: 2, MaxCount: 5}})
	minl.onTapAt(minl.pxOf(minl.r.SliderHandleX(20, 0, 100)), 6)
	minl.onTapAt(minl.pxOf(minl.r.SliderHandleX(20, 0, 100)), 6)
	if got := minl.RangeValues(); len(got) != 2 {
		t.Fatalf("minCount=2 must block remove, got %v", got)
	}
	// editable 与 draggableTrack 互斥（官方）。
	if (SliderProps{Range: true, RangeOpts: RangeOptions{Editable: true, DraggableTrack: true}}).EditableEnabled() {
		t.Fatal("editable+draggableTrack must be disabled")
	}
}

// hover handle 放大过渡：目标翻转后进度推进并吸附；disabled/reduced-motion 冻结。
func TestSlider_HoverTransition(t *testing.T) {
	in := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, DefaultValue: 30})
	if !in.hoverSettled() {
		t.Fatal("idle must be settled at progress 0")
	}
	in.setHoverTarget(true)
	for i := 0; i < 60; i++ {
		in.advanceHover(0.05)
	}
	if in.hoverProgress < 1 {
		t.Fatalf("hover progress = %v want 1", in.hoverProgress)
	}
	if !in.hoverSettled() {
		t.Fatal("hover must settle at progress 1")
	}
	in.setHoverTarget(false)
	for i := 0; i < 60; i++ {
		in.advanceHover(0.05)
	}
	if in.hoverProgress > 0 {
		t.Fatalf("hover-out progress = %v want 0", in.hoverProgress)
	}
	// disabled 不放大。
	d := BuildSlider(DefaultScopeCtx(), SliderProps{Width: 200, Disabled: true})
	d.setHoverTarget(true)
	if d.hoverTarget {
		t.Fatal("disabled must not enlarge handle")
	}
	// reduced-motion 直接吸附（不逐步推进）。
	r := BuildSlider(DefaultScopeCtx().WithMotion(ScopeMotionConfig{Enabled: true, ReducedMotion: true}),
		SliderProps{Width: 200, DefaultValue: 30})
	r.setHoverTarget(true)
	if r.advanceHover(0.05) {
		t.Fatal("reduced-motion must snap, not animate")
	}
	if r.hoverProgress != 1 {
		t.Fatalf("reduced-motion progress = %v want 1", r.hoverProgress)
	}
}

// tooltip.autoAdjustOverflow：官方默认 true；显式 false 关闭翻转/平移。
func TestSliderTooltipAutoAdjust(t *testing.T) {
	if !SliderTooltipAutoAdjust(SliderTooltipProps{}) {
		t.Fatal("default autoAdjustOverflow = false want true")
	}
	if SliderTooltipAutoAdjust(SliderTooltipProps{AutoAdjustOverflow: false, AutoAdjustOverflowSet: true}) {
		t.Fatal("explicit autoAdjustOverflow=false ignored")
	}
}
