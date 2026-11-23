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
	Collapsible    bool
}

// SplitterProps configures one Splitter (official SplitterProps).
type SplitterProps struct {
	Panels          []SplitterPanel
	Orientation     string // horizontal | vertical
	Vertical        bool
	Collapsible     bool
	Lazy            bool
	DestroyOnHidden bool
	OnResize        func(sizes []float64)
	OnResizeEnd     func(sizes []float64)
	OnResizeStart   func(sizes []float64)
	Width           float64
	Height          float64
	TrackID         string
}

// DefaultSplitterProps returns antd 6.5.1 aligned defaults.
func DefaultSplitterProps() SplitterProps {
	return SplitterProps{Orientation: "horizontal", Width: 480, Height: 200}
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
