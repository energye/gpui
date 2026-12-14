//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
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

func TestRadioWireframeToken(t *testing.T) {
	seed := theme.DefaultTokens()
	seed.Wireframe = true
	r := ResolveRadio(seed, DefaultRadioProps())
	if r.DotSize != r.RadioSize-8 {
		t.Fatalf("wireframe dot = %v want %v", r.DotSize, r.RadioSize-8)
	}
	if colorString(r.DotColor) != colorString(seed.ColorPrimary) || colorString(r.BoxBgChecked) != colorString(seed.ColorBgContainer) {
		t.Fatalf("wireframe colors = %s/%s", colorString(r.DotColor), colorString(r.BoxBgChecked))
	}
}

func TestRadioGroupFocusCallbacksAndController(t *testing.T) {
	var gotFocus, gotBlur int
	ctl := &RadioGroupController{}
	s := &radioGroupState{props: RadioGroupProps{
		Name: "plan", Controller: ctl, Options: []RadioOption{{Value: "a"}, {Value: "b"}},
		OnFocus: func() { gotFocus++ }, OnBlur: func() { gotBlur++ },
	}}
	ctl.state = s
	n := focus.NewFocusNode("")
	s.bindNode("a", n)
	if n.DebugLabel != "plan.a" {
		t.Fatalf("focus debug label = %q", n.DebugLabel)
	}
	n.OnFocusChange(true)
	n.OnFocusChange(false)
	if gotFocus != 1 || gotBlur != 1 {
		t.Fatalf("focus/blur callbacks = %d/%d", gotFocus, gotBlur)
	}
	if ctl.Name() != "plan" {
		t.Fatalf("controller name = %q", ctl.Name())
	}
}
