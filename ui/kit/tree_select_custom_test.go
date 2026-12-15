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

func TestTreeSelectTagRenderBoxes(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TreeData = []TreeSelectNode{{Value: "a", Title: "Alpha"}, {Value: "b", Title: "Beta"}}
	p.Multiple = true
	p.DefaultValue = []string{"a", "b"}
	in := BuildTreeSelect(DefaultScopeCtx(), p)
	boxes := in.TagBoxes()
	if len(boxes) != 2 || boxes[0].value != "a" || boxes[1].label != "Beta" {
		t.Fatalf("tag boxes = %+v", boxes)
	}
	rc := in.TagBoxRect(boxes[0])
	if rc.Max.X <= rc.Min.X || rc.Max.Y <= rc.Min.Y {
		t.Fatalf("tag rect = %+v", rc)
	}
	p.TreeNodeLabelProp = "value"
	in2 := BuildTreeSelect(DefaultScopeCtx(), p)
	if got := in2.labelFor("a"); got != "a" {
		t.Fatalf("treeNodeLabelProp value = %q", got)
	}
}
