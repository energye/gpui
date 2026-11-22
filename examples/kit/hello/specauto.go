//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — hello v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func hello_Facts() map[string]any {
	out := map[string]any{}
	out["hello.alive"] = 1
	return out
}

type helloController struct{ tokens theme.Tokens }

func (c helloController) Facts() map[string]any { return hello_Facts() }
func (c helloController) ScrollY() float64      { return 0 }
func (c helloController) InjectPointer(input.PointerEvent) {
}
func (c helloController) InjectKey(input.KeyEvent) {}

func runhelloSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/hello/spec.json"
	return uitest.RunHeadless(helloController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
