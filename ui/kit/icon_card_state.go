//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"sync"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// IconCardInstance owns one mounted interactive icon card (WIDGET_MODEL
// State segment). The five-state machine lives in the behavior
// InteractiveRegion (hover/pressed/tap); appearance resolves from the
// region's live state at paint time, so a hover flip repaints without a
// widget rebuild.
type IconCardInstance struct {
	props IconCardProps
	ctx   scope.Ctx
	pal   iconCardPalette

	// region survives rebuilds: the card never rebuilds on hover (paint-time
	// state reads), so the machine's hover bit is stable while mounted.
	region *behavior.InteractiveRegion

	// glyph specs resolved once per build: idle tokens + hover primary
	// (twotone secondary derives via generate(primary)[0] inside the painter).
	idleSpec  IconPaintSpec
	hoverSpec IconPaintSpec

	// painted parts the change hook refreshes.
	bg    *rendering.RenderBox
	glyph *rendering.RenderBox
	label *rendering.RenderText

	radius float64

	mu      sync.Mutex
	mounted bool
}

func newIconCardInstance(ctx scope.Ctx, props IconCardProps) *IconCardInstance {
	return &IconCardInstance{props: props, ctx: ctx.Normalize()}
}

// Mount snapshots the context (theme tokens for the palette).
func (in *IconCardInstance) Mount(ctx scope.Ctx) {
	if in == nil {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	in.ctx = ctx.Normalize()
	in.mounted = true
}

// Unmount clears the live context.
func (in *IconCardInstance) Unmount() {
	if in == nil {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	in.mounted = false
}

// States reports the composed machine bits (hover/pressed/...) for tests
// and windows.
func (in *IconCardInstance) States() scope.WidgetState {
	if in == nil || in.region == nil {
		return 0
	}
	return in.region.States()
}

// Clicks counts arena-winning taps (test/window observation).
func (in *IconCardInstance) Clicks() int {
	if in == nil || in.region == nil {
		return 0
	}
	return in.region.Ctl().Clicks()
}

// SetDisabled flips the card's disabled look and swallows interaction.
func (in *IconCardInstance) SetDisabled(disabled bool) {
	if in == nil || in.region == nil {
		return
	}
	in.region.Ctl().SetDisabled(disabled)
	in.repaintCardState()
}

// updateProps swaps the card props (label text, click hook, sizes stay
// build-time; a size change rebuilds via the widget layer). Paint-only
// refresh after the swap.
func (in *IconCardInstance) updateProps(p IconCardProps) {
	if in == nil {
		return
	}
	in.mu.Lock()
	in.props = p
	in.mu.Unlock()
	if in.label != nil {
		in.label.SetText(p.iconCardLabel())
	}
	in.repaintCardState()
}

// repaintCardState refreshes every state-resolved surface. Called from the
// region change hook (UI thread) and after disabled flips.
func (in *IconCardInstance) repaintCardState() {
	if in == nil {
		return
	}
	if in.glyph != nil {
		in.glyph.MarkNeedsPaint()
	}
	if in.bg != nil {
		in.bg.MarkNeedsPaint()
	}
	if in.label != nil {
		c := in.cardLabelColor()
		in.label.SetColor(c.R, c.G, c.B, c.A)
	}
}

// cardGlyphSpec picks idle vs hover glyph spec from the live region state.
// Pressed keeps the hover look (antd overview parity: press does not dim).
func (in *IconCardInstance) cardGlyphSpec() IconPaintSpec {
	if in.region != nil && in.region.States().Has(scope.StateHover) {
		return in.hoverSpec
	}
	return in.idleSpec
}

// cardBgBorder picks the idle/hover/pressed background and border pair.
func (in *IconCardInstance) cardBgBorder() (bg, border theme.Color) {
	st := scope.WidgetState(0)
	if in.region != nil {
		st = in.region.States()
	}
	switch {
	case st.Has(scope.StateDisabled):
		return in.pal.bg, in.pal.border
	case st.Has(scope.StatePressed):
		return in.pal.pressedBg, in.pal.hoverBorder
	case st.Has(scope.StateHover):
		return in.pal.hoverBg, in.pal.hoverBorder
	default:
		return in.pal.bg, in.pal.border
	}
}

// cardLabelColor picks the idle vs hover caption color.
func (in *IconCardInstance) cardLabelColor() theme.Color {
	if in.region != nil && in.region.States().Has(scope.StateHover) {
		return in.pal.hoverGlyph
	}
	return in.pal.label
}
