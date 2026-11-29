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

// collapse_render.go — Collapse 实例（折叠面板：header + body，展开/收起）。
// header 点击切换 active（手风琴模式互斥）；展开项画 body 内容。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// CollapseInstance owns one mounted Collapse render tree.
type CollapseInstance struct {
	props  CollapseProps
	ctx    ScopeCtx
	r      CollapseResolved
	active []string
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// header 命中矩形（key→rect）。
	headerRects map[string]rendering.Rect
	w, h        float64
}

// BuildCollapse constructs one Collapse render subtree.
func BuildCollapse(ctx ScopeCtx, p CollapseProps) *CollapseInstance {
	c := ctx.Normalize()
	in := &CollapseInstance{props: p, ctx: c, r: ResolveCollapse(c.Theme, p), headerRects: map[string]rendering.Rect{}}
	if p.ActiveKeySet {
		in.active = append([]string(nil), p.ActiveKey...)
	} else {
		in.active = append([]string(nil), p.DefaultActiveKey...)
		if p.Accordion && len(in.active) == 0 && len(p.Items) > 0 {
			in.active = []string{p.Items[0].Key}
		}
	}
	in.refresh()
	return in
}

// ActiveKeys reports the live active keys (facts).
func (in *CollapseInstance) ActiveKeys() []string { return append([]string(nil), in.active...) }

// Size reports the collapse edges.
func (in *CollapseInstance) Size() (float64, float64) { return in.w, in.h }

func (in *CollapseInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 400
}

// headerHeight returns the resolved header height (padding + line-height).
func (in *CollapseInstance) headerHeight() float64 {
	return in.r.HeaderPadT + in.r.HeaderPadB + in.r.FontSize*in.r.LineHeight
}

// refresh rebuilds the paint face + header rects.
func (in *CollapseInstance) refresh() {
	in.r = ResolveCollapse(in.ctx.Theme, in.props)
	headerH := in.headerHeight()
	y := 0.0
	in.headerRects = map[string]rendering.Rect{}
	for _, it := range in.props.Items {
		in.headerRects[it.Key] = rendering.Rect{
			Min: rendering.Point{X: 0, Y: y},
			Max: rendering.Point{X: in.width(), Y: y + headerH},
		}
		y += headerH
		if CollapseHasKey(in.active, it.Key) && it.Children != "" {
			bodyH := in.r.ContentPadV*2 + in.bodyTextHeight(it.Children)
			y += bodyH
		}
	}
	in.w, in.h = in.width(), y
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("collapse-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// bodyTextHeight returns the body content height (single-line approx per text).
func (in *CollapseInstance) bodyTextHeight(text string) float64 {
	return in.r.FontSize * in.ctx.Theme.LineHeight
}

// onTapAt routes a header click to toggle that panel.
func (in *CollapseInstance) onTapAt(x, y float64) {
	for _, it := range in.props.Items {
		rc, ok := in.headerRects[it.Key]
		if !ok || !rectContains(rc, x, y) {
			continue
		}
		// collapsible=disabled：不可折叠。
		collapsible := in.props.Collapsible
		if it.Collapsible != "" {
			collapsible = it.Collapsible
		}
		if collapsible == "disabled" {
			return
		}
		in.active = CollapseToggleKey(in.active, it.Key, in.props.Accordion)
		if in.props.OnChange != nil {
			in.props.OnChange(append([]string(nil), in.active...))
		}
		in.refresh()
		return
	}
}

// paint draws the panels.
func (in *CollapseInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	bordered := CollapseBordered(in.props)
	ghost := in.props.Ghost
	headerH := r.HeaderPadT + r.HeaderPadB + r.FontSize*r.LineHeight
	// 容器底（官方 .ant-collapse 背景 colorFillAlter；ghost 透明）。
	if !ghost {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.HeaderBg.R, r.HeaderBg.G, r.HeaderBg.B, r.HeaderBg.A)
	}
	y := 0.0
	for idx, it := range in.props.Items {
		active := CollapseHasKey(in.active, it.Key)
		// 展开图标（start 左 / end 右）：官方 expand-icon marginInlineStart/End。
		var iconX, titleX float64
		if in.props.ExpandIconPlacement == "end" {
			iconX = size.Width - r.HeaderPadR - r.IconSize
			titleX = r.HeaderPadL
		} else {
			iconX = r.HeaderPadL + r.IconGapStart
			titleX = iconX + r.IconSize + r.IconGapEnd
		}
		if !(it.ShowArrowSet && !it.ShowArrow) {
			in.paintArrow(pc, iconX+r.IconSize/2, y+headerH/2, active, r.IconColor)
		}
		in.paintText(pc, it.Label, titleX, y+headerH/2-r.FontSize*r.LineHeight/2, r.FontSize, r.Text)
		// extra（右上，抵 padR）。
		if it.Extra != "" {
			ex := size.Width - r.HeaderPadR - in.measure(it.Extra)
			in.paintText(pc, it.Extra, ex, y+headerH/2-r.FontSize*r.LineHeight/2, r.FontSize, r.IconColor)
		}
		y += headerH
		// body（展开时渲染；forceRender 隐藏态不画）。
		destroyHidden := in.props.DestroyOnHidden || in.props.DestroyInactivePanel
		renderBody := active && it.Children != ""
		if !active && it.ForceRender && !destroyHidden {
			renderBody = false
		}
		if renderBody {
			bodyH := r.ContentPadV*2 + in.bodyTextHeight(it.Children)
			if !ghost {
				rendering.FillRect(pc, 0, y, size.Width, bodyH, r.ContentBg.R, r.ContentBg.G, r.ContentBg.B, r.ContentBg.A)
				// 内容区顶边线（官方 .ant-collapse-content borderTop 1px）。
				if bordered {
					rendering.FillRect(pc, 0, y, size.Width, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
				}
			}
			in.paintText(pc, it.Children, r.ContentPadH, y+r.ContentPadV, r.FontSize, r.Text)
			y += bodyH
		}
		// 项底分隔线（官方 item borderBottom 1px；末项无；bordered 非 ghost）。
		if bordered && !ghost && idx < len(in.props.Items)-1 {
			rendering.FillRect(pc, 0, y, size.Width, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		}
	}
	// 外边框（bordered 非 ghost；圆角 8）。
	if bordered && !ghost {
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	}
}

// paintArrow draws the expand/collapse chevron（官方 anticon-right，展开转 down）。
func (in *CollapseInstance) paintArrow(pc *rendering.PaintContext, cx, cy float64, active bool, col theme.Color) {
	name := "right"
	if active {
		name = "down"
	}
	sz := in.r.IconSize
	pc.Save()
	pc.Translate(cx-sz/2, cy-sz/2)
	if !prim.PaintAntdIcon(pc, sz, name, "outlined", col, col, false) {
		path := rendering.NewPath()
		const s = 4.0
		if active {
			path.MoveTo(cx-s, cy+s/2)
			path.LineTo(cx+s, cy+s/2)
			path.LineTo(cx, cy-s)
		} else {
			path.MoveTo(cx-s, cy-s/2)
			path.LineTo(cx+s, cy-s/2)
			path.LineTo(cx, cy+s)
		}
		path.Close()
		rendering.FillPath(pc, path, col.R, col.G, col.B, col.A)
	}
	pc.RestoreCanvas()
}

func (in *CollapseInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *CollapseInstance) measure(text string) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

// Outer returns the render root.
func (in *CollapseInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *CollapseInstance) updateProps(p CollapseProps) {
	in.props = p
	if p.ActiveKeySet {
		in.active = append([]string(nil), p.ActiveKey...)
	}
	in.refresh()
}
