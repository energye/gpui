//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/input"
)

// TestMentionsVirtualScroll 锁死 @ 建议列表虚拟滚动：大列表钳制、小列表不消费。
func TestMentionsVirtualScroll(t *testing.T) {
	mk := func(n int) *MentionsInstance {
		p := DefaultMentionsProps()
		p.TrackID = "v"
		opts := make([]SelectOption, n)
		for i := range opts {
			opts[i] = SelectOption{Label: "user", Value: "u"}
		}
		p.Options = opts
		in := BuildMentions(DefaultScopeCtx(), p)
		in.open = true
		in.refresh()
		return in
	}

	small := mk(3)
	if small.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 100}) {
		t.Fatal("小列表不应消费滚轮")
	}
	if small.scrollY != 0 {
		t.Fatalf("小列表 scrollY 应 0，got %v", small.scrollY)
	}

	big := mk(100)
	if big.list == nil {
		t.Fatal("大列表应构建 in.list")
	}
	lh := float64(len(big.filteredOptions())) * big.r.OptionHeight
	if lh > 250 {
		lh = 250
	}
	contentH := float64(len(big.filteredOptions())) * big.r.OptionHeight
	max := contentH - lh
	if !big.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 999999}) {
		t.Fatal("大列表应消费滚轮")
	}
	if big.scrollY != max {
		t.Fatalf("下滚应钳制到 max=%v，got %v", max, big.scrollY)
	}
	big.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: -999999})
	if big.scrollY != 0 {
		t.Fatalf("上滚应钳制到 0，got %v", big.scrollY)
	}
}