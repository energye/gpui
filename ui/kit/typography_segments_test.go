package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

func TestTypographySegmentRuns(t *testing.T) {
	face := prim.LoadSystemFace(14)
	if face == nil {
		t.Skipf("no system face")
	}
	seed := theme.DefaultTokens()
	res := ResolveTypography(seed, DefaultTypographyProps(), false)
	segs := []TypographySegment{
		{Text: "plain "},
		{Text: "bold", Strong: true},
		{Text: " "},
		{Text: "code", Code: true},
		{Text: " "},
		{Text: "Esc", Keyboard: true},
		{Text: " "},
		{Text: "mark", Mark: true},
		{Text: "danger", Type: TypographyTypeDanger},
	}
	runs := typographySegmentRuns(segs, res, face, seed)
	if len(runs) != len(segs) {
		t.Fatalf("runs = %d want %d", len(runs), len(segs))
	}
	// plain run: no chrome
	if runs[0].BgA != 0 || runs[0].BorderWidth != 0 {
		t.Fatalf("plain run has chrome: %+v", runs[0])
	}
	// strong: heavier derived face
	if runs[1].Face == nil || runs[1].Face == face {
		t.Fatalf("strong run did not derive a bold face")
	}
	// code: bg + border + radius + padding
	if runs[3].BgA == 0 || runs[3].BorderWidth == 0 || runs[3].Radius == 0 || runs[3].PadInline == 0 {
		t.Fatalf("code run chrome missing: %+v", runs[3])
	}
	// keyboard: bg + bottom band, no full border
	if runs[5].BgA == 0 || runs[5].BorderBottomWidth == 0 || runs[5].BorderWidth != 0 {
		t.Fatalf("keyboard run chrome wrong: %+v", runs[5])
	}
	// mark: bg only
	if runs[7].BgA == 0 {
		t.Fatalf("mark run bg missing")
	}
	// typed: danger color differs from default text color
	if runs[8].R == res.Color.R && runs[8].G == res.Color.G && runs[8].B == res.Color.B {
		t.Fatalf("danger segment did not recolor")
	}
}
