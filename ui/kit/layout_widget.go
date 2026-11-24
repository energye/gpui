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

// layout_widget.go — Layout 布局骨架（官方 Layout/Header/Sider/Content/Footer）。
// Layout=纵向列（含 Sider 时其子区横向排）；Header 深色高 64；Sider 深色可折叠
// 侧栏（宽 200/收起 80 + trigger）；Footer 布局底色。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Layout is the page layout root (vertical column).
func Layout(props LayoutProps, children ...Widget) Widget {
	return layoutRootWidget{props: props, children: children}
}

type layoutRootWidget struct {
	props    LayoutProps
	children []Widget
}

func (w layoutRootWidget) childWidgets() []Widget { return w.children }

func (w layoutRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	r := ResolveLayout(ctx.Theme())
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	// hasSider=true：Layout 子区横向排（Sider 在左）；否则纵向列。铺满底色。
	horizontal := w.props.HasSider
	cross := prim.CrossStretch
	f := prim.NewFlexBoxJustify(horizontal, 0, cross, rendering.FlexJustifyStart, false, ctx.Dir(), items)
	return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.BodyBg}, f)
}

// Header is the top bar (height 64, dark bg).
func Header(props HeaderProps, children ...Widget) Widget {
	return layoutBandWidget{kind: "header", props: props, children: children}
}

// Footer is the bottom bar (layout bg, vertical padding).
func Footer(props FooterProps, children ...Widget) Widget {
	return layoutBandWidget{kind: "footer", props: FooterProps2Header(props), children: children}
}

// Content is the main content area.
func Content(props ContentProps, children ...Widget) Widget {
	return layoutBandWidget{kind: "content", props: HeaderProps{TrackID: props.TrackID}, children: children}
}

type layoutBandWidget struct {
	kind     string
	props    HeaderProps
	children []Widget
}

func (w layoutBandWidget) childWidgets() []Widget { return w.children }

func (w layoutBandWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	r := ResolveLayout(ctx.Theme())
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	inner := prim.NewFlexBoxJustify(true, 0, prim.CrossCenter, rendering.FlexJustifyStart, false, ctx.Dir(), items)
	switch w.kind {
	case "header":
		box := prim.NewSizedBox(0, r.HeaderHeight, inner)
		return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.HeaderBg, FixedH: r.HeaderHeight}, box)
	case "footer":
		pad := prim.NewPaddingBox(prim.EdgeInsets{Top: r.FooterPadV, Bottom: r.FooterPadV, Left: r.FooterPadH, Right: r.FooterPadH}, inner)
		return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.FooterBg}, pad)
	default:
		return prim.NewPaddingBox(prim.EdgeInsets{Top: 24, Right: 24, Bottom: 24, Left: 24}, inner)
	}
}

// Sider is the collapsible side panel.
func Sider(props SiderProps, children ...Widget) Widget {
	return layoutSiderWidget{props: props, children: children}
}

type layoutSiderWidget struct {
	props    SiderProps
	children []Widget
}

func (w layoutSiderWidget) childWidgets() []Widget { return w.children }

func (w layoutSiderWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	r := ResolveLayout(ctx.Theme())
	p := w.props
	collapsed := p.DefaultCollapsed
	if p.CollapsedSet {
		collapsed = p.Collapsed
	}
	wid := p.Width
	if wid <= 0 {
		wid = 200
	}
	if collapsed {
		wid = p.CollapsedWidth
		if wid <= 0 {
			wid = 80
		}
	}
	bg := r.SiderBg
	if SiderTheme(p) == "light" {
		bg = r.SiderLightBg
	}
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	col := prim.NewFlexBoxJustify(false, 0, prim.CrossStretch, rendering.FlexJustifyStart, false, ctx.Dir(), items)
	box := prim.NewSizedBox(wid, 0, col)
	return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: bg, FixedW: wid}, box)
}

// SiderInstance owns one collapsible sider with a clickable trigger.
// Collapsible/ReverseArrow/OnCollapse drive the trigger bar and toggle.
type SiderInstance struct {
	props     SiderProps
	ctx       ScopeCtx
	collapsed bool
	trigger   rendering.Rect
	region    *behavior.InteractiveRegion
	face      *rendering.AbsoluteBox
	outer     rendering.RenderObject
}

// BuildSider constructs one interactive sider (click trigger toggles collapse).
func BuildSider(ctx ScopeCtx, p SiderProps, children ...rendering.RenderObject) *SiderInstance {
	c := ctx.Normalize()
	in := &SiderInstance{props: p, ctx: c}
	in.collapsed = p.DefaultCollapsed
	if p.CollapsedSet {
		in.collapsed = p.Collapsed
	}
	in.refresh(children)
	return in
}

// Collapsed reports the live collapsed state.
func (in *SiderInstance) Collapsed() bool { return in.collapsed }

func (in *SiderInstance) width() float64 {
	wid := in.props.Width
	if wid <= 0 {
		wid = 200
	}
	if in.collapsed {
		wid = in.props.CollapsedWidth
		if wid <= 0 {
			wid = 80
		}
	}
	return wid
}

func (in *SiderInstance) refresh(children []rendering.RenderObject) {
	r := ResolveLayout(in.ctx.Theme)
	wid := in.width()
	bg := r.SiderBg
	if SiderTheme(in.props) == "light" {
		bg = r.SiderLightBg
	}
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	col := prim.NewFlexBoxJustify(false, 0, prim.CrossStretch, rendering.FlexJustifyStart, false, in.ctx.Dir, items)
	h := in.ctx.Theme.ControlHeight * 6
	// trigger 条（可收起时显示在底部；reverseArrow 决定箭头方向）。
	trigH := 0.0
	if in.props.Collapsible {
		trigH = r.TriggerHeight
		in.trigger = rendering.Rect{Min: rendering.Point{X: 0, Y: h - trigH}, Max: rendering.Point{X: wid, Y: h}}
	}
	canvas := rendering.NewAbsoluteBox(wid, h)
	canvas.Place(prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: bg, FixedW: wid}, col), 0, 0)
	if trigH > 0 {
		arrow := "«"
		if in.collapsed {
			arrow = "»"
		}
		if in.props.ReverseArrow {
			if in.collapsed {
				arrow = "«"
			} else {
				arrow = "»"
			}
		}
		lbl := prim.NewLabel(prim.LabelProps{Text: arrow, Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Color: r.TriggerColor, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		lbl.SetOffset(rendering.Point{X: wid/2 - 4, Y: h - trigH + trigH/2 - in.ctx.Theme.FontSize/2})
		tb := prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.TriggerBg, FixedW: wid, FixedH: trigH}, lbl)
		canvas.Place(tb, 0, h-trigH)
	}
	in.face = canvas
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, canvas)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

func (in *SiderInstance) onTapAt(x, y float64) {
	if !in.props.Collapsible || in.trigger.Max.X <= 0 {
		return
	}
	if rectContains(in.trigger, x, y) {
		in.collapsed = !in.collapsed
		if in.props.OnCollapse != nil {
			in.props.OnCollapse(in.collapsed)
		}
		in.refresh(in.region.Children())
	}
}

// Outer returns the sider render root.
func (in *SiderInstance) Outer() rendering.RenderObject { return in.outer }

// FooterProps2Header bridges the FooterProps→HeaderProps for the shared band widget.
func FooterProps2Header(p FooterProps) HeaderProps { return HeaderProps{TrackID: p.TrackID} }

