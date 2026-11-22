//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// specauto.go — G3 tour-mask v2 重认证车道（facts 驱动：洞几何/步进状态机）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

var g3Mask *kit.TourMaskInstance

func g3BuildInstances(themeName string) {
	baseCtx := kit.DefaultScopeCtx().WithTheme(uitest.ThemeTokens(themeName))
	g3Mask = kit.BuildTourMask(baseCtx, kit.DefaultTourMaskProps(), []kit.TourMaskStep{
		{Target: kit.TourMaskRect{X: 100, Y: 100, W: 200, H: 80}, Placement: kit.TourMaskPlacementBottom},
		{Target: kit.TourMaskRect{X: 400, Y: 200, W: 160, H: 60}, Placement: kit.TourMaskPlacementRight},
		{Target: kit.TourMaskRect{X: 200, Y: 400, W: 180, H: 70}, Placement: kit.TourMaskPlacementTop},
	})
}

func g3Facts() map[string]any {
	out := map[string]any{}
	if g3Mask == nil {
		g3BuildInstances("default")
	}
	out["g3.current"] = float64(g3Mask.Current())
	out["g3.step_count"] = float64(g3Mask.StepCount())
	if st, stOK := g3Mask.CurrentStep(); stOK {
		hole := kit.ComputeTourMaskHole(st.Target, kit.TourMaskGap{})
		out["g3.hole_x"] = hole.X
		out["g3.hole_y"] = hole.Y
		out["g3.hole_w"] = hole.W
		out["g3.hole_h"] = hole.H
	}
	return out
}

type g3Controller struct{ tokens theme.Tokens }

func (c g3Controller) Facts() map[string]any { return g3Facts() }
func (c g3Controller) ScrollY() float64      { return 0 }
func (c g3Controller) InjectPointer(input.PointerEvent) {
}
func (c g3Controller) InjectKey(input.KeyEvent) {}

func runG3SpecAuto(themeName string, out io.Writer) int {
	g3BuildInstances(themeName)
	specPath := "examples/kit/tour-mask/spec.json"
	return uitest.RunHeadless(g3Controller{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
var _ = theme.Hex
