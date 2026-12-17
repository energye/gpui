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

// popover_props.go — Popover 配置面（官方 PopoverProps = Tooltip 共享 + title/content）。

// PopoverProps configures one Popover.
type PopoverProps struct {
	Title   string
	Content string // 卡片内容（禁图资产：文本等价）
	// TitleWidget is a custom title node（official title ReactNode）；
	// when set it replaces Title text in the card header.
	TitleWidget Widget
	// ContentWidget is a custom content node（official content ReactNode）；
	// when set it replaces Content text in the card body.
	ContentWidget      Widget
	Placement          TooltipPlacement
	Arrow              bool
	ArrowSet           bool
	ArrowPointAtCenter bool // 官方 arrow={{pointAtCenter:true}}
	Color              string
	Wireframe          bool // wireframe 主题：title 底分隔线
	Open               bool
	OpenSet            bool
	DefaultOpen        bool
	Trigger            string
	MouseEnterDelay    float64
	MouseLeaveDelay    float64
	Child              Widget
	OnOpenChange       func(bool)
	TrackID            string
}

// DefaultPopoverProps returns antd 6.5.1 aligned defaults.
func DefaultPopoverProps() PopoverProps {
	return PopoverProps{
		Placement:       TooltipTop,
		Arrow:           true,
		Trigger:         "hover",
		MouseEnterDelay: 0.1,
		MouseLeaveDelay: 0.1,
	}
}
