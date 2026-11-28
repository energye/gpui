//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import (
	"github.com/energye/gpui/render"
)

// FlexAlign selects cross-axis placement inside a flex container.
type FlexAlign int

const (
	// FlexAlignStart packs children at the cross start.
	FlexAlignStart FlexAlign = iota
	// FlexAlignCenter centers children on the cross axis.
	FlexAlignCenter
	// FlexAlignStretch stretches children to the container cross extent.
	FlexAlignStretch
)

// FlexJustify selects main-axis distribution (CSS justify-content /
// Flutter MainAxisAlignment).
type FlexJustify int

const (
	// FlexJustifyStart packs children at the main start (default).
	FlexJustifyStart FlexJustify = iota
	// FlexJustifyCenter centers the run on the main axis.
	FlexJustifyCenter
	// FlexJustifyEnd packs children at the main end.
	FlexJustifyEnd
	// FlexJustifySpaceBetween puts equal space between children.
	FlexJustifySpaceBetween
	// FlexJustifySpaceAround puts half-space at the ends, full between.
	FlexJustifySpaceAround
	// FlexJustifySpaceEvenly puts equal space around every child.
	FlexJustifySpaceEvenly
)

// FlexSpec is one flex child. FixedW/FixedH carry the measured natural size
// of a non-flex child; Flex > 0 shares leftover main space; Tight mirrors
// Expanded (must fill share) versus Flexible (may be smaller); IsSpacer marks
// empty space with no content.
type FlexSpec struct {
	FixedW, FixedH float64
	Flex           int
	Tight          bool
	IsSpacer       bool
}

// FlexPlacement is the computed geometry of one flex child.
type FlexPlacement struct {
	W, H float64
	X, Y float64
}

// FlexResult is the full flex geometry: outer size plus per-child boxes.
type FlexResult struct {
	Outer Size
	Boxes []FlexPlacement
}

