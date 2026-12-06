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

// size changer 判定 + 切页/切条数。
func TestPagination_SizeChangerQuickJumper(t *testing.T) {
	if !PaginationShowSizeChanger(PaginationProps{ShowSizeChanger: true}) {
		t.Fatal("explicit show must show")
	}
	if !PaginationShowSizeChanger(PaginationProps{Total: 100, TotalBoundaryShowSizeChanger: 50}) {
		t.Fatal("total boundary must auto-show")
	}
	if PaginationShowSizeChanger(PaginationProps{Total: 10, TotalBoundaryShowSizeChanger: 50}) {
		t.Fatal("below boundary must hide")
	}
	in := BuildPagination(DefaultScopeCtx(), PaginationProps{Total: 500, ShowQuickJumper: true})
	in.gotoPage(3)
	if in.Current() != 3 {
		t.Fatalf("gotoPage = %v want 3", in.Current())
	}
	var size int
	in2 := BuildPagination(DefaultScopeCtx(), PaginationProps{Total: 500, ShowSizeChanger: true,
		PageSizeOptions: []int{10, 20, 50}, OnShowSizeChange: func(cur, s int) { size = s }})
	in2.cyclePageSize()
	if size != 20 {
		t.Fatalf("cyclePageSize = %v want 20", size)
	}
}
