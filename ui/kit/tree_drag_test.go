//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under the Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "testing"

// 拖拽重排：从节点 a 拖到节点 b 上，OnDrop 收到 drag→drop 与位置。
func TestTreeDraggable(t *testing.T) {
	var dropped []string
	in := BuildTree(DefaultScopeCtx(), TreeProps{
		Draggable: true,
		TreeData: []TreeNode{
			{Key: "a", Title: "A"},
			{Key: "b", Title: "B"},
		},
		OnDrop: func(from, to string, pos int) { dropped = []string{from, to} },
	})
	rh := in.r.TitleHeight
	gap := in.r.RowGap
	rowFull := rh + gap
	in.onDragMove(10, rh/2)                    // 按在 a 上
	in.onDragMove(10, rowFull+rh/2)            // 拖到 b 上
	in.onDragEnd()
	if len(dropped) != 2 || dropped[0] != "a" || dropped[1] != "b" {
		t.Fatalf("drop = %v want [a b]", dropped)
	}
	// 非 draggable 不触发。
	var dropped2 []string
	off := BuildTree(DefaultScopeCtx(), TreeProps{
		TreeData: []TreeNode{{Key: "a", Title: "A"}, {Key: "b", Title: "B"}},
		OnDrop:   func(from, to string, pos int) { dropped2 = []string{from, to} },
	})
	off.onDragMove(10, rh/2)
	off.onDragMove(10, rowFull+rh/2)
	off.onDragEnd()
	if len(dropped2) != 0 {
		t.Fatalf("non-draggable must not drop, got %v", dropped2)
	}
}
