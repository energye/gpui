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
	props  SplitterProps
	ctx    ScopeCtx
	r      SplitterResolved
	sizes  []float64 // 面板百分比
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// 拖拽条命中区。
	barRects []rendering.Rect
	dragging int // 当前拖拽的条索引（-1 无）
	w, h     float64
}

// BuildSplitter constructs one Splitter render subtree.
func BuildSplitter(ctx ScopeCtx, p SplitterProps) *SplitterInstance {
	c := ctx.Normalize()
	in := &SplitterInstance{props: p, ctx: c, r: ResolveSplitter(c.Theme), dragging: -1}
	in.sizes = SplitterInitialSizes(p.Panels)
	in.refresh()
	return in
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

// refresh rebuilds the paint face + bar rects.
func (in *SplitterInstance) refresh() {
	in.r = ResolveSplitter(in.ctx.Theme)
	in.w, in.h = in.width(), in.height()
	in.barRects = in.barRects[:0]
	vertical := SplitterIsVertical(in.props)
	total := in.w
	if vertical {
		total = in.h
	}
	pos := 0.0
	for i := 0; i < len(in.sizes)-1; i++ {
		pos += total * in.sizes[i] / 100
		// 拖拽条（可拖拽区 splitBarDraggableSize 居中）。
		half := in.r.DraggableSize / 2
		if vertical {
			in.barRects = append(in.barRects, rendering.Rect{Min: rendering.Point{X: 0, Y: pos - half}, Max: rendering.Point{X: in.w, Y: pos + half}})
		} else {
			in.barRects = append(in.barRects, rendering.Rect{Min: rendering.Point{X: pos - half, Y: 0}, Max: rendering.Point{X: pos + half, Y: in.h}})
		}
	}
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("splitter-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnDragMove = in.onDragMove
	reg.OnDragEnd = in.onDragEnd
	in.region = reg
	in.outer = reg
}

// onDragMove adjusts adjacent panels when dragging a bar.
func (in *SplitterInstance) onDragMove(x, y float64) {
	// 定位命中的拖拽条。
	bar := -1
	for i, rc := range in.barRects {
		if rectContains(rc, x, y) {
			bar = i
			break
		}
	}
	if bar < 0 {
		// 拖拽中：按坐标反查最近的条（拖动时指针可能偏离条带）。
		bar = in.nearestBar(x, y)
	}
	if bar < 0 {
		return
	}
	// 检查相邻面板可拖拽。
	if !SplitterPanelResizable(in.props.Panels[bar]) || !SplitterPanelResizable(in.props.Panels[bar+1]) {
		return
	}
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
	in.refresh()
}

// nearestBar finds the bar closest to (x,y) along the split axis.
func (in *SplitterInstance) nearestBar(x, y float64) int {
	vertical := SplitterIsVertical(in.props)
	pos := x
	if vertical {
		pos = y
	}
	best, bestDist := -1, in.r.DraggableSize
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

// paint draws panels + bars.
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
	for i, s := range in.sizes {
		extent := total * s / 100
		// destroyOnHidden：面板 size=0（收起）时销毁内容（此处无内容子节点，仅语义占位）。
		hidden := in.props.DestroyOnHidden && extent <= 0
		// lazy：延迟渲染（首帧标记，静态窗直接渲染）。
		_ = in.props.Lazy
		if !hidden {
			if vertical {
				rendering.FillRect(pc, 0, pos, size.Width, extent, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
			} else {
				rendering.FillRect(pc, pos, 0, extent, size.Height, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
			}
			if vertical {
				rendering.StrokeRectBorder(pc, 0, pos, size.Width, extent, 0, 1, r.BarColor.R, r.BarColor.G, r.BarColor.B, r.BarColor.A)
			} else {
				rendering.StrokeRectBorder(pc, pos, 0, extent, size.Height, 0, 1, r.BarColor.R, r.BarColor.G, r.BarColor.B, r.BarColor.A)
			}
		}
		pos += extent
		// 拖拽条（除最后一个面板）。
		if i < len(in.sizes)-1 {
			barCol := r.BarColor
			if in.dragging == i {
				barCol = r.BarHoverColor
			}
			half := r.BarSize / 2
			if vertical {
				rendering.FillRect(pc, 0, pos-half, size.Width, r.BarSize, barCol.R, barCol.G, barCol.B, barCol.A)
			} else {
				rendering.FillRect(pc, pos-half, 0, r.BarSize, size.Height, barCol.R, barCol.G, barCol.B, barCol.A)
			}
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
