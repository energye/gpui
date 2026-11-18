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

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// ---- Icon ----

type iconWidget struct{ props IconProps }

// Icon builds an official icon as a Widget (static; spin ticker is P4).
func Icon(props IconProps) Widget { return iconWidget{props: props} }

func (w iconWidget) Render(ctx BuildContext) rendering.RenderObject {
	box := BuildIconBox(ctx.ScopeCtx(), w.props, 0, "")
	if box == nil {
		return nil
	}
	return box.Outer
}

// ---- Typography ----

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
	if win := ctx.Window(); win != nil {
		win.addScrollable(rendering.NewScrollable(vp))
	}
	return vp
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
