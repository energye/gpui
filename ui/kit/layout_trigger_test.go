package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// collapsedWidth=0 时出现官方零宽浮动 trigger：宽/高=controlHeightLG，
// 位置贴 Sider 右缘、top=headerHeight；样式可 typed 覆盖。
func TestSiderZeroWidthTrigger(t *testing.T) {
	p := DefaultSiderProps()
	p.Collapsible = true
	p.CollapsedWidth = 0
	p.Collapsed = true
	p.CollapsedSet = true
	in := BuildSider(DefaultScopeCtx(), p)
	if !in.ZeroWidth() {
		t.Fatal("collapsedWidth=0 must render zero-width trigger")
	}
	if in.Width() != 0 {
		t.Fatalf("collapsed width = %v want 0", in.Width())
	}
	r := ResolveLayout(theme.DefaultTokens())
	tr := in.TriggerRect()
	if tr.Min.X != 0 || tr.Min.Y != r.HeaderHeight || tr.Max.X-tr.Min.X != r.ZeroTriggerWidth || tr.Max.Y-tr.Min.Y != r.ZeroTriggerHeight {
		t.Fatalf("zero trigger rect = %+v want x=0 y=%v w=%v h=%v", tr, r.HeaderHeight, r.ZeroTriggerWidth, r.ZeroTriggerHeight)
	}

	top, w, h := 12.0, 52.0, 34.0
	p.ZeroWidthTriggerStyle = &SiderZeroWidthTriggerStyle{Top: &top, Width: &w, Height: &h}
	in = BuildSider(DefaultScopeCtx(), p)
	tr = in.TriggerRect()
	if tr.Min.Y != top || tr.Max.X-tr.Min.X != w || tr.Max.Y-tr.Min.Y != h {
		t.Fatalf("styled zero trigger rect = %+v want y=%v w=%v h=%v", tr, top, w, h)
	}
}

// 默认 collapsedWidth=80 不进入零宽模式，底部 trigger 仍是 200×triggerHeight。
func TestSiderBottomTriggerAndCustomNode(t *testing.T) {
	p := DefaultSiderProps()
	p.Collapsible = true
	in := BuildSider(DefaultScopeCtx(), p)
	if in.ZeroWidth() {
		t.Fatal("default collapsedWidth must not use zero-width trigger")
	}
	r := ResolveLayout(theme.DefaultTokens())
	tr := in.TriggerRect()
	if tr.Max.X-tr.Min.X != 200 || tr.Max.Y-tr.Min.Y != r.TriggerHeight {
		t.Fatalf("bottom trigger = %+v want 200x%v", tr, r.TriggerHeight)
	}
	// Custom trigger node can be attached without changing the band geometry.
	in.SetTriggerRO(prim.NewSizedBox(40, 20, nil))
	tr = in.TriggerRect()
	if tr.Max.X-tr.Min.X != 200 || tr.Max.Y-tr.Min.Y != r.TriggerHeight {
		t.Fatalf("custom trigger band = %+v want 200x%v", tr, r.TriggerHeight)
	}
}