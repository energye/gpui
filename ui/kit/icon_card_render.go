//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// BuildIconCard builds one interactive icon card: the behavior five-state
// machine (hover/pressed/tap) wrapped around a state-resolved painted card
// (background + border + glyph + caption). Appearance reads the region's
// live state at paint time, so hover flips repaint exactly the touched
// card's two pictures — no widget rebuild, no subtree churn.
//
// Geometry mirrors the official icon overview slot: fixed card box, centered
// glyph edge near the top, caption pinned below it.
func BuildIconCard(ctx scope.Ctx, p IconCardProps) *IconCardInstance {
	c := ctx.Normalize()
	in := newIconCardInstance(c, p)
	in.pal = resolveIconCardPalette(c.Theme)
	in.radius = c.Theme.RadiusSM

	w := p.iconCardW()
	h := p.iconCardH()
	edge := p.iconCardSize()

	// Glyph specs: idle tokens + hover primary. The static Rotate stays
	// baked (ResolveStaticIconPaintSpec); spin never enters cards.
	idleProps := DefaultIconProps(p.Name)
	idleProps.Variant = p.Variant
	idleProps.Size, idleProps.SizeSet = edge, true
	idleInst := BuildIcon(c, idleProps)
	in.idleSpec = ResolveStaticIconPaintSpec(idleInst)
	hoverSpec := in.idleSpec
	hoverSpec.Main = in.pal.hoverGlyph
	hoverSpec.HasSecond = false
	hoverSpec.Secondary = theme.Color{}
	in.hoverSpec = hoverSpec

	// Background + border paint: state-resolved at paint time. The idle
	// math matches prim.NewDecoratedBox exactly (fill rrect + 1px stroke at
	// the full rect) so the static window stays bit-identical to the
	// non-interactive composition.
	in.bg = prim.NewCustomPaint(w, h, func(pc *rendering.PaintContext, size rendering.Size) {
		bg, border := in.cardBgBorder()
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, in.radius,
			bg.R, bg.G, bg.B, bg.A)
		rendering.StrokeRoundRect(pc, 0, 0, size.Width, size.Height, in.radius,
			1, border.R, border.G, border.B, border.A)
	}, false, nil)
	in.bg.SetDebugName("f1-icon-card-bg")

	// Glyph paint: dispatches idle/hover spec from the live state.
	in.glyph = prim.NewCustomPaint(edge, edge, func(pc *rendering.PaintContext, size rendering.Size) {
		spec := in.cardGlyphSpec()
		IconPainterForSpec(spec)(pc, size)
	}, false, nil)
	in.glyph.SetDebugName("f1-icon-card-glyph")

	// Caption: same prim.Label construction as kit.Text (pixel parity);
	// hover recolor flips the live color via SetColor (paint-only).
	labelText := p.iconCardLabel()
	in.label = prim.NewLabel(prim.LabelProps{
		Text: labelText,
		Style: prim.TextStyle{
			FontSize: 10,
			Color:    in.pal.label,
			HasColor: true,
		},
		MaxWidth: w - 16,
		Face:     p.Face,
		Seed:     c.Theme,
	})

	// Place: official icon-overview slot semantics — glyph horizontally
	// centered with its bottom pinned above the caption, caption centered
	// by its measured width below (pre-rewrite 184x100 catalog geometry:
	// the highlight fills the whole card, so the glyph must sit inside it,
	// not at the padding origin).
	ix := (w - edge) / 2
	const iconBottom = 52.0
	const nameY = 66.0
	canvas := rendering.NewAbsoluteBox(w, h)
	canvas.Place(in.bg, 0, 0)
	canvas.Place(in.glyph, ix, iconBottom-edge)
	nw := in.label.MeasureWidth(labelText)
	nx := (w - nw) / 2
	if nx < 0 {
		nx = 0
	}
	canvas.Place(in.label, nx, nameY)

	// Rounded clip: parity with prim.NewDecoratedBox — the rrect clip crops
	// the border stroke's outer AA so the idle pixels stay bit-identical to
	// the non-interactive composition.
	clip := rendering.NewRenderClipRRect(canvas)
	clip.FixedWidth, clip.FixedHeight = w, h
	clip.Radius = in.radius

	// Five-state machine: hover/pressed repaint through the change hook,
	// tap fires the click hook with the icon name.
	in.region = behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled: p.Disabled || c.Disabled,
		Label:    p.AriaLabel,
	}, clip)
	in.region.SetDebugName("f1-icon-card-" + p.Name)
	in.region.OnStateChange = in.repaintCardState
	in.region.OnTap = func() {
		if in.props.OnClick != nil {
			in.props.OnClick(in.props.Name)
		}
	}
	return in
}

// Outer returns the render root (the interactive region).
func (in *IconCardInstance) Outer() *behavior.InteractiveRegion {
	if in == nil {
		return nil
	}
	return in.region
}
