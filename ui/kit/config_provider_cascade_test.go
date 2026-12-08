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

import "testing"

func TestFormPropsFromScope(t *testing.T) {
	off := true
	ctx := DefaultScopeCtx().WithVirtual(true)
	ctx.Size = ScopeSizeSmall
	ctx.Variant = ScopeVariantFilled
	ctx.Disabled = off
	p := formPropsFromScope(FormProps{}, ctx)
	if p.Size != "small" || p.Variant != "filled" || !p.Disabled {
		t.Fatalf("form scope cascade=%+v", p)
	}
	explicit := formPropsFromScope(FormProps{Size: "large", Variant: "borderless"}, ctx)
	if explicit.Size != "large" || explicit.Variant != "borderless" {
		t.Fatalf("explicit form props overridden: %+v", explicit)
	}
}

func TestFormEnglishValidateMessages(t *testing.T) {
	m := DefaultFormValidateMessagesEn()
	if m.Required != "'${name}' is required" || m.StringMin == "" {
		t.Fatalf("english messages=%+v", m)
	}
}

func TestPopupMatchWidthScope(t *testing.T) {
	ctx := DefaultScopeCtx()
	if !ScopePopupMatchWidth(ctx, true) || ScopePopupMatchWidth(ctx, false) {
		t.Fatal("nil popupMatchWidth must keep component default")
	}
	off := false
	ctx.PopupMatchWidth = &off
	if ScopePopupMatchWidth(ctx, true) {
		t.Fatal("provider popupMatchWidth=false not honored")
	}
	on := true
	ctx.PopupMatchWidth = &on
	if !ScopePopupMatchWidth(ctx, false) {
		t.Fatal("provider popupMatchWidth=true not honored")
	}
}
