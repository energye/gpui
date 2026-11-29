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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// BuildTypography is the sole construction entry: build → bind → attach.
// The render root is a single styled label (no operator chrome yet —
// operators land with the copy/edit legs); the WidgetNode welds the
// binding per KIT_FRAME_BINDING_PLAN 件 1.
func BuildTypography(ctx scope.Ctx, p TypographyProps) (*TypographyInstance, *scope.WidgetNode) {
	c := ctx.Normalize()
	disabled := scope.DisabledOr(c.Disabled, p.Disabled)
	res := ResolveTypography(c.Theme, p, disabled)

	label := rendering.NewRenderText(p.Value)
	if len(p.Segments) > 0 {
		base := p.Face
		if base == nil {
			base = c.Face
		}
		label.SetRuns(typographySegmentRuns(p.Segments, res, base, c.Theme))
	}
	if p.MaxWidth > 0 {
		label.SetMaxWidth(p.MaxWidth)
	}
	if p.Face != nil {
		label.SetFace(p.Face)
	}
	if st := res.TypographyLabelStyle(); st.FontSize > 0 {
		label.SetFontSize(st.FontSize)
		label.SetColor(st.Color.R, st.Color.G, st.Color.B, st.Color.A)
	}
	if res.Weight > 0 {
		label.SetFontWeight(res.Weight)
	}
	label.SetDecoration(res.Decoration)
	label.SetItalic(p.Italic)
	// 行距按官方 token：Title=lineHeightHeading{Level}，Paragraph=lineHeight。
	if res.LineMult > 0 {
		label.LineSpacing = res.LineMult
	}
	// Ellipsis quick path: rows cap + overflow mark (binary cut lands with
	// the measure leg; single-line overflow uses the render-level mark).
	if p.Ellipsis.On && !p.Ellipsis.Middle {
		if rows := p.Ellipsis.Rows; rows > 0 {
			label.SetMaxLines(rows)
		}
		label.SetOverflow(rendering.TextOverflowEllipsis)
	}

	inst := newTypographyInstance(c, p, label)
	// 组装根（chips/operators/suffix/click 区）：Attach 的绑定目标；
	// 无任何包装件时 buildTypographyRoot 返回裸 label（旧形态）。
	inst.root = buildTypographyRoot(inst, disabled, p, res, label)
	node := scope.Attach(inst, TypographySubscribedAspects()...)
	inst.Mount(c, node)
	return inst, node
}

// Syntax sugar for the four antd forms.

// BuildTypographyText builds inline text.
func BuildTypographyText(ctx scope.Ctx, p TypographyProps) (*TypographyInstance, *scope.WidgetNode) {
	p.Kind = TypographyText
	return BuildTypography(ctx, p)
}

// BuildTypographyTitle builds a heading; level defaults to 1.
func BuildTypographyTitle(ctx scope.Ctx, p TypographyProps) (*TypographyInstance, *scope.WidgetNode) {
	p.Kind = TypographyTitle
	if p.Level <= 0 {
		p.Level = 1
	}
	return BuildTypography(ctx, p)
}

// BuildTypographyParagraph builds a body paragraph.
func BuildTypographyParagraph(ctx scope.Ctx, p TypographyProps) (*TypographyInstance, *scope.WidgetNode) {
	p.Kind = TypographyParagraph
	return BuildTypography(ctx, p)
}

// BuildTypographyLink builds hyperlink-styled text.
func BuildTypographyLink(ctx scope.Ctx, p TypographyProps) (*TypographyInstance, *scope.WidgetNode) {
	p.Kind = TypographyLink
	return BuildTypography(ctx, p)
}

// typographySegmentRuns builds rich inline runs (strong/code/mark/keyboard/
// decoration/type) for a Paragraph's Segments (children equivalence). Each run
// carries its own face (bold via weight), color, decoration and inline chrome;
// the line wraps as one paragraph in the rich-text engine.
func typographySegmentRuns(segs []TypographySegment, res ResolvedTypography, base Face, seed theme.Tokens) []rendering.TextRun {
	size := res.FontSize
	if size <= 0 {
		size = 14
	}
	out := make([]rendering.TextRun, 0, len(segs))
	for _, s := range segs {
		if s.Text == "" {
			continue
		}
		r := rendering.TextRun{Text: s.Text, Face: base, FontSize: size}
		col := res.Color
		if s.Type != "" {
			col = resolveSegmentColor(seed, s.Type, res.Color)
		}
		r.R, r.G, r.B, r.A = col.R, col.G, col.B, col.A
		if r.A == 0 {
			r.A = 1
		}
		if s.Strong {
			r.Face = prim.DeriveFace(base, size, prim.WeightSemibold)
		}
		if s.Underline {
			r.Decoration |= prim.DecorationUnderline
		}
		if s.Delete {
			r.Decoration |= prim.DecorationLineThrough
		}
		switch {
		case s.Code:
			r.FontSize = size * 0.85
			r.Face = prim.DeriveFace(base, r.FontSize, 0)
			r.BgR, r.BgG, r.BgB, r.BgA = res.ChipBg.R, res.ChipBg.G, res.ChipBg.B, res.ChipBg.A
			r.BorderR, r.BorderG, r.BorderB, r.BorderA = res.ChipBorder.R, res.ChipBorder.G, res.ChipBorder.B, res.ChipBorder.A
			r.BorderWidth = 1
			r.Radius = res.ChipRadius
			r.PadInline, r.PadTop, r.PadBottom = size*0.4, size*0.2, size*0.1
		case s.Keyboard:
			r.FontSize = size * 0.85
			r.Face = prim.DeriveFace(base, r.FontSize, 0)
			r.BgR, r.BgG, r.BgB, r.BgA = res.KbdBg.R, res.KbdBg.G, res.KbdBg.B, res.KbdBg.A
			r.BorderR, r.BorderG, r.BorderB, r.BorderA = res.ChipBorder.R, res.ChipBorder.G, res.ChipBorder.B, res.ChipBorder.A
			r.BorderBottomWidth = 2
			r.Radius = res.ChipRadius
			r.PadInline, r.PadTop, r.PadBottom = size*0.4, size*0.15, size*0.1
		case s.Mark:
			r.BgR, r.BgG, r.BgB, r.BgA = res.MarkBg.R, res.MarkBg.G, res.MarkBg.B, res.MarkBg.A
			r.Radius = res.ChipRadius
			r.PadInline = 1
		}
		out = append(out, r)
	}
	return out
}

// resolveSegmentColor maps a segment's semantic type to its token color
// (mirrors ResolveTypography's type switch; "" keeps fallback).
func resolveSegmentColor(seed theme.Tokens, t TypographyType, fallback theme.Color) theme.Color {
	switch t {
	case TypographyTypeSecondary:
		return seed.ColorTextDescription
	case TypographyTypeSuccess:
		return seed.ColorSuccess
	case TypographyTypeWarning:
		return seed.ColorWarning
	case TypographyTypeDanger:
		return seed.ColorError
	default:
		return fallback
	}
}
