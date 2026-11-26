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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ---- Text ----

type textWidget struct {
	value      string
	size       float64
	color      *theme.Color
	family     string
	weight     prim.FontWeight
	hasWeight  bool
	lineHeight float64
	maxWidth   float64
	ellipsis   bool
}

// TextOption configures Text.
type TextOption func(*textWidget)

// TextSize overrides the body font size (logical px).
func TextSize(px float64) TextOption {
	return func(w *textWidget) { w.size = px }
}

// TextColor overrides the text color.
func TextColor(c theme.Color) TextOption {
	return func(w *textWidget) { w.color = &c }
}

// TextFamily selects a named family (code blocks use the code face).
func TextWeight(weight prim.FontWeight) TextOption {
	return func(w *textWidget) { w.weight, w.hasWeight = weight, true }
}

func TextFamily(family string) TextOption {
	return func(w *textWidget) { w.family = family }
}

// TextLineHeight sets an explicit CSS line-height multiplier（heading 面：
// Result title lineHeightHeading3 等；0/未设 = seed 默认）.
// TextMaxWidth constrains the run width (CSS max-width semantics).
func TextMaxWidth(px float64) TextOption {
	return func(w *textWidget) { w.maxWidth = px }
}

// TextEllipsis truncates with an ellipsis at max-width (single-line).
func TextEllipsis() TextOption {
	return func(w *textWidget) { w.ellipsis = true }
}

func TextLineHeight(mult float64) TextOption {
	return func(w *textWidget) { w.lineHeight = mult }
}

// Text builds a single-style text run.
func Text(value string, opts ...TextOption) Widget {
	w := textWidget{value: value}
	for _, opt := range opts {
		if opt != nil {
			opt(&w)
		}
	}
	return w
}

func (w textWidget) Render(ctx BuildContext) rendering.RenderObject {
	st := prim.TextStyle{}
	if w.size > 0 {
		st.FontSize = w.size
	}
	if w.color != nil {
		st.Color = *w.color
		st.HasColor = true
	}
	if w.family != "" {
		st.Family = w.family
	}
	if w.hasWeight {
		st.Weight = w.weight
	}
	lp := prim.LabelProps{Text: w.value, Style: st, Seed: ctx.Theme(), Face: ctx.Face()}
	// antd 全局 body line-height = lineHeight token（1.5714）：文本默认继承它，
	// 与 CSS 语义一致；显式 TextLineHeight 覆盖优先。此前默认走字体原生行高，
	// 导致内容块（Statistic/Timeline/Result…）比官方矮。
	if w.lineHeight > 0 {
		lp.LineMult = w.lineHeight
	} else if ctx.Theme().LineHeight > 0 {
		lp.LineMult = ctx.Theme().LineHeight
	}
	if w.maxWidth > 0 {
		lp.MaxWidth = w.maxWidth
	}
	if w.ellipsis {
		lp.MaxLines = 1
		lp.Ellipsis = true
	}
	return prim.NewLabel(lp)
}

// ---- Row / Column ----

type flexWidget struct {
	horizontal bool
	spacing    float64
	mainMin    bool
	children   []Widget
}

// Column stacks children vertically.
func Column(children ...Widget) Widget {
	return flexWidget{children: children}
}

// Row lays children out horizontally.
func Row(children ...Widget) Widget {
	return flexWidget{horizontal: true, children: children}
}

// ColumnMin is Column with MainAxisSize.min (height shrinks to content).
func ColumnMin(children ...Widget) Widget {
	return flexWidget{mainMin: true, children: children}
}

// RowMin is Row with MainAxisSize.min (width shrinks to content).
func RowMin(children ...Widget) Widget {
	return flexWidget{horizontal: true, mainMin: true, children: children}
}

// ColumnSpacing / RowSpacing add logical-pixel gaps between children.
func ColumnSpacing(spacing float64, children ...Widget) Widget {
	return flexWidget{spacing: spacing, children: children}
}

// RowSpacing adds logical-pixel gaps between children.
func RowSpacing(spacing float64, children ...Widget) Widget {
	return flexWidget{horizontal: true, spacing: spacing, children: children}
}

