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
		OnChange: func(v float64) { changes = append(changes, v) },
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
