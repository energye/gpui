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

// specauto.go — F0-2 decor v2 重认证车道（facts 断言：装饰 resolve/混合公式
// ——ResolveDecor/blendAlphaColor 纯函数与窗探针同源；像素面挂账呈现链）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func f0DecorFacts() map[string]any {
	out := map[string]any{}
	seed := theme.DefaultTokens()
	// ResolveDecor：props>ctheme>seed。
	props := kit.PrimDecorProps{Bg: &seed.ColorPrimary, BorderWidth: ptrF(2)}
	resolved := kit.PrimResolveDecor(props, nil, seed)
	out["decor.props_bg"] = fmt.Sprintf("%d,%d,%d", int(resolved.Bg.R*255), int(resolved.Bg.G*255), int(resolved.Bg.B*255))
	out["decor.props_border_width"] = resolved.BorderWidth
	// 混合公式：alpha 叠加（F0-2 混合公式探针同源）。
	mixed := theme.BlendAlphaColor(theme.Hex("#000000"), theme.Hex("#ffffff"))
	out["decor.blend_black_on_white"] = fmt.Sprintf("%d,%d,%d", int(mixed.R*255), int(mixed.G*255), int(mixed.B*255))
	// 渐变面 resolve。
	out["decor.radius_default"] = resolved.Radius
	return out
}

func ptrF(v float64) *float64 { return &v }

type f0DecorController struct{ tokens theme.Tokens }

func (c f0DecorController) Facts() map[string]any { return f0DecorFacts() }
func (c f0DecorController) ScrollY() float64      { return 0 }
func (c f0DecorController) InjectPointer(input.PointerEvent) {
}
func (c f0DecorController) InjectKey(input.KeyEvent) {}

func runF0DecorSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-decor/spec.json"
	return uitest.RunHeadless(f0DecorController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
