//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// v2 assertion-kind unit tests: each kind gets a synthetic anchored tree /
// frame and pins pass, fail and Skip semantics (no silent greens).

import (
	"image"
	"image/color"
	"testing"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func v2Tree() rendering.RenderObject {
	box := func(w, h float64) rendering.RenderObject {
		return rendering.NewRenderColorBox(w, h, 0, 0, 0, 0)
	}
	a := box(10, 10)
	rendering.SetAnchor(a, "t-a", rendering.AnchorInteractive)
	b1 := box(20, 20)
	rendering.SetAnchor(b1, "t-b", rendering.AnchorPassive)
	b2 := box(5, 5)
	rendering.SetAnchor(b2, "t-b", rendering.AnchorInteractive)
	row := rendering.NewRenderFlex(true, 0, 0, false, []rendering.FlexItem{
		{Child: a}, {Child: b1}, {Child: b2},
	})
	row.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 50})
	return row
}

func v2Ctx(snapshot image.Image) *EvalContext {
	return &EvalContext{Root: v2Tree(), Snapshot: snapshot, Tokens: theme.DefaultTokens()}
}

func mustOK(t *testing.T, a *AssertionV2, ctx *EvalContext, why string) {
	t.Helper()
	r := EvalV2(a, ctx)
	if r.Skip != "" {
		t.Fatalf("%s: unexpected skip %q", why, r.Skip)
	}
	if !r.OK {
		t.Fatalf("%s: want OK, got %v", why, r.Value)
	}
}

func mustFail(t *testing.T, a *AssertionV2, ctx *EvalContext, why string) {
	t.Helper()
	r := EvalV2(a, ctx)
	if r.Skip != "" {
		t.Fatalf("%s: unexpected skip %q", why, r.Skip)
	}
	if r.OK {
		t.Fatalf("%s: want FAIL, got OK %v", why, r.Value)
	}
}

func mustSkip(t *testing.T, a *AssertionV2, ctx *EvalContext, why string) {
	t.Helper()
	r := EvalV2(a, ctx)
	if r.Skip == "" {
		t.Fatalf("%s: want Skip, got ok=%v val=%v", why, r.OK, r.Value)
	}
}

// frame paints a 60x30 image: box t-b (10..30, 0..20) filled #ff0000 with a
// 1px #0000ff top border; the rest transparent.
func v2Frame() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 60, 30))
	red := color.RGBA{R: 0xff, G: 0, B: 0, A: 0xff}
	blue := color.RGBA{R: 0, G: 0, B: 0xff, A: 0xff}
	for y := 0; y < 20; y++ {
		for x := 10; x < 30; x++ {
			if y == 0 {
				img.Set(x, y, blue)
			} else {
				img.Set(x, y, red)
			}
		}
	}
	return img
}

func TestV2StructureKinds(t *testing.T) {
	ctx := v2Ctx(nil)
	mustOK(t, &AssertionV2{Kind: "exists", Anchor: "t-b"}, ctx, "exists t-b")
	mustOK(t, &AssertionV2{Kind: "absent", Anchor: "nope"}, ctx, "absent nope")
	mustFail(t, &AssertionV2{Kind: "absent", Anchor: "t-a"}, ctx, "absent t-a")
	mustOK(t, &AssertionV2{Kind: "count", Anchor: "t-b", Min: 2}, ctx, "count t-b >= 2")
	mustFail(t, &AssertionV2{Kind: "count", Anchor: "t-b", Min: 3}, ctx, "count t-b >= 3")
	mustSkip(t, &AssertionV2{Kind: "bogus"}, ctx, "unknown kind")
}

func TestV2GeometryKinds(t *testing.T) {
	ctx := v2Ctx(nil)
	gap := 0.0
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, Relation: "rightOf", Ref: "t-a", Gap: &gap}, ctx, "t-b#1 rightOf t-a")
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-a", Relation: "rightOf", Ref: "t-b", Gap: &gap}, ctx, "t-a NOT rightOf t-b")
	smin, smax := 4.0, 22.0
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, SizeMin: &smin, SizeMax: &smax}, ctx, "t-b#1 size in [4,22]")
	smax2 := 4.0
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-a", SizeMax: &smax2}, ctx, "t-a size > 4 fails max")
	vp := rendering.Rect{Min: rendering.Point{}, Max: rendering.Point{X: 100, Y: 50}}
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, InView: true}, &EvalContext{Root: ctx.Root, Viewport: &vp}, "in viewport")
	vp2 := rendering.Rect{Min: rendering.Point{}, Max: rendering.Point{X: 20, Y: 10}}
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, InView: true}, &EvalContext{Root: ctx.Root, Viewport: &vp2}, "outside viewport")
	mustOK(t, &AssertionV2{Kind: "sideIn", Anchor: "t-b", Index: 1, Ref: "t-a", Relation: "right"}, ctx, "t-b#1 sideIn right of t-a")
	mustFail(t, &AssertionV2{Kind: "sideIn", Anchor: "t-a", Ref: "t-b", Relation: "right"}, ctx, "t-a NOT right of t-b")
}