// ComputeFlexLayout computes Row (horizontal=true) or Column geometry.
// mainMax/crossMax come from the parent constraints; spacing is logical px;
// rtl mirrors a Row's child order. justify distributes leftover main space
// when no flex child consumes it (CSS justify-content).
func ComputeFlexLayout(horizontal bool, mainMax, crossMax, spacing float64, rtl bool, cross FlexAlign, justify FlexJustify, items []FlexSpec) FlexResult {
	if spacing < 0 {
		spacing = 0
	}
	if mainMax >= Unbounded/2 {
		mainMax = 1e9
	}
	bounded := mainMax < 1e9/2
	n := len(items)
	sizes := make([]FlexPlacement, n)
	var usedMain float64
	var totalFlex float64
	isFlex := make([]bool, n)
	for i, it := range items {
		if it.Flex > 0 {
			isFlex[i] = true
			totalFlex += float64(it.Flex)
			continue
		}
		if horizontal {
			sizes[i] = FlexPlacement{W: it.FixedW, H: it.FixedH}
			usedMain += it.FixedW
		} else {
			sizes[i] = FlexPlacement{W: it.FixedW, H: it.FixedH}
			usedMain += it.FixedH
		}
	}
	gaps := 0.0
	if n > 1 {
		gaps = spacing * float64(n-1)
	}
	leftover := 0.0
	if bounded {
		leftover = mainMax - usedMain - gaps
		if leftover < 0 {
			leftover = 0
		}
	}
	for i, it := range items {
		if !isFlex[i] {
			continue
		}
		share := 0.0
		if totalFlex > 0 {
			share = leftover * float64(it.Flex) / totalFlex
		}
		if horizontal {
			sizes[i].W = share
			if !it.IsSpacer {
				sizes[i].H = it.FixedH // 交叉尺寸来自预测量
			}
		} else {
			sizes[i].H = share
			if !it.IsSpacer {
				sizes[i].W = it.FixedW
			}
		}
	}
	// Cross extent = max measured cross (含 flex 子项的预测量)。
	crossUsed := 0.0
	for i, it := range items {
		if isFlex[i] && it.IsSpacer {
			continue
		}
		c := it.FixedH
		if !horizontal {
			c = it.FixedW
		}
		if c > crossUsed {
			crossUsed = c
		}
	}
	if cross == FlexAlignStretch && crossMax < Unbounded/2 {
		crossUsed = crossMax
	}
	mainUsed := gaps
	for i, it := range items {
		if isFlex[i] {
			if horizontal {
				mainUsed += sizes[i].W
			} else {
				mainUsed += sizes[i].H
			}
		} else if horizontal {
			mainUsed += it.FixedW
		} else {
			mainUsed += it.FixedH
		}
	}
	var outer Size
	if horizontal {
		w := mainUsed
		if bounded {
			w = mainMax
		}
		outer = Size{Width: w, Height: crossUsed}
	} else {
		h := mainUsed
		if bounded {
			h = mainMax
		}
		outer = Size{Width: crossUsed, Height: h}
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if horizontal && rtl {
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	}
	// Justify: distribute leftover main space among children (CSS
	// justify-content). Only meaningful when bounded and no flex child ate it.
	startOffset := 0.0
	extraGap := 0.0
	if bounded && n > 0 {
		free := mainMax - mainUsed
		if free < 0 {
			free = 0
		}
		switch justify {
		case FlexJustifyCenter:
			startOffset = free / 2
		case FlexJustifyEnd:
			startOffset = free
		case FlexJustifySpaceBetween:
			if n > 1 {
				extraGap = free / float64(n-1)
			}
		case FlexJustifySpaceAround:
			extraGap = free / float64(n)
			startOffset = extraGap / 2
		case FlexJustifySpaceEvenly:
			extraGap = free / float64(n+1)
			startOffset = extraGap
		}
	}
	cursor := startOffset
	crossExtent := outer.Height
	if !horizontal {
		crossExtent = outer.Width
	}
	for _, oi := range order {
		if horizontal {
			sizes[oi].X = cursor
			sizes[oi].Y = crossOffset(cross, crossExtent, sizes[oi].H)
			cursor += sizes[oi].W + spacing + extraGap
		} else {
			sizes[oi].Y = cursor
			sizes[oi].X = crossOffset(cross, crossExtent, sizes[oi].W)
			cursor += sizes[oi].H + spacing + extraGap
		}
	}
	return FlexResult{Outer: outer, Boxes: sizes}
}

func crossOffset(cross FlexAlign, extent, child float64) float64 {
	if cross == FlexAlignCenter && extent > child {
		return (extent - child) / 2
	}
	return 0
}

// StackSpec is one stack layer. Positioned layers carry explicit offsets and
// optional sizes (<= 0 wraps content); others stack at origin.
type StackSpec struct {
	W, H       float64
	Positioned bool
	X, Y       float64
	Width      float64
	Height     float64
}

// StackResult is the stack outer size plus per-layer offsets.
type StackResult struct {
	Outer Size
	Boxes []FlexPlacement
}

// StackedSpec wraps a normal layer at origin.
func StackedSpec(w, h float64) StackSpec { return StackSpec{W: w, H: h} }

// PositionedSpec wraps a layer with explicit offsets and optional size.
func PositionedSpec(w, h, x, y, pw, ph float64) StackSpec {
	return StackSpec{W: w, H: h, Positioned: true, X: x, Y: y, Width: pw, Height: ph}
}

// ComputeStackLayout sizes to the largest non-positioned layer; positioned
// layers keep their offsets.
func ComputeStackLayout(parent Constraints, layers []StackSpec) StackResult {
	var maxW, maxH float64
	for _, l := range layers {
		if l.Positioned {
			continue
		}
		if l.W > maxW {
			maxW = l.W
		}
		if l.H > maxH {
			maxH = l.H
		}
	}
	outer := parent.Tighten(Size{Width: maxW, Height: maxH})
	boxes := make([]FlexPlacement, len(layers))
	for i, l := range layers {
		if !l.Positioned {
			boxes[i] = FlexPlacement{W: l.W, H: l.H}
			continue
		}
		w, h := l.Width, l.Height
		if w <= 0 {
			w = l.W
		}
		if h <= 0 {
			h = l.H
		}
		boxes[i] = FlexPlacement{W: w, H: h, X: l.X, Y: l.Y}
	}
	return StackResult{Outer: outer, Boxes: boxes}
}

// FlexItem is one child of RenderFlex.
type FlexItem struct {
	Child    RenderObject
	Flex     int
	Tight    bool
	IsSpacer bool
}

// RenderFlex is a Row/Column container: fixed children are measured with
// loose constraints, flex children share the bounded main axis.
type RenderFlex struct {
	Base
	Horizontal bool
	Spacing    float64
	Align      FlexAlign
	// Justify distributes leftover main space (CSS justify-content). Default
	// FlexJustifyStart keeps the historical pack-at-start behavior.
	Justify FlexJustify
	RTL     bool
	// MainMin sizes the main axis to content (Flutter MainAxisSize.min).
	// The default fills a bounded main axis.
	MainMin bool
	// Wrap flows children into multiple runs when the main axis overflows
	// (CSS flex-wrap: wrap). Ignored when unbounded on the main axis.
	Wrap  bool
	items []FlexItem
}

// NewRenderFlex builds a flex container. Nil children are skipped.
func NewRenderFlex(horizontal bool, spacing float64, align FlexAlign, rtl bool, items []FlexItem) *RenderFlex {
	f := &RenderFlex{Horizontal: horizontal, Spacing: spacing, Align: align, RTL: rtl}
	f.Init(f)
	for _, it := range items {
		if it.Child == nil {
			continue
		}
		f.items = append(f.items, it)
		f.AddChild(it.Child)
	}
	return f
}

// Layout implements RenderObject.
func (f *RenderFlex) Layout(c Constraints) Size {
	if sz, ok := f.LayoutSkipIfClean(c); ok {
		return sz
	}
	// Flutter RenderFlex.performLayout: non-flex children measure with an
	// unconstrained MAIN axis — nested Row/Column shrink-wraps to content
	// instead of stretching to the parent's max（否则嵌套 Flex 的布局宽被
	// 记成自然宽，flex share 被吃光、固定子项排到队首——typography 操作符
	// 行实测）。Flex children get the leftover below; cross axis stays bounded.
	inner := Constraints{MinWidth: 0, MinHeight: 0}
	if f.Horizontal {
		inner.MaxWidth = Unbounded
		inner.MaxHeight = c.MaxHeight
	} else {
		inner.MaxWidth = c.MaxWidth
		inner.MaxHeight = Unbounded
	}
	specs := make([]FlexSpec, len(f.items))
	for i, it := range f.items {
		if ManualLayoutOf(it.Child) {
			specs[i] = FlexSpec{Flex: it.Flex, Tight: it.Tight, IsSpacer: it.IsSpacer}
			continue
		}
		// Flutter performLayout：flex 子项先按"主轴无界、交叉轴随父"测一次，
		// 取交叉尺寸；否则仅含 flex 子项的容器交叉尺寸恒 0（Alert section
		// flex:1 → 根高塌成 padding 16；Timeline 同类）。
		sz := it.Child.Layout(inner)
		specs[i] = FlexSpec{Flex: it.Flex, Tight: it.Tight, IsSpacer: it.IsSpacer,
			FixedW: sz.Width, FixedH: sz.Height}
	}
	mainMax, crossMax := c.MaxWidth, c.MaxHeight
	if !f.Horizontal {
		mainMax, crossMax = c.MaxHeight, c.MaxWidth
	}
	if f.Wrap && mainMax < Unbounded/2 {
		return f.layoutWrap(c, mainMax, crossMax)
	}
	res := ComputeFlexLayout(f.Horizontal, mainMax, crossMax, f.Spacing, f.RTL, f.Align, f.Justify, specs)
	if f.MainMin {
		used := 0.0
		for i := range res.Boxes {
			if f.Horizontal {
				used += res.Boxes[i].W
			} else {
				used += res.Boxes[i].H
			}
		}
		if len(res.Boxes) > 1 {
			used += f.Spacing * float64(len(res.Boxes)-1)
		}
		if f.Horizontal {
			res.Outer.Width = used
		} else {
			res.Outer.Height = used
		}
	}
	out := c.Tighten(res.Outer)
	f.setSize(out)
	for i, it := range f.items {
		if ManualLayoutOf(it.Child) {
			continue
		}
		box := res.Boxes[i]
		if it.Flex > 0 && !it.IsSpacer && it.Child != nil {
			var cc Constraints
			if f.Horizontal {
				mainMin := 0.0
				if it.Tight {
					mainMin = box.W
				}
				crossMin, crossLimit := 0.0, crossMax
				if f.Align == FlexAlignStretch {
					crossMin, crossLimit = res.Outer.Height, res.Outer.Height
				}
				cc = Constraints{MinWidth: mainMin, MaxWidth: box.W, MinHeight: crossMin, MaxHeight: crossLimit}
			} else {
				mainMin := 0.0
				if it.Tight {
					mainMin = box.H
				}
				crossMin, crossLimit := 0.0, crossMax
				if f.Align == FlexAlignStretch {
					crossMin, crossLimit = res.Outer.Width, res.Outer.Width
				}
				cc = Constraints{MinWidth: crossMin, MaxWidth: crossLimit, MinHeight: mainMin, MaxHeight: box.H}
			}
			it.Child.Layout(cc)
			if f.Horizontal && f.Align == FlexAlignCenter {
				box.Y = (res.Outer.Height - it.Child.Size().Height) / 2
			}
			if !f.Horizontal && f.Align == FlexAlignCenter {
				box.X = (res.Outer.Width - it.Child.Size().Width) / 2
			}
		}
		// Flutter RenderFlex: align-items stretch applies to fixed children
		// too (not only flex:1 ones) — a non-flex child keeps its natural main
		// size and is re-laid out tight on the cross axis (Layout with Sider
		// in an auto-height row: sider must fill the row height).
		if it.Flex == 0 && !it.IsSpacer && it.Child != nil && f.Align == FlexAlignStretch {
			sz := it.Child.Size()
			if f.Horizontal && sz.Height != res.Outer.Height {
				it.Child.Layout(Constraints{MinWidth: sz.Width, MaxWidth: sz.Width, MinHeight: res.Outer.Height, MaxHeight: res.Outer.Height})
			} else if !f.Horizontal && sz.Width != res.Outer.Width {
				it.Child.Layout(Constraints{MinWidth: res.Outer.Width, MaxWidth: res.Outer.Width, MinHeight: sz.Height, MaxHeight: sz.Height})
			}
		}
		if it.Child != nil {
			it.Child.SetOffset(Point{X: box.X, Y: box.Y})
		}
	}
	f.RememberConstraints(c)
	f.clearLayoutDirty()
	return out
}

// layoutWrap flows fixed-size children into runs along the main axis and
// stacks runs along the cross axis (CSS flex-wrap: wrap). Flex shares are not
// honored in wrap mode (children keep natural size, matching antd Flex wrap).
func (f *RenderFlex) layoutWrap(c Constraints, mainMax, crossMax float64) Size {
	inner := Constraints{MinWidth: 0, MinHeight: 0}
	if f.Horizontal {
		inner.MaxWidth = Unbounded
		inner.MaxHeight = c.MaxHeight
	} else {
		inner.MaxWidth = c.MaxWidth
		inner.MaxHeight = Unbounded
	}
	n := len(f.items)
	main := make([]float64, n)
	cross := make([]float64, n)
	for i, it := range f.items {
		if it.Child == nil {
			continue
		}
		sz := it.Child.Layout(inner)
		if f.Horizontal {
			main[i], cross[i] = sz.Width, sz.Height
		} else {
			main[i], cross[i] = sz.Height, sz.Width
		}
	}
	type run struct{ start, end int }
	var runs []run
	start := 0
	cur := 0.0
	for i := 0; i < n; i++ {
		need := main[i]
		if i > start {
			need += f.Spacing
		}
		if i > start && cur+need > mainMax {
			runs = append(runs, run{start, i})
			start = i
			cur = main[i]
			continue
		}
		if i > start {
			cur += f.Spacing
		}
		cur += main[i]
	}
	if start < n {
		runs = append(runs, run{start, n})
	}
	var mainExtent, crossExtent float64
	for _, r := range runs {
		runMain, runCross := 0.0, 0.0
		for i := r.start; i < r.end; i++ {
			runMain += main[i]
			if cross[i] > runCross {
				runCross = cross[i]
			}
		}
		if r.end-r.start > 1 {
			runMain += f.Spacing * float64(r.end-r.start-1)
		}
		if runMain > mainExtent {
			mainExtent = runMain
		}
		crossExtent += runCross
	}
	crossExtent += f.Spacing * float64(maxInt(0, len(runs)-1))
	var outer Size
	if f.Horizontal {
		outer = c.Tighten(Size{Width: mainMax, Height: crossExtent})
	} else {
		outer = c.Tighten(Size{Width: crossExtent, Height: mainMax})
	}
	f.setSize(outer)
	runY := 0.0
	for _, r := range runs {
		runMain, runCross := 0.0, 0.0
		for i := r.start; i < r.end; i++ {
			runMain += main[i]
			if cross[i] > runCross {
				runCross = cross[i]
			}
		}
		count := r.end - r.start
		gaps := 0.0
		if count > 1 {
			gaps = f.Spacing * float64(count-1)
		}
		free := mainMax - runMain - gaps
		if free < 0 {
			free = 0
		}
		off, extra := 0.0, 0.0
		switch f.Justify {
		case FlexJustifyCenter:
			off = free / 2
		case FlexJustifyEnd:
			off = free
		case FlexJustifySpaceBetween:
			if count > 1 {
				extra = free / float64(count-1)
			}
		case FlexJustifySpaceAround:
			extra = free / float64(count)
			off = extra / 2
		case FlexJustifySpaceEvenly:
			extra = free / float64(count+1)
			off = extra
		}
		cursor := off
		for i := r.start; i < r.end; i++ {
			it := f.items[i]
			var x, y float64
			if f.Horizontal {
				x = cursor
				y = runY
				if f.Align == FlexAlignCenter && runCross > cross[i] {
					y += (runCross - cross[i]) / 2
				}
			} else {
				y = cursor
				x = runY
				if f.Align == FlexAlignCenter && runCross > cross[i] {
					x += (runCross - cross[i]) / 2
				}
			}
			if it.Child != nil {
				it.Child.SetOffset(Point{X: x, Y: y})
			}
			cursor += main[i] + f.Spacing + extra
		}
		runY += runCross + f.Spacing
	}
	f.RememberConstraints(c)
	f.clearLayoutDirty()
	return outer
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Paint implements RenderObject.
func (f *RenderFlex) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !f.NeedsPaint() && !SubtreeNeedsPaint(f) {
		return
	}
	pc.NotePaintVisit()
	if !pc.CompositeOnly || f.NeedsPaint() {
		for _, ch := range f.Children() {
			off := ch.Offset()
			if pc.HasViewportClip && cullChild(pc, off, ch.Size()) {
				continue
			}
			ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
		}
		f.clearPaintDirty()
		return
	}
	for _, ch := range f.Children() {
		if !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
			continue
		}
		off := ch.Offset()
		if pc.HasViewportClip && cullChild(pc, off, ch.Size()) {
			continue
		}
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
}

// Record implements Recordable: no own content; children at their offsets.
func (f *RenderFlex) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || f == nil {
		return
	}
	recordChildrenInto(rec, f, ox, oy, scale)
}

