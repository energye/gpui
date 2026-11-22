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

// specauto.go — F0-5 motion v2 重认证车道（facts 断言：动效开关/减动效/
// 缓动 token——ScopeMotionConfig 纯逻辑同源；像素面挂账呈现链）。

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

func f0MotionFacts() map[string]any {
	out := map[string]any{}
	on := kit.ScopeMotionConfig{Enabled: true}
	off := kit.ScopeMotionConfig{Enabled: false}
	reduced := kit.ScopeMotionConfig{Enabled: true, ReducedMotion: true}
	out["motion.on_enabled"] = boolInt(on.MotionEnabled())
	out["motion.off_enabled"] = boolInt(off.MotionEnabled())
	out["motion.reduced_enabled"] = boolInt(reduced.MotionEnabled())
	seed := theme.DefaultTokens()
	out["motion.duration_mid"] = seed.MotionDurationMid
	out["motion.duration_fast"] = seed.MotionDurationFast
	return out
}

type f0MotionController struct{ tokens theme.Tokens }

func (c f0MotionController) Facts() map[string]any { return f0MotionFacts() }
func (c f0MotionController) ScrollY() float64      { return 0 }
func (c f0MotionController) InjectPointer(input.PointerEvent) {
}
func (c f0MotionController) InjectKey(input.KeyEvent) {}

func runF0MotionSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-motion/spec.json"
	return uitest.RunHeadless(f0MotionController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
