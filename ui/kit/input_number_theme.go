//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// input_number_theme.go — InputNumber 几何/颜色（官方 input-number/style/token.ts
// prepareComponentToken verbatim，复用 Input 几何）。

import (
	"math"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/theme"
)

// InputNumberResolved carries geometry + colors for one InputNumber.
type InputNumberResolved struct {
	InputResolved                 // 复用 Input 几何（height/pad/font/radius）
	ControlWidth      float64     // 90
	HandleWidth       float64     // controlHeightSM - lineWidth*2 = 22
	HandleFont        float64     // fontSize/2 = 7
	HandleBg          theme.Color // colorBgContainer
	HandleActiveBg    theme.Color // colorFillAlter
	HandleHoverColor  theme.Color // colorPrimary
	HandleBorderColor theme.Color // colorBorder
}

// ResolveInputNumber resolves geometry + colors from seed + props.
func ResolveInputNumber(seed theme.Tokens, props InputNumberProps) InputNumberResolved {
	// 复用 Input 几何（size/variant 一致）。
	base := ResolveInput(seed, InputProps{
		Size: props.Size, Variant: props.Variant, VariantSet: props.VariantSet,
		Bordered: props.Bordered, BorderedSet: props.BorderedSet,
		Status: props.Status, Disabled: props.Disabled,
	})
	r := InputNumberResolved{
		InputResolved:     base,
		ControlWidth:      90,
		HandleWidth:       seed.ControlHeightSM - seed.LineWidth*2, // 22
		HandleFont:        seed.FontSize / 2,                       // 7
		HandleBg:          seed.ColorBgContainer,
		HandleActiveBg:    seed.ColorFillAlter,
		HandleHoverColor:  seed.ColorPrimary,
		HandleBorderColor: seed.ColorBorder,
	}
	return r
}

// roundToPrecision rounds v to n decimal places.
func roundToPrecision(v float64, n int) float64 {
	if n < 0 {
		return v
	}
	pow := math.Pow(10, float64(n))
	return math.Round(v*pow) / pow
}

// FormatInputNumber formats v to a display string (precision / separator).
func FormatInputNumber(p InputNumberProps, v float64) string {
	return FormatInputNumberInfo(p, v, InputNumberFormatterInfo{})
}

// FormatInputNumberInfo formats with the official formatter info
// ({userTyping,input}); the formatter receives the live edit state.
func FormatInputNumberInfo(p InputNumberProps, v float64, info InputNumberFormatterInfo) string {
	if p.Formatter != nil {
		return p.Formatter(v, info)
	}
	if p.PrecisionSet && p.Precision > 0 {
		return formatFixed(v, p.Precision, p.DecimalSeparator)
	}
	// 去尾零。
	return formatTrim(v, p.DecimalSeparator)
}

// ParseInputNumber parses edited text back to a number (official parser wins;
// otherwise DecimalSeparator is normalized; invalid text is ignored).
func ParseInputNumber(p InputNumberProps, s string) (float64, bool) {
	if p.Parser != nil {
		return p.Parser(s), true
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if p.DecimalSeparator != "" && p.DecimalSeparator != "." {
		s = strings.ReplaceAll(s, p.DecimalSeparator, ".")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// formatFixed formats v with exactly n decimals (custom separator).
func formatFixed(v float64, n int, sep string) string {
	s := itoaFloat(v, n)
	if sep != "" && sep != "." {
		s = replaceDot(s, sep)
	}
	return s
}

// formatTrim formats v without trailing zeros.
func formatTrim(v float64, sep string) string {
	s := itoaTrim(v)
	if sep != "" && sep != "." {
		s = replaceDot(s, sep)
	}
	return s
}

func replaceDot(s, sep string) string {
	out := ""
	for _, c := range s {
		if c == '.' {
			out += sep
		} else {
			out += string(c)
		}
	}
	return out
}

// itoaFloat formats v with exactly n decimals.
func itoaFloat(v float64, n int) string {
	return strconv.FormatFloat(v, 'f', n, 64)
}

// itoaTrim formats v without trailing zeros.
func itoaTrim(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