// HitTest implements RenderObject (children front-to-back reverse).
func (f *RenderFlex) HitTest(p Point) RenderObject {

	kids := f.Children()
	for i := len(kids) - 1; i >= 0; i-- {
		ch := kids[i]
		off := ch.Offset()
		if hit := ch.HitTest(Point{X: p.X - off.X, Y: p.Y - off.Y}); hit != nil {
			return hit
		}
	}
	sz := f.Size()
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return f
	}
	return nil
}

// StackItem is one child of RenderStack.
type StackItem struct {
	Child      RenderObject
	Positioned bool
	X, Y       float64
	Width      float64
	Height     float64
}

// RenderStack layers children; non-positioned children size the stack and
// paint at origin, positioned children keep explicit offsets.
type RenderStack struct {
	Base
	items []StackItem
}

// NewRenderStack builds a stack container. Nil children are skipped.
func NewRenderStack(items []StackItem) *RenderStack {
	s := &RenderStack{}
	s.Init(s)
	for _, it := range items {
		if it.Child == nil {
			continue
		}
		s.items = append(s.items, it)
		s.AddChild(it.Child)
	}
	return s
}

// Layout implements RenderObject.
func (s *RenderStack) Layout(c Constraints) Size {
	if sz, ok := s.LayoutSkipIfClean(c); ok {
		return sz
	}
	inner := Constraints{MinWidth: 0, MaxWidth: c.MaxWidth, MinHeight: 0, MaxHeight: c.MaxHeight}
	specs := make([]StackSpec, len(s.items))
	for i, it := range s.items {
		if ManualLayoutOf(it.Child) {
			specs[i] = StackedSpec(it.Child.Size().Width, it.Child.Size().Height)
			continue
		}
		var sz Size
		if it.Positioned && (it.Width > 0 || it.Height > 0) {
			cc := Constraints{MinWidth: 0, MaxWidth: inner.MaxWidth, MinHeight: 0, MaxHeight: inner.MaxHeight}
			if it.Width > 0 {
				cc.MinWidth, cc.MaxWidth = it.Width, it.Width
			}
			if it.Height > 0 {
				cc.MinHeight, cc.MaxHeight = it.Height, it.Height
			}
			sz = it.Child.Layout(cc)
		} else {
			sz = it.Child.Layout(inner)
		}
		if it.Positioned {
			specs[i] = PositionedSpec(sz.Width, sz.Height, it.X, it.Y, it.Width, it.Height)
		} else {
			specs[i] = StackedSpec(sz.Width, sz.Height)
		}
	}
	res := ComputeStackLayout(c, specs)
	out := c.Tighten(res.Outer)
	s.setSize(out)
	for i, it := range s.items {
		if ManualLayoutOf(it.Child) {
			continue
		}
		box := res.Boxes[i]
		if it.Positioned && (it.Width > 0 || it.Height > 0) {
			// Already laid out tight above; keep the computed size.
		}
		it.Child.SetOffset(Point{X: box.X, Y: box.Y})
	}
	s.RememberConstraints(c)
	s.clearLayoutDirty()
	return out
}

