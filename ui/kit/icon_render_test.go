package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
)

func TestIcon_PRD_Render(t *testing.T) {
	resetIconSources()
	// ICO-04/SetSize layout square; hit == layout == paint.
	lay := ComputeIconLayout(ResolveIconSize(IconProps{Size: 24, SizeSet: true}))
	if lay.Edge != 24 {
		t.Fatalf("edge=%v want 24", lay.Edge)
	}
	if !lay.Hit(12, 12) || lay.Hit(24, 12) || lay.Hit(-1, 0) {
		t.Fatalf("hit must equal layout square")
	}
	// ICO-12 custom painter wins over name.
	p := DefaultIconProps("custom-heart")
	p.CustomPainter, p.CustomPainterID = "heart-key", "heart-key"
	in := NewIcon(p.Name)
	_ = in
	in2 := BuildIcon(DefaultScopeCtx(), p)
	spec := ResolveIconPaintSpec(in2)
	if spec.CustomKey == "" {
		t.Fatalf("custom key must survive resolve")
	}
	if IconPainterForSpec(spec) == nil {
		t.Fatalf("custom painter must exist")
	}
	// ICO-13 single offline source resolves.
	fam := CreateFromIconfont(IconfontOptions{Sources: []string{"s1"}})
	fam.Register("s1", "icon-example", "check")
	off := fam.NewIcon("icon-example")
	if off.CustomPainter == "" {
		t.Fatalf("iconfont type must map to painter")
	}
	// ICO-14 multi source: last declared wins (scriptUrl[] order semantics);
	// same-source second register must not drop the earlier key. Family must
	// declare both sources — scoped resolution (Sources 消费修复 2026-11-22，
	// 旧实现 Sources 死字段、全局查找越界解析他源字形)。
	mfam := CreateFromIconfont(IconfontOptions{Sources: []string{"s1", "s2"}})
	mfam.Register("s1", "icon-dup", "check")
	mfam.Register("s2", "icon-dup", "close")
	dup := mfam.NewIcon("icon-dup")
	if dup.CustomPainter != "close" {
		t.Fatalf("multi source last must win, got %q", dup.CustomPainter)
	}
	if again := mfam.NewIcon("icon-example"); again.CustomPainter != "check" {
		t.Fatalf("same-source merge dropped icon-example, got %q", again.CustomPainter)
	}
	// Built-in registry covers all 24 P0 names.
	for _, n := range prim.IconGlyphNames() {
		if !prim.IsKnownIconGlyph(n) {
			t.Fatalf("registry misses %q", n)
		}
	}
	if prim.IsKnownIconGlyph("no-such-icon-xyz") {
		t.Fatalf("unknown must miss")
	}
	// Line width follows 16px clamp.
	if w := prim.IconLineWidth(16); w < 1.6 || w > 2.5 {
		t.Fatalf("line width %v outside 1.6..2.5", w)
	}
}

// ICO-10 (PRD §6.9): the official basic demo matrix — multiple names,
// spin, and rotate coexist without panic; every glyph resolves a painter.
func TestIcon_PRD_ICO10_BasicDemoMatrix(t *testing.T) {
	resetIconSources()
	mk := func(name, variant string, spin bool, rotate float64) {
		p := DefaultIconProps(name)
		p.Variant = variant
		p.Spin = spin
		p.Rotate = rotate
		in := BuildIcon(scope.DefaultCtx(), p)
		if IconPainterForSpec(ResolveIconPaintSpec(in)) == nil {
			t.Fatalf("%s/%s failed to resolve a painter", name, variant)
		}
	}
	mk("home", "outlined", false, 0)
	mk("setting", "filled", false, 0)
	mk("smile", "outlined", false, 0)
	mk("sync", "outlined", true, 0)
	mk("smile", "outlined", false, 180)
	mk("loading", "outlined", false, 0)
}

// ICO-15 (PRD §6.9, L2): no explicit size → layout exactly the default 16.
func TestIcon_PRD_ICO15_DefaultLayout(t *testing.T) {
	lay := ComputeIconLayout(ResolveIconSize(IconProps{}))
	if lay.Edge < 15.5 || lay.Edge > 16.5 {
		t.Fatalf("default layout edge = %v, want 16 (±0.5)", lay.Edge)
	}
}
