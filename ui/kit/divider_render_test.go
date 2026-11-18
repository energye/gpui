package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

func dividerRoot(t *testing.T, p DividerProps) *rendering.RenderPadding {
	t.Helper()
	ro := BuildDividerNode(scope.DefaultCtx(), p)
	pad, ok := ro.(*rendering.RenderPadding)
	if !ok {
		t.Fatalf("root = %T, want *rendering.RenderPadding", ro)
	}
	return pad
}

func TestBuildDividerPlainLayout(t *testing.T) {
	pad := dividerRoot(t, DefaultDividerProps())
	got := pad.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	if !near(got.Width, 300) || !near(got.Height, 49) {
		t.Fatalf("plain size = %+v, want 300x49", got)
	}
	rule, ok := pad.Children()[0].(*rendering.RenderRule)
	if !ok {
		t.Fatalf("rail = %T", pad.Children()[0])
	}
	if rule.Pattern != rendering.RuleSolid || !near(rule.Thickness, 1) {
		t.Fatalf("rail = %+v", rule)
	}
}

func TestBuildDividerWithTextLayout(t *testing.T) {
	p := DefaultDividerProps()
	p.Children = "Text"
	p.TitlePlacement = DividerTitleCenter
	pad := dividerRoot(t, p)
	got := pad.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	if !near(got.Width, 300) || got.Height <= 49 {
		t.Fatalf("text size = %+v", got)
	}
	flex, ok := pad.Children()[0].(*rendering.RenderFlex)
	if !ok {
		t.Fatalf("content = %T", pad.Children()[0])
	}
	kids := flex.Children()
	if len(kids) != 3 {
		t.Fatalf("rails/title = %d children", len(kids))
	}
	start, end := kids[0].Size().Width, kids[2].Size().Width
	if !near(start, end) {
		t.Fatalf("center rails = %v/%v", start, end)
	}

	p.TitlePlacement = DividerTitleStart
	pad = dividerRoot(t, p)
	pad.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	flex = pad.Children()[0].(*rendering.RenderFlex)
	kids = flex.Children()
	if kids[0].Size().Width >= kids[2].Size().Width {
		t.Fatalf("start rails = %v/%v", kids[0].Size().Width, kids[2].Size().Width)
	}
}

func TestBuildDividerVerticalLayout(t *testing.T) {
	p := DefaultDividerProps()
	p.Orientation = DividerVertical
	p.Children = "ignored"
	pad := dividerRoot(t, p)
	got := pad.Layout(rendering.Constraints{MaxWidth: 200, MaxHeight: 100})
	if !near(got.Width, 17) || !near(got.Height, 12.6) {
		t.Fatalf("vertical size = %+v, want 17x12.6", got)
	}
	rule, ok := pad.Children()[0].(*rendering.RenderRule)
	if !ok {
		t.Fatalf("vertical rail = %T", pad.Children()[0])
	}
	if rule.Horizontal || !near(rule.OffsetY, -0.84) {
		t.Fatalf("vertical rule = %+v", rule)
	}
}

func TestBuildDividerPatterns(t *testing.T) {
	for _, tc := range []struct {
		variant DividerVariant
		want    rendering.RulePattern
	}{
		{DividerSolid, rendering.RuleSolid},
		{DividerDashed, rendering.RuleDashed},
		{DividerDotted, rendering.RuleDotted},
	} {
		p := DefaultDividerProps()
		p.Variant = tc.variant
		pad := dividerRoot(t, p)
		rule := pad.Children()[0].(*rendering.RenderRule)
		if rule.Pattern != tc.want {
			t.Fatalf("variant %v pattern = %v, want %v", tc.variant, rule.Pattern, tc.want)
		}
	}
}

func TestDividerWidgetLayout(t *testing.T) {
	tree := newElementTree(scope.DefaultCtx(), Divider(DividerProps{Children: "Section"}))
	ro := tree.RenderObject()
	if ro == nil {
		t.Fatal("widget produced no render object")
	}
	got := ro.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	if !near(got.Width, 300) || got.Height <= 49 {
		t.Fatalf("widget size = %+v", got)
	}
}
