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

	"github.com/energye/gpui/ui/kit/internal/scope"
)

// findStateInElement walks the mounted element tree and returns the first
// State matching match (tests only; the tree is package-private).
func findStateInElement(e elementInternal, match func(State) bool) State {
	if e == nil {
		return nil
	}
	switch x := e.(type) {
	case *statefulElement:
		if match(x.state) {
			return x.state
		}
		return findStateInElement(x.child, match)
	case *statelessElement:
		return findStateInElement(x.child, match)
	case *singleChildElement:
		return findStateInElement(x.child, match)
	case *multiChildElement:
		for _, c := range x.children {
			if s := findStateInElement(c, match); s != nil {
				return s
			}
		}
	}
	return nil
}

func buildUnderDisabledCtx(t *testing.T, w Widget) *elementTree {
	t.Helper()
	off := true
	tree := newElementTree(scope.DefaultCtx(), ConfigProvider(ConfigProviderProps{
		Child:             w,
		ComponentDisabled: &off,
	}))
	if tree.RenderObject() == nil {
		t.Fatal("tree produced no render object")
	}
	return tree
}

// TestConfigProviderDisabledCascade proves the official DisabledContext
// consumers (checkbox/radio/switch/slider/rate/tree/transfer/float-button)
// merge ConfigProvider.componentDisabled into their effective disabled state
// while an explicit props value stays independent (OR semantics).
func TestConfigProviderDisabledCascade(t *testing.T) {
	// checkbox (single)
	{
		tree := buildUnderDisabledCtx(t, Checkbox(CheckboxProps{Label: "a"}))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*checkboxState); return ok }).(*checkboxState)
		if !st.inst.props.Disabled {
			t.Fatal("checkbox: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// checkbox group
	{
		tree := buildUnderDisabledCtx(t, CheckboxGroup(CheckboxGroupProps{Options: []CheckboxOption{{Label: "a", Value: "a"}}}))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*checkboxGroupState); return ok }).(*checkboxGroupState)
		if st.props.Disabled {
			t.Fatal("checkbox group: props mutated")
		}
		child := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*checkboxState); return ok }).(*checkboxState)
		if !child.inst.props.Disabled {
			t.Fatal("checkbox group: option not disabled by componentDisabled")
		}
		tree.Unmount()
	}
	// radio (single)
	{
		tree := buildUnderDisabledCtx(t, Radio(RadioProps{Label: "a"}))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*radioState); return ok }).(*radioState)
		if !st.inst.props.Disabled {
			t.Fatal("radio: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// radio group
	{
		tree := buildUnderDisabledCtx(t, RadioGroup(RadioGroupProps{Options: []RadioOption{{Label: "a", Value: "a"}}}))
		child := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*radioState); return ok }).(*radioState)
		if !child.inst.props.Disabled {
			t.Fatal("radio group: option not disabled by componentDisabled")
		}
		tree.Unmount()
	}
	// switch
	{
		tree := buildUnderDisabledCtx(t, Switch(DefaultSwitchProps()))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*switchState); return ok }).(*switchState)
		if !st.inst.props.Disabled {
			t.Fatal("switch: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// slider
	{
		tree := buildUnderDisabledCtx(t, Slider(SliderProps{Width: 200}))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*sliderState); return ok }).(*sliderState)
		if !st.inst.props.Disabled {
			t.Fatal("slider: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// rate
	{
		tree := buildUnderDisabledCtx(t, Rate(RateProps{}))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*rateState); return ok }).(*rateState)
		if !st.inst.props.Disabled {
			t.Fatal("rate: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// tree
	{
		tree := buildUnderDisabledCtx(t, Tree(DefaultTreeProps()))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*treeState); return ok }).(*treeState)
		if !st.inst.props.Disabled {
			t.Fatal("tree: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// transfer
	{
		tree := buildUnderDisabledCtx(t, Transfer(DefaultTransferProps()))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*transferState); return ok }).(*transferState)
		if !st.disabled() {
			t.Fatal("transfer: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// float button
	{
		tree := buildUnderDisabledCtx(t, FloatButton(DefaultFloatButtonProps()))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*floatButtonState); return ok }).(*floatButtonState)
		if !st.inst.props.Disabled {
			t.Fatal("float-button: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
	// float button group (menu mode)
	{
		p := DefaultFloatButtonGroupProps()
		p.Trigger = FloatButtonTriggerClick
		p.Icon = "FileTextOutlined"
		tree := buildUnderDisabledCtx(t, FloatButtonGroup(p))
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*floatButtonGroupState); return ok }).(*floatButtonGroupState)
		if !st.disabled() {
			t.Fatal("float-button group: componentDisabled not cascaded")
		}
		tree.Unmount()
	}
}
