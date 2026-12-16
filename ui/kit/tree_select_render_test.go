package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func treeSelectTestData() []TreeSelectNode {
	return []TreeSelectNode{
		{Value: "parent 1", Title: "parent 1", Children: []TreeSelectNode{
			{Value: "parent 1-0", Title: "parent 1-0", Children: []TreeSelectNode{
				{Value: "leaf1", Title: "leaf1"},
				{Value: "leaf2", Title: "leaf2"},
			}},
			{Value: "parent 1-1", Title: "parent 1-1", Children: []TreeSelectNode{
				{Value: "leaf3", Title: "leaf3"},
			}},
		}},
	}
}

func newTestTreeSelect(p TreeSelectProps) *TreeSelectInstance {
	return BuildTreeSelect(DefaultScopeCtx().WithTheme(theme.DefaultTokens()), p)
}

func treeSelectRowTitles(in *TreeSelectInstance) []string {
	out := make([]string, 0, len(in.rows))
	for _, r := range in.rows {
		out = append(out, r.node.Title)
	}
	return out
}

func TestTreeSelectSearchKeepsAncestors(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TrackID = "t-search"
	p.TreeData = treeSelectTestData()
	p.ShowSearchSet, p.ShowSearch = true, true
	p.SearchValueSet, p.SearchValue = true, "leaf"
	in := newTestTreeSelect(p)

	if got := in.RowCount(); got != 6 {
		t.Fatalf("rows = %d want 6 (%v)", got, treeSelectRowTitles(in))
	}
	if got := in.SearchText(); got != "leaf" {
		t.Fatalf("search = %q want leaf", got)
	}
}

func TestTreeSelectSearchTitleProp(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TrackID = "t-search-title"
	p.TreeData = treeSelectTestData()
	p.ShowSearchSet, p.ShowSearch = true, true
	p.SearchValueSet, p.SearchValue = true, "1-1"
	p.TreeNodeFilterProp = "title"
	in := newTestTreeSelect(p)

	// value 不含 "1-1"；title 命中 parent 1-1，保留祖先 parent 1。
	if got := in.RowCount(); got != 2 {
		t.Fatalf("rows = %d want 2 (%v)", got, treeSelectRowTitles(in))
	}
}

func TestTreeSelectSearchCustomFilter(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TrackID = "t-search-filter"
	p.TreeData = treeSelectTestData()
	p.ShowSearchSet, p.ShowSearch = true, true
	p.SearchValueSet, p.SearchValue = true, "x"
	p.Filter = func(input string, n TreeSelectNode) bool { return n.Value == "leaf2" }
	in := newTestTreeSelect(p)

	// 只有 leaf2 命中 → parent 1 / parent 1-0 作祖先保留。
	if got := in.RowCount(); got != 3 {
		t.Fatalf("rows = %d want 3 (%v)", got, treeSelectRowTitles(in))
	}
	if titles := treeSelectRowTitles(in); titles[len(titles)-1] != "leaf2" {
		t.Fatalf("last row = %q want leaf2", titles[len(titles)-1])
	}
}

func TestTreeSelectLoadDataFillsChildren(t *testing.T) {
	loaded := 0
	p := DefaultTreeSelectProps()
	p.TrackID = "t-lazy"
	p.TreeData = []TreeSelectNode{
		{Value: "lazy", Title: "Expand to load"},
		{Value: "leaf", Title: "Tree Node", IsLeaf: true},
	}
	p.LoadData = func(n TreeSelectNode) { loaded++ }
	in := newTestTreeSelect(p)

	in.beginLoad(p.TreeData[0])
	if loaded != 1 {
		t.Fatalf("LoadData calls = %d want 1", loaded)
	}
	if in.loadingKey != "lazy" {
		t.Fatalf("loadingKey = %q want lazy", in.loadingKey)
	}

	// 宿主回填子级后 updateProps → 自动结束 loading 并展开。
	next := p
	next.TreeData = []TreeSelectNode{
		{Value: "lazy", Title: "Expand to load", Children: []TreeSelectNode{
			{Value: "child1", Title: "Tree Node", IsLeaf: true},
			{Value: "child2", Title: "Tree Node", IsLeaf: true},
		}},
		{Value: "leaf", Title: "Tree Node", IsLeaf: true},
	}
	in.updateProps(next)
	if in.loadingKey != "" {
		t.Fatalf("loadingKey = %q want cleared", in.loadingKey)
	}
	if got := in.RowCount(); got != 4 {
		t.Fatalf("rows after load = %d want 4 (%v)", got, treeSelectRowTitles(in))
	}
}

func TestTreeSelectAutoClearSearchOnSelect(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TrackID = "t-autoclear"
	p.TreeData = treeSelectTestData()
	p.Multiple = true
	p.SearchValueSet, p.SearchValue = true, "leaf"
	in := newTestTreeSelect(p)

	in.selectNode(TreeSelectNode{Value: "leaf1", Title: "leaf1"})
	if got := in.SearchText(); got != "" {
		t.Fatalf("search = %q want cleared (autoClearSearchValue)", got)
	}
	if got := len(in.Value()); got != 1 {
		t.Fatalf("value len = %d want 1", got)
	}
}

func TestTreeSelectNotFoundContent(t *testing.T) {
	p := DefaultTreeSelectProps()
	if got := TreeSelectNotFound(p); got != "No data" {
		t.Fatalf("default notFound = %q want No data", got)
	}
	p.NotFoundContentSet, p.NotFoundContent = true, "无匹配数据"
	if got := TreeSelectNotFound(p); got != "无匹配数据" {
		t.Fatalf("custom notFound = %q", got)
	}
}

func TestTreeSelectPopupMatchWidthScope(t *testing.T) {
	p := DefaultTreeSelectProps()
	p.TrackID = "t-mw"
	p.TreeData = treeSelectTestData()
	in := newTestTreeSelect(p)
	if got := in.popupWidth(); got != in.width() {
		t.Fatalf("default popupWidth = %v want trigger width %v", got, in.width())
	}
	off := false
	ctx := DefaultScopeCtx().WithTheme(theme.DefaultTokens())
	ctx.PopupMatchWidth = &off
	in2 := BuildTreeSelect(ctx, p)
	if got := in2.popupWidth(); got <= 0 || got == in2.width() {
		t.Fatalf("provider popupMatchWidth=false popupWidth = %v want content width (trigger %v)", got, in2.width())
	}
}
