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

// layout_props.go — Layout 配置面（官方 Layout/Sider）。声明式布局骨架：
// Layout(children...) 含 Header/Content/Footer/Sider。

import "github.com/energye/gpui/ui/theme"

// LayoutProps configures the Layout root (official Layout).
type LayoutProps struct {
	HasSider bool
	TrackID  string
}

// SiderProps configures the collapsible side panel (official Sider).
type SiderProps struct {
	Width            float64 // default 200
	CollapsedWidth   float64 // default 80
	Collapsed        bool
	CollapsedSet     bool
	DefaultCollapsed bool
	Collapsible      bool
	ReverseArrow     bool
	Theme            string // light | dark (default dark)
	Trigger          bool   // show built-in trigger (false + set = hide)
	TriggerSet       bool
	// TriggerWidget is a custom trigger node（official trigger ReactNode）;
	// rendered in the bottom trigger band or zero-width floating trigger.
	TriggerWidget Widget
	Breakpoint    string
	// Screens 视口断点图（Window.Screens 或 ScreensOf(width)）；与 Breakpoint
	// 组合实现官方 `max-width: dimensionMaxMap[breakpoint]` 自动收拢。
	Screens ScreenMap
	// ZeroWidthTriggerStyle is the typed equivalent of official
	// zeroWidthTriggerStyle (CSSProperties) for the collapsedWidth==0 trigger.
	ZeroWidthTriggerStyle *SiderZeroWidthTriggerStyle
	OnCollapse            func(collapsed bool)
	OnBreakpoint          func(broken bool)
	TrackID               string
}

// SiderZeroWidthTriggerStyle overrides the zero-width trigger geometry/colors.
type SiderZeroWidthTriggerStyle struct {
	Top        *float64
	Width      *float64
	Height     *float64
	Background *theme.Color
	Color      *theme.Color
	Radius     *float64
}

// HeaderProps configures the top bar (official Layout.Header).
type HeaderProps struct {
	TrackID string
}

// ContentProps configures the main content area (official Layout.Content).
type ContentProps struct {
	TrackID string
}

// FooterProps configures the bottom bar (official Layout.Footer).
type FooterProps struct {
	TrackID string
}

// DefaultLayoutProps returns antd 6.5.1 aligned defaults.
func DefaultLayoutProps() LayoutProps { return LayoutProps{} }

// DefaultSiderProps returns antd 6.5.1 aligned defaults (width 200, collapsed 80, dark).
func DefaultSiderProps() SiderProps {
	return SiderProps{
		Width:          200,
		CollapsedWidth: 80,
		Theme:          "dark",
		Trigger:        true,
	}
}

// SiderTheme resolves the effective theme (default dark).
func SiderTheme(p SiderProps) string {
	if p.Theme == "" {
		return "dark"
	}
	return p.Theme
}
