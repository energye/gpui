package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func cascaderTestOptions() []CascaderOption {
	return []CascaderOption{
		{Value: "zhejiang", Label: "Zhejiang", Children: []CascaderOption{
			{Value: "hangzhou", Label: "Hangzhou", Children: []CascaderOption{
				{Value: "xihu", Label: "West Lake", IsLeaf: true},
			}},
		}},
		{Value: "jiangsu", Label: "Jiangsu", Children: []CascaderOption{
			{Value: "nanjing", Label: "Nanjing", Children: []CascaderOption{
				{Value: "zhonghuamen", Label: "Zhong Hua Men", IsLeaf: true},
			}},
		}},
	}
}

func newTestCascader(p CascaderProps) *CascaderInstance {
	return BuildCascader(DefaultScopeCtx().WithTheme(theme.DefaultTokens()), p)
}

func TestCascaderMultipleToggle(t *testing.T) {
	p := DefaultCascaderProps()
	p.TrackID = "t-multi"
	p.Options = cascaderTestOptions()
	p.Multiple = true
	p.DefaultOpen = true
	in := newTestCascader(p)

	in.choosePath([]string{"zhejiang", "hangzhou", "xihu"})
	in.choosePath([]string{"jiangsu", "nanjing", "zhonghuamen"})
	if got := len(in.MultiValue()); got != 2 {
		t.Fatalf("multi len = %d want 2", got)
	}
	// 再点同一条 = 取消。
	in.choosePath([]string{"zhejiang", "hangzhou", "xihu"})
	if got := len(in.MultiValue()); got != 1 {
		t.Fatalf("multi len after toggle off = %d want 1", got)
	}
	if !in.isSelected([]string{"jiangsu", "nanjing", "zhonghuamen"}) {
		t.Fatalf("remaining path should stay selected")
	}
	if !in.IsOpen() {
		t.Fatalf("multiple selection must keep popup open")
	}
}

func TestCascaderSearchFilter(t *testing.T) {
	p := DefaultCascaderProps()
	p.TrackID = "t-search"
	p.Options = cascaderTestOptions()
	p.ShowSearch = true
	in := newTestCascader(p)

	in.search = "zh"
	res := in.searchResults()
	// "Zhejiang / ..." (contains zhejiang→zh) 与 "Jiangsu / ... / Zhong Hua Men"(zhong→zh)。
	if len(res) != 2 {
		t.Fatalf("search results = %d want 2", len(res))
	}
	in.search = "west"
	if got := len(in.searchResults()); got != 1 {
		t.Fatalf("search 'west' = %d want 1", got)
	}
}

func TestCascaderLoadData(t *testing.T) {
	opts := []CascaderOption{
		{Value: "lazy", Label: "Lazy Load"}, // 无 children 且非 IsLeaf → 可加载
	}
	calls := 0
	p := DefaultCascaderProps()
	p.TrackID = "t-lazy"
	p.Options = opts
	p.LoadData = func(selected []CascaderOption) { calls++ }
	in := newTestCascader(p)

	in.beginLoad([]string{"lazy"}, opts[0])
	if calls != 1 {
		t.Fatalf("loadData calls = %d want 1", calls)
	}
	if !in.loading {
		t.Fatalf("loading should be true after beginLoad")
	}
	// 宿主异步回填子级后 updateProps → loading 清除。
	p.Options[0].Children = []CascaderOption{
		{Value: "c1", Label: "Child 1", IsLeaf: true},
	}
	in.updateProps(p)
	if in.loading {
		t.Fatalf("loading should clear once children arrive")
	}
}
