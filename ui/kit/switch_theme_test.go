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

// 官方 prepareComponentToken 默认档（fontSize14×lineHeight=22 / controlHeight
// 32/2=16 / padding=2 固定）。
func TestResolveSwitch_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSwitch(seed, DefaultSwitchProps())
	if r.TrackHeight != seed.FontSize*seed.LineHeight || r.TrackHeight != 22 {
		t.Fatalf("trackHeight = %v want fontSize*lineHeight=22", r.TrackHeight)
	}
	if r.TrackHeightSM != seed.ControlHeight/2 || r.TrackHeightSM != 16 {
		t.Fatalf("trackHeightSM = %v want controlHeight/2=16", r.TrackHeightSM)
	}
	if r.TrackPadding != 2 {
		t.Fatalf("trackPadding = %v want 2 (官方固定值)", r.TrackPadding)
	}
	if r.HandleSize != 18 || r.HandleSizeSM != 12 {
		t.Fatalf("handleSize = %v/%v want 18/12", r.HandleSize, r.HandleSizeSM)
	}
	if r.TrackMinWidth != 44 || r.TrackMinWidthSM != 28 {
		t.Fatalf("trackMinWidth = %v/%v want 44/28", r.TrackMinWidth, r.TrackMinWidthSM)
	}
	if r.InnerMinMargin != 9 || r.InnerMaxMargin != 24 {
		t.Fatalf("innerMargins = %v/%v want 9/24", r.InnerMinMargin, r.InnerMaxMargin)
	}
	if r.InnerMinMarginSM != 6 || r.InnerMaxMarginSM != 18 {
		t.Fatalf("innerMarginsSM = %v/%v want 6/18", r.InnerMinMarginSM, r.InnerMaxMarginSM)
	}
	// 活动档默认 = 中档几何。
	if r.Height != 22 || r.MinWidth != 44 || r.Handle != 18 || r.Small {
		t.Fatalf("active geometry = %v/%v/%v small=%v", r.Height, r.MinWidth, r.Handle, r.Small)
	}
}

func TestResolveSwitch_Faces(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSwitch(seed, SwitchProps{})
	if r.TrackBg != seed.ColorTextQuaternary || r.TrackBgHover != seed.ColorTextTertiary {
		t.Fatalf("unchecked face mismatch")
	}
	if r.TrackBgChecked != seed.ColorPrimary || r.TrackBgCheckedHover != seed.ColorPrimaryHover {
		t.Fatalf("checked face mismatch")
	}
	if r.TextColor != seed.ColorTextLightSolid || r.TextFontSize != seed.FontSizeSM {
		t.Fatalf("text face mismatch")
	}
	if r.HandleBg != seed.ColorWhite {
		t.Fatalf("handleBg mismatch")
	}
	// handleShadow 0 2px 4px rgba(0,35,11,0.2)。
	want := theme.Color{R: 0, G: 0x23 / 255.0, B: 0x0b / 255.0, A: 0.2}
	if r.HandleShadow != want {
		t.Fatalf("handleShadow = %v want %v", r.HandleShadow, want)
	}
	// loading 图标：medium=根字号继承（官方 .anticon 无覆盖，DOM 读数 14px）；
	// 色 rgba(0,0,0,opacityLoading)，checked 转 colorPrimary。
	if r.LoadingIconSize != seed.FontSize {
		t.Fatalf("loadingIconSize = %v want root fontSize", r.LoadingIconSize)
	}
	if r.LoadingIconColor.A != seed.OpacityLoading {
		t.Fatalf("loadingIconColor alpha = %v want opacityLoading", r.LoadingIconColor.A)
	}
	if r.LoadingIconColorChecked != seed.ColorPrimary {
		t.Fatalf("loadingIconColorChecked mismatch")
	}
	if r.DisabledOpacity != seed.OpacityLoading {
		t.Fatalf("disabledOpacity mismatch")
	}
}

func TestResolveSwitch_SmallFace(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSwitch(seed, SwitchProps{Size: SwitchSizeSmall})
	if !r.Small || r.Height != 16 || r.MinWidth != 28 || r.Handle != 12 {
		t.Fatalf("small face = %v/%v/%v", r.Height, r.MinWidth, r.Handle)
	}
	if r.MinMargin != 6 || r.MaxMargin != 18 {
		t.Fatalf("small margins = %v/%v want 6/18", r.MinMargin, r.MaxMargin)
	}
	if r.LoadingIconSize != seed.FontSizeIcon*0.75 {
		t.Fatalf("small loadingIconSize = %v want fontSizeIcon*0.75", r.LoadingIconSize)
	}
	// legacy 'default' 别名同 medium（官方 v7 收敛前过渡）。
	rd := ResolveSwitch(seed, SwitchProps{Size: "default"})
	if rd.Small {
		t.Fatalf("legacy default size should map to medium face")
	}
}

func TestResolveSwitch_StateColor(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveSwitch(seed, SwitchProps{})
	// 未选四态：quaternary / hover tertiary。
	if got := r.switchTrackColor(false, false, false, false); got != seed.ColorTextQuaternary {
		t.Fatalf("unchecked rest = %v", got)
	}
	if got := r.switchTrackColor(false, true, false, false); got != seed.ColorTextTertiary {
		t.Fatalf("unchecked hover = %v", got)
	}
	// 已选：primary / hover primaryHover；muted 无 hover 面。
	if got := r.switchTrackColor(true, false, false, false); got != seed.ColorPrimary {
		t.Fatalf("checked rest = %v", got)
	}
	if got := r.switchTrackColor(true, true, false, false); got != seed.ColorPrimaryHover {
		t.Fatalf("checked hover = %v", got)
	}
	if got := r.switchTrackColor(true, true, false, true); got != seed.ColorPrimary {
		t.Fatalf("checked loading hover should stay primary (mergedDisabled)")
	}
	// alpha：disabled/loading 0.65，enabled 1。
	if a := r.switchAlpha(false, false); a != 1 {
		t.Fatalf("enabled alpha = %v", a)
	}
	if a := r.switchAlpha(false, true); a != seed.OpacityLoading {
		t.Fatalf("loading alpha = %v", a)
	}
}