// ColumnSpacingMin is ColumnSpacing with MainAxisSize.min.
func ColumnSpacingMin(spacing float64, children ...Widget) Widget {
	return flexWidget{spacing: spacing, mainMin: true, children: children}
}

// RowSpacingMin is RowSpacing with MainAxisSize.min.
func RowSpacingMin(spacing float64, children ...Widget) Widget {
	return flexWidget{horizontal: true, spacing: spacing, mainMin: true, children: children}
}

func (w flexWidget) childWidgets() []Widget { return w.children }

func (w flexWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	cross := prim.CrossStart
	if w.mainMin {
		return prim.NewFlexBoxMin(w.horizontal, w.spacing, cross, ctx.Dir(), children)
	}
	return prim.NewFlexBox(w.horizontal, w.spacing, cross, ctx.Dir(), children)
}

// ---- Padding / Center / SizedBox ----

// EdgeInsets is a four-side logical-pixel inset.
type EdgeInsets = prim.EdgeInsets

// EdgeInsetsAll applies the same inset on all four sides.
func EdgeInsetsAll(v float64) EdgeInsets {
	return EdgeInsets{Left: v, Top: v, Right: v, Bottom: v}
}

// EdgeInsetsSymmetric applies horizontal/vertical insets.
func EdgeInsetsSymmetric(horizontal, vertical float64) EdgeInsets {
	return EdgeInsets{Left: horizontal, Top: vertical, Right: horizontal, Bottom: vertical}
}

// EdgeInsetsOnly applies per-side insets.
func EdgeInsetsOnly(left, top, right, bottom float64) EdgeInsets {
	return EdgeInsets{Left: left, Top: top, Right: right, Bottom: bottom}
}

type paddingWidget struct {
	insets EdgeInsets
	child  Widget
}

// Padding insets one child.
func Padding(insets EdgeInsets, child Widget) Widget {
	return paddingWidget{insets: insets, child: child}
}

func (w paddingWidget) childWidget() Widget { return w.child }

func (w paddingWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewPaddingBox(w.insets, child)
}

type centerWidget struct{ child Widget }

// Center positions its child at the center of the available space.
func Center(child Widget) Widget { return centerWidget{child: child} }

func (w centerWidget) childWidget() Widget { return w.child }

func (w centerWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.Center(child)
}

type sizedBoxWidget struct {
	width, height float64
	child         Widget
}

// SizedBox pins a box size; zero means unconstrained on that axis.
func SizedBox(width, height float64, child Widget) Widget {
	return sizedBoxWidget{width: width, height: height, child: child}
}

func (w sizedBoxWidget) childWidget() Widget { return w.child }

func (w sizedBoxWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewSizedBox(w.width, w.height, child)
}

// ---- Stack / Positioned ----

type stackWidget struct{ children []Widget }

// Stack layers children at origin; Positioned children keep explicit offsets.
func Stack(children ...Widget) Widget { return stackWidget{children: children} }

func (w stackWidget) childWidgets() []Widget { return w.children }

func (w stackWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	items := make([]prim.StackChild, len(w.children))
	for i, cw := range w.children {
		item := prim.StackChild{}
		if i < len(children) {
			item.Child = children[i]
		}
		if p, ok := cw.(positionedWidget); ok {
			item.Positioned = true
			item.X, item.Y = p.left, p.top
			item.Width, item.Height = p.width, p.height
		}
		items[i] = item
	}
	return prim.NewStackBox(items)
}

type positionedWidget struct {
	left, top     float64
	width, height float64
	child         Widget
}

// Positioned places child at (left, top) inside a Stack; width/height 0 wraps
// the child.
func Positioned(left, top float64, child Widget) Widget {
	return positionedWidget{left: left, top: top, child: child}
}

// PositionedSize places child with an explicit size inside a Stack.
func PositionedSize(left, top, width, height float64, child Widget) Widget {
	return positionedWidget{left: left, top: top, width: width, height: height, child: child}
}

func (w positionedWidget) Build(ctx BuildContext) Widget {
	if w.width > 0 || w.height > 0 {
		return SizedBox(w.width, w.height, w.child)
	}
	return w.child
}
