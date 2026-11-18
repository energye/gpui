package kit

import "testing"

func TestDividerPropsDefaults(t *testing.T) {
	p := DefaultDividerProps()
	if p.Orientation != "" || p.Variant != DividerSolid || p.Size != DividerSizeUnset {
		t.Fatalf("defaults = %+v", p)
	}
	if p.Plain || p.Dashed || p.Vertical || p.TitlePlacement != DividerTitleCenter {
		t.Fatalf("defaults = %+v", p)
	}
	if p.Children != "" || p.OrientationMargin != "" || p.AriaLabel != "" {
		t.Fatalf("defaults = %+v", p)
	}
	// All 12 official params are represented on the struct.
	p.Children, p.ClassNames, p.Dashed = "T", map[string]string{"root": "r"}, true
	p.Orientation, p.OrientationMargin, p.Plain = DividerVertical, "20", true
	p.Size, p.TitlePlacement, p.Type = DividerSizeSmall, DividerTitleEnd, DividerHorizontal
	p.Variant, p.Vertical, p.VerticalSet = DividerDotted, true, true
	if p.Children != "T" || p.ClassNames["root"] != "r" || !p.Dashed ||
		p.Orientation != DividerVertical || p.OrientationMargin != "20" || !p.Plain ||
		p.Size != DividerSizeSmall || p.TitlePlacement != DividerTitleEnd ||
		p.Type != DividerHorizontal || p.Variant != DividerDotted ||
		!p.Vertical || !p.VerticalSet {
		t.Fatalf("props not stored: %+v", p)
	}
}

func TestDividerEffectiveValues(t *testing.T) {
	p := DefaultDividerProps()
	if got := p.EffectiveOrientation(); got != DividerHorizontal {
		t.Fatalf("orientation = %v", got)
	}
	p.Orientation = DividerVertical
	p.Vertical = false
	p.VerticalSet = true
	if got := p.EffectiveOrientation(); got != DividerVertical {
		t.Fatalf("orientation precedence = %v", got)
	}
	p.Orientation = ""
	p.Type = DividerVertical
	if got := p.EffectiveOrientation(); got != DividerHorizontal {
		t.Fatalf("explicit vertical=false should beat type, got %v", got)
	}
	p.VerticalSet = false
	if got := p.EffectiveOrientation(); got != DividerVertical {
		t.Fatalf("type fallback = %v", got)
	}
	p.Type = ""

	p.Variant = DividerDotted
	p.Dashed = true
	if got := p.EffectiveVariant(); got != DividerDotted {
		t.Fatalf("variant dotted = %v", got)
	}
	p.Variant = DividerSolid
	if got := p.EffectiveVariant(); got != DividerDashed {
		t.Fatalf("dashed sugar = %v", got)
	}
	p.Dashed = false
	if got := p.EffectiveVariant(); got != DividerSolid {
		t.Fatalf("variant solid = %v", got)
	}

	p.TitlePlacement = "left"
	if got := p.EffectiveTitlePlacement(); got != DividerTitleStart {
		t.Fatalf("left alias = %v", got)
	}
	p.TitlePlacement = "right"
	if got := p.EffectiveTitlePlacement(); got != DividerTitleEnd {
		t.Fatalf("right alias = %v", got)
	}
}
