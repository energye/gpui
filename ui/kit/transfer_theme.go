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

import "github.com/energye/gpui/ui/theme"

// transfer_theme.go — Transfer 度量/颜色（官方 prepareComponentToken verbatim：
// listWidth=180 / listHeight=200 / listWidthLG=250 / headerHeight=controlHeightLG /
// itemHeight=controlHeight / itemPaddingBlock=(controlHeight-fontHeight)/2 /
// transferHeaderVerticalPadding=ceil((controlHeightLG-lineWidth-fontHeight)/2)）。

// TransferResolved carries transfer geometry + colors.
type TransferResolved struct {
	ListW, ListH      float64
	ListWLG           float64
	HeaderH           float64
	ItemH             float64
	ItemPadBlock      float64
	HeaderPadV        float64
	Radius            float64
	Border            theme.Color
	Bg                theme.Color
	HeaderDivider     theme.Color
	Text              theme.Color
	DescColor         theme.Color
	CountColor        theme.Color
	ItemHoverBg       theme.Color
	DisabledBg        theme.Color
	StatusColor       theme.Color
	ActionGap         float64
	SearchPad         float64
}

// ResolveTransfer resolves transfer geometry/colors.
func ResolveTransfer(seed theme.Tokens, p TransferProps) TransferResolved {
	fontH := float64(int(seed.FontSize*seed.LineHeight + 0.5))
	r := TransferResolved{
		ListW: 180, ListH: 200, ListWLG: 250,
		HeaderH: seed.ControlHeightLG, ItemH: seed.ControlHeight,
		ItemPadBlock: (seed.ControlHeight - fontH) / 2,
		HeaderPadV:   float64(int((seed.ControlHeightLG-seed.LineWidth-fontH)/2 + 0.999)),
		Radius:       seed.RadiusLG,
		Border:       seed.ColorBorder,
		Bg:           seed.ColorBgContainer,
		HeaderDivider: seed.ColorSplit,
		Text:         seed.ColorText,
		DescColor:    seed.ColorTextDescription,
		CountColor:   seed.ColorTextDescription,
		ItemHoverBg:  seed.ColorFillAlter,
		DisabledBg:   seed.ColorFillAlter,
		ActionGap:    seed.MarginXS,
		SearchPad:    seed.PaddingXS,
	}
	switch p.Status {
	case "error":
		r.StatusColor = seed.ColorError
	case "warning":
		r.StatusColor = seed.ColorWarning
	}
	return r
}
