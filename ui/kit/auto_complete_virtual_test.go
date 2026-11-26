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

// TestAutoCompleteVirtualScroll 锁死虚拟滚动：大列表滚动钳制 [0, 内容高-可见高]，
// 小列表不消费滚轮（避免吞掉页面滚动）。
func TestAutoCompleteVirtualScroll(t *testing.T) {
	mk := func(n int) *AutoCompleteInstance {
		p := DefaultAutoCompleteProps()
		p.TrackID = "v"
		p.ListHeight = 256
		p.OpenSet = true
		p.Open = true
		opts := make([]SelectOption, n)
		for i := range opts {
			opts[i] = SelectOption{Label: "item", Value: "v"}
		}
		p.Options = opts
		return BuildAutoComplete(DefaultScopeCtx(), p)
	}

	// 小列表（3 项，必小于 ListHeight）：不消费滚轮。
	small := mk(3)
	if small.onListWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 100}) {
		t.Fatal("小列表不应消费滚轮")
	}
	if small.scrollY != 0 {
		t.Fatalf("小列表 scrollY 应 0，got %v", small.scrollY)
	}

	// 大列表（100 项 3200 > 256）：滚轮下滚 → 钳制到 max；上滚 → 0。
	big := mk(100)
	contentH := float64(len(big.rows())) * big.r.OptionHeight
	lh, show := big.popupHeight()
	if !show || lh <= 0 {
		t.Fatalf("大列表应展示，lh=%v show=%v", lh, show)
	}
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