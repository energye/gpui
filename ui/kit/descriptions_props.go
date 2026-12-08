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

import "github.com/energye/gpui/ui/theme"

// Descriptions layout sizes.
const (
	DescriptionsSizeLarge  = "large"
	DescriptionsSizeMedium = "medium"
	DescriptionsSizeSmall  = "small"
)

// Descriptions layouts.
const (
	DescriptionsLayoutHorizontal = "horizontal"
	DescriptionsLayoutVertical   = "vertical"
)

// DescriptionsItem is one entry（官方 items[]；children ReactNode 桌面类型化
// 为 string 或 Widget 组合）.
type DescriptionsItem struct {
	Label   string
	Content string
	// ContentWidget renders rich content（优先于 Content）.
	ContentWidget Widget
	// Span 占列数（默认 1；跨列等分剩余宽）.
	Span int
	// SpanFilled is official span='filled': fills the remaining columns of the
	// current row and ends the row.
	SpanFilled bool
	// SpanMap is the responsive span per breakpoint (official span object).
	SpanMap map[string]int
	// LabelStyle overrides this item's label color/background (official
	// item.labelStyle typed minimal face).
	LabelStyle *DescriptionsItemLabelStyle
}

// DescriptionsItemLabelStyle is the per-item label typed style.
type DescriptionsItemLabelStyle struct {
	Color *theme.Color
	Bg    *theme.Color
}

// DescriptionsProps configures one antd Descriptions（官方 API 12 行；响应式
// column Record<Breakpoint> 挂账 DIFF；jsx 式 items 同 items 面）.
type DescriptionsProps struct {
	Title    string
	Extra    Widget
	Bordered bool
	// Column 每行列数（默认 3；>0 恒优先于 ColumnMap）.
	Column int
	// ColumnMap 响应式列数（官方 column: Partial<Record<Breakpoint,number>>）.
	ColumnMap map[string]int
	// Screens 视口断点图（Window.Screens 或 ScreensOf(width)）.
	Screens ScreenMap
	Layout  string // horizontal (default) | vertical
	Size    string // large (default) | medium | small
	// Colon renders the ":" suffix after labels（默认 true；bordered 恒无）.
	Colon    bool
	ColonSet bool
	Items    []DescriptionsItem
	Styles   DescriptionsStyles
	TrackID  string
}

// DescriptionsStyles typed semantic overrides（C11 contentStyle/labelStyle
// 类型化最小面）.
type DescriptionsStyles struct {
	LabelBg      *theme.Color // 官方 labelStyle.background 等价
	ContentBg    *theme.Color // 官方 contentStyle.background 等价
	LabelColor   *theme.Color
	ContentColor *theme.Color
	TitleColor   *theme.Color
}

// DefaultDescriptionsProps returns official defaults (column 3, horizontal,
// large, colon on).
func DefaultDescriptionsProps() DescriptionsProps { return DescriptionsProps{} }

// DescriptionsDefaultColumnMap is the official DEFAULT_COLUMN_MAP fallback
// used when a column map has no active breakpoint.
var DescriptionsDefaultColumnMap = map[string]int{
	"xxxl": 4, "xxl": 3, "xl": 3, "lg": 3, "md": 3, "sm": 2, "xs": 1,
}

// DescriptionsColumn resolves the effective column count: explicit Column,
// then the responsive ColumnMap, then the official default breakpoint map.
func DescriptionsColumn(p DescriptionsProps) int {
	if p.Column > 0 {
		return p.Column
	}
	if n, ok := MatchScreenInt(p.Screens, p.ColumnMap); ok && n > 0 {
		return n
	}
	if n, ok := MatchScreenInt(p.Screens, DescriptionsDefaultColumnMap); ok && n > 0 {
		return n
	}
	return 3
}
