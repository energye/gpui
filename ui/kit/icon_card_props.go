//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"github.com/energye/gpui/ui/theme"
)

// IconCardProps configures one interactive catalog card (antd icon overview
// page parity): hover highlights the card, click activates the hook.
// Value semantics: create, pass to IconCard.
type IconCardProps struct {
	// Name is the icon registry name (kebab, e.g. "step-backward").
	Name string
	// Variant selects the official theme: outlined|filled|twotone.
	Variant string
	// Label captions the card; empty falls back to Name.
	Label string
	// Size is the glyph edge; 0 means DefaultIconCardGlyph (32).
	Size float64
	// CardW/CardH are the card box edges; 0 means the official default
	// 184x96 catalog slot.
	CardW float64
	CardH float64
	// OnClick fires once per tap with the card's icon name.
	OnClick func(name string)
	// Disabled swallows hover/press/click and shows the disabled tokens.
	Disabled bool
	// AriaLabel overrides the semantic label; empty falls back to Name.
	AriaLabel string
	// Face overrides the app font; nil = use BuildContext.Face().
	Face Face
}

// DefaultIconCardGlyph is the catalog glyph edge (matches the current
// showcase composition: a 32px glyph in the 36px slot).
const DefaultIconCardGlyph = 32.0

// DefaultIconCardW / DefaultIconCardH are the official catalog card slot.
const (
	DefaultIconCardW = 184.0
	DefaultIconCardH = 96.0
)

// iconCardPalette is one card's state palette, resolved from theme tokens
// (icon.md 6.2.2: no hardcoded brand colors).
type iconCardPalette struct {
	bg     theme.Color
	border theme.Color
	glyph  theme.Color
	label  theme.Color

	hoverBg     theme.Color
	hoverBorder theme.Color
	hoverGlyph  theme.Color

	pressedBg theme.Color
}

// resolveIconCardPalette maps the card states to Design Tokens:
// idle = container bg + secondary border + secondary text; hover/press =
// primary bg tokens + primary glyph and label (antd icon overview parity).
func resolveIconCardPalette(tok theme.Tokens) iconCardPalette {
	return iconCardPalette{
		bg:     tok.ColorBgContainer,
		border: tok.ColorBorderSecondary,
		glyph:  tok.ColorTextSecondary,
		label:  tok.ColorTextSecondary,

		hoverBg:     tok.ColorPrimaryBg,
		hoverBorder: tok.ColorPrimary,
		hoverGlyph:  tok.ColorPrimary,

		pressedBg: tok.ColorPrimaryBgHover,
	}
}

// iconCardLabel returns the caption text.
func (p IconCardProps) iconCardLabel() string {
	if p.Label != "" {
		return p.Label
	}
	return p.Name
}

// iconCardSize returns the glyph edge.
func (p IconCardProps) iconCardSize() float64 {
	if p.Size > 0 {
		return p.Size
	}
	return DefaultIconCardGlyph
}

// iconCardW returns the card width.
func (p IconCardProps) iconCardW() float64 {
	if p.CardW > 0 {
		return p.CardW
	}
	return DefaultIconCardW
}

// iconCardH returns the card height.
func (p IconCardProps) iconCardH() float64 {
	if p.CardH > 0 {
		return p.CardH
	}
	return DefaultIconCardH
}
