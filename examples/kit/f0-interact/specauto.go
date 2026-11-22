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

// specauto.go — F0-4 interact v2 重认证车道（facts 断言：五态机/手势手势面
// ——NewInteractiveRegion/NewInteractive 纯逻辑同源；像素面挂账呈现链）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func boolInt(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

const (
	disabledStateBit = 1 << 3
	loadingStateBit  = 1 << 4
)

func f0InteractFacts() map[string]any {
	out := map[string]any{}
	// region 五态机（headless 构造：hover/pressed 由注入面覆盖——facts 面
	// 断言初始态+disabled/loading 预置态语义）。
	r1 := kit.NewInteractiveRegionForTest(kit.InteractiveConfigForTest("r1", false, false))
	out["interact.idle_states"] = int(r1.States())
	r2 := kit.NewInteractiveRegionForTest(kit.InteractiveConfigForTest("r2", true, false))
	out["interact.disabled_states"] = int(r2.States())
	out["interact.disabled_flag"] = boolInt(r2.States().Has(disabledStateBit))
	r3 := kit.NewInteractiveRegionForTest(kit.InteractiveConfigForTest("r3", false, true))
	out["interact.loading_flag"] = boolInt(r3.States().Has(loadingStateBit))
	return out
}

type f0InteractController struct{ tokens theme.Tokens }

func (c f0InteractController) Facts() map[string]any { return f0InteractFacts() }
func (c f0InteractController) ScrollY() float64      { return 0 }
func (c f0InteractController) InjectPointer(input.PointerEvent) {
}
func (c f0InteractController) InjectKey(input.KeyEvent) {}

func runF0InteractSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-interact/spec.json"
	return uitest.RunHeadless(f0InteractController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
