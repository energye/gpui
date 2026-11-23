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

// space_props.go — Space 配置面（官方 SpaceProps）。声明式间距容器：
// Space(SpaceProps{...}, children...)。几何复用 Flex gap（small/middle/large）。

// SpaceSize selects preset spacing (small/middle/large per antd).
type SpaceSize string

const (
	SpaceSizeSmall  SpaceSize = "small"
	SpaceSizeMiddle SpaceSize = "middle"
	SpaceSizeLarge  SpaceSize = "large"
)

// SpaceProps configures one Space container (official SpaceProps).
type SpaceProps struct {
	Size        SpaceSize
	SizePx      float64 // 显式数值 size（Size=="" 时生效）
	SizePxSet   bool
	Vertical    bool
	Orientation string // horizontal | vertical
	Wrap        bool
	Align       string // start | end | center | baseline
	Separator   Widget
	Split       Widget // deprecated alias for Separator
	Block       bool
	TrackID     string
}

// DefaultSpaceProps returns antd 6.5.1 aligned defaults (size=small).
func DefaultSpaceProps() SpaceProps {
	return SpaceProps{Size: SpaceSizeSmall, Orientation: "horizontal"}
}

// ResolveSpaceGap resolves the size token to logical px
// (small=paddingXS=8, middle=padding=16, large=paddingLG=24).
func ResolveSpaceGap(p SpaceProps, paddingXS, padding, paddingLG float64) float64 {
	if p.SizePxSet {
		return p.SizePx
	}
	switch p.Size {
	case SpaceSizeMiddle:
		return padding
	case SpaceSizeLarge:
		return paddingLG
	default:
		return paddingXS
	}
}

// SpaceIsVertical resolves vertical from Orientation over Vertical.
func SpaceIsVertical(p SpaceProps) bool {
	if p.Orientation != "" {
		return p.Orientation == "vertical"
	}
	return p.Vertical
}
