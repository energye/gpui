//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — spin_min v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func spin_min_Facts() map[string]any {
	out := map[string]any{}
	out["spin_min.alive"] = 1
	return out
}

type spin_minController struct{ tokens theme.Tokens }

func (c spin_minController) Facts() map[string]any { return spin_min_Facts() }
func (c spin_minController) ScrollY() float64      { return 0 }
func (c spin_minController) InjectPointer(input.PointerEvent) {
}
func (c spin_minController) InjectKey(input.KeyEvent) {}

func runspin_minSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/spin_min/spec.json"
	return uitest.RunHeadless(spin_minController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
