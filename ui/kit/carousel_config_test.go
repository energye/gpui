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

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestCarouselAdaptiveHeight(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultCarouselProps()
	p.AdaptiveHeight = true
	p.Panels = []CarouselPanel{{Title: "T", Body: "B"}, {Body: "only"}}
	in := BuildCarousel(DefaultScopeCtx(), p)
	want := carouselPanelHeight(seed, p.Panels[0])
	if _, h := in.Size(); h != want || h == p.Height {
		t.Fatalf("adaptive height = %v want %v (default %v)", h, want, p.Height)
	}
}

func TestCarouselWaitForAnimate(t *testing.T) {
	p := DefaultCarouselProps()
	p.Panels = []CarouselPanel{{}, {}, {}}
	p.WaitForAnimate = true
	in := BuildCarousel(DefaultScopeCtx(), p)
	in.animating = true
	in.gotoSlide(2)
	if in.Current() != 0 {
		t.Fatalf("waitForAnimate should block, cur=%d", in.Current())
	}
	in.props.WaitForAnimate = false
	in.gotoSlide(2)
	if in.Current() != 2 {
		t.Fatalf("goto after animate, cur=%d", in.Current())
	}
}
