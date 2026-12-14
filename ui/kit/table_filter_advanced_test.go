//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

func TestTableFilterModeAndOnClose(t *testing.T) {
	if got := tableFilterMode(TableColumn{}); got != "menu" {
		t.Fatalf("filterMode = %q, want menu", got)
	}
	if got := tableFilterMode(TableColumn{FilterMode: "tree"}); got != "tree" {
		t.Fatalf("filterMode = %q, want tree", got)
	}
	if !tableFilterOnClose(TableColumn{}) {
		t.Fatal("filterOnClose default must be true")
	}
	off := false
	if tableFilterOnClose(TableColumn{FilterOnClose: &off}) {
		t.Fatal("filterOnClose false must win")
	}
}

func TestTableFilterSearchMatch(t *testing.T) {
	s := &tableFilterMenuState{st: TableFilterState{Search: true}}
	s.values = map[string]bool{}
	if !s.matchFilter(TableFilter{Text: "New York", Value: "New York"}) {
		t.Fatal("empty query must match")
	}
	s.query = "new"
	if !s.matchFilter(TableFilter{Text: "New York", Value: "New York"}) {
		t.Fatal("case-insensitive text match failed")
	}
	if s.matchFilter(TableFilter{Text: "London", Value: "London"}) {
		t.Fatal("non-matching filter must hide")
	}
	s.st.SearchFunc = func(input string, f TableFilter) bool { return f.Value == "London" }
	if !s.matchFilter(TableFilter{Text: "London", Value: "London"}) {
		t.Fatal("custom search func must win")
	}
}

func TestTableFilterTreeLeavesAndChecked(t *testing.T) {
	filters := []TableFilter{
		{Text: "Cities", Children: []TableFilter{
			{Text: "New York", Value: "New York"},
			{Text: "London", Value: "London"},
		}},
	}
	leaves := tableFilterLeaves(filters)
	if len(leaves) != 2 {
		t.Fatalf("leaves = %v", leaves)
	}
	s := &tableFilterMenuState{st: TableFilterState{}}
	s.values = map[string]bool{"New York": true}
	if got := s.checkedValues(); len(got) != 1 || got[0] != "New York" {
		t.Fatalf("checked = %v", got)
	}
}

func TestTableSorterTooltip(t *testing.T) {
	show, target := tableSorterTooltip(TableProps{}, TableColumn{})
	if !show || target != "full-header" {
		t.Fatalf("default tooltip = %v/%q", show, target)
	}
	off := false
	show, _ = tableSorterTooltip(TableProps{}, TableColumn{ShowSorterTooltip: &off})
	if show {
		t.Fatal("column showSorterTooltip=false must win")
	}
	show, target = tableSorterTooltip(TableProps{SorterTooltipTarget: "sorter-icon"}, TableColumn{})
	if !show || target != "sorter-icon" {
		t.Fatalf("table target = %v/%q", show, target)
	}
}

func TestTableSorterTooltipText(t *testing.T) {
	col := TableColumn{}
	if got := tableSorterTooltipText("en-US", nil, col, nil, ""); got != "Click to sort ascending" {
		t.Fatalf("initial tooltip = %q", got)
	}
	if got := tableSorterTooltipText("en-US", nil, col, nil, "ascend"); got != "Click to sort descending" {
		t.Fatalf("asc tooltip = %q", got)
	}
	if got := tableSorterTooltipText("en-US", nil, col, nil, "descend"); got != "Click to cancel sorting" {
		t.Fatalf("desc tooltip = %q", got)
	}
	if got := tableSorterTooltipText("zh-CN", nil, col, nil, ""); got != "点击升序" {
		t.Fatalf("zh tooltip = %q", got)
	}
}
