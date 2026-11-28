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

// Fixed tour geometry aligned to antd 6.5.1 component tokens.
// Painting stays in prim when F0-2 lands; this file only computes rects.
const (
	TourMaskPanelWidthMax = 520.0
	TourMaskPanelH        = 180.0
	TourMaskPanelPad      = 16.0
	TourMaskPanelGap      = 12.0
	TourMaskZDefault      = 1001
)

// TourMaskHoleRect is the highlight hole in logical pixels.
type TourMaskHoleRect struct {
	X, Y, W, H float64
	Radius     float64
}

// TourMaskPanelRect is the guided panel rect in logical pixels.
type TourMaskPanelRect struct {
	X, Y, W, H float64
	ZIndex     int
	Placement  TourMaskPlacement
}

// ResolveTourMaskZ returns explicit zIndex else 1001 above modal 1000.
func ResolveTourMaskZ(props TourMaskProps) int {
	if props.ZIndexSet && props.ZIndex != 0 {
		return props.ZIndex
	}
	if props.ZIndex != 0 {
		return props.ZIndex
	}
	return TourMaskZDefault
}

// ComputeTourMaskHole expands the host-written target by gap offsets.
func ComputeTourMaskHole(target TourMaskRect, gap TourMaskGap) TourMaskHoleRect {
	if target.IsEmpty() {
		return TourMaskHoleRect{}
	}
	ox := gap.OffsetX
	oy := gap.OffsetY
	if ox < 0 {
		ox = 0
	}
	if oy < 0 {
		oy = 0
	}
	return TourMaskHoleRect{
		X:      target.X - ox,
		Y:      target.Y - oy,
		W:      target.W + ox*2,
		H:      target.H + oy*2,
		Radius: gap.Radius,
	}
}

// ComputeTourMaskPanel places the panel by placement around the hole.
// Empty target or center placement centers in the viewport.
func ComputeTourMaskPanel(viewportW, viewportH float64, hole TourMaskHoleRect, target TourMaskRect, placement TourMaskPlacement, zIndex int) TourMaskPanelRect {
	w := TourMaskPanelWidthMax
	if w > viewportW-48 {
		w = viewportW - 48
	}
	if w < 200 {
		w = 200
	}
	h := TourMaskPanelH
	if h > viewportH-48 {
		h = viewportH - 48
	}
	return placeTourPanel(viewportW, viewportH, hole, target, placement, zIndex, w, h, TourMaskPanelGap, 16)
}

// ComputeTourPanelFit places a content-sized panel (Tour fit-content) around
// the hole; official clamps the panel to the viewport edge (margin 0).
func ComputeTourPanelFit(viewportW, viewportH float64, hole TourMaskHoleRect, target TourMaskRect, placement TourMaskPlacement, zIndex int, w, h, gap float64) TourMaskPanelRect {
	return placeTourPanel(viewportW, viewportH, hole, target, placement, zIndex, w, h, gap, 0)
}

// placeTourPanel shares the placement math (margin = edge clamp inset).
func placeTourPanel(viewportW, viewportH float64, hole TourMaskHoleRect, target TourMaskRect, placement TourMaskPlacement, zIndex int, w, h, gap, margin float64) TourMaskPanelRect {
	place := placement
	if place == "" {
		place = TourMaskPlacementBottom
	}
	if target.IsEmpty() {
		place = TourMaskPlacementCenter
	}
	var x, y float64
	switch place {
	case TourMaskPlacementCenter:
		x = (viewportW - w) / 2
		y = (viewportH - h) / 2
	case TourMaskPlacementTop, TourMaskPlacementTopLeft, TourMaskPlacementTopRight:
		x = hole.X + hole.W/2 - w/2
		y = hole.Y - h - gap
	case TourMaskPlacementBottom, TourMaskPlacementBottomLeft, TourMaskPlacementBottomRight:
		x = hole.X + hole.W/2 - w/2
		y = hole.Y + hole.H + gap
	case TourMaskPlacementLeft, TourMaskPlacementLeftTop, TourMaskPlacementLeftBottom:
		x = hole.X - w - gap
		y = hole.Y + hole.H/2 - h/2
	case TourMaskPlacementRight, TourMaskPlacementRightTop, TourMaskPlacementRightBottom:
		x = hole.X + hole.W + gap
		y = hole.Y + hole.H/2 - h/2
	default:
		x = hole.X + hole.W/2 - w/2
		y = hole.Y + hole.H + gap
	}
	if x < margin {
		x = margin
	}
	if x+w > viewportW-margin {
		x = viewportW - w - margin
	}
	if y < margin {
		y = margin
	}
	if y+h > viewportH-margin {
		y = viewportH - h - margin
	}
	return TourMaskPanelRect{X: x, Y: y, W: w, H: h, ZIndex: zIndex, Placement: place}
}
