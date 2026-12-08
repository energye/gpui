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
		pad := prim.NewPaddingBox(prim.EdgeInsets{Left: r.HeaderPadding, Right: r.HeaderPadding}, inner)
		box := prim.NewSizedBox(0, r.HeaderHeight, pad)
		return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.HeaderBg, FixedH: r.HeaderHeight}, box)
	case "footer":
		pad := prim.NewPaddingBox(prim.EdgeInsets{Top: r.FooterPadV, Bottom: r.FooterPadV, Left: r.FooterPadH, Right: r.FooterPadH}, inner)
		return prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.FooterBg}, pad)
	default:
		return inner
	}
}

// Sider is the collapsible side panel (stateful: trigger toggles collapse).
func Sider(props SiderProps, children ...Widget) Widget {
	return siderWidget{props: props, children: children}
}

type siderWidget struct {
	props    SiderProps
	children []Widget
}

func (w siderWidget) CreateState() State { return &siderState{props: w.props, children: w.children} }

type siderState struct {
	StateBase
	props    SiderProps
	children []Widget
	inst     *SiderInstance
}

func (s *siderState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(siderWidget); ok {
		s.props = w.props
		s.children = w.children
	}
}

func (s *siderState) Build(ctx BuildContext) Widget {
	return siderBodyWidget{st: s, props: s.props, children: s.children}
}

func (s *siderState) Dispose() { s.inst = nil }

// siderBodyWidget renders the sider through SiderInstance; the instance keeps
// collapse state and reports trigger clicks back into the State.
type siderBodyWidget struct {
	st       *siderState
	props    SiderProps
	children []Widget
}

func (w siderBodyWidget) childWidgets() []Widget { return w.children }

func (w siderBodyWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	w.props.Screens = screensFor(ctx, w.props.Screens)
	if w.st.inst == nil {
		w.st.inst = BuildSider(ctx.ScopeCtx(), w.props, children...)
		w.st.inst.SetOnChange(func() { w.st.SetState(func() {}) })
	} else {
		w.st.inst.Update(ctx.ScopeCtx(), w.props, children)
	}
	return w.st.inst.Outer()
}

// SiderInstance owns one collapsible sider with a clickable trigger.
type SiderInstance struct {
	props     SiderProps
	ctx       ScopeCtx
	collapsed bool
	children  []rendering.RenderObject
	// responsive collapse memory: re-apply only when the breakpoint result
	// changes, so a user toggle is not overwritten on every rebuild.
	respSet    bool
	respActive bool
	respPoint  Breakpoint
	trigger    rendering.Rect
	region     *behavior.InteractiveRegion
	outer      rendering.RenderObject
	onChange   func()
}

// BuildSider constructs one interactive sider (trigger click toggles collapse).
func BuildSider(ctx ScopeCtx, p SiderProps, children ...rendering.RenderObject) *SiderInstance {
	c := ctx.Normalize()
	in := &SiderInstance{props: p, ctx: c, children: children}
	in.collapsed = p.DefaultCollapsed
	if p.CollapsedSet {
		in.collapsed = p.Collapsed
	}
	in.applyResponsive()
	in.refresh()
	return in
}

// SiderBreakpointCollapsed reports whether the breakpoint puts the sider in
// the collapsed state (official max-width media query).
func SiderBreakpointCollapsed(p SiderProps) bool {
	if p.Breakpoint == "" || p.Screens == nil {
		return false
	}
	bp := Breakpoint(p.Breakpoint)
	if !BreakpointValid(bp) {
		return false
	}
	if bp == BreakpointXS {
		return p.Screens[string(BreakpointXS)]
	}
	// width below this breakpoint's min means auto-collapse.
	return !p.Screens[string(bp)]
}

// applyResponsive re-applies the breakpoint collapse only when the resolved
// state or breakpoint changes (user trigger toggles survive rebuilds).
func (in *SiderInstance) applyResponsive() {
	if in.props.Breakpoint == "" || in.props.Screens == nil {
		return
	}
	active := SiderBreakpointCollapsed(in.props)
	bp := Breakpoint(in.props.Breakpoint)
	if !in.respSet || in.respActive != active || in.respPoint != bp {
		in.collapsed = active
		in.respSet = true
		in.respActive = active
		in.respPoint = bp
		if in.props.OnBreakpoint != nil {
			in.props.OnBreakpoint(active)
		}
	}
}

// SetOnChange installs the rebuild callback fired after a trigger toggle.
func (in *SiderInstance) SetOnChange(fn func()) { in.onChange = fn }

// Update swaps props/children (external updates do not reset collapse state
// unless the caller drives it explicitly).
func (in *SiderInstance) Update(ctx ScopeCtx, p SiderProps, children []rendering.RenderObject) {
	in.ctx = ctx.Normalize()
	in.props = p
	in.children = children
	if p.CollapsedSet {
		in.collapsed = p.Collapsed
	}
	in.applyResponsive()
	in.refresh()
}

// Collapsed reports the live collapsed state.
func (in *SiderInstance) Collapsed() bool { return in.collapsed }

func (in *SiderInstance) Width() float64 { return in.width() }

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

func (in *SiderInstance) refresh() {
	r := ResolveLayout(in.ctx.Theme)
	wid := in.width()
	bg := r.SiderBg
	if SiderTheme(in.props) == "light" {
		bg = r.SiderLightBg
	}
	childItems := make([]prim.FlexItem, 0, len(in.children))
	for _, ch := range in.children {
		childItems = append(childItems, prim.FlexItem{Child: ch})
	}
	content := prim.NewFlexBoxJustify(false, 0, prim.CrossStretch, rendering.FlexJustifyStart, false, in.ctx.Dir, childItems)
	items := []prim.FlexItem{{Child: content, Flex: 1}}
	in.trigger = rendering.Rect{}
	showTrigger := in.props.Collapsible
	if in.props.TriggerSet {
		showTrigger = in.props.Trigger
	}
	if showTrigger {
		trigH := r.TriggerHeight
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
		tw := lbl.MeasureWidth(arrow)
		lbl.SetOffset(rendering.Point{X: wid/2 - tw/2, Y: trigH/2 - in.ctx.Theme.FontSize*in.ctx.Theme.LineHeight/2})
		tb := prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: r.TriggerBg, FixedW: wid, FixedH: trigH}, lbl)
		tb.SetDebugName("layout-trigger-" + in.props.TrackID)
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID + ".trigger"}, tb)
		reg.OnTapAt = func(x, y float64) { in.toggle() }
		in.region = reg
		items = append(items, prim.FlexItem{Child: reg})
	}
	col := prim.NewFlexBoxJustify(false, 0, prim.CrossStretch, rendering.FlexJustifyStart, false, in.ctx.Dir, items)
	in.outer = prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: bg, FixedW: wid}, col)
}

func (in *SiderInstance) toggle() {
	in.collapsed = !in.collapsed
	if in.props.OnCollapse != nil {
		in.props.OnCollapse(in.collapsed)
	}
	if in.onChange != nil {
		in.onChange()
	}
}

// Outer returns the sider render root.
func (in *SiderInstance) Outer() rendering.RenderObject { return in.outer }

// FooterProps2Header bridges the FooterProps→HeaderProps for the shared band widget.
func FooterProps2Header(p FooterProps) HeaderProps { return HeaderProps{TrackID: p.TrackID} }
