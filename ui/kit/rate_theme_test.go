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

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/theme"
)

// 官方 prepareComponentToken：starSize=controlHeight×0.625=20 三档、
// starColor=yellow6、starBg=colorFillContent。
func TestResolveRate_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveRate(seed, DefaultRateProps())
	if r.StarSize != seed.ControlHeight*0.625 || r.StarSize != 20 {
		t.Fatalf("starSize = %v want controlHeight*0.625=20", r.StarSize)
	}
	if r.Count != 5 {
		t.Fatalf("count = %v want 5", r.Count)
	}
	// starColor=yellow6=pal[5]（preset yellow ladder）。
	base := theme.Hex(theme.PresetBaseColors["yellow"])
	pal := theme.GeneratePalette(base, false)
	if r.StarColor != pal[5] {
		t.Fatalf("starColor mismatch")
	}
	if r.StarBg != seed.ColorFillContent {
		t.Fatalf("starBg mismatch")
	}
	if r.Gap != seed.MarginXS {
		t.Fatalf("gap = %v want marginXS", r.Gap)
	}
	if r.Width != 5*20+4*8 || r.Height != 20 {
		t.Fatalf("row size = %v/%v", r.Width, r.Height)
	}
	// 三档：small 15 / large 25。
	rs := ResolveRate(seed, RateProps{Size: RateSizeSmall})
	if rs.StarSize != seed.ControlHeightSM*0.625 || rs.StarSize != 15 {
		t.Fatalf("small starSize = %v", rs.StarSize)
	}
	rl := ResolveRate(seed, RateProps{Size: RateSizeLarge})
	if rl.StarSize != seed.ControlHeightLG*0.625 || rl.StarSize != 25 {
		t.Fatalf("large starSize = %v", rl.StarSize)
	}
}

// 半区命中：AllowHalf 左半 0.5 步进/整星 +1；非 half 恒整星。
func TestRateStarStep(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveRate(seed, DefaultRateProps())
	if got := r.RateStarStep(0, false); got != 1 {
		t.Fatalf("first star full = %v", got)
	}
	if got := r.RateStarStep(19, false); got != 1 {
		t.Fatalf("first star edge = %v", got)
	}
	if got := r.RateStarStep(28, false); got != 2 {
		t.Fatalf("second star = %v", got)
	}
	if got := r.RateStarStep(999, false); got != 5 {
		t.Fatalf("beyond count clamps = %v", got)
	}
	rh := ResolveRate(seed, RateProps{AllowHalf: true})
	if got := rh.RateStarStep(2, true); got != 0.5 {
		t.Fatalf("left half = %v", got)
	}
	if got := rh.RateStarStep(12, true); got != 1 {
		t.Fatalf("right half = %v", got)
	}
	if got := rh.RateStarStep(28+2, true); got != 1.5 {
		t.Fatalf("second star left half = %v", got)
	}
}

// 官方语义：未选中重复点击同值清零（allowClear 默认 true）；allowClear=false
// 不清零；受控不落库。
func TestRateInstance_ToggleSemantics(t *testing.T) {
	c := DefaultScopeCtx()
	var got []float64
	in := BuildRate(c, RateProps{DefaultValue: 3, OnChange: func(v float64) { got = append(got, v) }})
	// 模拟第 3 星整星命中（x=2*(20+8)+10=66）。
	in.region.ObserveTapAt(66, 10)
	in.toggle()
	if in.Value() != 0 {
		t.Fatalf("re-click same star should clear = %v", in.Value())
	}
	if len(got) != 1 || got[0] != 0 {
		t.Fatalf("clear callback = %v", got)
	}
	in.region.ObserveTapAt(66, 10)
	in.toggle()
	if in.Value() != 3 {
		t.Fatalf("re-click after clear = %v", in.Value())
	}
	// allowClear=false：同值不清零。
	in2 := BuildRate(c, RateProps{DefaultValue: 3, AllowClear: false, AllowClearSet: true,
		OnChange: func(v float64) { got = append(got, v) }})
	in2.region.ObserveTapAt(66, 10)
	in2.toggle()
	if in2.Value() != 3 || got[len(got)-1] != 3 {
		t.Fatalf("allowClear=false must keep value")
	}
	// 受控：只回调不落库。
	in3 := BuildRate(c, RateProps{Value: 0, ValueSet: true, OnChange: func(v float64) { got = append(got, v) }})
	in3.region.ObserveTapAt(66, 10)
	in3.toggle()
	if in3.Value() != 0 || got[len(got)-1] != 3 {
		t.Fatalf("controlled rate must not flip props value")
	}
}

