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

	"github.com/energye/gpui/ui/rendering"
)

func layoutWidget(t *testing.T, w Widget) rendering.Size {
	t.Helper()
	tree := newElementTree(DefaultScopeCtx(), w)
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		t.Fatal("render root missing")
	}
	return ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 600, MinHeight: 0, MaxHeight: 300})
}

func TestBadgeCountWidgetSlot(t *testing.T) {
	sz := layoutWidget(t, Badge(BadgeProps{CountWidget: Text("VIP", TextSize(12))}))
	if sz.Width < 20 || sz.Height < 20 {
		t.Fatalf("badge count widget size = %vx%v", sz.Width, sz.Height)
	}
}

func TestDividerChildrenWidgetSlot(t *testing.T) {
	sz := layoutWidget(t, Divider(DividerProps{ChildrenWidget: Text("Custom", TextSize(14))}))
	if sz.Width <= 0 || sz.Height <= 0 {
		t.Fatalf("divider children widget size = %vx%v", sz.Width, sz.Height)
	}
}

func TestBreadcrumbItemRenderWidgetSlot(t *testing.T) {
	p := DefaultBreadcrumbProps()
	p.Items = []BreadcrumbItem{{Title: "Home"}, {Title: "Detail"}}
	p.ItemRenderWidget = func(item BreadcrumbItem, index int) Widget {
		return Text("Crumb-"+item.Title, TextSize(14))
	}
	sz := layoutWidget(t, Breadcrumb(p))
	if sz.Width <= 0 || sz.Height <= 0 {
		t.Fatalf("breadcrumb itemRender widget size = %vx%v", sz.Width, sz.Height)
	}
}
