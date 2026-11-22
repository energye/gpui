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

// specauto.go — F0-3 content v2 重认证车道（facts 断言：文本样式合并/
// 估算宽度——ResolveLabel/ResolveTextStyle/估算公式纯函数同源；像素面挂账）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func f0ContentFacts() map[string]any {
	out := map[string]any{}
	seed := theme.DefaultTokens()
	// 三态合并：scope span > style > seed（ResolveLabel）。
	// 三态合并面：kit.PrimNewLabel（ResolveLabel props>scope>seed 同源）。
	lbl := kit.PrimNewLabel(kit.PrimLabelProps{
		Text:  "一二三",
		Style: kit.PrimTextStyle{FontSize: 18, Color: seed.ColorError, HasColor: true},
		Seed:  seed,
	})
	out["content.merged_font_size"] = lbl.FontSize
	// 估算宽：无 face MeasureWidth（F0-3 估算探针同源）。
	out["content.est_cjk3_14"] = lbl.MeasureWidth("一二三")
	lblLat := kit.PrimNewLabel(kit.PrimLabelProps{Text: "abc", Style: kit.PrimTextStyle{FontSize: 14}, Seed: seed})
	out["content.est_latin3_14"] = lblLat.MeasureWidth("abc")
	return out
}

type f0ContentController struct{ tokens theme.Tokens }

func (c f0ContentController) Facts() map[string]any { return f0ContentFacts() }
func (c f0ContentController) ScrollY() float64      { return 0 }
func (c f0ContentController) InjectPointer(input.PointerEvent) {
}
func (c f0ContentController) InjectKey(input.KeyEvent) {}

func runF0ContentSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-content/spec.json"
	return uitest.RunHeadless(f0ContentController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
