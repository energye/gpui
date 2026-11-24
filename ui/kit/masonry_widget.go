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

// masonry_widget.go — Masonry 瀑布流（最短列分配；项高度显式；gutter/断点列）。

// Masonry builds one antd Masonry.
func Masonry(props MasonryProps) Widget { return masonryWidget{props: props} }

type masonryWidget struct{ props MasonryProps }

func (w masonryWidget) CreateState() State { return &masonryState{props: w.props} }

type masonryState struct {
	StateBase
	props MasonryProps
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
