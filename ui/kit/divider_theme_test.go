package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/theme"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestResolveDividerPlain(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveDivider(seed, DefaultDividerProps())
	if r.Orientation != DividerHorizontal || r.Variant != DividerSolid {
		t.Fatalf("orientation/variant = %v/%v", r.Orientation, r.Variant)
	}
	if !near(r.MarginBlock, 24) {
		t.Fatalf("margin = %v", r.MarginBlock)
	}
	if r.LineColor != seed.ColorSplit || !near(r.LineWidth, 1) {
		t.Fatalf("line = %+v/%v", r.LineColor, r.LineWidth)
	}
	if !near(r.TitleFontSize, 16) || r.TitleWeight != text.WeightMedium || r.TitleColor != seed.ColorTextHeading {
		t.Fatalf("title = %v/%v/%+v", r.TitleFontSize, r.TitleWeight, r.TitleColor)
	}
	if !near(r.TitlePadLeft, 16) || !near(r.TitlePadRight, 16) {
		t.Fatalf("padding = %v/%v", r.TitlePadLeft, r.TitlePadRight)
	}
	if r.RailStartFlex != 1 || r.RailEndFlex != 1 {
		t.Fatalf("center rails = %d/%d", r.RailStartFlex, r.RailEndFlex)
	}
}

func TestResolveDividerTextPlainAndSize(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultDividerProps()
	p.Children = "Text"
	r := ResolveDivider(seed, p)
	if !near(r.MarginBlock, 16) {
		t.Fatalf("with-text margin = %v", r.MarginBlock)
	}
	p.Plain = true
	r = ResolveDivider(seed, p)
	if !near(r.TitleFontSize, 14) || r.TitleWeight != text.WeightRegular || r.TitleColor != seed.ColorText {
		t.Fatalf("plain title = %v/%v/%+v", r.TitleFontSize, r.TitleWeight, r.TitleColor)
	}
	for _, tc := range []struct {
		size DividerSize
		want float64
	}{
		{DividerSizeSmall, 8},
		{DividerSizeMedium, 16},
		{DividerSizeLarge, 24},
	} {
		p.Size = tc.size
		if got := ResolveDivider(seed, p).MarginBlock; !near(got, tc.want) {
			t.Fatalf("size %v margin = %v, want %v", tc.size, got, tc.want)
		}
	}
}

func TestResolveDividerPlacementAndMargins(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultDividerProps()
	p.Children = "Text"
	p.TitlePlacement = DividerTitleStart
	r := ResolveDivider(seed, p)
	if r.RailStartFlex != 1 || r.RailEndFlex != 19 {
		t.Fatalf("start rails = %d/%d", r.RailStartFlex, r.RailEndFlex)
	}
	p.TitlePlacement = DividerTitleEnd
	r = ResolveDivider(seed, p)
	if r.RailStartFlex != 19 || r.RailEndFlex != 1 {
		t.Fatalf("end rails = %d/%d", r.RailStartFlex, r.RailEndFlex)
	}

	p.TitlePlacement = DividerTitleStart
	p.OrientationMargin = "20"
	r = ResolveDivider(seed, p)
	if r.RailStartFlex != 0 || r.RailEndFlex != 1 || !near(r.TitleMarginLeft, 20) || !near(r.TitlePadLeft, 0) {
		t.Fatalf("px margin = %+v", r)
	}
	p.OrientationMargin = "2em"
	if got := ResolveDivider(seed, p).TitleMarginLeft; !near(got, 32) {
		t.Fatalf("em margin = %v", got)
	}
	p.OrientationMargin = "10%"
	r = ResolveDivider(seed, p)
	if r.RailStartFlex != 1000 || r.RailEndFlex != 9000 {
		t.Fatalf("percent rails = %d/%d", r.RailStartFlex, r.RailEndFlex)
	}

	p.OrientationMargin = ""
	p.Styles.Content.ContentMargin = floatPtr(50)
	r = ResolveDivider(seed, p)
	if !near(r.TitleMarginLeft, 50) || !near(r.TitleMarginRight, 50) {
		t.Fatalf("styles.content.margin = %v/%v", r.TitleMarginLeft, r.TitleMarginRight)
	}
}

func TestResolveDividerVerticalAndStyles(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultDividerProps()
	p.Orientation = DividerVertical
	p.Children = "ignored"
	r := ResolveDivider(seed, p)
	if r.Title != "" || !near(r.MarginBlock, 0) {
		t.Fatalf("vertical title/margin = %q/%v", r.Title, r.MarginBlock)
	}
	if !near(r.VerticalHeight, 0.9*seed.FontSize) || !near(r.VerticalMarginInline, seed.MarginXS) || !near(r.VerticalOffset, -0.06*seed.FontSize) {
		t.Fatalf("vertical = %v/%v/%v", r.VerticalHeight, r.VerticalMarginInline, r.VerticalOffset)
	}

	line := theme.Hex("#7cb305")
	bg := theme.Hex("#fafafa")
	font := 18.0
	rootOpacity, railOpacity := 0.6, 0.85
	italic := true
	p = DefaultDividerProps()
	p.Children = "Styled"
	p.Variant = DividerDotted
	p.Styles.Root.LineColor = &line
	p.Styles.Root.LineWidth = floatPtr(2)
	p.Styles.Root.Background = &bg
	p.Styles.Root.Opacity = &rootOpacity
	p.Styles.Rail.Opacity = &railOpacity
	p.Styles.Content.ContentColor = &line
	p.Styles.Content.ContentSize = &font
	p.Styles.Content.ContentItalic = &italic
	r = ResolveDivider(seed, p)
	if r.LineColor != line || !near(r.LineWidth, 2) || r.Variant != DividerDotted {
		t.Fatalf("line override = %+v/%v/%v", r.LineColor, r.LineWidth, r.Variant)
	}
	if r.Background == nil || *r.Background != bg || !near(r.RootOpacity, 0.6) || !near(r.RailOpacity, 0.85) {
		t.Fatalf("root/rail style = %+v/%v/%v", r.Background, r.RootOpacity, r.RailOpacity)
	}
	if r.TitleColor != line || !near(r.TitleFontSize, 18) || !r.TitleItalic {
		t.Fatalf("content style = %+v/%v/%v", r.TitleColor, r.TitleFontSize, r.TitleItalic)
	}
}

func floatPtr(v float64) *float64 { return &v }
