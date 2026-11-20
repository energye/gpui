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
)

// DividerRole reports the a11y role: "separator" when labeled, "" when
// decorative (spec a11y probe surface; the declarative replacement for
// Instance.Role).
func DividerRole(p DividerProps) string {
	if p.AriaLabel != "" {
		return "separator"
	}
	return ""
}

// BuildDividerNode assembles the Divider render tree from L1 primitives.
// Anchors (DEV_MODE §1#5, official semantic names root/rail/content):
// "divider"=root(passive), "divider-rail"=rail(两段 index 0/1), "divider-content"=inner-text.
func BuildDividerNode(ctx scope.Ctx, p DividerProps) rendering.RenderObject {
	res := ResolveDivider(ctx.Theme, p)
	var node rendering.RenderObject
	switch res.Orientation {
	case DividerVertical:
		node = buildDividerVertical(res)
	default:
		if res.Title == "" {
			node = buildDividerPlain(res)
		} else {
			node = buildDividerWithText(ctx, p, res)
		}
	}
	if res.Background != nil {
		node = prim.NewDecoratedBox(0, 0, prim.DecorSpec{Bg: *res.Background}, node)
	}
	if res.RootOpacity < 1 {
		node = prim.NewOpacity(res.RootOpacity, node)
	}
	return TagAnchor(node, "divider", AnchorPassive)
}

func buildDividerPlain(res DividerResolved) rendering.RenderObject {
	rule := buildDividerRule(res, true, 0)
	return prim.NewPaddingBox(prim.EdgeInsets{Top: res.MarginBlock, Bottom: res.MarginBlock}, TagAnchor(rule, "divider-rail", AnchorPassive))
}

func buildDividerVertical(res DividerResolved) rendering.RenderObject {
	rule := prim.NewRule(prim.RuleSpec{
		Horizontal:  false,
		Thickness:   res.LineWidth,
		Color:       res.LineColor,
		Pattern:     dividerPattern(res.Variant),
		FixedLength: res.VerticalHeight,
		OffsetY:     res.VerticalOffset,
	})
	var child rendering.RenderObject = TagAnchor(rule, "divider-rail", AnchorPassive)
	if res.RailOpacity < 1 {
		child = prim.NewOpacity(res.RailOpacity, child)
	}
	return prim.NewPaddingBox(prim.EdgeInsets{
		Left: res.VerticalMarginInline, Right: res.VerticalMarginInline,
	}, child)
}

func buildDividerWithText(ctx scope.Ctx, p DividerProps, res DividerResolved) rendering.RenderObject {
	style := prim.TextStyle{
		FontSize: res.TitleFontSize,
		Color:    res.TitleColor,
		HasColor: true,
		LineMult: res.TitleLineHeight,
		Weight:   res.TitleWeight,
	}
	label := prim.NewLabel(prim.LabelProps{
		Text:     res.Title,
		Style:    style,
		Seed:     ctx.Theme,
		Face:     p.Face,
		MaxLines: 1,
	})
	content := prim.NewPaddingBox(prim.EdgeInsets{
		Left: res.TitlePadLeft + res.TitleMarginLeft, Right: res.TitlePadRight + res.TitleMarginRight,
	}, label)

	start := buildDividerRail(res, res.RailStartFlex)
	end := buildDividerRail(res, res.RailEndFlex)
	flex := prim.NewFlexBoxItems(true, 0, prim.CrossCenter, ctx.Dir, []prim.FlexItem{
		{Child: TagAnchor(start, "divider-rail", AnchorPassive), Flex: res.RailStartFlex, Tight: true},
		{Child: TagAnchor(content, "divider-content", AnchorPassive)},
		{Child: TagAnchor(end, "divider-rail", AnchorPassive), Flex: res.RailEndFlex, Tight: true},
	})
	return prim.NewPaddingBox(prim.EdgeInsets{Top: res.MarginBlock, Bottom: res.MarginBlock}, flex)
}

func buildDividerRail(res DividerResolved, flex int) rendering.RenderObject {
	if flex <= 0 {
		return prim.NewSizedBox(0, res.LineWidth, nil)
	}
	rule := buildDividerRule(res, true, flex)
	return rule
}

func buildDividerRule(res DividerResolved, horizontal bool, flex int) rendering.RenderObject {
	rule := prim.NewRule(prim.RuleSpec{
		Horizontal: horizontal,
		Thickness:  res.LineWidth,
		Color:      res.LineColor,
		Pattern:    dividerPattern(res.Variant),
	})
	if res.RailOpacity < 1 {
		return prim.NewOpacity(res.RailOpacity, rule)
	}
	return rule
}

func dividerPattern(v DividerVariant) prim.RulePattern {
	switch v {
	case DividerDashed:
		return prim.RuleDashed
	case DividerDotted:
		return prim.RuleDotted
	default:
		return prim.RuleSolid
	}
}
