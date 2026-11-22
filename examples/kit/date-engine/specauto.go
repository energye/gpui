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

// specauto.go — G4 date-engine v2 重认证车道（facts 断言：公历数学/
// 格式化 token 纯函数同源）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func dateEngineFacts() map[string]any {
	out := map[string]any{}
	d := kit.DateEngineDateOf(2026, 11, 22)
	out["g4.year"] = float64(d.Year)
	out["g4.month"] = float64(d.Month)
	out["g4.day"] = float64(d.Day)
	fmted := kit.FormatDateEngineDate(d, "YYYY-MM-DD", false, kit.DateEngineLocaleText{}, 1)
	out["g4.formatted"] = fmted
	return out
}

type dateEngineController struct{ tokens theme.Tokens }

func (c dateEngineController) Facts() map[string]any { return dateEngineFacts() }
func (c dateEngineController) ScrollY() float64      { return 0 }
func (c dateEngineController) InjectPointer(input.PointerEvent) {
}
func (c dateEngineController) InjectKey(input.KeyEvent) {}

func runDateEngineSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/date-engine/spec.json"
	return uitest.RunHeadless(dateEngineController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
