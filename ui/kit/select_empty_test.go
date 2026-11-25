package kit

import (
	"testing"

	"github.com/energye/gpui/ui/rendering"
)

func TestSelectNotFoundText(t *testing.T) {
	cases := []struct{ lang, want string }{
		{"zh-CN", "暂无数据"},
		{"en-US", "No data"},
		{"", "暂无数据"},      // 空语言回退 zh-CN
		{"xx-XX", "暂无数据"}, // 未知语言回退 zh-CN
	}
	for _, c := range cases {
		if got := selectNotFoundText(DefaultSelectProps(), c.lang); got != c.want {
			t.Errorf("selectNotFoundText(lang=%q) = %q want %q", c.lang, got, c.want)
		}
	}

	p := DefaultSelectProps()
	p.NotFoundContent = "No options"
	p.NotFoundContentSet = true
	if got := selectNotFoundText(p, "zh-CN"); got != "No options" {
		t.Errorf("显式 notFoundContent 应优先，got %q", got)
	}

	p = DefaultSelectProps()
	p.NotFoundContentSet = true // 显式空串 ≠ 未设置
	if got := selectNotFoundText(p, "zh-CN"); got != "" {
		t.Errorf("显式空 notFoundContent = %q want empty", got)
	}
}

func collectRenderText(n rendering.RenderObject) string {
	if n == nil {
		return ""
	}
	out := ""
	if t, ok := n.(*rendering.RenderText); ok {
		out += t.Text
	}
	for _, ch := range n.Children() {
		out += collectRenderText(ch)
	}
	return out
}

func TestSelectEmptyListRenders(t *testing.T) {
	in := BuildSelect(DefaultScopeCtx(), SelectProps{Options: nil, Open: true, OpenSet: true})
	_, h := in.Size()
	if h <= in.r.Height {
		t.Fatalf("empty open height = %v, want > trigger %v", h, in.r.Height)
	}
	if got := collectRenderText(in.Outer()); got != "暂无数据" {
		t.Fatalf("empty list text = %q want 暂无数据", got)
	}
}
