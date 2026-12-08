//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestTimelineItemPlacement(t *testing.T) {
	p := TimelineProps{Mode: TimelineModeAlternate}
	if got := TimelineItemPlacement(p, TimelineItem{}, 0); got != TimelineModeStart {
		t.Fatalf("alt even = %q", got)
	}
	if got := TimelineItemPlacement(p, TimelineItem{}, 1); got != TimelineModeEnd {
		t.Fatalf("alt odd = %q", got)
	}
	if got := TimelineItemPlacement(p, TimelineItem{Placement: "end"}, 0); got != TimelineModeEnd {
		t.Fatalf("explicit placement = %q", got)
	}
	if got := TimelineItemPlacement(p, TimelineItem{Position: "left"}, 1); got != TimelineModeStart {
		t.Fatalf("legacy position = %q", got)
	}
	if got := TimelineItemPlacement(TimelineProps{Mode: TimelineModeEnd}, TimelineItem{Placement: "start"}, 0); got != TimelineModeStart {
		t.Fatalf("override end mode = %q", got)
	}
}

func TestTimelineTitleSpan(t *testing.T) {
	r := ResolveTimeline(theme.DefaultTokens(), TimelineProps{})
	if got := timelineTitleSpan(TimelineProps{}, r); got != 0 {
		t.Fatalf("default span = %v, want 0", got)
	}
	if got := timelineTitleSpan(TimelineProps{TitleSpan: 100}, r); got != 100 {
		t.Fatalf("px span = %v", got)
	}
	if got := timelineTitleSpan(TimelineProps{TitleSpanPercent: "25%", Width: 600}, r); got != 150 {
		t.Fatalf("percent span = %v", got)
	}
}

func TestTimelineHorizontalLayout(t *testing.T) {
	p := TimelineProps{
		TrackID: "tlh", Orientation: "horizontal", Width: 600,
		Items: []TimelineItem{{Content: "Init"}, {Content: "Start"}, {Content: "Done"}},
	}
	ro, release := HeadlessTreeWithTheme(Timeline(p), theme.DefaultTokens(), 700, 800)
	defer release()
	rects := TrackedRects(ro)
	root, ok := rects["tlh#horizontal"]
	if !ok || root.Size().Width < 590 || root.Size().Height <= 0 {
		t.Fatalf("horizontal root = %+v ok=%v", root, ok)
	}
	c0, ok := rects["tlh#h0"]
	if !ok || c0.Size().Width < 100 {
		t.Fatalf("cell0 = %+v ok=%v", c0, ok)
	}
	if _, ok := rects["tlh#h2"]; !ok {
		t.Fatal("missing cell2")
	}
}
