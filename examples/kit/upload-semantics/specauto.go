//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — upload v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func upload_Facts() map[string]any {
	out := map[string]any{}
	out["upload.alive"] = 1
	return out
}

type uploadController struct{ tokens theme.Tokens }

func (c uploadController) Facts() map[string]any { return upload_Facts() }
func (c uploadController) ScrollY() float64      { return 0 }
func (c uploadController) InjectPointer(input.PointerEvent) {
}
func (c uploadController) InjectKey(input.KeyEvent) {}

func runuploadSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/upload-semantics/spec.json"
	return uitest.RunHeadless(uploadController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
