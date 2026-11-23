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

// affix_theme.go — Affix 颜色/几何（官方 prepareComponentToken verbatim）。
// zIndexPopup=zIndexBase+10=1010；fixed 定位。

import (
	"github.com/energye/gpui/ui/theme"
)

// AffixResolved carries affix geometry + colors.
type AffixResolved struct {
	ZIndex float64 // zIndexBase + 10 = 1010
	Bg     theme.Color
}

// ResolveAffix resolves affix geometry/colors from the theme seed.
func ResolveAffix(seed theme.Tokens) AffixResolved {
	return AffixResolved{
		ZIndex: seed.ZIndexBase + 10,
		Bg:     seed.ColorBgContainer,
	}
}
