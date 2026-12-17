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
	"github.com/energye/gpui/ui/theme"
)

func withLocaleCtx(locale string, w Widget) Widget {
	return ConfigProvider(ConfigProviderProps{Child: w, Locale: locale, LocaleSet: true})
}

// TestLocaleCtxFallback proves calendar/tour/modal-host read ConfigProvider
// locale when their own locale prop is unset (explicit props still win).
func TestLocaleCtxFallback(t *testing.T) {
	// Tour: default Locale empty → ctx.Locale en-US drives English button copy.
	{
		p := DefaultTourProps()
		p.TrackID = "tour-locale"
		p.Open = true
		p.ViewportW, p.ViewportH = 800, 600
		p.Steps = []TourStepProps{{Target: TourMaskRect{X: 100, Y: 100, W: 100, H: 50}, TargetSet: true, Title: "a"}, {Title: "b"}}
		tree := newElementTree(scope.DefaultCtx().WithTheme(theme.DefaultTokens()), withLocaleCtx("en-US", Tour(p)))
		_ = tree.RenderObject()
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*tourState); return ok }).(*tourState)
		if st.inst.locale != "en-US" {
			t.Fatalf("tour locale = %q want en-US", st.inst.locale)
		}
		// explicit Locale wins over ctx.
		p2 := p
		p2.Locale = "zh-CN"
		tree2 := newElementTree(scope.DefaultCtx().WithTheme(theme.DefaultTokens()), withLocaleCtx("en-US", Tour(p2)))
		_ = tree2.RenderObject()
		st2 := findStateInElement(tree2.root, func(s State) bool { _, ok := s.(*tourState); return ok }).(*tourState)
		if st2.inst.locale != "zh-CN" {
			t.Fatalf("tour explicit locale = %q want zh-CN", st2.inst.locale)
		}
		tree.Unmount()
		tree2.Unmount()
	}

	// ModalHost: locale from ctx fills ok/cancel copy when config text is empty.
	{
		ctx := scope.DefaultCtx().WithLocale("en-US")
		host := BuildModalHost(ctx, DefaultModalHostProps())
		h := host.Confirm(DefaultModalHostConfirmConfig())
		ents := host.Entries()
		if len(ents) != 1 || ents[0].ID != h.ID() {
			t.Fatalf("entries = %d", len(ents))
		}
		if ents[0].Config.OkText != "OK" || ents[0].Config.CancelText != "Cancel" {
			t.Fatalf("en modal host text = %q/%q want OK/Cancel", ents[0].Config.OkText, ents[0].Config.CancelText)
		}
		ctxZh := scope.DefaultCtx().WithLocale("zh-CN")
		hostZh := BuildModalHost(ctxZh, DefaultModalHostProps())
		hostZh.Confirm(DefaultModalHostConfirmConfig())
		entsZh := hostZh.Entries()
		if entsZh[0].Config.OkText != "确定" || entsZh[0].Config.CancelText != "取消" {
			t.Fatalf("zh modal host text = %q/%q want 确定/取消", entsZh[0].Config.OkText, entsZh[0].Config.CancelText)
		}
		host.Unmount()
		hostZh.Unmount()
	}

	// Calendar: LocaleName unset follows ctx.Locale (en-US → Sunday week start).
	{
		p := DefaultCalendarProps()
		p.TrackID = "cal-locale"
		p.Value = DateEngineDate{Year: 2024, Month: 6, Day: 15}
		p.ValueSet = true
		tree := newElementTree(scope.DefaultCtx().WithTheme(theme.DefaultTokens()), withLocaleCtx("en-US", Calendar(p)))
		_ = tree.RenderObject()
		st := findStateInElement(tree.root, func(s State) bool { _, ok := s.(*calendarState); return ok }).(*calendarState)
		if got := st.localeName(st.Context()); got != "en-US" {
			t.Fatalf("calendar locale = %q want en-US", got)
		}
		tree.Unmount()
	}
}
