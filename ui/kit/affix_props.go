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

// affix_props.go — Affix 配置面（官方 AffixProps）。

// AffixProps configures one Affix (official AffixProps).
type AffixProps struct {
	OffsetTop    float64
	OffsetTopSet bool
	OffsetBottom float64
	OffsetBottomSet bool
	ScrollY      float64 // 宿主滚动位置（固定态判定）
	ChildHeight  float64 // 被包裹内容高度
	ViewportH    float64 // 视口高度
	OnChange     func(affixed bool)
	TrackID      string
}

// DefaultAffixProps returns antd 6.5.1 aligned defaults (offsetTop=0).
func DefaultAffixProps() AffixProps {
	return AffixProps{ViewportH: 800}
}

// AffixOffsetTop resolves the top offset (default 0).
func AffixOffsetTop(p AffixProps) float64 {
	if p.OffsetTopSet {
		return p.OffsetTop
	}
	return 0
}

// AffixAffixed reports whether the element is affixed given the scroll state.
// 顶部固定：scrollY >= offsetTop；底部固定：scrollY + viewportH >= childBottom - offsetBottom。
func AffixAffixed(p AffixProps) bool {
	childH := p.ChildHeight
	if childH <= 0 {
		childH = 32
	}
	if p.OffsetBottomSet {
		// 底部固定：元素原始底边超过视口底 - offsetBottom 时固定。
		return p.ScrollY+p.ViewportH >= childH-p.OffsetBottom
	}
	return p.ScrollY >= AffixOffsetTop(p)
}

// AffixZIndex resolves the affix z-index (zIndexBase+10=1010).
func AffixZIndex(p AffixProps, zIndexBase float64) float64 {
	return zIndexBase + 10
}
