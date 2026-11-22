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
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestResolveTimeline_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveTimeline(seed, TimelineProps{})
	if r.DotSize != 10 {
		t.Fatalf("dotSize = %v want itemHeadSize 10", r.DotSize)
	}
	if r.TailWidth != seed.LineWidthBold {
		t.Fatalf("tailWidth = %v want lineWidthBold %v", r.TailWidth, seed.LineWidthBold)
	}
	if r.TailColor != seed.ColorSplit {
		t.Fatalf("tailColor mismatch")
	}
	if r.ItemPaddingBottom != seed.Padding*1.25 {
		t.Fatalf("itemPaddingBottom = %v want padding×1.25", r.ItemPaddingBottom)
	}
	if r.ContentFontSize != seed.FontSize || r.ContentColor != seed.ColorText {
		t.Fatalf("content face mismatch")
	}
	if r.ContentGap != 16 {
		t.Fatalf("contentGap = %v", r.ContentGap)
	}
}

func TestTimelineItemColor(t *testing.T) {
	seed := theme.DefaultTokens()
	cases := []struct {
		color string
		want  theme.Color
	}{
		{TimelineColorBlue, seed.ColorPrimary},
		{TimelineColorRed, seed.ColorError},
		{TimelineColorGreen, seed.ColorSuccess},
		{TimelineColorGray, seed.ColorTextDisabled},
		{"", seed.ColorPrimary}, // 默认 blue
	}
	for _, c := range cases {
		if got := TimelineItemColor(seed, c.color); got != c.want {
			t.Fatalf("%q: color mismatch", c.color)
		}
	}
}
