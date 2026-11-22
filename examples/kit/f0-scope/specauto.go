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

// specauto.go — F0-1 scope v2 重认证车道（facts 断言：主题/尺寸/方向解析
// 链 props>ctx>seed；像素面挂账——呈现证据归 K1/K2 链与 -auto-only 开发探针）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func f0ScopeFacts() map[string]any {
	out := map[string]any{}
	base := kit.DefaultScopeCtx()
	// 主题解析链：seed → ctx theme 覆盖 → props 覆盖（组件 props 面 F0-1 验证）。
	seedPrimary := base.Theme.ColorPrimary
	skin := base.WithTheme(func() theme.Tokens {
		t := base.Theme
		t.ColorPrimary = theme.Hex("#722ed1")
		return t
	}())
	out["scope.seed_primary"] = fmt.Sprintf("%d,%d,%d", int(seedPrimary.R*255), int(seedPrimary.G*255), int(seedPrimary.B*255))
	out["scope.skin_primary"] = fmt.Sprintf("%d,%d,%d", int(skin.Theme.ColorPrimary.R*255), int(skin.Theme.ColorPrimary.G*255), int(skin.Theme.ColorPrimary.B*255))
	// 尺寸/方向链。
	small := skin.WithSize(kit.ScopeSizeSmall)
	out["scope.small_size"] = string(small.Size)
	out["scope.small_font_size"] = small.Theme.FontSize
	rtl := small.WithDir(kit.ScopeDirRTL)
	out["scope.rtl_dir"] = string(rtl.Dir)
	// disabled 链。
	dis := skin.WithDisabled(true)
	out["scope.disabled"] = dis.Disabled
	return out
}

type f0ScopeController struct{ tokens theme.Tokens }

func (c f0ScopeController) Facts() map[string]any { return f0ScopeFacts() }
func (c f0ScopeController) ScrollY() float64      { return 0 }
func (c f0ScopeController) InjectPointer(input.PointerEvent) {
}
func (c f0ScopeController) InjectKey(input.KeyEvent) {}

func runF0ScopeSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-scope/spec.json"
	return uitest.RunHeadless(f0ScopeController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
