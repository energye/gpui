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

func TestTreeSelectMaxCount(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TreeData = []TreeSelectNode{{Value: "a", Title: "A"}, {Value: "b", Title: "B"}, {Value: "c", Title: "C"}}
	p.Multiple = true
	p.MaxCount = 2
	p.DefaultValue = []string{"a"}
	in := BuildTreeSelect(DefaultScopeCtx(), p)
	in.selectNode(TreeSelectNode{Value: "b", Title: "B"})
	if len(in.live) != 2 {
		t.Fatalf("select b = %v", in.live)
	}
	in.selectNode(TreeSelectNode{Value: "c", Title: "C"})
	if len(in.live) != 2 || in.live[1] != "b" {
		t.Fatalf("maxCount should ignore c: %v", in.live)
	}
	in.selectNode(TreeSelectNode{Value: "a", Title: "A"})
	if len(in.live) != 1 {
		t.Fatalf("remove a = %v", in.live)
	}
	if TreeSelectMaxCountActive(TreeSelectProps{Multiple: true, MaxCount: 2, ShowCheckedStrategy: "SHOW_PARENT"}) {
		t.Fatalf("SHOW_PARENT should disable maxCount")
	}
	if TreeSelectMaxCountActive(TreeSelectProps{TreeCheckable: true, MaxCount: 2, ShowCheckedStrategy: "SHOW_ALL"}) {
		t.Fatalf("SHOW_ALL non-strict should disable maxCount")
	}
}
