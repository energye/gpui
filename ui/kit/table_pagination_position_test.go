//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

func TestTablePaginationPlacements(t *testing.T) {
	top, bottom := tablePaginationPlacements(nil)
	if top != "" || bottom != TablePaginationBottomRight {
		t.Fatalf("default = %q/%q, want bottomRight", top, bottom)
	}
	top, bottom = tablePaginationPlacements([]string{TablePaginationTopLeft, TablePaginationBottomRight})
	if top != TablePaginationTopLeft || bottom != TablePaginationBottomRight {
		t.Fatalf("top+bottom = %q/%q", top, bottom)
	}
	top, bottom = tablePaginationPlacements([]string{TablePaginationNone})
	if top != "" || bottom != "" {
		t.Fatalf("none = %q/%q, want hidden", top, bottom)
	}
	top, bottom = tablePaginationPlacements([]string{TablePaginationTopCenter})
	if top != TablePaginationTopCenter || bottom != "" {
		t.Fatalf("topCenter = %q/%q", top, bottom)
	}
	top, bottom = tablePaginationPlacements([]string{"invalid"})
	if top != "" || bottom != TablePaginationBottomRight {
		t.Fatalf("invalid fallback = %q/%q", top, bottom)
	}
}

func TestTablePaginationJustify(t *testing.T) {
	if tablePaginationJustify(TablePaginationTopLeft) != FlexJustifyStart {
		t.Fatal("left must justify start")
	}
	if tablePaginationJustify(TablePaginationBottomCenter) != FlexJustifyCenter {
		t.Fatal("center must justify center")
	}
	if tablePaginationJustify(TablePaginationTopRight) != FlexJustifyEnd {
		t.Fatal("right must justify end")
	}
}
