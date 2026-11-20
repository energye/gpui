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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// IconLayout is the square layout box (WIDGET_MODEL Render segment).
type IconLayout struct {
	Edge float64
}

// ComputeIconLayout returns the size x size box; hit == layout == paint.
func ComputeIconLayout(edge float64) IconLayout {
	if edge <= 0 {
		edge = DefaultIconSize
	}
	return IconLayout{Edge: edge}
}

// IconHit reports square containment.
func (l IconLayout) Hit(x, y float64) bool {
	return x >= 0 && y >= 0 && x < l.Edge && y < l.Edge
}

// IconPaintSpec binds resolved colors to a glyph name for paint.
type IconPaintSpec struct {
	Name      string
	Variant   string
	Size      float64
	AngleDeg  float64
	TwoTone   bool
	HasSecond bool
	Main      theme.Color
	Secondary theme.Color
	CustomKey string
}

// ResolveIconPaintSpec derives the paint inputs from the resolved spec
// (declarative: pure function of props). AngleDeg carries the static Rotate
// only — spin phase rides the transform layer via SyncIconTransform.
func ResolveIconPaintSpec(spec IconSpec) IconPaintSpec {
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

// IconPainterForSpec returns the L1 painter for a spec. Custom keys
// resolve first as offline custom SVG (custom.tsx heart/panda,
// iconfont.cn symbols vendored in prim); then as glyph names when known
// (offline iconfont maps type to a glyph key); unknown custom keys draw
// a heart stand-in, never blank.
func IconPainterForSpec(spec IconPaintSpec) prim.Painter {
	name := spec.Name
	variant := spec.Variant
	if variant == "" {
		variant = "outlined"
	}
	if spec.CustomKey != "" {
		if prim.IsKnownCustomSVG(spec.CustomKey) {
			return prim.CustomSVGPainterFor(spec.Size, spec.CustomKey, spec.Main, spec.AngleDeg)
		}
		if prim.IsKnownAntdIcon(spec.CustomKey, variant) || prim.IsKnownIconGlyph(spec.CustomKey) {
			name = spec.CustomKey
		} else {
			name = "heart"
			variant = "filled"
		}
	} else if len(name) >= 10 && name[:10] == "__custom__" {
		name = "heart"
		variant = "filled"
	}
	return prim.IconPainterFor(spec.Size, prim.IconPaintSpec{
		Name:      name,
		Theme:     variant,
		Main:      spec.Main,
		Secondary: spec.Secondary,
		HasSecond: spec.HasSecond,
		TwoTone:   spec.TwoTone,
		AngleDeg:  spec.AngleDeg,
	})
}

// IconSubscribedAspects reports Ctx aspects icons read.
func IconSubscribedAspects() []scope.Aspect {
	return []scope.Aspect{scope.AspectTheme, scope.AspectMotion}
}