func TestResolveSwitch_Styles(t *testing.T) {
	seed := theme.DefaultTokens()
	bg := theme.Hex("#123456")
	r := ResolveSwitch(seed, SwitchProps{Styles: SwitchStyles{TrackBg: &bg}})
	if r.TrackBg != bg {
		t.Fatalf("styles.trackBg override broken")
	}
}

// 官方 changeHandler 语义：非受控翻转+双回调；受控只回调不落库；loading 抑制。
func TestSwitchInstance_ToggleSemantics(t *testing.T) {
	c := DefaultScopeCtx()
	// 非受控：defaultChecked=false → 点击翻转 true，onChange/onClick 各一次。
	var onChange, onClick []bool
	in := BuildSwitch(c, SwitchProps{OnChange: func(v bool) { onChange = append(onChange, v) },
		OnClick: func(v bool) { onClick = append(onClick, v) }})
	in.toggle()
	if !in.Checked() || len(onChange) != 1 || onChange[0] != true || len(onClick) != 1 {
		t.Fatalf("uncontrolled toggle = %v %v %v", in.Checked(), onChange, onClick)
	}
	in.toggle()
	if in.Checked() || len(onChange) != 2 {
		t.Fatalf("second toggle should flip back")
	}
	// 受控：CheckedSet 只回调不落库。
	in2 := BuildSwitch(c, SwitchProps{Checked: false, CheckedSet: true,
		OnChange: func(v bool) { onChange = append(onChange, v) }})
	in2.toggle()
	if in2.Checked() || onChange[len(onChange)-1] != true {
		t.Fatalf("controlled toggle must not flip props value")
	}
	// loading：抑制切换（官方 mergedDisabled）。
	in3 := BuildSwitch(c, SwitchProps{Loading: true, OnChange: func(v bool) { onChange = append(onChange, v) }})
	in3.toggle()
	if in3.Checked() || len(onChange) != len(onChange) {
		t.Fatalf("loading toggle must be suppressed")
	}
}

// 键盘语义：Space/Enter 切换（官方 button）；loading/disabled 吞键不切换。
func TestSwitch_KeyboardToggle(t *testing.T) {
	var got []bool
	in := BuildSwitch(DefaultScopeCtx(), SwitchProps{OnChange: func(v bool) { got = append(got, v) }})
	if !in.keyDown(focus.KeyEvent{KeyCode: focus.KeySpace, Pressed: true}) || !in.Checked() || len(got) != 1 {
		t.Fatalf("space toggle = %v %v", in.Checked(), got)
	}
	if !in.keyDown(focus.KeyEvent{KeyCode: focus.KeyEnter, Pressed: true}) || in.Checked() || len(got) != 2 {
		t.Fatalf("enter toggle = %v %v", in.Checked(), got)
	}
	load := BuildSwitch(DefaultScopeCtx(), SwitchProps{Loading: true, OnChange: func(v bool) { got = append(got, v) }})
	if !load.keyDown(focus.KeyEvent{KeyCode: focus.KeySpace, Pressed: true}) || load.Checked() || len(got) != 2 {
		t.Fatalf("loading must swallow key, checked=%v", load.Checked())
	}
}

// 组合 face 宽度：icon+文字 = icon edge + gap 4 + 文本（官方 Flex gap={4}）。
func TestSwitchIconContentWidth(t *testing.T) {
	seed := theme.DefaultTokens()
	base := MeasureSwitchTrackWidth(seed, nil, SwitchProps{CheckedChildren: "Happy"})
	withIcon := MeasureSwitchTrackWidth(seed, nil, SwitchProps{CheckedChildren: "Happy", CheckedIcon: "smile"})
	r := ResolveSwitch(seed, SwitchProps{})
	if diff := withIcon - base; diff != r.TextFontSize+switchIconGap {
		t.Fatalf("icon width delta = %v want %v", diff, r.TextFontSize+switchIconGap)
	}
	only := MeasureSwitchTrackWidth(seed, nil, SwitchProps{CheckedIcon: "check"})
	if only < r.MinWidth {
		t.Fatalf("icon-only width = %v < minWidth", only)
	}
}

// RTL：inline 镜像（把手 insetInlineStart 语义由 mirrorX 承担）。
func TestSwitch_RTLMirror(t *testing.T) {
	c := DefaultScopeCtx().WithDir(ScopeDirRTL)
	in := BuildSwitch(c, SwitchProps{})
	if got := in.mirrorX(100, 10, 20); got != 70 {
		t.Fatalf("rtl mirror = %v want 70", got)
	}
	ltr := BuildSwitch(DefaultScopeCtx(), SwitchProps{})
	if got := ltr.mirrorX(100, 10, 20); got != 10 {
		t.Fatalf("ltr mirror = %v want 10", got)
	}
}

// TestSwitchPressShift pins the official :active inner micro-shift values.
func TestSwitchPressShift(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultSwitchProps()
	if got := ResolveSwitch(seed, p).PressShift; got != 4 {
		t.Fatalf("medium press shift = %v want trackPadding*2=4", got)
	}
	p.Size = SwitchSizeSmall
	if got := ResolveSwitch(seed, p).PressShift; got != seed.MarginXXS/2 {
		t.Fatalf("small press shift = %v want marginXXS/2=%v", got, seed.MarginXXS/2)
	}
}