// Paint implements RenderObject.
func (s *RenderStack) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !s.NeedsPaint() && !SubtreeNeedsPaint(s) {
		return
	}
	pc.NotePaintVisit()
	if !pc.CompositeOnly || s.NeedsPaint() {
		for _, ch := range s.Children() {
			off := ch.Offset()
			ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
		}
		s.clearPaintDirty()
		return
	}
	for _, ch := range s.Children() {
		if !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
			continue
		}
		off := ch.Offset()
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
}

// Record implements Recordable: no own content; children at their offsets.
func (s *RenderStack) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || s == nil {
		return
	}
	recordChildrenInto(rec, s, ox, oy, scale)
}

// HitTest implements RenderObject (children front-to-back reverse).
func (s *RenderStack) HitTest(p Point) RenderObject {
	kids := s.Children()
	for i := len(kids) - 1; i >= 0; i-- {
		ch := kids[i]
		off := ch.Offset()
		if hit := ch.HitTest(Point{X: p.X - off.X, Y: p.Y - off.Y}); hit != nil {
			return hit
		}
	}
	sz := s.Size()
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return s
	}
	return nil
}

// Insets is a four-side logical-pixel padding.
type Insets struct {
	Left, Top, Right, Bottom float64
}

// RenderPadding insets one child by four sides.
type RenderPadding struct {
	Base
	Insets Insets
	child  RenderObject
}

