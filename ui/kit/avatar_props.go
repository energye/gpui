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

import (
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/theme"
)

// AvatarProps configures one antd Avatar (shape × size × src/icon/text).
type AvatarProps struct {
	Shape   string  // circle (default) | square
	Size    string  // large | medium (default) | small
	SizeNum float64 // custom number size (>0 wins over Size)
	// SizeMap responsive numeric size per breakpoint (official ScreenSizeMap);
	// resolved against Screens, number SizeNum still wins.
	SizeMap ScreenSizeMap
	// Screens is the viewport breakpoint map (Window.Screens or ScreensOf(width)).
	Screens ScreenMap
	// SrcBuf decoded image（官方 src URL 的桌面等价：内存 ImageBuf，
	// 禁图纪律不产生图片文件；DIFF）。
	SrcBuf    *render.ImageBuf
	SrcSet    bool
	Icon      string // antd icon name
	Children  string // text content
	Alt       string
	Gap       float64 // text padding (default 4)
	Draggable bool
	// OnError image load fail → return false shows fallback (icon/children).
	OnError func() bool
	Styles  AvatarStyles
	TrackID string
}

// AvatarStyles typed semantic overrides（官方 style backgroundColor/color，C11）.
type AvatarStyles struct {
	Bg    *theme.Color
	Color *theme.Color
}

// DefaultAvatarProps returns official defaults (circle, medium, gap 4).
func DefaultAvatarProps() AvatarProps { return AvatarProps{} }

// AvatarGroupProps configures Avatar.Group (overlapping + max count).
// MaxPopover* 依赖 Popover（F4）——C12 待回填，当前仅 +N 计数显示。
type AvatarGroupProps struct {
	Avatars  []AvatarProps
	MaxCount int
	Size     string
	Shape    string
	MaxStyle *AvatarProps
	// MaxPopoverPlacement/Trigger configure the +N overflow popover（官方
	// maxPopoverPlacement / maxPopoverTrigger；默认 top / hover）.
	MaxPopoverPlacement TooltipPlacement
	MaxPopoverTrigger   string
	// OnMaxPopoverChange observes the +N popover state (control verb).
	OnMaxPopoverChange func(open bool)
	TrackID            string
}

// DefaultAvatarGroupProps returns official defaults.
func DefaultAvatarGroupProps() AvatarGroupProps { return AvatarGroupProps{} }
