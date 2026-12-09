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

// spin_props.go — Spin 配置面（官方 SpinProps）。

// SpinProps configures one Spin (official SpinProps).
type SpinProps struct {
	Spinning    bool
	SpinningSet bool
	Size        string // small | medium | large
	Description string
	Tip         string // deprecated alias for Description
	Percent     float64
	PercentSet  bool
	Fullscreen  bool
	Delay       int // ms
	// Indicator is a custom spinner node（official indicator ReactNode）.
	Indicator Widget
	// Children wraps content under the spinner（official children）.
	Children []Widget
	TrackID  string
}

// DefaultSpinProps returns antd 6.5.1 aligned defaults (spinning=true).
func DefaultSpinProps() SpinProps {
	return SpinProps{Spinning: true, Size: "medium"}
}

// SpinIsSpinning reports whether spinning (default true).
func SpinIsSpinning(p SpinProps) bool {
	if p.SpinningSet {
		return p.Spinning
	}
	return true
}

// SpinDescription resolves the description (Tip deprecated alias).
func SpinDescription(p SpinProps) string {
	if p.Description != "" {
		return p.Description
	}
	return p.Tip
}

// SpinDotSize resolves the dot diameter (dotSize=controlHeightLG/2 etc).
func SpinDotSize(p SpinProps, medium, small, large float64) float64 {
	switch p.Size {
	case "small":
		return small
	case "large":
		return large
	default:
		return medium
	}
}