// NewRenderPadding builds a padding container around child.
func NewRenderPadding(insets Insets, child RenderObject) *RenderPadding {
	p := &RenderPadding{Insets: insets, child: child}
	p.Init(p)
	if child != nil {
		p.AddChild(child)
	}
	return p
}

// Layout implements RenderObject.
func (p *RenderPadding) Layout(c Constraints) Size {
	if sz, ok := p.LayoutSkipIfClean(c); ok {
		return sz
	}
	inner := Constraints{
		MinWidth:  0,
		MaxWidth:  subClamp(c.MaxWidth, p.Insets.Left+p.Insets.Right),
		MinHeight: 0,
		MaxHeight: subClamp(c.MaxHeight, p.Insets.Top+p.Insets.Bottom),
	}
	var childSize Size
	if p.child != nil {
		childSize = p.child.Layout(inner)
		p.child.SetOffset(Point{X: p.Insets.Left, Y: p.Insets.Top})
	}
	out := c.Tighten(Size{
		Width:  childSize.Width + p.Insets.Left + p.Insets.Right,
		Height: childSize.Height + p.Insets.Top + p.Insets.Bottom,
	})
	p.setSize(out)
	p.RememberConstraints(c)
	p.clearLayoutDirty()
	return out
}

// Paint implements RenderObject.
func (p *RenderPadding) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !p.NeedsPaint() && !SubtreeNeedsPaint(p) {
		return
	}
	pc.NotePaintVisit()
	if p.child != nil {
		off := p.child.Offset()
		p.child.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
	p.clearPaintDirty()
}

