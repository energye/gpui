//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// text_paint.go — 组件共用的单行文字/图标绘制与测宽入口（prim.NewLabel
// 的唯一薄封装，避免各组件复制同构 body）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// paintKitText draws one text line with its top-left at y.
func paintKitText(pc *rendering.PaintContext, ctx ScopeCtx, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: ctx.Theme, Face: ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

// paintKitTextCentered draws one text line vertically centered on cy.
func paintKitTextCentered(pc *rendering.PaintContext, ctx ScopeCtx, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	paintKitText(pc, ctx, text, x, cy-fontSize*ctx.Theme.LineHeight/2, fontSize, col)
}

// paintKitGlyph draws one icon glyph with its top-left at (x, cy-edge/2).
func paintKitGlyph(pc *rendering.PaintContext, name string, x, cy, edge float64, themeName string, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: themeName, Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// measureKitText reports text width (0 for empty); the single measuring probe.
func measureKitText(ctx ScopeCtx, text string, fontSize float64, weight int) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: prim.FontWeight(weight)}, Seed: ctx.Theme, Face: ctx.Face})
	return probe.MeasureWidth(text)
}
