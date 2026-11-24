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
	"github.com/energye/gpui/ui/theme"
)

// form_theme.go — Form 度量/颜色（官方 prepareComponentToken verbatim：
// labelRequiredMarkColor=colorError / labelColor=colorTextHeading /
// labelFontSize=fontSize / labelHeight=controlHeight /
// labelColonMarginInlineStart=marginXXS/2 / End=marginXS /
// itemMarginBottom=marginLG / verticalLabelPadding 底=paddingXS /
// inlineItemMarginBottom=0；错误文案 fontSizeSM=12、间距 marginXXS=4）。

// FormResolved carries the resolved form geometry + colors for one size.
type FormResolved struct {
	Layout  string
	Size    string
	RequiredMark string
	LabelWrap    bool
	LabelAlign   string
	Colon        bool
	Variant string
	Disabled bool

	LabelColor        theme.Color
	RequiredMarkColor theme.Color
	ErrorColor        theme.Color
	WarningColor      theme.Color
	ExtraColor        theme.Color

	LabelFontSize    float64
	LabelHeight      float64
	ErrorFontSize    float64
	ColonMarginStart float64
	ColonMarginEnd   float64
	ItemMarginBottom float64
	InlineMarginEnd  float64
	VerticalLabelGap float64
	HelperGap        float64
	LabelColSpan     int
	WrapperColSpan   int
	FormWidth        float64
	ControlHeight    float64
}

// ResolveForm resolves form geometry/colors from seed + props.
func ResolveForm(seed theme.Tokens, p FormProps) FormResolved {
	r := FormResolved{
		Layout:            FormLayout(p),
		RequiredMark:      FormRequiredMark(p),
		LabelAlign:        formLabelAlign(p),
		LabelWrap:         p.LabelWrap,
		Colon:             FormColon(p),
		Size:              p.Size,
		Variant:           p.Variant,
		Disabled:          p.Disabled,
		LabelColor:        seed.ColorTextHeading,
		RequiredMarkColor: seed.ColorError,
		ErrorColor:        seed.ColorError,
		WarningColor:      seed.ColorWarning,
		ExtraColor:        seed.ColorTextDescription,
		LabelFontSize:     seed.FontSize,
		LabelHeight:       seed.ControlHeight,
		ErrorFontSize:     seed.FontSizeSM,
		ColonMarginStart:  seed.MarginXXS / 2,
		ColonMarginEnd:    seed.MarginXS,
		ItemMarginBottom:  seed.MarginLG,
		InlineMarginEnd:   seed.Margin,
		VerticalLabelGap:  seed.PaddingXS,
		HelperGap:         seed.MarginXXS,
		LabelColSpan:      8,
		WrapperColSpan:    16,
		FormWidth:         FormWidth(p),
		ControlHeight:     seed.ControlHeight,
	}
	if r.Size == "" {
		r.Size = "middle"
	}
	switch r.Size {
	case "small":
		r.ControlHeight = seed.ControlHeightSM
	case "large":
		r.ControlHeight = seed.ControlHeightLG
	}
	if p.LabelCol.Span > 0 {
		r.LabelColSpan = p.LabelCol.Span
	}
	if p.WrapperCol.Span > 0 {
		r.WrapperColSpan = p.WrapperCol.Span
	}
	if r.Layout == "inline" {
		r.ItemMarginBottom = 0
	}
	return r
}

func formLabelAlign(p FormProps) string {
	if p.LabelAlign == "left" {
		return "left"
	}
	return "right"
}

// FormResolveSize maps Form size to the control size tier（middle → medium）.
func FormResolveSize(size string) string {
	switch size {
	case "small":
		return "small"
	case "large":
		return "large"
	}
	return "medium"
}