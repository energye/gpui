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

// splitter_props.go — Splitter 配置面（官方 SplitterProps + Splitter.Panel）。

// SplitterPanel is one panel (official Splitter.Panel: defaultSize/min/max/resizable/collapsible).
type SplitterPanel struct {
	DefaultSizePct float64 // 面板占比（%）
	MinPct         float64
	MaxPct         float64
	Resizable      bool
	ResizableSet   bool
	// Collapsible enables collapse at both sides（official boolean form）.
	Collapsible bool
	// CollapsibleStart/End select one side（official object form）.
	CollapsibleStart bool
	CollapsibleEnd   bool
}

// SplitterCollapseIcon is the deprecated collapsibleIcon slot（official
// {start?, end?} ReactNode pair；对应新 collapsible.icon）.
type SplitterCollapseIcon struct {
	Start Widget
	End   Widget
}

// SplitterProps configures one Splitter (official SplitterProps).
type SplitterProps struct {
	Panels          []SplitterPanel
	Orientation     string // horizontal | vertical
	Vertical        bool
	Collapsible     bool // globally enable both panel sides（official collapsible 的桌面等价控制）
	Lazy            bool
	DestroyOnHidden bool
	// DraggerIcon is a custom node painted on each drag bar（official draggerIcon）.
	DraggerIcon Widget
	// CollapsibleIcon customizes the collapse glyphs（official collapsibleIcon）.
	CollapsibleIcon *SplitterCollapseIcon
	OnResize      func(sizes []float64)
	OnResizeEnd   func(sizes []float64)
	OnResizeStart func(sizes []float64)
	// OnCollapse fires after a collapse-bar click（official onCollapse）.
	OnCollapse func(collapsed []bool, sizes []float64)
	// OnDraggerDoubleClick fires on double-click of a drag bar（official callback）.
	OnDraggerDoubleClick func(index int)
	Width                float64
	Height               float64
	TrackID              string
}

// DefaultSplitterProps returns antd 6.5.1 aligned defaults.
func DefaultSplitterProps() SplitterProps {
	return SplitterProps{Orientation: "horizontal", Width: 480, Height: 200}
}

// SplitterCollapseIconFor picks one side's custom collapse node.
func SplitterCollapseIconFor(p SplitterProps, side string) Widget {
	if p.CollapsibleIcon == nil {
		return nil
	}
	if side == "end" {
		return p.CollapsibleIcon.End
	}
	return p.CollapsibleIcon.Start
}

// SplitterIsVertical resolves the orientation.
func SplitterIsVertical(p SplitterProps) bool {
	if p.Orientation != "" {
		return p.Orientation == "vertical"
	}
	return p.Vertical
}

// SplitterInitialSizes normalizes panel sizes to sum 100%.
func SplitterInitialSizes(panels []SplitterPanel) []float64 {
	n := len(panels)
	if n == 0 {
		return nil
	}
	out := make([]float64, n)
	sum := 0.0
	for i, p := range panels {
		if p.DefaultSizePct > 0 {
			out[i] = p.DefaultSizePct
		}
		sum += out[i]
	}
	// 未指定 defaultSize 的均分剩余。
	if sum < 100 {
		remain := 100 - sum
		unset := 0
		for _, p := range panels {
			if p.DefaultSizePct <= 0 {
				unset++
			}
		}
		if unset > 0 {
			for i, p := range panels {
				if p.DefaultSizePct <= 0 {
					out[i] = remain / float64(unset)
				}
			}
		}
	}
	return out
}

// SplitterPanelResizable reports whether a panel is resizable (default true).
func SplitterPanelResizable(p SplitterPanel) bool {
	if p.ResizableSet {
		return p.Resizable
	}
	return true
}

// SplitterPanelCollapsible resolves the two collapse sides (official boolean
// collapsible expands to both start/end; object form selects sides).
func SplitterPanelCollapsible(p SplitterPanel, global bool) (start, end bool) {
	if p.Collapsible || global {
		return true, true
	}
	return p.CollapsibleStart, p.CollapsibleEnd
}
