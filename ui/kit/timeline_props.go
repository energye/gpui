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

// Timeline modes.
const (
	TimelineModeStart     = "start"
	TimelineModeAlternate = "alternate"
	TimelineModeEnd       = "end"
)

// TimelineItem colors（官方 color：预设四态；自定义色走 Color 自定义面）.
const (
	TimelineColorBlue  = "blue"
	TimelineColorRed   = "red"
	TimelineColorGreen = "green"
	TimelineColorGray  = "gray"
)

// TimelineItem is one entry（官方 items[]；children ReactNode 桌面类型化为
// string 或 Widget 组合；dot ReactNode 类型化为图标名；horizontal orientation
// 挂账 DIFF-004）.
type TimelineItem struct {
	Color string // blue (default) | red | green | gray
	// Title is the item title (official items[].title; Label is the legacy alias).
	Title string
	// Content is the node face.
	Content string
	// ContentWidget renders rich content（优先于 Content）.
	ContentWidget Widget
	// Dot sets a custom icon name（官方 dot/icon ReactNode → 图标名；outlined）.
	Dot string
	// Label renders the opposite-side caption（alternate 模式）.
	Label string
	// Loading spins the dot（官方 item loading）.
	Loading bool
	// Placement explicit start|end (official items[].placement).
	Placement string
	// Position is the deprecated alias of Placement.
	Position string
}

// TimelineProps configures one antd Timeline（官方 API 9 行；horizontal
// orientation 与 titleSpan 挂账 DIFF）.
type TimelineProps struct {
	Mode string // start (default) | alternate | end
	// Orientation: vertical (default) | horizontal.
	Orientation string
	// TitleSpan is the dot-center offset in px (official titleSpan number;
	// vertical only). 0=unset -> default geometry.
	TitleSpan float64
	// TitleSpanPercent is the percentage form (e.g. "25%"; vertical only).
	TitleSpanPercent string
	// Width is the host-measured width for horizontal layout / percent span.
	Width float64
	// Pending appends a trailing node（官方 pending ReactNode → 文本）.
	Pending string
	// PendingDot overrides the pending icon（默认 loading spinning）.
	PendingDot string
	// Variant selects dot form（官方 variant：filled | outlined，默认 outlined）.
	Variant string
	Reverse bool
	Items   []TimelineItem
	TrackID string
}

// DefaultTimelineProps returns official defaults (mode start).
func DefaultTimelineProps() TimelineProps { return TimelineProps{} }
