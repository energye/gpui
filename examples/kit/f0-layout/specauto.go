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

// specauto.go — F0-2 layout v2 重认证车道（facts 断言：flex/stack/wrap 布局
// 数学——PrimFlexLayout 等纯函数与窗探针同源；像素面挂账呈现链）。

import (
	"fmt"
	"io"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
)

func f0LayoutFacts() map[string]any {
	out := map[string]any{}
	// Row：fixed 100 + flex1 + flex2，宽 420，gap 10 → flex 段=420-100-20=300 → 100/200。
	items := []kit.PrimFlexSpec{kit.PrimFixedSpec(100, 48), kit.PrimExpandedSpec(1), kit.PrimExpandedSpec(2)}
	row := kit.PrimFlexLayout(true, 420, 64, 10, kit.PrimDirLTR, kit.PrimCrossStart, items)
	out["layout.row_total_w"] = row.Outer.Width
	out["layout.row_flex1_w"] = row.Boxes[1].W
	out["layout.row_flex2_w"] = row.Boxes[2].W
	// Column：高 190，gap 10，两 fixed。
	colItems := []kit.PrimFlexSpec{kit.PrimFixedSpec(120, 60), kit.PrimFixedSpec(120, 60)}
	col := kit.PrimFlexLayout(false, 1e9, 190, 10, kit.PrimDirLTR, kit.PrimCrossStart, colItems)
	out["layout.col_total_h"] = col.Outer.Height
	// Wrap：420 宽三 150 盒 → 两行。
	wrapSizes := []rendering.Size{{Width: 150, Height: 50}, {Width: 150, Height: 50}, {Width: 150, Height: 50}}
	wrap := kit.PrimWrapLayout(rendering.Constraints{MaxWidth: 420, MaxHeight: 400}, 10, 10, kit.PrimCrossStart, wrapSizes)
	// 三 150 盒在 420 宽内换两行：行1 x=0,160；行2 y=60 x=0。
	out["layout.wrap_boxes"] = float64(len(wrap.Boxes))
	out["layout.wrap_box2_y"] = wrap.Boxes[2].Y
	return out
}

type f0LayoutController struct{ tokens theme.Tokens }

func (c f0LayoutController) Facts() map[string]any { return f0LayoutFacts() }
func (c f0LayoutController) ScrollY() float64      { return 0 }
func (c f0LayoutController) InjectPointer(input.PointerEvent) {
}
func (c f0LayoutController) InjectKey(input.KeyEvent) {}

func runF0LayoutSpecAuto(themeName string, out io.Writer) int {
	specPath := "examples/kit/f0-layout/spec.json"
	return uitest.RunHeadless(f0LayoutController{tokens: uitest.ThemeTokens(themeName)},
		func() (rendering.RenderObject, func()) {
			return rendering.NewAbsoluteBox(1, 1), func() {}
		}, specPath, themeName, out)
}

var _ = fmt.Sprintf
