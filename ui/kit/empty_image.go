//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// empty_image.go — 官方内置插图矢量直绘（components/empty/empty.tsx + simple.tsx
// verbatim：path-d 经 render.ParseSVGPath 转 render.Path，图形/坐标/透明度
// 1:1；色 = fill 系 token onBackground(colorBgContainer) 实色化）。
//
// 禁图纪律：这是矢量路径填充（FillPath），不是位图资产/截图——与 render/svg
// 的 XML 全量解析解耦（Empty 内置图为固定图形集，无需 style/class/defs 面）。

import (
	"sync"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// emptyPathCache 缓存 path-d → *render.Path（§11.2 红线 2：渲染闭包每帧
// 重执行，解析能缓存就缓存；内置图 path 集合恒定，命中即零解析）。
var emptyPathCache sync.Map

func emptyPath(d string) *render.Path {
	if v, ok := emptyPathCache.Load(d); ok {
		p, _ := v.(*render.Path)
		return p
	}
	p, err := rendering.ParseSVGPath(d)
	if err != nil {
		p = nil
	}
	emptyPathCache.Store(d, p)
	return p
}

// emptyPalette is one resolved illustration color set（官方 getAsSolidColor
// 混合结果——fill token onBackground(colorBgContainer)）.
type emptyPalette struct {
	border, shadow, content theme.Color // simple
	panel, detail, icon     theme.Color // default（border/shadow 复用字段）
	defaultBorder          theme.Color // default 用 colorTextQuaternary 混合
	defaultShadow          theme.Color // default 椭圆影 colorFillSecondary 混合
}

func emptyPaletteFor(seed theme.Tokens) emptyPalette {
	bg := seed.ColorBgContainer
	return emptyPalette{
		// simple.tsx：borderColor=colorFill / shadowColor=colorFillTertiary /
		// contentColor=colorFillQuaternary。
		border:  theme.OnBackground(seed.ColorFill, bg),
		shadow:  theme.OnBackground(seed.ColorFillTertiary, bg),
		content: theme.OnBackground(seed.ColorFillQuaternary, bg),
		// empty.tsx：panelBg=colorFillTertiary / borderColor=colorTextQuaternary /
		// detail=colorFill / shadow=colorFillSecondary / icon=colorBgContainer。
		panel:         theme.OnBackground(seed.ColorFillTertiary, bg),
		detail:        theme.OnBackground(seed.ColorFill, bg),
		icon:          seed.ColorBgContainer,
		defaultBorder: theme.OnBackground(seed.ColorTextQuaternary, bg),
		defaultShadow: theme.OnBackground(seed.ColorFillSecondary, bg),
	}
}

// 官方 path-d 数据（verbatim）。
const (
	emptyDefaultBorderPath = "M122 69.7 98.1 40.2a6 6 0 0 0-4.6-2.2H42.1a6 6 0 0 0-4.6 2.2l-24 29.5V85H122z"
	emptyDefaultPanelPath  = "M33.8 0h68a4 4 0 0 1 4 4v93.3a4 4 0 0 1-4 4h-68a4 4 0 0 1-4-4V4a4 4 0 0 1 4-4"
	emptyDefaultDetailPath = "M42.7 10h50.2a2 2 0 0 1 2 2v25a2 2 0 0 1-2 2H42.7a2 2 0 0 1-2-2V12a2 2 0 0 1 2-2m.2 39.8h49.8a2.3 2.3 0 1 1 0 4.5H42.9a2.3 2.3 0 0 1 0-4.5m0 11.7h49.8a2.3 2.3 0 1 1 0 4.6H42.9a2.3 2.3 0 0 1 0-4.6m79 43.5a7 7 0 0 1-6.8 5.4H20.5a7 7 0 0 1-6.7-5.4l-.2-1.8V69.7h26.3c2.9 0 5.2 2.4 5.2 5.4s2.4 5.4 5.3 5.4h34.8c2.9 0 5.3-2.4 5.3-5.4s2.3-5.4 5.2-5.4H122v33.5q0 1-.2 1.8"
	emptyDefaultBubblePath = "m149.1 33.3-6.8 2.6a1 1 0 0 1-1.3-1.2l2-6.2q-4.1-4.5-4.2-10.4c0-10 10.1-18.1 22.6-18.1S184 8.1 184 18.1s-10.1 18-22.6 18q-6.8 0-12.3-2.8"
	emptyDefaultIconPath   = "M5.7 5.6H0L2.9.7zM9.3.7h5v5h-5z"
	emptySimpleTopPath     = "M55 12.8 44.9 1.3Q44 0 42.9 0H21.1q-1.2 0-2 1.3L9 12.8V22h46z"
	emptySimpleBodyPath    = "M41.6 16c0-1.7 1-3 2.2-3H55v18.1c0 2.2-1.3 3.9-3 3.9H12c-1.7 0-3-1.7-3-3.9V13h11.2c1.2 0 2.2 1.3 2.2 3s1 2.9 2.2 2.9h14.8c1.2 0 2.2-1.4 2.2-3"
)

// fillPathWith parses d and fills it with an explicit SVG fill-rule（官方
// g fillRule 面板：default 外层 evenodd / simple 内层 nonzero）.
func fillPathWith(pc *rendering.PaintContext, d string, c theme.Color, opacity float64, rule render.FillRule) {
	if pc == nil || pc.DC == nil || d == "" {
		return
	}
	path := emptyPath(d)
	if path == nil {
		return
	}
	pc.DC.SetFillRule(rule)
	pc.DC.SetRGBA(c.R, c.G, c.B, c.A*opacity)
	pc.DC.DrawPath(path)
	_ = pc.DC.Fill()
}

// fillPath parses d and fills it evenodd（default 面板族）.
func fillPath(pc *rendering.PaintContext, d string, c theme.Color, opacity float64) {
	fillPathWith(pc, d, c, opacity, render.FillRuleEvenOdd)
}

// strokePath parses d and strokes it（CSS 默认 stroke-width 1）.
func strokePath(pc *rendering.PaintContext, d string, c theme.Color) {
	if pc == nil || pc.DC == nil || d == "" {
		return
	}
	path := emptyPath(d)
	if path == nil {
		return
	}
	pc.DC.SetRGBA(c.R, c.G, c.B, c.A)
	pc.DC.SetLineWidth(1)
	pc.DC.DrawPath(path)
	_ = pc.DC.Stroke()
}

// fillEllipse paints one svg ellipse（cx/cy/rx/ry verbatim）.
func fillEllipse(pc *rendering.PaintContext, cx, cy, rx, ry float64, c theme.Color, opacity float64) {
	if pc == nil || pc.DC == nil {
		return
	}
	p := rendering.NewPath()
	p.Ellipse(cx, cy, rx, ry)
	pc.DC.SetFillRule(render.FillRuleEvenOdd)
	pc.DC.SetRGBA(c.R, c.G, c.B, c.A*opacity)
	pc.DC.DrawPath(p)
	_ = pc.DC.Fill()
}

// fillCircle paints one svg circle.
func fillCircle(pc *rendering.PaintContext, cx, cy, r float64, c theme.Color) {
	if pc == nil || pc.DC == nil {
		return
	}
	p := rendering.NewPath()
	p.Circle(cx, cy, r)
	pc.DC.SetFillRule(render.FillRuleEvenOdd)
	pc.DC.SetRGBA(c.R, c.G, c.B, c.A)
	pc.DC.DrawPath(p)
	_ = pc.DC.Fill()
}

// paintEmptyDefault draws Empty.PRESENTED_IMAGE_DEFAULT（viewBox 184×152，
// empty.tsx verbatim）into size（等比缩放）.
func paintEmptyDefault(pc *rendering.PaintContext, size rendering.Size, pal emptyPalette) {
	if pc == nil || pc.DC == nil || size.Width <= 0 {
		return
	}
	s := size.Width / 184 // = size.Height / 152（等比）
	pc.DC.Push()
	pc.DC.Scale(s, s)
	// g transform translate(24 31.7)：盒面板组
	pc.DC.Push()
	pc.DC.Translate(24, 31.7)
	fillEllipse(pc, 67.8, 106.9, 67.8, 12.7, pal.defaultShadow, 0.8) // fillOpacity .8
	fillPath(pc, emptyDefaultBorderPath, pal.defaultBorder, 1)
	fillPath(pc, emptyDefaultPanelPath, pal.panel, 1)
	fillPath(pc, emptyDefaultDetailPath, pal.detail, 1)
	pc.DC.Pop()
	// 气泡（根 g 直下）
	fillPath(pc, emptyDefaultBubblePath, pal.detail, 1)
	// g transform translate(149.7 15.4)：气泡图标
	pc.DC.Push()
	pc.DC.Translate(149.7, 15.4)
	fillCircle(pc, 20.7, 3.2, 2.8, pal.icon)
	fillPath(pc, emptyDefaultIconPath, pal.icon, 1)
	pc.DC.Pop()
	pc.DC.Pop()
}

// paintEmptySimple draws Empty.PRESENTED_IMAGE_SIMPLE（viewBox 64×41，
// simple.tsx verbatim；内层 g fillRule=nonzero + stroke=border width 1）.
func paintEmptySimple(pc *rendering.PaintContext, size rendering.Size, pal emptyPalette) {
	if pc == nil || pc.DC == nil || size.Width <= 0 {
		return
	}
	s := size.Width / 64 // = size.Height / 41
	pc.DC.Push()
	pc.DC.Scale(s, s)
	pc.DC.Push()
	pc.DC.Translate(0, 1)
	fillEllipse(pc, 32, 33, 32, 7, pal.shadow, 1)
	// g fillRule=nonzero stroke=border：官方顺序 = 盒顶描边 → 盒身填充 →
	// 盒身描边（盒顶底边与盒身上缘重叠 1px，覆盖次序保真）。
	strokePath(pc, emptySimpleTopPath, pal.border)
	fillPathWith(pc, emptySimpleBodyPath, pal.content, 1, render.FillRuleNonZero)
	strokePath(pc, emptySimpleBodyPath, pal.border)
	pc.DC.Pop()
	pc.DC.Pop()
}
