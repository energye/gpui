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

import "strconv"

// progress_props.go — Progress 配置面（官方 ProgressProps + Line/Circle/Dashboard）。

// ProgressSuccess is the success segment (official success: {percent, strokeColor}).
type ProgressSuccess struct {
	Percent     float64
	StrokeColor string
}

// ProgressPercentPosition sets the line info alignment and whether it is
// inside or outside the track（official percentPosition object）.
type ProgressPercentPosition struct {
	Align string // start | center | end
	Type  string // inner | outer
}

// ProgressGradient is the official strokeColor gradient object.
// Two forms: From/To/Direction (CSS linear-gradient direction string), or
// Stops keyed by percentage ("0%", "50%", "100%") for multi-stop gradients.
type ProgressGradient struct {
	From      string
	To        string
	Direction string
	Stops     map[string]string
}

// ProgressProps configures one Progress (official ProgressProps).
type ProgressProps struct {
	Percent         float64
	Type            string // line | circle | dashboard
	Status          string // success | exception | normal | active
	ShowInfo        bool
	ShowInfoSet     bool
	StrokeColor     string
	StrokeGradient  *ProgressGradient // official strokeColor object form
	RailColor       string
	TrailColor      string // deprecated alias
	StrokeLinecap   string // round | butt | square
	Size            string // small | medium | number
	SizePx          float64
	SizePxSet       bool
	Format          func(percent float64) string
	PercentPosition *ProgressPercentPosition
	Success         *ProgressSuccess
	// line steps
	Steps    int
	Rounding func(step int) int
	// circle/dashboard
	StrokeWidth  float64
	GapDegree    float64
	GapDegreeSet bool
	GapPlacement string
	GapPosition  string
	TrackID      string
}

// DefaultProgressProps returns antd 6.5.1 aligned defaults.
func DefaultProgressProps() ProgressProps {
	return ProgressProps{
		Type:          "line",
		ShowInfo:      true,
		StrokeLinecap: "round",
		Size:          "medium",
	}
}

// ProgressShowInfo reports whether info shows (default true).
func ProgressShowInfo(p ProgressProps) bool {
	if p.ShowInfoSet {
		return p.ShowInfo
	}
	return true
}

// ProgressPercentPositionResolved returns the official percentPosition
// defaults（align=end, type=outer）.
func ProgressPercentPositionResolved(p ProgressProps) (align, typ string) {
	align, typ = "end", "outer"
	if p.PercentPosition == nil {
		return
	}
	if p.PercentPosition.Align != "" {
		align = p.PercentPosition.Align
	}
	if p.PercentPosition.Type != "" {
		typ = p.PercentPosition.Type
	}
	if typ != "inner" {
		typ = "outer"
	}
	return
}

// ProgressGapPlacement returns the dashboard gap side（new gapPlacement wins;
// deprecated gapPosition aliases are accepted; default bottom）.
func ProgressGapPlacement(p ProgressProps) string {
	if p.GapPlacement != "" {
		return p.GapPlacement
	}
	if p.GapPosition != "" {
		return p.GapPosition
	}
	return "bottom"
}

// ProgressText returns the displayed info text (official format default: percent + "%").
func ProgressText(p ProgressProps) string {
	if p.Format != nil {
		return p.Format(p.Percent)
	}
	return strconv.Itoa(int(p.Percent+0.5)) + "%"
}

// ProgressLineHeight resolves the line bar height (size medium ~8, small ~6).
func ProgressLineHeight(p ProgressProps, sizeMedium, sizeSmall float64) float64 {
	if p.SizePxSet && p.SizePx > 0 {
		return p.SizePx
	}
	if p.Size == "small" {
		return sizeSmall
	}
	return sizeMedium
}

// ProgressCircleDiameter resolves the circle/dashboard canvas diameter.
func ProgressCircleDiameter(p ProgressProps) float64 {
	if p.SizePxSet && p.SizePx > 0 {
		return p.SizePx
	}
	if p.Size == "small" {
		return 80
	}
	return 120
}

// ProgressStrokeWidth resolves the circle stroke width (% of diameter).
func ProgressStrokeWidth(p ProgressProps) float64 {
	if p.StrokeWidth > 0 {
		return p.StrokeWidth
	}
	return 6
}

// ProgressGapDegree resolves the dashboard gap angle (default 75).
func ProgressGapDegree(p ProgressProps) float64 {
	if p.GapDegreeSet {
		return p.GapDegree
	}
	return 75
}
