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

// 官方 genCheckboxStyle 默认档：size=controlInteractiveSize=controlHeight/2，
// 半选方块=fontSizeLG/2，文案两侧 paddingXS，组列距 marginXS。
func TestResolveCheckbox_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveCheckbox(seed, DefaultCheckboxProps())
	if r.Size != seed.ControlInteractiveSize || r.Size != 16 {
		t.Fatalf("size = %v want controlInteractiveSize=16", r.Size)
	}
	if r.Radius != seed.RadiusSM {
		t.Fatalf("radius = %v want borderRadiusSM", r.Radius)
	}
	if r.IndeterminateSize != seed.FontSizeLG/2 {
		t.Fatalf("indeterminateSize = %v want fontSizeLG/2", r.IndeterminateSize)
	}
	if r.LabelPad != seed.PaddingXS || r.GroupGap != seed.MarginXS {
		t.Fatalf("pads = %v/%v want paddingXS/marginXS", r.LabelPad, r.GroupGap)
	}
	if r.BoxBg != seed.ColorBgContainer || r.BoxBorder != seed.ColorBorder {
		t.Fatalf("rest face mismatch")
	}
	if r.BoxBgChecked != seed.ColorPrimary || r.BoxBgCheckedHover != seed.ColorPrimaryHover {
		t.Fatalf("checked face mismatch")
	}
	if r.CheckColor != seed.ColorWhite || r.CheckDisabledCol != seed.ColorTextDisabled {
		t.Fatalf("check face mismatch")
	}
	if r.LabelColor != seed.ColorText || r.LabelColorDisabled != seed.ColorTextDisabled {
		t.Fatalf("label face mismatch")
	}
}

func TestResolveCheckbox_Overrides(t *testing.T) {
	seed := theme.DefaultTokens()
	bg := theme.Hex("#123456")
	border := theme.Hex("#234567")
	label := theme.Hex("#345678")
	r := ResolveCheckbox(seed, CheckboxProps{Styles: CheckboxStyles{
		BoxBg: &bg, BoxBorderColor: &border, LabelColor: &label,
	}})
	if r.BoxBg != bg || r.BoxBorder != border || r.LabelColor != label {
		t.Fatalf("styles overrides broken")
	}
}

// 官方 toggleOption/受控语义：非受控翻转+回调；受控只回调；Group 值列表增删。
func TestCheckboxInstance_ToggleSemantics(t *testing.T) {
	c := DefaultScopeCtx()
	var got []bool
	in := BuildCheckbox(c, CheckboxProps{OnChange: func(v bool) { got = append(got, v) }})
	in.toggle()
	if !in.Checked() || len(got) != 1 || got[0] != true {
		t.Fatalf("uncontrolled toggle = %v %v", in.Checked(), got)
	}
	in.toggle()
	if in.Checked() || len(got) != 2 {
		t.Fatalf("second toggle should flip back")
	}
	// 受控只回调不落库。
	in2 := BuildCheckbox(c, CheckboxProps{Checked: false, CheckedSet: true,
		OnChange: func(v bool) { got = append(got, v) }})
	in2.toggle()
	if in2.Checked() || got[len(got)-1] != true {
		t.Fatalf("controlled toggle must not flip props value")
	}
}

func TestCheckboxGroup_ToggleOption(t *testing.T) {
	// 直接走状态机语义（Build 侧 widgets 由窗车道验证）。
	st := &checkboxGroupState{props: CheckboxGroupProps{
		Options:              []CheckboxOption{{Label: "Apple", Value: "Apple"}, {Label: "Pear", Value: "Pear"}},
		DefaultCheckedValues: []string{"Apple"},
	}}
	st.values = append([]string{}, st.props.DefaultCheckedValues...)
	var last []string
	st.props.OnChange = func(v []string) { last = v }
	st.toggleOption("Pear", true)
	if len(st.groupValues()) != 2 || last[1] != "Pear" {
		t.Fatalf("toggleOption add = %v %v", st.groupValues(), last)
	}
	st.toggleOption("Apple", false)
	if len(st.groupValues()) != 1 || st.groupValues()[0] != "Pear" {
		t.Fatalf("toggleOption remove = %v", st.groupValues())
	}
	// 受控组：Value 真值不落库（只回调最新列表）。
	st2 := &checkboxGroupState{props: CheckboxGroupProps{
		Options:  []CheckboxOption{{Value: "A"}, {Value: "B"}},
		Value:    []string{"A"},
		ValueSet: true,
	}}
	var last2 []string
	st2.props.OnChange = func(v []string) { last2 = v }
	st2.toggleOption("B", true)
	if len(st2.groupValues()) != 1 || last2[0] != "A" || last2[1] != "B" {
		t.Fatalf("controlled group = %v %v", st2.groupValues(), last2)
	}
}

// 勾笔几何：短臂+长臂比例锚定官方 ::after（w=5/14s h=8/14s）。
func TestCheckboxCheckMarkSegs(t *testing.T) {
	segs := CheckMarkSegs(16)
	if segs[0] != 4.6 || segs[1] != 8.4 || segs[2] != 12.4 || segs[3] != 5.6 {
		t.Fatalf("segs = %v", segs)
	}
	segs24 := CheckMarkSegs(24)
	if segs24[0] < 4.6*1.5-1e-9 || segs24[0] > 4.6*1.5+1e-9 {
		t.Fatalf("scaled segs = %v", segs24)
	}
}
