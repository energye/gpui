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

func TestMenuHorizontalOverflow(t *testing.T) {
	items := []MenuItem{
		{Key: "1", Label: "Navigation One"},
		{Key: "2", Label: "Navigation Two"},
		{Key: "3", Label: "Navigation Three"},
		{Key: "4", Label: "Navigation Four"},
		{Key: "5", Label: "Navigation Five"},
	}
	in := BuildMenu(DefaultScopeCtx(), MenuProps{Mode: MenuModeHorizontal, Width: 240, Items: items})
	last := in.rows[len(in.rows)-1]
	if last.item.Key != "__menu_overflow__" || last.kind != MenuItemKindSubMenu || len(last.item.Children) == 0 {
		t.Fatalf("overflow row = %+v", last)
	}
	if in.w != 240 {
		t.Fatalf("overflow width = %v", in.w)
	}
}
