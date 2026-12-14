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

func TestCardLoadingSkeleton(t *testing.T) {
	normal := layoutWidget(t, Card(CardProps{Title: "Card", Children: "body"}))
	loading := layoutWidget(t, Card(CardProps{Title: "Card", Loading: true}))
	if loading.Height <= normal.Height {
		t.Fatalf("loading card height %v <= normal %v", loading.Height, normal.Height)
	}
}

func TestStatisticLoadingSkeleton(t *testing.T) {
	normal := layoutWidget(t, Statistic(StatisticProps{Title: "Active", Value: 1}))
	loading := layoutWidget(t, Statistic(StatisticProps{Title: "Active", Value: 1, Loading: true}))
	if loading.Height <= normal.Height {
		t.Fatalf("loading statistic height %v <= normal %v", loading.Height, normal.Height)
	}
}

func TestCheckableTagGroupWrap(t *testing.T) {
	p := DefaultCheckableTagGroupProps()
	p.Wrap, p.MaxWidth = true, 120
	p.Options = []CheckableTagOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma"}, {Value: "d", Label: "Delta"}}
	sz := layoutWidget(t, CheckableTagGroup(p))
	if sz.Width != 120 || sz.Height <= 22 {
		t.Fatalf("tag group wrap = %vx%v want width 120 and multi-row height", sz.Width, sz.Height)
	}
}

func TestCardTabsAdapter(t *testing.T) {
	base := Card(CardProps{Title: "Card", Children: "body", W: 300})
	tabs := Card(CardProps{Children: "body", W: 300,
		TabList: []CardTabItem{{Key: "1", Tab: "Tab 1"}, {Key: "2", Tab: "Tab 2"}}})
	a := layoutWidget(t, base)
	b := layoutWidget(t, tabs)
	if b.Height <= 0 || b.Width != 300 {
		t.Fatalf("tabs card size = %vx%v", b.Width, b.Height)
	}
	if b.Height <= a.Height-20 {
		t.Fatalf("tabs card height %v unexpectedly close to base %v", b.Height, a.Height)
	}
}
