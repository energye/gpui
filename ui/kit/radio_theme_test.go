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

	"github.com/energye/gpui/ui/theme"
)

// 官方 prepareComponentToken 默认档：radioSize=fontSizeLG=16、
// dotSize=radioSize-(4+lineWidth)×2=6（非 wireframe）。
func TestResolveRadio_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveRadio(seed, DefaultRadioProps())
	if r.RadioSize != seed.FontSizeLG || r.RadioSize != 16 {
		t.Fatalf("radioSize = %v want fontSizeLG=16", r.RadioSize)
	}
	if r.DotSize != 16-(4+seed.LineWidth)*2 || r.DotSize != 6 {
		t.Fatalf("dotSize = %v want radioSize-(4+lineWidth)*2=6", r.DotSize)
	}
	// 非 wireframe：radioColor=colorWhite / radioBgColor=colorPrimary。
	if r.DotColor != seed.ColorWhite {
		t.Fatalf("radioColor mismatch")
	}
	if r.BoxBgChecked != seed.ColorPrimary || r.BoxBorderChecked != seed.ColorPrimary {
		t.Fatalf("radioBgColor face mismatch")
	}
	// 盒面：container/colorBorder；失效面。
	if r.BoxBg != seed.ColorBgContainer || r.BoxBorder != seed.ColorBorder {
		t.Fatalf("rest face mismatch")
	}
	if r.BoxBgDisabled != seed.ColorBgContainerDisabled || r.DotColorDisabled != seed.ColorTextDisabled {
		t.Fatalf("disabled face mismatch")
	}
	if r.LabelPad != seed.PaddingXS || r.WrapperMarginEnd != seed.MarginXS {
		t.Fatalf("pads = %v/%v want paddingXS/marginXS", r.LabelPad, r.WrapperMarginEnd)
	}
}

func TestResolveRadioButtonFace(t *testing.T) {
	seed := theme.DefaultTokens()
	// 中档 outline。
	r := ResolveRadioButtonFace(seed, RadioGroupProps{}, RadioProps{Button: true, BtnFirst: true, BtnLast: true})
	if r.BtnHeight != seed.ControlHeight || r.BtnHeight != 32 {
		t.Fatalf("btnHeight = %v want controlHeight=32", r.BtnHeight)
	}
	if r.BtnPadInline != seed.PaddingContentHorizontal-seed.LineWidth {
		t.Fatalf("btnPadInline = %v want padding-lineWidth", r.BtnPadInline)
	}
	if r.BtnRadius != seed.Radius {
		t.Fatalf("btnRadius = %v want borderRadius", r.BtnRadius)
	}
	// outline checked：bg container + 字 primary。
	if r.BtnCheckedBg != seed.ColorBgContainer || r.BtnCheckedColor != seed.ColorPrimary {
		t.Fatalf("outline checked face mismatch")
	}
	// solid checked：bg primary + 字 white。
	rs := ResolveRadioButtonFace(seed, RadioGroupProps{ButtonStyle: RadioStyleSolid}, RadioProps{Button: true})
	if !rs.Solid || rs.BtnSolidCheckedBg != seed.ColorPrimary || rs.BtnSolidCheckedColor != seed.ColorTextLightSolid {
		t.Fatalf("solid checked face mismatch")
	}
	// 失效面：containerDisabled/textDisabled；checked-disabled=colorFill 底。
	if r.BtnDisabledBg != seed.ColorBgContainerDisabled || r.BtnCheckedDisabledBg != seed.ControlItemBgActiveDisabled {
		t.Fatalf("disabled button faces mismatch")
	}
	// large 档：controlHeightLG/fontSizeLG/radiusLG。
	rl := ResolveRadioButtonFace(seed, RadioGroupProps{Size: RadioSizeLarge}, RadioProps{Button: true, BtnFirst: true, BtnLast: true})
	if rl.BtnHeight != seed.ControlHeightLG || rl.BtnTextFontSize != seed.FontSizeLG || rl.BtnRadius != seed.RadiusLG {
		t.Fatalf("large face = %v/%v/%v", rl.BtnHeight, rl.BtnTextFontSize, rl.BtnRadius)
	}
	// small 档：controlHeightSM + paddingXS-lineWidth 内距。
	rsm := ResolveRadioButtonFace(seed, RadioGroupProps{Size: RadioSizeSmall}, RadioProps{Button: true, BtnFirst: true, BtnLast: true})
	if rsm.BtnHeight != seed.ControlHeightSM || rsm.BtnPadInline != seed.PaddingXS-seed.LineWidth {
		t.Fatalf("small face = %v/%v", rsm.BtnHeight, rsm.BtnPadInline)
	}
}

// 单选语义：已选中重复点击不回调；未选中恒真回调；受控不落库。
func TestRadioInstance_ToggleSemantics(t *testing.T) {
	c := DefaultScopeCtx()
	var got []bool
	in := BuildRadio(c, RadioProps{OnChange: func(v bool) { got = append(got, v) }}, RadioGroupProps{})
	in.toggle()
	if !in.Checked() || len(got) != 1 {
		t.Fatalf("first select = %v %v", in.Checked(), got)
	}
	in.toggle() // 已选中：不重复回调（rc 单选语义）
	if len(got) != 1 {
		t.Fatalf("re-select must not fire callback")
	}
	// 受控只回调不落库。
	in2 := BuildRadio(c, RadioProps{Checked: false, CheckedSet: true,
		OnChange: func(v bool) { got = append(got, v) }}, RadioGroupProps{})
	in2.toggle()
	if in2.Checked() || got[len(got)-1] != true {
		t.Fatalf("controlled select must not flip props value")
	}
}

// 组单选语义：selectOption 换值+回调；受控不落库。
func TestRadioGroup_SelectOption(t *testing.T) {
	st := &radioGroupState{props: RadioGroupProps{
		Options:      []RadioOption{{Value: "a"}, {Value: "b"}},
		DefaultValue: "a",
	}}
	st.value = st.props.DefaultValue
	var last string
	st.props.OnChange = func(v string) { last = v }
	st.selectOption("b")
	if st.groupValue() != "b" || last != "b" {
		t.Fatalf("selectOption = %v %v", st.groupValue(), last)
	}
	// 受控组不落库。
	st2 := &radioGroupState{props: RadioGroupProps{Options: []RadioOption{{Value: "a"}},
		Value: "a", ValueSet: true}}
	var last2 string
	st2.props.OnChange = func(v string) { last2 = v }
	st2.selectOption("b")
	if st2.groupValue() != "a" || last2 != "b" {
		t.Fatalf("controlled group = %v %v", st2.groupValue(), last2)
	}
}

// 按钮位次圆角：首项圆左角/末项圆右角/中项方角。
func TestRadioButtonPositionRadii(t *testing.T) {
	seed := theme.DefaultTokens()
	first := ResolveRadioButtonFace(seed, RadioGroupProps{}, RadioProps{Button: true, BtnFirst: true})
	mid := ResolveRadioButtonFace(seed, RadioGroupProps{}, RadioProps{Button: true})
	last := ResolveRadioButtonFace(seed, RadioGroupProps{}, RadioProps{Button: true, BtnLast: true})
	if first.BtnRadius != seed.Radius || mid.BtnRadius != 0 || last.BtnRadius != seed.Radius {
		t.Fatalf("position radii = %v/%v/%v", first.BtnRadius, mid.BtnRadius, last.BtnRadius)
	}
}