// Record implements Recordable: no own content; child at its offset.
func (p *RenderPadding) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || p == nil {
		return
	}
	recordChildrenInto(rec, p, ox, oy, scale)
}

// HitTest implements RenderObject.
func (p *RenderPadding) HitTest(pt Point) RenderObject {
	if p.child != nil {
		off := p.child.Offset()
		if hit := p.child.HitTest(Point{X: pt.X - off.X, Y: pt.Y - off.Y}); hit != nil {
			return hit
		}
	}
	return nil
}

func subClamp(v, sub float64) float64 {
	if v >= Unbounded/2 {
		return v
	}
	v -= sub
	if v < 0 {
		return 0
	}
	return v
}

// cullChild reports whether a child's layout bounds are wholly outside the
// current viewport clip. Bounds are conservative: special paints that draw
// outside layout bounds must either disable culling or handle their own clip.
//
// off is parent-local; the viewport clip lives in viewport-content space, so
// the child rect must be lifted by the parent's absolute origin first. Using
// the raw offset culls every nested row once scrollY exceeds its local
// height (the icon page lost all card glyphs while scrolling).
func cullChild(pc *PaintContext, off Point, size Size) bool {
	if pc == nil || !pc.HasViewportClip || pc.ViewportClipW <= 0 || pc.ViewportClipH <= 0 {
		return false
	}
	x, y := pc.OriginX+off.X, pc.OriginY+off.Y
	return x >= pc.ViewportClipX+pc.ViewportClipW ||
		y >= pc.ViewportClipY+pc.ViewportClipH ||
		x+size.Width <= pc.ViewportClipX ||
		y+size.Height <= pc.ViewportClipY
}
