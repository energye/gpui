package kit

// affix_paint.go — shared prefix/suffix affix painting (icon name or text),
// used by Input and InputNumber so both render real antd glyphs / text and
// can measure the affix for layout.

import (
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func affixIsIcon(s string) bool {
	return prim.IsKnownAntdIcon(s, iconPaintTheme(s)) || prim.IsKnownIconGlyph(s)
}

// AffixWidth returns the painted affix width (icon edge or measured text).
func AffixWidth(seed theme.Tokens, face text.Face, s string, fontSize float64) float64 {
	if s == "" {
		return 0
	}
	if affixIsIcon(s) {
		return fontSize
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  s,
		Style: prim.TextStyle{FontSize: fontSize, HasColor: true, Weight: 400},
		Seed:  seed,
		Face:  face,
	})
	return lbl.MeasureWidth(s)
}

// PaintAffix draws a prefix (anchor = left) or suffix (anchor = right) that is
// either a known antd icon name or plain text.
func PaintAffix(pc *rendering.PaintContext, seed theme.Tokens, face text.Face, s string, anchor, cy, edge, fontSize float64, iconCol, textCol theme.Color, prefix bool) {
	if s == "" {
		return
	}
	if affixIsIcon(s) {
		x := anchor
		if !prefix {
			x = anchor - edge
		}
		spec := prim.IconPaintSpec{Name: s, Theme: iconPaintTheme(s), Main: iconCol}
		pc.Save()
		pc.Translate(x, cy-edge/2)
		prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
		pc.RestoreCanvas()
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  s,
		Style: prim.TextStyle{FontSize: fontSize, Color: textCol, HasColor: true, Weight: 400},
		Seed:  seed,
		Face:  face,
	})
	tw := lbl.MeasureWidth(s)
	x := anchor
	if !prefix {
		x = anchor - tw
	}
	pc.PaintChildAt(lbl, x, cy-fontSize*seed.LineHeight/2)
}
