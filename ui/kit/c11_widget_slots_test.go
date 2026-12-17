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

func TestAutoCompleteOptionRenderRects(t *testing.T) {
	p := DefaultAutoCompleteProps()
	p.Options = []SelectOption{{Label: "Alpha", Value: "a"}, {Label: "Beta", Value: "b"}}
	p.OptionRender = func(option SelectOption, index int) Widget { return Text(option.Label) }
	in := BuildAutoComplete(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	if got := len(in.OptionOverlayRects()); got != 2 {
		t.Fatalf("option render rects = %d want 2", got)
	}
}

func TestTreeSelectNodeRenderRects(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TreeDefaultExpandAll = true
	p.TreeData = []TreeSelectNode{{Value: "1", Title: "Node 1"}, {Value: "2", Title: "Node 2"}}
	p.NodeRender = func(node TreeSelectNode) Widget { return Text(node.Title) }
	in := BuildTreeSelect(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	if got := len(in.NodeOverlayRects()); got == 0 {
		t.Fatal("node render rects missing")
	}
}

func TestImagePreviewRenderSlots(t *testing.T) {
	p := ImagePreviewOverlayProps{Width: 800, Height: 600, Images: nil,
		Cover:       Text("cover"),
		Actions:     Text("actions"),
		CloseIcon:   Text("x"),
		ImageRender: func(original Widget, info ImageRenderInfo) Widget { return original },
	}
	if sz := layoutWidget(t, ImagePreviewOverlay(p)); sz.Width <= 0 || sz.Height <= 0 {
		t.Fatalf("image preview slots size = %vx%v", sz.Width, sz.Height)
	}
}

type fakeScrollTarget struct {
	y, h     float64
	handlers []func(float64)
	topCalls int
	yCalls   int
}

func (f *fakeScrollTarget) ScrollY() float64   { f.yCalls++; return f.y }
func (f *fakeScrollTarget) ViewportH() float64 { return f.h }
func (f *fakeScrollTarget) ScrollToTop(int)    { f.topCalls++ }
func (f *fakeScrollTarget) AddScrollHandler(fn func(float64)) func() {
	f.handlers = append(f.handlers, fn)
	i := len(f.handlers) - 1
	return func() { f.handlers = append(f.handlers[:i], f.handlers[i+1:]...) }
}

func TestAffixScrollTarget(t *testing.T) {
	target := &fakeScrollTarget{y: 40, h: 600}
	tree := newElementTree(DefaultScopeCtx(), Affix(AffixProps{Target: target, OffsetTop: 10}, Text("pin")))
	if ro := tree.RenderObject(); ro != nil {
		ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 600, MinHeight: 0, MaxHeight: 300})
	}
	if len(target.handlers) == 0 {
		t.Fatalf("affix did not subscribe to the custom scroll target (scrollY calls=%d)", target.yCalls)
	}
	tree.Unmount()
}

func TestBackTopScrollTarget(t *testing.T) {
	target := &fakeScrollTarget{y: 500, h: 600}
	tree := newElementTree(DefaultScopeCtx(), FloatButtonBackTop(FloatButtonBackTopProps{Target: target, VisibilityHeight: 400}))
	if ro := tree.RenderObject(); ro != nil {
		ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 600, MinHeight: 0, MaxHeight: 300})
	}
	if len(target.handlers) == 0 {
		t.Fatal("backtop did not subscribe to the custom scroll target")
	}
	tree.Unmount()
}

func TestConfigProviderAutoInsertSpace(t *testing.T) {
	yes, no := true, false
	p := DefaultButtonProps()
	p.Title = "中文"
	btn := Button(p)
	on := layoutWidget(t, ConfigProvider(ConfigProviderProps{AutoInsertSpaceInButton: &yes, Child: btn}))
	off := layoutWidget(t, ConfigProvider(ConfigProviderProps{AutoInsertSpaceInButton: &no, Child: btn}))
	if on.Width <= off.Width {
		t.Fatalf("autoInsertSpace width on=%v off=%v want on>off", on.Width, off.Width)
	}
}

func TestTableControllerScrollTo(t *testing.T) {
	ctl := &TableController{}
	p := DefaultTableProps()
	p.Controller = ctl
	p.Scroll = TableScroll{Y: 120, Virtual: true}
	p.Rows = make([]map[string]any, 30)
	for i := range p.Rows {
		p.Rows[i] = map[string]any{"name": "row"}
	}
	p.RowKey = func(row map[string]any) string { return "k" }
	p.Columns = []TableColumn{{Key: "name", Title: "Name", DataIndex: "name", Width: 100}}
	tree := newElementTree(DefaultScopeCtx(), SizedBox(400, 0, Table(p)))
	defer tree.Unmount()
	if ro := tree.RenderObject(); ro != nil {
		ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: 300})
	}
	ctl.ScrollTo(TableScrollTo{TopSet: true, Top: 50})
	if got := ctl.ScrollTop(); got != 50 {
		t.Fatalf("scroll top = %v want 50", got)
	}
}

func TestSelectOptionRenderRects(t *testing.T) {
	p := DefaultSelectProps()
	p.TrackID = "sel-or"
	p.Options = []SelectOption{{Label: "Alpha", Value: "a"}, {Label: "Beta", Value: "b"}}
	p.OptionRender = func(option SelectOption, index int) Widget { return Text(option.Label) }
	in := BuildSelect(DefaultScopeCtx(), p)
	in.open = true
	in.refresh()
	if got := len(in.OptionOverlayRects()); got != 2 {
		t.Fatalf("option render rects = %d want 2", got)
	}
}
