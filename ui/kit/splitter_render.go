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

// splitter_render.go — Splitter 实例（可拖拽分隔面板）。面板按百分比横向/纵向排，
// 面板间画拖拽条；拖拽条 OnDragMove 调整相邻面板尺寸。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SplitterInstance owns one mounted Splitter render tree.
type SplitterInstance struct {
	props     SplitterProps
	ctx       ScopeCtx
	r         SplitterResolved
	sizes     []float64 // 面板百分比
	region    *behavior.InteractiveRegion
	face      *rendering.RenderBox
	outer     rendering.RenderObject
	children  []rendering.RenderObject
	canvas    *rendering.AbsoluteBox
	contentBs []*rendering.RenderBox
	dragging  int
	lazyReady bool
	// 拖拽条命中区。
	barRects []rendering.Rect
	w, h     float64
}

// BuildSplitter constructs one Splitter render subtree.
func BuildSplitter(ctx ScopeCtx, p SplitterProps, children ...rendering.RenderObject) *SplitterInstance {
	c := ctx.Normalize()
	in := &SplitterInstance{props: p, ctx: c, r: ResolveSplitter(c.Theme), dragging: -1, children: children}
	in.sizes = SplitterInitialSizes(p.Panels)
	in.refresh()
	return in
}

// Update swaps props/children; panel count change resets sizes.
func (in *SplitterInstance) Update(ctx ScopeCtx, p SplitterProps, children []rendering.RenderObject) {
	in.ctx = ctx.Normalize()
	in.props = p
	in.children = children
	if len(p.Panels) != len(in.sizes) {
		in.sizes = SplitterInitialSizes(p.Panels)
	}
	in.canvas = nil
	in.contentBs = nil
	in.refresh()
}

// Sizes reports the live panel sizes (facts).
func (in *SplitterInstance) Sizes() []float64 { return append([]float64(nil), in.sizes...) }

// Size reports the splitter edges.
func (in *SplitterInstance) Size() (float64, float64) { return in.w, in.h }

func (in *SplitterInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 480
}

func (in *SplitterInstance) height() float64 {
	if in.props.Height > 0 {
		return in.props.Height
	}
	return 200
}

// refresh rebuilds geometry; the render structure is built once and content
// boxes are resized/offset in place so an active drag never swaps the region.
func (in *SplitterInstance) refresh() {
	in.r = ResolveSplitter(in.ctx.Theme)
	in.w, in.h = in.width(), in.height()
	vertical := SplitterIsVertical(in.props)
	total := in.w
	if vertical {
		total = in.h
	}
	in.barRects = in.barRects[:0]
	pos := 0.0
	for i := 0; i < len(in.sizes)-1; i++ {
		pos += total * in.sizes[i] / 100
		half := in.r.DraggableSize / 2
		if vertical {
			in.barRects = append(in.barRects, rendering.Rect{Min: rendering.Point{X: 0, Y: pos - half}, Max: rendering.Point{X: in.w, Y: pos + half}})
		} else {
			in.barRects = append(in.barRects, rendering.Rect{Min: rendering.Point{X: pos - half, Y: 0}, Max: rendering.Point{X: pos + half, Y: in.h}})
		}
	}

	if in.canvas == nil || len(in.contentBs) != len(in.children) {
		in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
		in.face.SetDebugName("splitter-" + in.props.TrackID)
		in.canvas = rendering.NewAbsoluteBox(in.w, in.h)
		in.contentBs = make([]*rendering.RenderBox, len(in.children))
		for i, ch := range in.children {
			if ch == nil {
				continue
			}
			box := prim.NewSizedBox(0, 0, ch)
			in.contentBs[i] = box
			in.canvas.Place(box, 0, 0)
		}
		in.canvas.Place(in.face, 0, 0)
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
		reg.OnDragMove = in.onDragMove
		reg.OnDragEnd = in.onDragEnd
		in.region = reg
		in.outer = reg
	}
	in.layoutContent()
}

// layoutContent sizes/positions panel content boxes from the current sizes.
func (in *SplitterInstance) layoutContent() {
	vertical := SplitterIsVertical(in.props)
	total := in.w
	if vertical {
		total = in.h
	}
	p := 0.0
	for i, sz := range in.sizes {
		extent := total * sz / 100
		// lazy：延迟渲染——首次交互（拖拽）前不布局面板内容。
		if in.props.Lazy && !in.lazyReady {
			p += extent
			continue
		}
		// destroyOnHidden：面板收起（占比 0）时不渲染内容。
		if in.props.DestroyOnHidden && extent <= 0 {
			if i < len(in.contentBs) && in.contentBs[i] != nil {
				in.contentBs[i].Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 0, MinHeight: 0, MaxHeight: 0})
				in.contentBs[i].SetOffset(rendering.Point{X: -100000, Y: -100000})
			}
			p += extent
			continue
		}
		if i < len(in.contentBs) && in.contentBs[i] != nil {
			pw, ph := extent, in.h
			if vertical {
				pw, ph = in.w, extent
			}
			in.contentBs[i].FixedWidth = pw
			in.contentBs[i].FixedHeight = ph
			in.contentBs[i].Layout(rendering.Constraints{MinWidth: pw, MaxWidth: pw, MinHeight: ph, MaxHeight: ph})
			if vertical {
				in.contentBs[i].SetOffset(rendering.Point{X: 0, Y: p})
			} else {
				in.contentBs[i].SetOffset(rendering.Point{X: p, Y: 0})
			}
		}
		p += extent
	}
	in.face.MarkNeedsPaint()
}

