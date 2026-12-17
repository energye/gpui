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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// masonry_widget.go — Masonry 瀑布流（最短列分配；自动测高/Fresh；gutter/断点列）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Masonry builds one antd Masonry.
func Masonry(props MasonryProps) Widget { return masonryWidget{props: props} }

type masonryWidget struct{ props MasonryProps }

func (w masonryWidget) CreateState() State { return &masonryState{props: w.props} }

type masonryState struct {
	StateBase
	props    MasonryProps
	measured map[string]float64
}

func (s *masonryState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(masonryWidget); ok {
		s.props = w.props
	}
}

func (s *masonryState) Build(ctx BuildContext) Widget {
	p := s.props
	cols := MasonryColumns(p)
	width := MasonryWidth(p)
	items := make([]MasonryItem, 0, len(p.Items)+len(p.Children))
	items = append(items, p.Items...)
	for _, c := range p.Children {
		ci := c
		items = append(items, MasonryItem{Key: ci.Key, Height: ci.Height, Column: ci.Column,
			Render: func(MasonryItem) Widget { return ci.Child }})
	}
	colW := masonryColumnWidth(width, p.GapX, cols)
	for i := range items {
		if items[i].Height > 0 {
			continue
		}
		if !p.Fresh {
			if h, ok := s.measured[items[i].Key]; ok {
				items[i].Height = h
				continue
			}
		}
		items[i].Height = s.measureItem(ctx, items[i], colW)
		if s.measured == nil {
			s.measured = map[string]float64{}
		}
		s.measured[items[i].Key] = items[i].Height
	}
	placements, height := MasonryLayout(items, cols, p.GapX, p.GapY, width)
	if p.OnLayoutChange != nil {
		p.OnLayoutChange(append([]MasonryPlacement{}, placements...))
	}
	widgets := []Widget{SizedBox(width, height, nil)}
	for i, it := range items {
		pl := placements[i]
		var body Widget
		if it.Render != nil {
			body = it.Render(it)
		} else if p.ItemRender != nil {
			body = p.ItemRender(it)
		} else if str, ok := it.Data.(string); ok {
			body = Text(str, TextSize(ctx.Theme().FontSize), TextColor(ctx.Theme().ColorText))
		} else {
			body = SizedBox(0, 0, nil)
		}
		widgets = append(widgets, PositionedSize(pl.X, pl.Y, pl.W, pl.H, body))
	}
	return SizedBox(width, height, Stack(widgets...))
}

// masonryColumnWidth resolves the item content width used by auto measurement.
func masonryColumnWidth(width, gapX float64, cols int) float64 {
	if cols <= 0 {
		cols = 1
	}
	w := (width - gapX*float64(cols-1)) / float64(cols)
	if w < 0 {
		return 0
	}
	return w
}

// measureItem renders an item in a detached element tree at column width and
// returns its natural height (official ResizeObserver initial measure
// equivalent; Fresh re-measures on every build).
func (s *masonryState) measureItem(ctx BuildContext, it MasonryItem, colW float64) float64 {
	body := it.Render
	var w Widget
	if body != nil {
		w = body(it)
	} else if s.props.ItemRender != nil {
		w = s.props.ItemRender(it)
	} else if str, ok := it.Data.(string); ok {
		w = Text(str, TextSize(ctx.Theme().FontSize), TextColor(ctx.Theme().ColorText))
	} else {
		return 0
	}
	if w == nil || colW <= 0 {
		return 0
	}
	root := SizedBox(colW, 0, w)
	tree := newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, root)
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		return 0
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: colW, MinHeight: 0, MaxHeight: rendering.Unbounded})
	return sz.Height
}
