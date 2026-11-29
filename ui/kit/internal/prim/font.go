package prim

import "github.com/energye/gpui/render/text"

// Face is the text face type used by kit labels. It aliases render/text.Face
// so product widgets never import render directly.
type Face = text.Face

// FontWeight mirrors render/text.FontWeight through the L1 facade.
type FontWeight = text.FontWeight

const (
	// WeightRegular is 400.
	WeightRegular = text.WeightRegular
	// WeightMedium is 500.
	WeightMedium = text.WeightMedium
	// WeightSemibold is 600 (antd fontWeightStrong, used by Typography strong/title).
	WeightSemibold = text.FontWeight(600)
	// WeightBold is 700.
	WeightBold = text.WeightBold
)

// DeriveFace returns face at size points carrying weight w (single derivation
// entry; 0 weight keeps the source grade). Product widgets build per-run bold
// faces through this facade instead of importing render/text directly.
func DeriveFace(face Face, size float64, w FontWeight) Face {
	return text.DeriveFace(face, size, w)
}

// LoadSystemFace loads the default UI font chain at the given point size.
// Returns nil when no system font is available (text stays invisible rather
// than drawing black bars).
func LoadSystemFace(points float64) Face {
	if points <= 0 {
		points = 14
	}
	// MultiFace chain: UI first, then CJK/Thai/Devanagari/Arabic. A single
	// LoadDefaultFace drops CJK glyphs (the hello snapshot showed only the
	// Latin fragments of mixed strings).
	face, _, err := text.LoadMultiFace(points)
	if err == nil && face != nil {
		return face
	}
	face, _, err = text.LoadDefaultFace(points)
	if err != nil {
		return nil
	}
	return face
}
