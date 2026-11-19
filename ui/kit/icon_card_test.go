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

	"github.com/energye/gpui/ui/kit/internal/scope"
)

// TestIconCard_HoverStateResolvesPrimaryTokens (ICO-C1): hover flips the
// machine bit and the appearance resolvers switch to the primary token set;
// idle resolves the container/secondary set. No hardcoded colors.
func TestIconCard_HoverStateResolvesPrimaryTokens(t *testing.T) {
	ctx := scope.DefaultCtx()
	inst := BuildIconCard(ctx, IconCardProps{Name: "check", Variant: "outlined"})
	defer inst.Unmount()

	if inst.Outer() == nil {
		t.Fatal("card region missing")
	}
	if w := inst.Outer().Size(); inst.Outer() != nil && w.Width != 0 && w.Width != DefaultIconCardW {
		// Pre-layout size may be zero (unit build); only guard a wrong fixed value.
		t.Fatalf("unexpected card width %v", w.Width)
	}

	idleMain := inst.cardGlyphSpec().Main
	// The idle glyph color is the icon's own resolution (theme colorText) —
	// the same value the non-interactive catalog card renders.
	if idleMain != ctx.Theme.ColorText {
		t.Fatalf("idle glyph color = %v want ColorText", idleMain)
	}
	bg, border := inst.cardBgBorder()
	if bg != ctx.Theme.ColorBgContainer || border != ctx.Theme.ColorBorderSecondary {
		t.Fatalf("idle bg/border = %v/%v want container/border-secondary", bg, border)
	}

	// Hover: machine bit flips, change hook repaints, resolvers go primary.
	changed := 0
	inst.region.OnStateChange = func() { changed++; inst.repaintCardState() }
	inst.region.Ctl().SetHover(true)
	if !inst.States().Has(scope.StateHover) {
		t.Fatal("hover bit not set")
	}
	if changed != 1 {
		t.Fatalf("change hook fired %d times, want 1", changed)
	}
	if inst.cardGlyphSpec().Main != ctx.Theme.ColorPrimary {
		t.Fatalf("hover glyph color = %v want ColorPrimary", inst.cardGlyphSpec().Main)
	}
	bg, border = inst.cardBgBorder()
	if bg != ctx.Theme.ColorPrimaryBg || border != ctx.Theme.ColorPrimary {
		t.Fatalf("hover bg/border = %v/%v want primary-bg/primary", bg, border)
	}
	if lc := inst.cardLabelColor(); lc != ctx.Theme.ColorPrimary {
		t.Fatalf("hover label color = %v want ColorPrimary", lc)
	}

	// Hover out restores idle.
	inst.region.Ctl().SetHover(false)
	if inst.States().Has(scope.StateHover) {
		t.Fatal("hover bit stuck")
	}
	if changed != 2 {
		t.Fatalf("change hook fired %d times, want 2", changed)
	}
	if inst.cardGlyphSpec().Main != ctx.Theme.ColorText {
		t.Fatal("hover-out did not restore idle glyph color")
	}
}

// TestIconCard_ClickFiresHook (ICO-C2): an arena tap counts one click and
// carries the icon name to the hook.
func TestIconCard_ClickFiresHook(t *testing.T) {
	ctx := scope.DefaultCtx()
	got := ""
	inst := BuildIconCard(ctx, IconCardProps{
		Name:    "step-backward",
		OnClick: func(name string) { got = name },
	})
	defer inst.Unmount()

	if !inst.region.Ctl().DirectTap() {
		t.Fatal("direct tap not activated")
	}
	if inst.Clicks() != 1 {
		t.Fatalf("clicks=%d want 1", inst.Clicks())
	}
	// OnTap fires through the region wiring.
	inst.region.OnTap()
	if got != "step-backward" {
		t.Fatalf("click hook got %q want %q", got, "step-backward")
	}
}

// TestIconCard_DisabledSwallows (ICO-C3): disabled clears hover/pressed and
// blocks hover re-entry.
func TestIconCard_DisabledSwallows(t *testing.T) {
	ctx := scope.DefaultCtx()
	inst := BuildIconCard(ctx, IconCardProps{Name: "check", Disabled: true})
	defer inst.Unmount()

	inst.region.Ctl().SetHover(true)
	if inst.States().Has(scope.StateHover) {
		t.Fatal("disabled card must not hover")
	}
	if inst.cardGlyphSpec().Main != ctx.Theme.ColorText {
		t.Fatal("disabled card must keep idle glyph color")
	}
}

// TestIconCard_LabelParity (ICO-C4): caption falls back to the icon name and
// keeps the 10px catalog size; label is a live RenderText for hover recolor.
func TestIconCard_LabelParity(t *testing.T) {
	ctx := scope.DefaultCtx()
	inst := BuildIconCard(ctx, IconCardProps{Name: "home"})
	defer inst.Unmount()
	if inst.label == nil {
		t.Fatal("label missing")
	}
	if inst.label.Text != "home" {
		t.Fatalf("label text %q want %q", inst.label.Text, "home")
	}
	if inst.label.FontSize != 10 {
		t.Fatalf("label size %v want 10", inst.label.FontSize)
	}
	// Custom label wins.
	inst2 := BuildIconCard(ctx, IconCardProps{Name: "home", Label: "首页"})
	defer inst2.Unmount()
	if inst2.label.Text != "首页" {
		t.Fatalf("custom label %q", inst2.label.Text)
	}
}
