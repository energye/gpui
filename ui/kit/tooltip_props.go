//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// tooltip_props.go — Tooltip 配置面（官方 TooltipProps + 共享 API）。

// TooltipPlacement selects the bubble side (12 directions, 官方同名).
type TooltipPlacement string

const (
	TooltipTop         TooltipPlacement = "top"
	TooltipBottom      TooltipPlacement = "bottom"
	TooltipLeft        TooltipPlacement = "left"
	TooltipRight       TooltipPlacement = "right"
	TooltipTopLeft     TooltipPlacement = "topLeft"
	TooltipTopRight    TooltipPlacement = "topRight"
	TooltipBottomLeft  TooltipPlacement = "bottomLeft"
	TooltipBottomRight TooltipPlacement = "bottomRight"
	TooltipLeftTop     TooltipPlacement = "leftTop"
	TooltipLeftBottom  TooltipPlacement = "leftBottom"
	TooltipRightTop    TooltipPlacement = "rightTop"
	TooltipRightBottom TooltipPlacement = "rightBottom"
)

// TooltipProps configures one Tooltip.
type TooltipProps struct {
	Title string // 提示文字（禁图资产：文本气泡）
	// ContentWidget is a custom content node（official title ReactNode）.
	ContentWidget Widget
	// IconWidget is an optional leading icon node（desktop slot extension）.
	IconWidget         Widget
	Placement          TooltipPlacement
	Arrow              bool
	ArrowSet           bool
	ArrowPointAtCenter bool   // 官方 arrow={{pointAtCenter:true}}
	Color              string // 背景色覆盖
	Open               bool
	OpenSet            bool
	DefaultOpen        bool
	Trigger            string // hover | focus | click（默认 hover）
	MouseEnterDelay    float64
	MouseLeaveDelay    float64
	Child              Widget // 触发内容（必填）
	OnOpenChange       func(bool)
	TrackID            string
}

// DefaultTooltipProps returns antd 6.5.1 aligned defaults.
func DefaultTooltipProps() TooltipProps {
	return TooltipProps{
		Placement:       TooltipTop,
		Arrow:           true,
		Trigger:         "hover",
		MouseEnterDelay: 0.1,
		MouseLeaveDelay: 0.1,
	}
}

// TooltipHasContent reports whether the bubble has visible content.
func TooltipHasContent(p TooltipProps) bool {
	return p.Title != "" || p.ContentWidget != nil
}

// TooltipPlacementOf resolves the effective placement.
func TooltipPlacementOf(p TooltipProps) TooltipPlacement {
	if p.Placement != "" {
		return p.Placement
	}
	return TooltipTop
}

// TooltipArrowVisible resolves whether the arrow shows.
func TooltipArrowVisible(p TooltipProps) bool {
	if p.ArrowSet {
		return p.Arrow
	}
	return true
}
