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
	"math"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedAvatar is the theme-resolved Avatar face（官方 style/index.ts）。
type ResolvedAvatar struct {
	Shape           string
	Size            float64 // container edge
	FontSize        float64 // text font size
	IconSize        float64
	Radius          float64 // circle=size/2; square=borderRadius(LG/SM)
	Bg              theme.Color
	TextColor       theme.Color
	Gap             float64
	Mode            string  // image | icon | text | empty
	ResponsiveScale float64 // text fit scale (1 = no scale)
}

// avatarContainerSize maps named size → controlHeight token.
func avatarContainerSize(seed theme.Tokens, p AvatarProps) (size, iconSize, radius float64) {
	if p.SizeNum > 0 {
		// custom number: icon/text scale proportionally to default 32;
		// square radius stays base borderRadius token（官方 class 不随数值尺寸变）.
		return p.SizeNum, 18 * p.SizeNum / 32, seed.Radius
	}
	if size, ok := MatchScreen(p.Screens, p.SizeMap); ok && size > 0 {
		// responsive ScreenSizeMap: official icon/text font size = size/2.
		return size, size / 2, seed.Radius
	}
	switch p.Size {
	case "large":
		return seed.ControlHeightLG, seed.FontSizeHeading3, seed.RadiusLG
	case "small":
		return seed.ControlHeightSM, seed.FontSize, seed.RadiusSM
	default: // medium
		return seed.ControlHeight, math.Round((seed.FontSizeLG + seed.FontSizeXL) / 2), seed.Radius
	}
}

// ResolveAvatar merges props > theme seed.
func ResolveAvatar(seed theme.Tokens, p AvatarProps) ResolvedAvatar {
	size, iconSize, squareRadius := avatarContainerSize(seed, p)
	shape := p.Shape
	if shape == "" {
		shape = "circle"
	}
	radius := size / 2
	if shape == "square" {
		radius = squareRadius
	}
	gap := p.Gap
	if gap <= 0 {
		gap = 4
	}
	fontSize := seed.FontSize
	if mapSize, ok := MatchScreen(p.Screens, p.SizeMap); ok && mapSize > 0 {
		fontSize = mapSize / 2
	}
	r := ResolvedAvatar{
		Shape: shape, Size: size, FontSize: fontSize, IconSize: iconSize,
		Radius: radius, Bg: seed.ColorTextPlaceholder, TextColor: theme.Hex("#ffffff"),
		Gap: gap, ResponsiveScale: 1,
	}
	if p.Styles.Bg != nil {
		r.Bg = *p.Styles.Bg
	}
	if p.Styles.Color != nil {
		r.TextColor = *p.Styles.Color
	}
	sizeKey, iconKey, textKey := "containerSize", "iconFontSize", "textFontSize"
	if p.Size == "large" {
		sizeKey, iconKey, textKey = "containerSizeLG", "iconFontSizeLG", "textFontSizeLG"
	} else if p.Size == "small" {
		sizeKey, iconKey, textKey = "containerSizeSM", "iconFontSizeSM", "textFontSizeSM"
	}
	if _, responsive := MatchScreen(p.Screens, p.SizeMap); p.SizeNum <= 0 && !responsive {
		r.Size = theme.ComponentTokenNumber(seed, "Avatar", sizeKey, r.Size)
		r.IconSize = theme.ComponentTokenNumber(seed, "Avatar", iconKey, r.IconSize)
		r.FontSize = theme.ComponentTokenNumber(seed, "Avatar", textKey, r.FontSize)
	}
	if r.Shape == "circle" {
		r.Radius = r.Size / 2
	}
	switch {
	case p.SrcSet:
		r.Mode = "image"
		r.Bg = theme.Color{} // transparent
	case p.Icon != "":
		r.Mode = "icon"
	case p.Children != "":
		r.Mode = "text"
	default:
		r.Mode = "empty"
	}
	return r
}

// AvatarTextScale computes responsive text fit（官方 responsive demo：
// 文本宽 >容器-2×gap → 缩放字号）. measuredWidth = 原始字号测宽.
func AvatarTextScale(r ResolvedAvatar, measuredWidth float64) float64 {
	avail := r.Size - 2*r.Gap
	if avail <= 0 || measuredWidth <= avail {
		return 1
	}
	return avail / measuredWidth
}

// ResolvedAvatarGroup is the group face（genGroupStyle）.
type ResolvedAvatarGroup struct {
	Space       float64 // marginXXS (non-overlapping gap)
	Overlapping float64 // -marginXS
	BorderColor theme.Color
	BorderWidth float64
	MaxCount    int
	Overflow    int // hidden count (+N)
}

// ResolveAvatarGroup merges props > theme seed.
func ResolveAvatarGroup(seed theme.Tokens, p AvatarGroupProps) ResolvedAvatarGroup {
	r := ResolvedAvatarGroup{
		Space: seed.MarginXXS, Overlapping: -seed.MarginXS,
		BorderColor: seed.ColorBgContainer, BorderWidth: seed.LineWidth,
		MaxCount: p.MaxCount,
	}
	if p.MaxCount > 0 && len(p.Avatars) > p.MaxCount {
		r.Overflow = len(p.Avatars) - p.MaxCount
	}
	return r
}
