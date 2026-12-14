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
	OffsetTop       float64
	OffsetTopSet    bool
	OffsetBottom    float64
	OffsetBottomSet bool
	// Target selects a custom scroll container（官方 target 的 typed 宿主接口）.
	Target      ScrollTarget
	ScrollY     float64 // 宿主滚动位置（固定态判定）
	Top         float64 // 包裹元素在文档中的页面 y（固定判定的锚点）
	Width       float64 // 包裹宽度（官方 block 宽度=父宽）
	ChildHeight float64 // 被包裹内容高度
	ViewportH   float64 // 视口高度
	OnChange    func(affixed bool)
	TrackID     string
}

// DefaultAffixProps returns antd 6.5.1 aligned defaults (offsetTop=0).
func DefaultAffixProps() AffixProps {
	return AffixProps{ViewportH: 800, Width: 160, ChildHeight: 32}
}

// AffixOffsetTop resolves the top offset (default 0).
func AffixOffsetTop(p AffixProps) float64 {
	if p.OffsetTopSet {
		return p.OffsetTop
	}
	return 0
}

// AffixedTop reports whether the wrapper is pinned to the viewport top:
// the element's document top scrolled above offsetTop.
func affixChildHeight(p AffixProps) float64 {
	if p.ChildHeight > 0 {
		return p.ChildHeight
	}
	return 32
}

func AffixAffixed(p AffixProps) bool {
	if p.OffsetBottomSet {
		// 底部固定：元素底边低于「视口底 − offsetBottom」时固定。
		return p.Top+affixChildHeight(p)-p.ScrollY > p.ViewportH-p.OffsetBottom
	}
	return p.Top-p.ScrollY < AffixOffsetTop(p)
}

// AffixFixedTop returns the viewport y when pinned to the top.
func AffixFixedTop(p AffixProps) float64 { return AffixOffsetTop(p) }

// AffixFixedBottom returns the viewport bottom inset when pinned to bottom.
func AffixFixedBottom(p AffixProps) float64 { return p.OffsetBottom }

// AffixZIndex resolves the affix z-index (zIndexBase+10=1010).
func AffixZIndex(p AffixProps, zIndexBase float64) float64 {
	return zIndexBase + 10
}
