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

// 实现模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// ---- Icon ----

type iconStatefulWidget struct{ props IconProps }

// Icon builds an official icon as a Widget. Spin is owned by the component:
// the state registers a ticker only while motion is enabled and the icon is
// actually spinning.
func Icon(props IconProps) Widget { return iconStatefulWidget{props: props} }

func (w iconStatefulWidget) CreateState() State { return &iconState{props: w.props} }

type iconState struct {
	StateBase
	props  IconProps
	box    *IconBox
	phase  float64 // spin accumulator 0..1; State owns it (W3)
	ticker *iconSpinTicker
}

func (s *iconState) Build(ctx BuildContext) Widget {
	if s.box == nil {
		s.buildBox(ctx)
	} else {
		s.updateBox(ctx)
	}
	if s.box == nil {
		return nil
	}
	return renderObjectWidget{ro: s.box.Outer}
}

func (s *iconState) buildBox(ctx BuildContext) {
	s.disposeTicker()
	s.box = BuildIconBox(ctx.ScopeCtx(), s.props, 0, "")
	s.syncTicker(ctx)
}

func (s *iconState) updateBox(ctx BuildContext) {
	// Declarative: rebuild from the accumulated configuration. The phase is
	// State-owned and survives; the glyph re-derives from props.
	s.buildBox(ctx)
	s.box.SyncIconTransform(s.phase)
	s.box.Outer.MarkNeedsPaint()
}

func (s *iconState) syncTicker(ctx BuildContext) {
	spin := IconSpins(s.props, ctx.Motion())
	if spin && s.ticker == nil {
		s.ticker = &iconSpinTicker{state: s}
		ctx.Window().AddTicker(s.ticker)
	}
	if !spin && s.ticker != nil {
		removeStateTicker(ctx, s.ticker)
		s.ticker = nil
	}
}

func (s *iconState) Dispose() { s.disposeTicker() }

func (s *iconState) disposeTicker() {
	if s.ticker == nil {
		return
	}
	removeStateTicker(s.Context(), s.ticker)
	s.ticker = nil
}

// iconSpinTicker adapts IconInstance to the shared frame scheduler.
type iconSpinTicker struct{ state *iconState }

func (t *iconSpinTicker) Tick(dt float64) bool {
	if t == nil || t.state == nil || t.state.box == nil {
		return false
	}
	s := t.state
	if !s.props.Spin {
		return false
	}
	// Transform layer only — the inner glyph never re-records (spin perf
	// contract: rotation rides the outer transform, no subtree rebuild).
	s.phase = IconPhaseAfter(s.phase, dt)
	s.box.SyncIconTransform(s.phase)
	s.box.Outer.MarkNeedsPaint()
	return true
}

func (t *iconSpinTicker) WantsFrame() bool {
	return t != nil && t.state != nil && t.state.props.Spin
}

// ---- Typography ----// ---- Typography ----

type typographyWidget struct{ props TypographyProps }

// Typography builds one of the antd text forms as a Widget.
func Typography(props TypographyProps) Widget { return typographyWidget{props: props} }

func (w typographyWidget) Render(ctx BuildContext) rendering.RenderObject {
	p := w.props
	if p.Face == nil {
		p.Face = ctx.Face()
	}
	_, node := BuildTypography(ctx.ScopeCtx(), p)
	if node == nil {
		return nil
	}
	return node.Root
}

// ---- GestureDetector ----

// GestureDetectorProps configures tap handling for a visual subtree.
type GestureDetectorProps struct {
	OnTap     func()
	Disabled  bool
	Focusable bool
	Label     string
}

type gestureDetectorWidget struct {
	props GestureDetectorProps
	child Widget
}

// GestureDetector wraps a child with the F0 arena/pointer chain.
func GestureDetector(props GestureDetectorProps, child Widget) Widget {
	return gestureDetectorWidget{props: props, child: child}
}

func (w gestureDetectorWidget) childWidget() Widget { return w.child }

func (w gestureDetectorWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	region := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
		Disabled:  w.props.Disabled || ctx.Disabled(),
		Focusable: w.props.Focusable,
		Label:     w.props.Label,
	}, child)
	region.OnTap = w.props.OnTap
	return region
}

// ---- Opacity / ClipRRect ----

type opacityWidget struct {
	value float64
	child Widget
}

// Opacity blends a child subtree as one group.
func Opacity(value float64, child Widget) Widget {
	return opacityWidget{value: value, child: child}
}

func (w opacityWidget) childWidget() Widget { return w.child }

func (w opacityWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewOpacity(w.value, child)
}

type clipRRectWidget struct {
	radius float64
	child  Widget
}

// ClipRRect clips a child to a rounded rectangle.
func ClipRRect(radius float64, child Widget) Widget {
	return clipRRectWidget{radius: radius, child: child}
}

