//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestListGridColumnResponsive(t *testing.T) {
	p := ListProps{GridColumnMap: map[string]int{"xs": 1, "md": 2, "lg": 4}, Screens: ScreensOf(1000)}
	if got := ListGridColumn(p); got != 4 {
		t.Fatalf("grid col = %d, want 4", got)
	}
	p.Screens = ScreensOf(500)
	if got := ListGridColumn(p); got != 1 {
		t.Fatalf("narrow grid col = %d, want 1", got)
	}
	p.GridColumn = 3
	if got := ListGridColumn(p); got != 3 {
		t.Fatalf("explicit grid col = %d, want 3", got)
	}
}

func TestListRenderItemAndPagination(t *testing.T) {
	ctl := &ListController{}
	var rendered []string
	p := ListProps{
		TrackID: "list-pg", Controller: ctl, Width: 300,
		Items:      []ListItem{{Title: "a"}, {Title: "b"}, {Title: "c"}},
		Pagination: &ListPagination{PageSize: 2},
		RenderItem: func(item ListItem, index int) Widget {
			rendered = append(rendered, item.Title)
			return Text(item.Title)
		},
	}
	ro, release := HeadlessTreeWithTheme(List(p), theme.DefaultTokens(), 400, 800)
	defer release()
	if ctl.Total() != 3 || ctl.PageSize() != 2 || ctl.Page() != 1 {
		t.Fatalf("controller = total %d size %d page %d", ctl.Total(), ctl.PageSize(), ctl.Page())
	}
	if len(rendered) != 2 || rendered[0] != "a" || rendered[1] != "b" {
		t.Fatalf("rendered page = %v", rendered)
	}
	rects := TrackedRects(ro)
	if _, ok := rects["list-pg#item0"]; !ok {
		t.Fatal("render item anchor missing")
	}
}

func TestListVirtualHeight(t *testing.T) {
	items := make([]ListItem, 50)
	for i := range items {
		items[i] = ListItem{Title: "row"}
	}
	ro, release := HeadlessTreeWithTheme(List(ListProps{Width: 300, Height: 120, Virtual: true, Items: items}), theme.DefaultTokens(), 400, 800)
	defer release()
	if ro.Size().Height > 200 {
		t.Fatalf("virtual list height = %v, want viewport 120", ro.Size().Height)
	}
}
