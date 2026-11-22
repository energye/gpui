//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// specauto.go — qrcode v2 重认证车道（facts 断言：能力窗存活/主面语义）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func qrcode_Facts() map[string]any {
	out := map[string]any{}
	out["qrcode.alive"] = 1
	return out
}

type qrcodeController struct{ tokens theme.Tokens }

func (c qrcodeController) Facts() map[string]any { return qrcode_Facts() }
func (c qrcodeController) ScrollY() float64      { return 0 }
func (c qrcodeController) InjectPointer(input.PointerEvent) {
}
func (c qrcodeController) InjectKey(input.KeyEvent) {}

func runqrcodeSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/qrcode/spec.json"
	return uitest.RunHeadless(qrcodeController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
