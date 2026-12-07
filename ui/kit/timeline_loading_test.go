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

func timelineDotSpin(t *testing.T, w timelineItemWidget) bool {
	t.Helper()
	dot := w.buildDot()
	iw, ok := dot.(iconStatefulWidget)
	if !ok {
		t.Fatalf("dot is %T, want iconStatefulWidget", dot)
	}
	return iw.props.Spin
}

func TestTimelineLoadingSpin(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveTimeline(seed, TimelineProps{})
	if !timelineDotSpin(t, timelineItemWidget{item: TimelineItem{Loading: true}, r: r, seed: seed}) {
		t.Fatal("item.loading must spin (官方 LoadingOutlined)")
	}
	if !timelineDotSpin(t, timelineItemWidget{pending: true, r: r, seed: seed}) {
		t.Fatal("legacy pending default dot must spin")
	}
	if !timelineDotSpin(t, timelineItemWidget{pending: true, pendingDot: "loading", r: r, seed: seed}) {
		t.Fatal("pendingDot=loading must spin")
	}
	if timelineDotSpin(t, timelineItemWidget{item: TimelineItem{Dot: "smile"}, r: r, seed: seed}) {
		t.Fatal("custom dot icon must stay static")
	}
}
