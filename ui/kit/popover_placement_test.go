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

func TestPopoverGeometryThemes(t *testing.T) {
	cases := []struct {
		name     string
		tokens   theme.Tokens
		wire     bool
		wantW    float64
		wantH    float64
		margin   float64
		titlePt  float64
		contentV float64
	}{
		{"default", theme.DefaultTokens(), false, 201, 98, 8, 0, 0},
		{"dark", theme.DarkTokens(), false, 201, 98, 8, 0, 0},
		{"compact", theme.CompactTokens(), false, 201, 88, 4, 0, 0},
		{"dark-compact", theme.DarkCompactTokens(), false, 201, 88, 4, 0, 0},
		{"wireframe", theme.DefaultTokens(), true, 209, 100, 0, 5, 12},
		{"wireframe-compact", theme.CompactTokens(), true, 193, 84, 0, 4, 8},
	}
	for _, c := range cases {
		p := DefaultPopoverProps()
		p.Title = "Title"
		p.Content = "Content\nContent"
		p.Wireframe = c.wire
		in := BuildPopover(DefaultScopeCtx().WithTheme(c.tokens), p)
		if in.r.TitleMarginBottom != c.margin {
			t.Fatalf("%s margin = %v want %v", c.name, in.r.TitleMarginBottom, c.margin)
		}
		if c.wire {
			if in.r.TitlePadTop != c.titlePt || in.r.ContentPadV != c.contentV {
				t.Fatalf("%s wire pads = %v/%v want %v/%v", c.name, in.r.TitlePadTop, in.r.ContentPadV, c.titlePt, c.contentV)
			}
		}
		w, h := in.BubbleSize()
		if w != c.wantW || h != c.wantH {
			t.Fatalf("%s bubble = %vx%v want %vx%v", c.name, w, h, c.wantW, c.wantH)
		}
	}
}

func TestPopoverArrowSwitch(t *testing.T) {
	p := DefaultPopoverProps()
	if !PopoverArrowVisible(p) {
		t.Fatal("arrow default should be visible")
	}
	p.Arrow = false
	p.ArrowSet = true
	if PopoverArrowVisible(p) {
		t.Fatal("arrow=false should hide")
	}
}

// ContentWidget 槽：自定义内容进入气泡内容树，并参与气泡尺寸测量。
func TestPopoverContentWidget(t *testing.T) {
	p := DefaultPopoverProps()
	p.TrackID = "pop-content-test"
	p.ContentWidget = TrackedRect("pop-content-node", Text("widget"))
	p.Open = true
	p.OpenSet = true
	in := BuildPopover(DefaultScopeCtx(), p)
	in.SetContentSize(60, 24)
	ro, release := HeadlessTree(in.popupContentWidget(), 300, 200)
	defer release()
	if _, ok := TrackedRects(ro)["pop-content-node"]; !ok {
		t.Fatal("content widget node missing from popup content tree")
	}
	w, h := in.BubbleSize()
	if w < 60 || h < 24 {
		t.Fatalf("bubble size = %vx%v, want at least content 60x24", w, h)
	}
}

// TitleWidget 槽：自定义标题进入气泡标题区树，并参与气泡尺寸测量。
func TestPopoverTitleWidget(t *testing.T) {
	p := DefaultPopoverProps()
	p.TrackID = "pop-title-test"
	p.TitleWidget = TrackedRect("pop-title-node", Text("custom title"))
	p.Open = true
	p.OpenSet = true
	in := BuildPopover(DefaultScopeCtx(), p)
	in.SetTitleSize(80, 20)
	ro, release := HeadlessTree(in.popupContentWidget(), 300, 200)
	defer release()
	if _, ok := TrackedRects(ro)["pop-title-node"]; !ok {
		t.Fatal("title widget node missing from popup content tree")
	}
	w, h := in.BubbleSize()
	if w < 80 || h < 20 {
		t.Fatalf("bubble size = %vx%v, want at least title 80x20", w, h)
	}
}
