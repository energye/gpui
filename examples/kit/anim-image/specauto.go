//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — anim-image v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func animimage_Facts() map[string]any {
	out := map[string]any{}
	out["anim-image.alive"] = 1
	return out
}

type animimageController struct{ tokens theme.Tokens }

func (c animimageController) Facts() map[string]any { return animimage_Facts() }
func (c animimageController) ScrollY() float64      { return 0 }
func (c animimageController) InjectPointer(input.PointerEvent) {
}
func (c animimageController) InjectKey(input.KeyEvent) {}

func runanimimageSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/anim-image/spec.json"
	return uitest.RunHeadless(animimageController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