// 分层活态：value=2.5 → 前 2 星 full、第 3 星 half（bg 层亮）。
func TestRateInstance_HalfFace(t *testing.T) {
	c := DefaultScopeCtx()
	in := BuildRate(c, RateProps{AllowHalf: true, DefaultValue: 2.5})
	in.syncFaces()
	if in.stars[0].bg.Opacity != 0 || in.stars[0].active.Opacity != 1 {
		t.Fatalf("star0 should be full")
	}
	if in.stars[2].bg.Opacity != 1 || in.stars[2].active.Opacity != 0 {
		t.Fatalf("star2 bg should be visible under half")
	}
	if in.stars[2].halfAct == nil || in.stars[2].halfAct.Opacity != 1 {
		t.Fatalf("star2 half clip should be visible")
	}
	if in.stars[4].bg.Opacity != 1 || in.stars[4].halfAct.Opacity != 0 {
		t.Fatalf("star4 should be empty")
	}
}

// 键盘：方向键 ±step（allowHalf 0.5）、Home/End 端点；RTL 命中镜像。
func TestRateKeyboard(t *testing.T) {
	var changes []float64
	in := BuildRate(DefaultScopeCtx(), RateProps{Count: 5, DefaultValue: 2,
		OnChange: func(v float64) { changes = append(changes, v) }})
	if !in.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}) || in.Value() != 3 {
		t.Fatalf("right = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF51, Pressed: true})
	if in.Value() != 2 {
		t.Fatalf("left = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF57, Pressed: true})
	if in.Value() != 5 {
		t.Fatalf("end = %v", in.Value())
	}
	in.keyDown(focus.KeyEvent{KeyCode: 0xFF50, Pressed: true})
	if in.Value() != 0 {
		t.Fatalf("home = %v", in.Value())
	}
	h := BuildRate(DefaultScopeCtx(), RateProps{Count: 5, DefaultValue: 2, AllowHalf: true})
	h.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true})
	if h.Value() != 2.5 {
		t.Fatalf("half step = %v want 2.5", h.Value())
	}
	// RTL 判定（命中镜像由 toggle 消费）。
	r := BuildRate(DefaultScopeCtx().WithDir(ScopeDirRTL), RateProps{Count: 5})
	if !r.rtl() {
		t.Fatal("rtl must be true")
	}
}

// TestRateHoverPreviewAndScale pins hover preview fill, onHoverChange and
// the 1.1 star scale transition.
func TestRateHoverPreviewAndScale(t *testing.T) {
	var hover []float64
	p := DefaultRateProps()
	p.OnHoverChange = func(v float64) { hover = append(hover, v) }
	in := BuildRate(DefaultScopeCtx(), p)
	pitch := in.r.StarSize + in.r.Gap
	x := pitch*3 + in.r.StarSize/2
	in.onHoverPoint(x, in.r.Height/2)
	if in.hoverVal != 4 {
		t.Fatalf("hoverVal = %v, want 4", in.hoverVal)
	}
	if in.stars[3].scaleTarget != 1.1 || in.stars[0].scaleTarget != 1 {
		t.Fatalf("scale targets = %v/%v", in.stars[3].scaleTarget, in.stars[0].scaleTarget)
	}
	// preview fill: first four stars full, fifth empty.
	for i := 0; i < 4; i++ {
		if got := in.stars[i].active.OpacityParams(); got != 1 {
			t.Fatalf("star %d active opacity = %v, want 1", i, got)
		}
	}
	if got := in.stars[4].bg.OpacityParams(); got != 1 {
		t.Fatalf("star 4 bg opacity = %v, want 1", got)
	}
	if !in.motionRunning() {
		t.Fatal("scale transition must run")
	}
	in.advanceMotion(0.3)
	if in.motionRunning() {
		t.Fatal("scale transition must settle")
	}
	if got := in.stars[3].scale.SX; math.Abs(got-1.1) > 1e-9 {
		t.Fatalf("hovered scale = %v, want 1.1", got)
	}
	in.clearHover()
	if in.hoverVal != 0 || in.displayValue() != in.Value() {
		t.Fatalf("hover must clear: %v/%v", in.hoverVal, in.displayValue())
	}
	if len(hover) < 2 || hover[0] != 4 || hover[len(hover)-1] != 0 {
		t.Fatalf("onHoverChange = %v", hover)
	}
}

func TestRateFocusAndKeyDown(t *testing.T) {
	var focusN, blurN int
	n := focus.NewFocusNode("")
	bindRateFocus(n, RateProps{OnFocus: func() { focusN++ }, OnBlur: func() { blurN++ }})
	n.OnFocusChange(true)
	n.OnFocusChange(false)
	if focusN != 1 || blurN != 1 {
		t.Fatalf("focus/blur = %d/%d", focusN, blurN)
	}
	var got RateKeyEvent
	in := BuildRate(DefaultScopeCtx(), RateProps{OnKeyDown: func(e RateKeyEvent) { got = e }})
	if !in.keyDown(focus.KeyEvent{KeyCode: 0xFF53, Pressed: true}) {
		t.Fatalf("right key not handled")
	}
	if got.KeyCode != 0xFF53 {
		t.Fatalf("key callback = %+v", got)
	}
}
