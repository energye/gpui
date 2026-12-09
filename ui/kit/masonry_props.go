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

// masonry_props.go — Masonry 配置面（官方 MasonryProps + MasonryItem）。
// 桌面类型化等价：项高度显式（官方自动测量+ResizeObserver 挂账 DIFF-002）。

// MasonryItem is one waterfall entry（官方 MasonryItem）.
type MasonryItem struct {
	Key  string
	Data any
	// Height 项高度（官方 MasonryItem.height）；0 时按 Render 内容自动测量.
	Height float64
	// Column 强制所在列（官方 MasonryItem.column；0 = 自动最短列）.
	Column int
	// Render 项内容（官方 itemRender 的项级等价；nil = 用 ItemRender）.
	Render func(item MasonryItem) Widget
}

// MasonryPlacement is one resolved item position（onLayoutChange 元素）.
type MasonryPlacement struct {
	Key    string
	Column int
	X, Y   float64
	W, H   float64
}

// MasonryProps configures one Masonry.
type MasonryProps struct {
	// Columns 固定列数（默认 3）.
	Columns int
	// ResponsiveColumns 断点列数（按 Breakpoint 命中；官方 responsive columns）.
	ResponsiveColumns map[string]int
	// Breakpoint 当前断点（桌面显式；官方由窗口宽度驱动）.
	Breakpoint string
	// GapX/GapY 水平/垂直间距（官方 gutter 的类型化等价）.
	GapX, GapY float64
	// Items 瀑布流项.
	Items []MasonryItem
	// ItemRender 默认项渲染（官方 itemRender）.
	ItemRender func(item MasonryItem) Widget
	// Children 自定义内容（官方 children 优先；与 Items 同时给时 Children 追加为无高度项）.
	Children []MasonryChild
	// Fresh 持续监听子项尺寸变化（官方 fresh）：true 时每次 Build 重新测高，
	// 供内容高度变化（如交互/资源加载）后的重排；false 使用首次测量缓存.
	Fresh bool
	// OnLayoutChange 布局回调（官方 onLayoutChange）.
	OnLayoutChange func(placements []MasonryPlacement)
	// Width 瀑布流宽度（栅格列宽基准；默认 900）.
	Width   float64
	TrackID string
}

// MasonryChild is one custom content entry with explicit height.
type MasonryChild struct {
	Key    string
	Height float64
	Column int
	Child  Widget
}

// DefaultMasonryProps returns antd 6.5.1 aligned defaults (columns=3, gutter=0).
func DefaultMasonryProps() MasonryProps { return MasonryProps{} }

// MasonryColumns resolves the effective column count.
func MasonryColumns(p MasonryProps) int {
	if p.ResponsiveColumns != nil && p.Breakpoint != "" {
		if n, ok := p.ResponsiveColumns[p.Breakpoint]; ok && n > 0 {
			return n
		}
	}
	if p.Columns > 0 {
		return p.Columns
	}
	return 3
}

// MasonryWidth resolves the container width (default 900).
func MasonryWidth(p MasonryProps) float64 {
	if p.Width > 0 {
		return p.Width
	}
	return 900
}

// MasonryLayout assigns items to the shortest column (official waterfall order).
func MasonryLayout(items []MasonryItem, columns int, gapX, gapY, width float64) (placements []MasonryPlacement, height float64) {
	if columns <= 0 {
		columns = 1
	}
	colW := (width - gapX*float64(columns-1)) / float64(columns)
	if colW < 0 {
		colW = 0
	}
	heights := make([]float64, columns)
	for _, it := range items {
		col := it.Column
		if col <= 0 || col > columns {
			col = 1
			for c := 2; c <= columns; c++ {
				if heights[c-1] < heights[col-1] {
					col = c
				}
			}
		}
		x := float64(col-1) * (colW + gapX)
		y := heights[col-1]
		placements = append(placements, MasonryPlacement{Key: it.Key, Column: col - 1, X: x, Y: y, W: colW, H: it.Height})
		heights[col-1] = y + it.Height + gapY
	}
	for _, h := range heights {
		if h-gapY > height {
			height = h - gapY
		}
	}
	if height < 0 {
		height = 0
	}
	return placements, height
}
