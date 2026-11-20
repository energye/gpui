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
	"math"

	"github.com/energye/gpui/ui/rendering"
)

// IconBox is the Render-side icon host (WIDGET_MODEL Render segment).
// Static glyph content lives in the inner repaint-boundary box; spin
// rotation lives on the outer transform layer only (Flutter
// RotationTransition parity): per-frame ticks never re-resolve the paint
// spec, never swap OnPaint, never re-record the glyph.
type IconBox struct {
	Inner *rendering.RenderBox
	Outer *rendering.RenderTransform
	// Spec is the resolved paint/behavior face (pure function of props).
	Spec IconSpec
}

// IconSpinAngleRad converts a spin phase (0..1) to the outer layer angle in
// radians. The static Rotate is already baked into the inner glyph recording,
// so the outer transform carries the spin phase only; feeding it the effective
// angle would apply Rotate twice (rotate=180 becomes 360 and the glyph looks
// unrotated).
func IconSpinAngleRad(phase float64) float64 {
	return phase * 2 * math.Pi
}

// BuildIconBox builds one icon render box: static paint inside, transform
// outside. Size<=0 means the kit default edge; otherwise the size is passed
// into props so the painter draws exactly edge-sized (box == glyph).
func BuildIconBox(ctx ScopeCtx, props IconProps, size float64, debug string) *IconBox {
	if size > 0 {
		props.Size, props.SizeSet = size, true
	}
	edge := size
	if edge <= 0 {
		edge = ResolveIconSize(props)
	}
	spec := ResolveIconSpec(ctx, props)
	painter := IconPainterForSpec(ResolveStaticIconPaintSpec(spec))
	inner := PrimNewCustomPaint(edge, edge, painter, true, nil)
	if debug != "" {
		inner.SetDebugName(debug)
	}
	outer := PrimNewTransformed(IconSpinAngleRad(0), 1, 1, inner)
	if debug != "" {
		outer.SetDebugName(debug + "-rot")
	}
	outer.FixedWidth, outer.FixedHeight = edge, edge
	outer.SetRepaintBoundary(true)
	return &IconBox{Inner: inner, Outer: outer, Spec: spec}
}

// SyncIconTransform pushes the given spin phase to the outer layer.
// Call after a tick; paint-only, never layout.
func (b *IconBox) SyncIconTransform(phase float64) {
	if b == nil || b.Outer == nil {
		return
	}
	b.Outer.SetRotation(IconSpinAngleRad(phase))
}

// ResolveStaticIconPaintSpec snapshots the resolved paint inputs with the
// static Rotate only: spin phase never enters the painter (it rides the
// transform layer via SyncIconTransform).
func ResolveStaticIconPaintSpec(spec IconSpec) IconPaintSpec {
	return IconPaintSpec{
		Name:      spec.Name,
		Variant:   spec.Variant,
		Size:      spec.Size,
		AngleDeg:  spec.Rotate,
		TwoTone:   spec.TwoTone,
		HasSecond: spec.HasSecond,
		Main:      spec.Main,
		Secondary: spec.Secondary,
		CustomKey: spec.CustomKey,
	}
}
