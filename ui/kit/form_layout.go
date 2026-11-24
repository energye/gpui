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
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// form_layout.go — Form.Item 三段式布局（label / 控件 / 错误文案）。
// 度量取官方 token：label 高=controlHeight、labelColon 前 2 后 8、
// 控件↔错误距 4、错误 12px colorError、项底距 marginLG=24（inline 0）、
// vertical label 底距 paddingXS=8。

// formMeasureText measures a run width with the inherited face.
func formMeasureText(ctx BuildContext, text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: fontSize, Weight: 400},
		Face:  ctx.Face(), Seed: ctx.Theme(),
	})
	return lbl.MeasureWidth(text)
}

// formColWidth maps a 24-grid span to logical px.
func formColWidth(span int, width float64) float64 {
	if span <= 0 {
		return 0
	}
	return width * float64(span) / 24
}

// formItemLabel builds the label block (star + text + colon + optional) with
// right alignment inside labelW for horizontal forms.
func formItemLabel(ctx BuildContext, r FormResolved, p FormItemProps, layout string, labelW float64, required, colon bool, align string) Widget {
	// Form-level colon already resolved by caller (p.Colon nil → form value);
	// 绘制冒号仅 horizontal。
	requiredMark := r.RequiredMark
	if requiredMark == "" {
		requiredMark = "true"
	}
	var parts []Widget
	contentW := 0.0
	if required && requiredMark == "true" {
		parts = append(parts, Text("*", TextSize(r.LabelFontSize), TextColor(r.RequiredMarkColor)))
		parts = append(parts, SizedBox(r.HelperGap, 0, nil))
		contentW += formMeasureText(ctx, "*", r.LabelFontSize) + r.HelperGap
	}
	labelMax := labelW
	if labelMax <= 0 {
		labelMax = 0
	}
	opts := []TextOption{TextSize(r.LabelFontSize), TextColor(r.LabelColor)}
	if !r.LabelWrap {
		if horizonLabelMax := labelMax - contentW - 60; horizonLabelMax > 8 {
			opts = append(opts, TextMaxWidth(horizonLabelMax), TextEllipsis())
		}
	}
	if p.Label != "" {
		parts = append(parts, Text(p.Label, opts...))
		contentW += formMeasureText(ctx, p.Label, r.LabelFontSize)
	}
	if colon && layout == "horizontal" && p.Label != "" {
		parts = append(parts, SizedBox(r.ColonMarginStart, 0, nil),
			Text(":", TextSize(r.LabelFontSize), TextColor(r.LabelColor)), SizedBox(r.ColonMarginEnd, 0, nil))
		contentW += r.ColonMarginStart + formMeasureText(ctx, ":", r.LabelFontSize) + r.ColonMarginEnd
	}
	if requiredMark == "optional" && !required && p.Label != "" {
		parts = append(parts, SizedBox(r.HelperGap, 0, nil),
			Text("（可选）", TextSize(r.LabelFontSize), TextColor(r.ExtraColor)))
		contentW += r.HelperGap + formMeasureText(ctx, "（可选）", r.LabelFontSize)
	}
	row := Row(parts...)
	if layout != "horizontal" {
		// vertical/inline：label 自适应宽度（vertical 换行由 extent 决定）。
		return row
	}
	if labelW > 0 && align != "left" {
		prefix := labelW - contentW
		if prefix < 0 {
			prefix = 0
		}
		row = Row(SizedBox(prefix, 0, nil), row)
	}
	// horizontal：label 高 = controlHeight，内容垂直居中（与控件同高对齐）。
	return SizedBox(labelW, r.LabelHeight, Center(row))
}

// formItemFeedback renders help/errors/extra under the control column.
func formItemFeedback(ctx BuildContext, r FormResolved, errors, warnings []string, help, extra string) Widget {
	var lines []Widget
	if help != "" {
		lines = append(lines, Text(help, TextSize(r.ErrorFontSize), TextColor(r.ExtraColor)))
	} else if len(errors) > 0 {
		lines = append(lines, Text(strings.Join(errors, "\n"), TextSize(r.ErrorFontSize), TextColor(r.ErrorColor)))
	} else if len(warnings) > 0 {
		lines = append(lines, Text(strings.Join(warnings, "\n"), TextSize(r.ErrorFontSize), TextColor(r.WarningColor)))
	}
	if extra != "" {
		lines = append(lines, Text(extra, TextSize(r.LabelFontSize), TextColor(r.ExtraColor)))
	}
	if len(lines) == 0 {
		return nil
	}
	return Padding(EdgeInsets{Top: r.HelperGap}, ColumnSpacingMin(0, lines...))
}

func formStatusColor(r FormResolved, status string) theme.Color {
	switch status {
	case "error":
		return r.ErrorColor
	case "warning":
		return r.WarningColor
	}
	return r.LabelColor
}