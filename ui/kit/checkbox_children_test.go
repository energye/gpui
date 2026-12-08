//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestCheckboxChildrenWidget(t *testing.T) {
	ro, release := HeadlessTreeWithTheme(Checkbox(CheckboxProps{Children: Text("Rich child")}), theme.DefaultTokens(), 400, 200)
	defer release()
	if ro.Size().Width <= 0 || ro.Size().Height <= 0 {
		t.Fatalf("rich checkbox size = %vx%v", ro.Size().Width, ro.Size().Height)
	}
}

func TestCheckboxOptionLabelWidget(t *testing.T) {
	p := CheckboxGroupProps{TrackID: "cbg-rich", Options: []CheckboxOption{
		{Value: "a", LabelWidget: Text("Rich A")},
	}}
	ro, release := HeadlessTreeWithTheme(CheckboxGroup(p), theme.DefaultTokens(), 500, 200)
	defer release()
	rects := TrackedRects(ro)
	if _, ok := rects["cbg-richopt0"]; !ok {
		t.Fatal("rich option anchor missing")
	}
}

func TestCheckboxGroupChildrenGridSpans(t *testing.T) {
	p := CheckboxGroupProps{
		TrackID: "cbg-span", Width: 240,
		Children: []CheckboxGroupChild{
			{Span: 12, Value: "a", Build: func(checked bool, onChange func(bool)) Widget {
				return Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Label: "A", OnChange: onChange})
			}},
			{Span: 12, Value: "b", Build: func(checked bool, onChange func(bool)) Widget {
				return Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Label: "B", OnChange: onChange})
			}},
		},
	}
	ro, release := HeadlessTreeWithTheme(CheckboxGroup(p), theme.DefaultTokens(), 500, 200)
	defer release()
	rects := TrackedRects(ro)
	c0, ok0 := rects["cbg-spanchild0"]
	c1, ok1 := rects["cbg-spanchild1"]
	if !ok0 || !ok1 || c0.Size().Width < 100 || c1.Size().Width < 100 {
		t.Fatalf("span children rects = %+v/%+v", c0, c1)
	}
	if c0.Min.Y != c1.Min.Y {
		t.Fatalf("12+12 span must share one row: y %v vs %v", c0.Min.Y, c1.Min.Y)
	}
}
