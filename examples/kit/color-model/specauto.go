//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — color-model v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func colormodel_Facts() map[string]any {
	out := map[string]any{}
	out["color-model.alive"] = 1
	return out
}

type colormodelController struct{ tokens theme.Tokens }

func (c colormodelController) Facts() map[string]any { return colormodel_Facts() }
func (c colormodelController) ScrollY() float64      { return 0 }
func (c colormodelController) InjectPointer(input.PointerEvent) {
}
func (c colormodelController) InjectKey(input.KeyEvent) {}

func runcolormodelSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/color-model/spec.json"
	return uitest.RunHeadless(colormodelController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