func TestV2CenteredIn(t *testing.T) {
	container := rendering.NewRenderColorBox(40, 10, 0, 0, 0, 0)
	rendering.SetAnchor(container, "wrap", rendering.AnchorPassive)
	inner := rendering.NewRenderColorBox(10, 10, 0, 0, 0, 0)
	rendering.SetAnchor(inner, "icon", rendering.AnchorInteractive)
	row := rendering.NewRenderFlex(true, 0, 1 /*center*/, false, []rendering.FlexItem{
		{Child: inner},
	})
	row.Layout(rendering.Constraints{MinWidth: 40, MaxWidth: 40, MinHeight: 10, MaxHeight: 10})
	_ = row
	container.Layout(rendering.Constraints{MaxWidth: 40, MaxHeight: 10})
	root := rendering.NewRenderColorBox(40, 10, 0, 0, 0, 0)
	root.AddChild(container)
	root.AddChild(row)
	rendering.SetAnchor(container, "wrap", rendering.AnchorPassive)
	rendering.SetAnchor(inner, "icon", rendering.AnchorInteractive)
	root.Layout(rendering.Constraints{MaxWidth: 40, MaxHeight: 10})
	ctx := &EvalContext{Root: root}
	mustOK(t, &AssertionV2{Kind: "centeredIn", Anchor: "icon", Ref: "wrap"}, ctx, "icon centered in wrap")
}

func TestV2ColorKinds(t *testing.T) {
	ctx := v2Ctx(v2Frame())
	inner := &[4]float64{0, 0.15, 1, 0.8} // 越过顶部 1px 边框的内部区域
	mustOK(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "#ff0000", Tolerance: 8}, ctx, "box interior avg red")
	mustFail(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "#00ff00", Tolerance: 8}, ctx, "box interior NOT green")
	ratio := 0.9
	mustOK(t, &AssertionV2{Kind: "colorRatio", Anchor: "t-b", Color: "#ff0000", Tolerance: 8, MinRatio: &ratio}, ctx, "red ratio >= 0.9 (19/20 行含边框)")
	mustFail(t, &AssertionV2{Kind: "colorRatio", Anchor: "t-b", Color: "#0000ff", Tolerance: 8, MinRatio: &ratio}, ctx, "blue ratio < 0.9")
	// Token reference resolves through ctx.Tokens and evaluates (colorSplit
	// is a gray → not the red region → FAIL, not Skip).
	mustFail(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "token:colorSplit", Tolerance: 8}, ctx, "token colorSplit != red region")
	mustSkip(t, &AssertionV2{Kind: "color", Anchor: "nope", Color: "#ff0000"}, ctx, "missing anchor")
	mustSkip(t, &AssertionV2{Kind: "color", Anchor: "t-b", Color: "#ff0000"}, v2Ctx(nil), "no snapshot → Skip")
}

func TestV2ColorDelta(t *testing.T) {
	f1 := v2Frame()
	f2 := v2Frame()
	ctx := &EvalContext{Root: v2Tree(), Snapshot: f2, Baseline: f1}
	tight := 0.1
	mustOK(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b", MaxDelta: &tight}, ctx, "identical frames delta 0")
	// Flip a pixel inside t-b → mean delta 0.425 > 0.1.
	f2.Set(20, 10, color.RGBA{R: 0, G: 0xff, B: 0, A: 0xff})
	mustFail(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b", MaxDelta: &tight}, ctx, "changed frame delta > max")
	mustSkip(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b"}, v2Ctx(f1), "no baseline → Skip")
}

var two = 2.0

func TestV2BorderScanline(t *testing.T) {
	ctx := v2Ctx(v2Frame())
	w1 := 1.0
	mustOK(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8, BorderW: &w1}, ctx, "1px top border")
	w2 := 2.0
	mustFail(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8, BorderW: &w2}, ctx, "1px != 2px")
	mustOK(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8}, ctx, "top border blue")
	mustFail(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "top", Color: "#ff0000", Tolerance: 8}, ctx, "top border NOT red")
	// 底边线色 = 填充红（扫描线读边线本身）。
	mustOK(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "bottom", Color: "#ff0000", Tolerance: 8}, ctx, "bottom edge line red")
	// 无描边色的边 → 宽 0 ≠ 期望 1 → FAIL（缺描边是缺陷不是 Skip）。
	mustFail(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#00ff00", Tolerance: 8, BorderW: &w1}, ctx, "no green border → width 0 fails")
	mustSkip(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff"}, v2Ctx(nil), "no snapshot → Skip")
}

func TestV2StateKinds(t *testing.T) {
	ctx := v2Ctx(nil)
	ctx.FocusedAnchor = "t-a"
	mustOK(t, &AssertionV2{Kind: "focus", FocusName: "t-a"}, ctx, "focus t-a")
	mustFail(t, &AssertionV2{Kind: "focus", FocusName: "t-b"}, ctx, "focus NOT t-b")
	ctx.Overlays = map[string]int{"modal": 1}
	cnt := 1
	mustOK(t, &AssertionV2{Kind: "overlay", Band: "modal", Count: &cnt}, ctx, "modal count 1")
	zero := 0
	mustFail(t, &AssertionV2{Kind: "overlay", Band: "modal", Count: &zero}, ctx, "modal count 0 fails")
	mustOK(t, &AssertionV2{Kind: "scroll", Count: &zero}, ctx, "scroll 0")
}

func TestV2TextKind(t *testing.T) {
	// Tree with a tagged text node.
	txt := rendering.NewRenderText("共 12 条")
	rendering.SetAnchor(txt, "t-text", rendering.AnchorPassive)
	txt.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 30})
	ctx := &EvalContext{Root: txt}
	mustOK(t, &AssertionV2{Kind: "text", Anchor: "t-text", Substr: "12 条"}, ctx, "text substring hit")
	mustFail(t, &AssertionV2{Kind: "text", Anchor: "t-text", Substr: "99 条"}, ctx, "text substring miss")
	mustSkip(t, &AssertionV2{Kind: "text", Anchor: "t-text"}, ctx, "missing substr")
}