func (w clipRRectWidget) childWidget() Widget { return w.child }

func (w clipRRectWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewClipRRect(w.radius, child)
}

// ---- ScrollView ----

type scrollViewWidget struct{ child Widget }

// ScrollView clips and scrolls one child viewport (wheel/drag).
func ScrollView(child Widget) Widget { return scrollViewWidget{child: child} }

func (w scrollViewWidget) childWidget() Widget { return w.child }

func (w scrollViewWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	vp := rendering.NewRenderViewport(child)
	vp.ShowScrollbar = true
	if win := ctx.Window(); win != nil {
		win.addScrollable(rendering.NewScrollable(vp))
	}
	return vp
}

// updateRenderChild keeps the viewport (and its scroll offset + registered
// Scrollable) across descendant rebuilds; only the content child is swapped.
func (w scrollViewWidget) updateRenderChild(ctx BuildContext, ro rendering.RenderObject, child rendering.RenderObject) rendering.RenderObject {
	if vp, ok := ro.(*rendering.RenderViewport); ok {
		vp.SetContent(child)
		return vp
	}
	return w.renderWithChild(ctx, child)
}

// ---- Two-axis ScrollView / ScrollSticky ----

// ScrollViewBoth clips and scrolls one child on BOTH axes (wide tables).
// fixedH > 0 pins the viewport height; onScroll/onViewport 接线给调用方做
// 表头同步与虚拟窗口。
func ScrollViewBoth(child Widget, fixedH float64, onScroll func(x, y float64), onViewport func(*rendering.RenderViewport)) Widget {
	return scrollViewBothWidget{child: child, fixedH: fixedH, onScroll: onScroll, onViewport: onViewport}
}

type scrollViewBothWidget struct {
	child      Widget
	fixedH     float64
	onScroll   func(x, y float64)
	onViewport func(*rendering.RenderViewport)
}

func (w scrollViewBothWidget) childWidget() Widget { return w.child }

func (w scrollViewBothWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	vp := rendering.NewRenderViewport(child)
	vp.AllowHorizontal = true
	vp.ShowScrollbar = true
	if w.fixedH > 0 {
		vp.FixedHeight = w.fixedH
	}
	vp.OnScroll = w.onScroll
	if w.onViewport != nil {
		w.onViewport(vp)
	}
	if win := ctx.Window(); win != nil {
		win.addScrollable(rendering.NewScrollable(vp))
	}
	return vp
}

func (w scrollViewBothWidget) updateRenderChild(ctx BuildContext, ro rendering.RenderObject, child rendering.RenderObject) rendering.RenderObject {
	if vp, ok := ro.(*rendering.RenderViewport); ok {
		vp.SetContent(child)
		vp.FixedHeight = w.fixedH
		vp.OnScroll = w.onScroll
		if w.onViewport != nil {
			w.onViewport(vp)
		}
		return vp
	}
	return w.renderWithChild(ctx, child)
}

// ScrollStickyX freezes one layer horizontally against ancestor scroll (frozen columns).
func ScrollStickyX(child Widget) Widget { return scrollStickyWidget{child: child, followX: true} }

// ScrollPinY pins one layer under an ancestor viewport's visible top
// (sticky header); maxShift caps the travel (table body height).
func ScrollPinY(child Widget, maxShift float64) Widget {
	return scrollStickyWidget{child: child, pinY: true, maxShift: maxShift}
}

type scrollStickyWidget struct {
	child    Widget
	followX  bool
	pinY     bool
	maxShift float64
}

func (w scrollStickyWidget) childWidget() Widget { return w.child }

func (w scrollStickyWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return rendering.NewRenderScrollLink(child, w.followX, w.pinY, w.maxShift)
}

// ---- DecoratedBox / CustomPaint ----

type decoratedBoxWidget struct {
	spec  PrimDecorSpec
	child Widget
}

// DecoratedBox draws background/border/shadow around one child.
func DecoratedBox(spec PrimDecorSpec, child Widget) Widget {
	return decoratedBoxWidget{spec: spec, child: child}
}

func (w decoratedBoxWidget) childWidget() Widget { return w.child }

func (w decoratedBoxWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewDecoratedBox(0, 0, w.spec, child)
}

type customPaintWidget struct {
	width, height float64
	painter       PrimPainter
	boundary      bool
	child         Widget
}

// CustomPaint draws via an L1 painter; boundary=true isolates repaint.
func CustomPaint(width, height float64, painter PrimPainter, boundary bool, child Widget) Widget {
	return customPaintWidget{width: width, height: height, painter: painter, boundary: boundary, child: child}
}

func (w customPaintWidget) childWidget() Widget { return w.child }

func (w customPaintWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewCustomPaint(w.width, w.height, w.painter, w.boundary, child)
}