// onDragMove adjusts adjacent panels when dragging a bar.
func (in *SplitterInstance) onDragMove(x, y float64) {
	// 拖拽中锁定起始条（指针移出条带仍保持同一条）；按起点激活时用
	// 拖拽柄宽度容差（首次 move 已离开按下点，按 DraggableSize 取最近）。
	bar := in.dragging
	if bar < 0 {
		bar = in.nearestBarTol(x, y, in.r.DraggableSize*2)
	}
	if bar < 0 {
		return
	}
	// 检查相邻面板可拖拽。
	if !SplitterPanelResizable(in.props.Panels[bar]) || !SplitterPanelResizable(in.props.Panels[bar+1]) {
		return
	}
	in.lazyReady = true
	if in.dragging < 0 {
		in.dragging = bar
		if in.props.OnResizeStart != nil {
			in.props.OnResizeStart(append([]float64(nil), in.sizes...))
		}
	}
	vertical := SplitterIsVertical(in.props)
	total := in.w
	pos := y
	if !vertical {
		pos = x
	} else {
		total = in.h
	}
	// 目标百分比：pos 处应为 bar 左/上边界的累计。
	before := 0.0
	for i := 0; i < bar; i++ {
		before += in.sizes[i]
	}
	targetPct := pos / total * 100
	newSize := targetPct - before
	// min/max 钳制。
	p := in.props.Panels[bar]
	minPct := p.MinPct
	maxPct := p.MaxPct
	if maxPct <= 0 {
		maxPct = 100
	}
	if newSize < minPct {
		newSize = minPct
	}
	if newSize > maxPct {
		newSize = maxPct
	}
	delta := newSize - in.sizes[bar]
	if delta == 0 {
		return
	}
	in.sizes[bar] += delta
	in.sizes[bar+1] -= delta
	if in.props.OnResize != nil {
		in.props.OnResize(append([]float64(nil), in.sizes...))
	}
	in.layoutContent()
}

// nearestBarTol finds the bar closest to (x,y) within tol along the split axis.
func (in *SplitterInstance) nearestBarTol(x, y, tol float64) int {
	vertical := SplitterIsVertical(in.props)
	pos := x
	if vertical {
		pos = y
	}
	best, bestDist := -1, tol
	for i, rc := range in.barRects {
		center := (rc.Min.X + rc.Max.X) / 2
		if vertical {
			center = (rc.Min.Y + rc.Max.Y) / 2
		}
		d := pos - center
		if d < 0 {
			d = -d
		}
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

func (in *SplitterInstance) onDragEnd() {
	if in.dragging >= 0 {
		in.dragging = -1
		if in.props.OnResizeEnd != nil {
			in.props.OnResizeEnd(append([]float64(nil), in.sizes...))
		}
	}
}

// paint draws the split bars (official: 2px line + 20px handle, panels透明).
func (in *SplitterInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	vertical := SplitterIsVertical(in.props)
	total := size.Width
	if vertical {
		total = size.Height
	}
	pos := 0.0
	for i := 0; i < len(in.sizes)-1; i++ {
		pos += total * in.sizes[i] / 100
		line := r.LineColor
		if in.dragging == i {
			line = r.LineHover
		}
		halfBar := r.BarSize / 2
		halfHandle := r.DraggableSize / 2
		if vertical {
			// ::before 竖线整宽，::after 手柄 20px 宽横条。
			rendering.FillRect(pc, 0, pos-halfBar, size.Width, r.BarSize, line.R, line.G, line.B, line.A)
			cx := size.Width / 2
			rendering.FillRect(pc, cx-halfHandle, pos-halfBar, r.DraggableSize, r.BarSize, r.HandleColor.R, r.HandleColor.G, r.HandleColor.B, r.HandleColor.A)
		} else {
			rendering.FillRect(pc, pos-halfBar, 0, r.BarSize, size.Height, line.R, line.G, line.B, line.A)
			cy := size.Height / 2
			rendering.FillRect(pc, pos-halfBar, cy-halfHandle, r.BarSize, r.DraggableSize, r.HandleColor.R, r.HandleColor.G, r.HandleColor.B, r.HandleColor.A)
		}
	}
}

// Outer returns the render root.
func (in *SplitterInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *SplitterInstance) updateProps(p SplitterProps) {
	in.props = p
	if len(p.Panels) != len(in.sizes) {
		in.sizes = SplitterInitialSizes(p.Panels)
	}
	in.refresh()
}

var _ = theme.Color{}
