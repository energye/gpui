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

// BadgeSize mirrors the official size union.
type BadgeSize string

const (
	BadgeMedium BadgeSize = "medium"
	BadgeSmall  BadgeSize = "small"
)

// BadgeProps configures one antd Badge (count/dot/status × color × size).
// Child = wrapped content (nil = standalone独立使用); official demos wrap
// Avatar/Card — 组合验证窗另案，本窗用白名单 DecoratedBox 占位（DIFF）。
type BadgeProps struct {
	Count    int
	CountSet bool
	// CountWidget renders the official count ReactNode slot（优先于
	// Count/CountIcon 的文本/图标面）.
	CountWidget   Widget
	CountIcon     string // custom count icon (e.g. clock-circle)
	Dot           bool
	OverflowCount int // 0 → default 99
	ShowZero      bool
	Size          BadgeSize // "" → medium
	Status        string    // success/processing/default/error/warning
	Color         string    // preset name / custom hex
	Offset        [2]float64
	OffsetSet     bool
	Title         string
	Text          string // status text / colorful text
	Child         Widget
	// ChildW/ChildH: wrapped child box edges for indicator positioning
	//（官方自动测量包裹件；桌面显式尺寸类型化等价，DIFF）。
	ChildW, ChildH float64
	Styles         BadgeStyles
	TrackID        string
	Href           string
	OnLinkClick    func()
}

// BadgeStyles typed semantic overrides (C11 styles 等价).
type BadgeStyles struct {
	IndicatorBg    *theme.Color
	IndicatorColor *theme.Color
}

// DefaultBadgeProps returns official defaults: overflowCount 99, size medium.
func DefaultBadgeProps() BadgeProps { return BadgeProps{} }

// RibbonProps configures Badge.Ribbon.
type RibbonProps struct {
	Text           string
	Color          string // preset / custom hex
	Placement      string // start | end (default end)
	Child          Widget
	ChildW, ChildH float64
	TrackID        string
}

// DefaultRibbonProps returns official defaults (placement end).
func DefaultRibbonProps() RibbonProps { return RibbonProps{} }
