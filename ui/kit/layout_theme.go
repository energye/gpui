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

// layout_theme.go — Layout 几何/颜色（官方 prepareComponentToken verbatim）。
// headerHeight=controlHeight*2=64、headerBg=#001529、siderBg=#001529、
// bodyBg/footerBg=colorBgLayout、triggerHeight=controlHeightLG+marginXXS*2、
// paddingInline=controlHeightLG*1.25。

import (
	"github.com/energye/gpui/ui/theme"
)

// LayoutResolved carries layout chrome geometry + colors.
type LayoutResolved struct {
	HeaderHeight  float64 // controlHeight*2 = 64
	HeaderPadding float64 // controlHeightLG*1.25 = 50
	HeaderBg      theme.Color
	HeaderColor   theme.Color
	SiderBg       theme.Color
	SiderLightBg  theme.Color
	BodyBg        theme.Color
	FooterBg      theme.Color
	FooterPadV    float64 // controlHeightSM = 24
	FooterPadH    float64 // paddingInline
	TriggerHeight float64 // controlHeightLG + marginXXS*2
	TriggerBg     theme.Color
	TriggerColor  theme.Color
	// ZeroTriggerWidth/Height: controlHeightLG（官方 zeroTrigger token）.
	ZeroTriggerWidth  float64
	ZeroTriggerHeight float64
	ZeroTriggerRadius float64
}

// ResolveLayout resolves layout chrome from the theme seed.
func ResolveLayout(seed theme.Tokens) LayoutResolved {
	padInline := seed.ControlHeightLG * 1.25
	return LayoutResolved{
		HeaderHeight:      seed.ControlHeight * 2,
		HeaderPadding:     padInline,
		HeaderBg:          theme.Hex("#001529"),
		HeaderColor:       seed.ColorText,
		SiderBg:           theme.Hex("#001529"),
		SiderLightBg:      seed.ColorBgContainer,
		BodyBg:            seed.ColorBgLayout,
		FooterBg:          seed.ColorBgLayout,
		FooterPadV:        seed.ControlHeightSM,
		FooterPadH:        padInline,
		TriggerHeight:     seed.ControlHeightLG + seed.MarginXXS*2,
		TriggerBg:         theme.Hex("#002140"),
		TriggerColor:      seed.ColorTextLightSolid,
		ZeroTriggerWidth:  seed.ControlHeightLG,
		ZeroTriggerHeight: seed.ControlHeightLG,
		ZeroTriggerRadius: seed.RadiusLG,
	}
}
