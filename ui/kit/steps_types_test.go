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

import "testing"

func TestStepsTypesLayout(t *testing.T) {
	items := []StepsItem{{Title: "Finished", Content: "This is a content."}, {Title: "In Progress"}, {Title: "Waiting"}}
	p := DefaultStepsProps()
	p.Items = items
	p.Width = 720
	p.Current = 1
	p.CurrentSet = true
	base := BuildSteps(DefaultScopeCtx(), p)
	if _, h := base.Size(); h <= 0 {
		t.Fatalf("default height")
	}
	p.Type = "inline"
	inl := BuildSteps(DefaultScopeCtx(), p)
	if _, h := inl.Size(); h <= 0 || h >= 200 {
		t.Fatalf("inline height = %v", h)
	}
	p.Type = "navigation"
	nav := BuildSteps(DefaultScopeCtx(), p)
	if _, h := nav.Size(); h <= 0 {
		t.Fatalf("navigation height")
	}
	p.Type = "panel"
	pan := BuildSteps(DefaultScopeCtx(), p)
	if _, h := pan.Size(); h <= 0 {
		t.Fatalf("panel height")
	}
	if StepsVariant(DefaultStepsProps()) != "filled" {
		t.Fatalf("default variant")
	}
	if StepsVariant(StepsProps{Variant: "outlined"}) != "outlined" {
		t.Fatalf("outlined variant")
	}
}
