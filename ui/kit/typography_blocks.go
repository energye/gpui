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

// typography_blocks.go — Typography 块级子节点（<ul>/<blockquote>/<pre> 的桌面
// 组合等价，Flutter 组合语义 C4）：由白名单件组合，内容子件可为 Text/Link 等。

// TypographyList renders an unordered list (<ul>): each item prefixed with a
// bullet marker, vertically stacked. Item widgets are composed by the caller
// (e.g. TypographyLink items).
func TypographyList(items ...Widget) Widget {
	return Stateless(func(ctx BuildContext) Widget {
		t := ctx.Theme()
		rows := make([]Widget, 0, len(items))
		for _, it := range items {
			rows = append(rows, Padding(EdgeInsets{Top: 2, Bottom: 2},
				Row(
					Text("•", TextColor(t.ColorText), TextSize(t.FontSize)),
					SizedBox(8, 1, nil),
					it,
				)))
		}
		return Column(rows...)
	})
}

// TypographyQuote renders a blockquote: a left rule (colorBorder, 4px) with
// inset content (antd blockquote: borderLeft 4px + padding-inline-start).
func TypographyQuote(child Widget) Widget {
	return Stateless(func(ctx BuildContext) Widget {
		t := ctx.Theme()
		return DecoratedBox(PrimDecorSpec{
			Border: t.ColorBorder, BorderWidth: 4,
			// NoSides = 上/右/下/左（CSS TRBL）：只留左边框。
			NoSides: [4]bool{true, true, true, false},
		}, Padding(EdgeInsets{Left: 12, Top: 4, Bottom: 4}, child))
	})
}

// TypographyCodeBlock renders a <pre> block: filled container
// (colorFillAlter, radius 6) with inset monospace-intent body text.
func TypographyCodeBlock(text string) Widget {
	return Stateless(func(ctx BuildContext) Widget {
		t := ctx.Theme()
		return DecoratedBox(PrimDecorSpec{Bg: t.ColorFillAlter, Radius: 6},
			Padding(EdgeInsetsAll(12),
				Text(text, TextColor(t.ColorText), TextSize(t.FontSize))))
	})
}
