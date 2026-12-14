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

import "testing"

func TestSplitterCollapseIconSlot(t *testing.T) {
	start, end := Text("S"), Text("E")
	p := SplitterProps{CollapsibleIcon: &SplitterCollapseIcon{Start: start, End: end}}
	if SplitterCollapseIconFor(p, "start") != start || SplitterCollapseIconFor(p, "end") != end {
		t.Fatalf("custom collapse icon slot mismatch")
	}
	if SplitterCollapseIconFor(SplitterProps{}, "start") != nil {
		t.Fatalf("nil slot expected")
	}
}
