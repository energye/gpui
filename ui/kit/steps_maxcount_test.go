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

func TestStepsCollapseMaxCount(t *testing.T) {
	cases := [][]int{
		{0, 1, 2, -1, 5, 6},
		{0, 1, 2, -1, 5, 6},
		{0, 1, 2, 3, -1, 6},
		{0, -1, 2, 3, 4, -1, 6},
		{0, -1, 3, 4, 5, 6},
		{0, 1, -1, 4, 5, 6},
		{0, 1, -1, 4, 5, 6},
	}
	for current, want := range cases {
		got := StepsCollapseIndexes(7, current, 5)
		if len(got) != len(want) {
			t.Fatalf("current=%d got=%v want=%v", current, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("current=%d got=%v want=%v", current, got, want)
			}
		}
	}
}

func TestStepsMaxCountDisplayAndStatus(t *testing.T) {
	items := make([]StepsItem, 7)
	for i := range items {
		items[i] = StepsItem{Title: "Step"}
	}
	items[2].Status, items[2].StatusSet = StepsError, true
	in := BuildSteps(DefaultScopeCtx(), StepsProps{Items: items, Current: 6, MaxCount: 5, Width: 600, Status: StepsProcess})
	if in.DisplayCount() != 6 {
		t.Fatalf("display count = %d", in.DisplayCount())
	}
	if in.OriginIndex(2) != -1 {
		t.Fatalf("origin[2] = %d", in.OriginIndex(2))
	}
	if in.ItemStatus(2) != StepsError {
		t.Fatalf("ellipsis status = %v", in.ItemStatus(2))
	}
	// 点击显示第 5 项（origin=5）→ onChange 原索引 5。
	var changed = -1
	in.props.OnChange = func(cur int) { changed = cur }
	in.onTapAt(450, 4)
	if changed != 5 {
		t.Fatalf("onChange origin = %d", changed)
	}
}

func TestStepsMaxCountNotApplied(t *testing.T) {
	items := make([]StepsItem, 7)
	items2, origin := StepsDisplayItems(StepsProps{Items: items, MaxCount: 2})
	if len(items2) != 7 || len(origin) != 7 || origin[6] != 6 {
		t.Fatalf("maxCount<3 should not collapse")
	}
	items3, _ := StepsDisplayItems(StepsProps{Items: items, MaxCount: 7})
	if len(items3) != 7 {
		t.Fatalf("maxCount==len should not collapse")
	}
}

var _ = theme.DefaultTokens
