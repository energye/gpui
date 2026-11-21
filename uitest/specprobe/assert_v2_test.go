//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// v2 assertion-kind unit tests: each kind gets a synthetic tracked tree /
// frame and pins pass, fail and Skip semantics (no silent greens). Trees build
// via the PRODUCTION path (kit.TrackedRect + kit.HeadlessTree) — the same
// primitives example windows use.

import (
	"image"
	"image/color"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func v2Tree(t *testing.T) rendering.RenderObject {
	box := func(id string, w, h float64) kit.Widget {
		return kit.TrackedRect(id, kit.SizedBox(w, h,
			kit.DecoratedBox(kit.PrimDecorSpec{Border: theme.Hex("#d9d9d9"), BorderWidth: 1}, nil)))
	}
	row := kit.Row(
		box("t-a", 10, 10),
		box("t-b#0", 20, 20),
		box("t-b#1", 5, 5),
	)
	root, release := kit.HeadlessTree(row, 100, 50)
	t.Cleanup(release)
	return root
}

func v2Ctx(t *testing.T, snapshot image.Image) *EvalContext {
	return &EvalContext{
		Rects:    kit.TrackedRects(v2Tree(t)),
		Texts:    map[string]string{},
		Snapshot: snapshot,
		Tokens:   theme.DefaultTokens(),
	}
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

// v2Frame paints a 60x30 image: box t-b#0 (10..30, 0..20) filled #ff0000 with a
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
	ctx := v2Ctx(t, nil)
	mustOK(t, &AssertionV2{Kind: "exists", Anchor: "t-b"}, ctx, "exists t-b")
	mustOK(t, &AssertionV2{Kind: "absent", Anchor: "nope"}, ctx, "absent nope")
	mustFail(t, &AssertionV2{Kind: "absent", Anchor: "t-a"}, ctx, "absent t-a")
	mustOK(t, &AssertionV2{Kind: "count", Anchor: "t-b", Min: 2}, ctx, "count t-b >= 2")
	mustFail(t, &AssertionV2{Kind: "count", Anchor: "t-b", Min: 3}, ctx, "count t-b >= 3")
	mustSkip(t, &AssertionV2{Kind: "bogus"}, ctx, "unknown kind")
}

func TestV2GeometryKinds(t *testing.T) {
	ctx := v2Ctx(t, nil)
	gap := 0.0
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, Relation: "rightOf", Ref: "t-a", Gap: &gap}, ctx, "t-b#1 rightOf t-a")
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-a", Relation: "rightOf", Ref: "t-b", Gap: &gap}, ctx, "t-a NOT rightOf t-b")
	smin, smax := 4.0, 22.0
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, SizeMin: &smin, SizeMax: &smax}, ctx, "t-b#1 size in [4,22]")
	smax2 := 4.0
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-a", SizeMax: &smax2}, ctx, "t-a size > 4 fails max")
	vp := rendering.Rect{Min: rendering.Point{}, Max: rendering.Point{X: 100, Y: 50}}
	mustOK(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, InView: true}, &EvalContext{Rects: ctx.Rects, Viewport: &vp}, "in viewport")
	vp2 := rendering.Rect{Min: rendering.Point{}, Max: rendering.Point{X: 20, Y: 10}}
	mustFail(t, &AssertionV2{Kind: "geometry", Anchor: "t-b", Index: 1, InView: true}, &EvalContext{Rects: ctx.Rects, Viewport: &vp2}, "outside viewport")
	mustOK(t, &AssertionV2{Kind: "sideIn", Anchor: "t-b", Index: 1, Ref: "t-a", Relation: "right"}, ctx, "t-b#1 sideIn right of t-a")
	mustFail(t, &AssertionV2{Kind: "sideIn", Anchor: "t-a", Ref: "t-b", Relation: "right"}, ctx, "t-a NOT right of t-b")
}

func TestV2CenteredIn(t *testing.T) {
	box := func(id string, w, h float64) kit.Widget {
		return kit.TrackedRect(id, kit.SizedBox(w, h, nil))
	}
	wrap := kit.TrackedRect("wrap", kit.Row(
		kit.SizedBox(15, 10, nil),
		box("icon", 10, 10),
		kit.SizedBox(15, 10, nil),
	))
	root, release := kit.HeadlessTree(wrap, 60, 20)
	t.Cleanup(release)
	ctx := &EvalContext{Rects: kit.TrackedRects(root)}
	mustOK(t, &AssertionV2{Kind: "centeredIn", Anchor: "icon", Ref: "wrap"}, ctx, "icon centered in wrap")
}

func TestV2ColorKinds(t *testing.T) {
	ctx := v2Ctx(t, v2Frame())
	inner := &[4]float64{0, 0.15, 1, 0.8} // 越过顶部 1px 边框的内部区域
	mustOK(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "#ff0000", Tolerance: 8}, ctx, "box interior avg red")
	mustFail(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "#00ff00", Tolerance: 8}, ctx, "box interior NOT green")
	ratio := 0.9
	mustOK(t, &AssertionV2{Kind: "colorRatio", Anchor: "t-b", Color: "#ff0000", Tolerance: 8, MinRatio: &ratio}, ctx, "red ratio >= 0.9 (19/20 行含边框)")
	mustFail(t, &AssertionV2{Kind: "colorRatio", Anchor: "t-b", Color: "#0000ff", Tolerance: 8, MinRatio: &ratio}, ctx, "blue ratio < 0.9")
	mustFail(t, &AssertionV2{Kind: "color", Anchor: "t-b", Region: inner, Color: "token:colorSplit", Tolerance: 8}, ctx, "token colorSplit != red region")
	mustSkip(t, &AssertionV2{Kind: "color", Anchor: "nope", Color: "#ff0000"}, ctx, "missing anchor")
	mustSkip(t, &AssertionV2{Kind: "color", Anchor: "t-b", Color: "#ff0000"}, v2Ctx(t, nil), "no snapshot → Skip")
}

func TestV2ColorDelta(t *testing.T) {
	f1 := v2Frame()
	f2 := v2Frame()
	ctx := &EvalContext{Rects: v2Ctx(t, nil).Rects, Snapshot: f2, Baseline: f1}
	tight := 0.1
	mustOK(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b", MaxDelta: &tight}, ctx, "identical frames delta 0")
	// Flip a pixel inside t-b → mean delta 0.425 > 0.1.
	f2.Set(20, 10, color.RGBA{R: 0, G: 0xff, B: 0, A: 0xff})
	mustFail(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b", MaxDelta: &tight}, ctx, "changed frame delta > max")
	mustSkip(t, &AssertionV2{Kind: "colorDelta", Anchor: "t-b"}, v2Ctx(t, f1), "no baseline → Skip")
}

func TestV2BorderScanline(t *testing.T) {
	ctx := v2Ctx(t, v2Frame())
	w1 := 1.0
	mustOK(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8, BorderW: &w1}, ctx, "1px top border")
	w2 := 2.0
	mustFail(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8, BorderW: &w2}, ctx, "1px != 2px")
	mustOK(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff", Tolerance: 8}, ctx, "top border blue")
	mustFail(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "top", Color: "#ff0000", Tolerance: 8}, ctx, "top border NOT red")
	mustOK(t, &AssertionV2{Kind: "borderColor", Anchor: "t-b", BorderEdge: "bottom", Color: "#ff0000", Tolerance: 8}, ctx, "bottom edge line red")
	mustFail(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#00ff00", Tolerance: 8, BorderW: &w1}, ctx, "no green border → width 0 fails")
	mustSkip(t, &AssertionV2{Kind: "borderWidth", Anchor: "t-b", BorderEdge: "top", Color: "#0000ff"}, v2Ctx(t, nil), "no snapshot → Skip")
}

func TestV2StateKinds(t *testing.T) {
	ctx := v2Ctx(t, nil)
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
	// Text facts come from the controller's Texts map (registered subtree text).
	ctx := &EvalContext{Texts: map[string]string{"t-text": "共 12 条"}}
	mustOK(t, &AssertionV2{Kind: "text", Anchor: "t-text", Substr: "12 条"}, ctx, "text substring hit")
	mustFail(t, &AssertionV2{Kind: "text", Anchor: "t-text", Substr: "99 条"}, ctx, "text substring miss")
	mustSkip(t, &AssertionV2{Kind: "text", Anchor: "t-text"}, ctx, "missing substr")
}

func TestV2L4FactChannel(t *testing.T) {
	ctx := &EvalContext{
		Tokens: theme.DefaultTokens(),
		Facts: map[string]any{
			"divider#0.root.margin_block": 24.0,
			"divider#0.line.color":        theme.Hex("#7cb305"),
		},
	}
	mustOK(t, &AssertionV2{Kind: "fact", Expr: "fact:divider#0.root.margin_block", Expect: 24}, ctx, "fact margin 24")
	mustFail(t, &AssertionV2{Kind: "fact", Expr: "fact:divider#0.root.margin_block", Expect: 16}, ctx, "fact margin mismatch")
	mustOK(t, &AssertionV2{Kind: "fact", Expr: "fact:divider#0.line.color", Expect: "#7cb305"}, ctx, "fact hex color")
	mustSkip(t, &AssertionV2{Kind: "fact", Expr: "fact:nope.key", Expect: 1}, ctx, "missing fact skips")
	mustOK(t, &AssertionV2{Kind: "token", Expr: "token:colorSplit", Expect: "token:colorSplit"}, ctx, "token self-equality")
}

// inkBand: 锚矩形内墨迹带中心 vs 矩形中心(骑线居中判形,2026-11-21 新增)。
func TestV2InkBand(t *testing.T) {
	// 60x40 白底;矩形 (0,0)-(60,40);墨带 [17,22](高6,中心20=矩形中心) → 过
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	bg := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ink := color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}
	for y := 0; y < 40; y++ {
		for x := 0; x < 60; x++ {
			img.Set(x, y, bg)
		}
	}
	for y := 17; y < 23; y++ {
		for x := 5; x < 55; x++ {
			img.Set(x, y, ink)
		}
	}
	ctx := &EvalContext{Rects: map[string]rendering.Rect{
		"div#0": {Min: rendering.Point{X: 0, Y: 0}, Max: rendering.Point{X: 60, Y: 40}},
	}, Snapshot: img}
	mustOK(t, &AssertionV2{Kind: "inkBand", Anchor: "div", Index: 0}, ctx, "居中墨带")

	// 墨带 [5,10](中心8,矩形中心20,偏12) → 失败
	img2 := image.NewRGBA(image.Rect(0, 0, 60, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 60; x++ {
			img2.Set(x, y, bg)
		}
	}
	for y := 5; y < 11; y++ {
		for x := 5; x < 55; x++ {
			img2.Set(x, y, ink)
		}
	}
	ctx2 := &EvalContext{Rects: ctx.Rects, Snapshot: img2}
	mustFail(t, &AssertionV2{Kind: "inkBand", Anchor: "div", Index: 0}, ctx2, "墨带偏上")

	// 全背景无墨 → 失败(不假绿)
	img3 := image.NewRGBA(image.Rect(0, 0, 60, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 60; x++ {
			img3.Set(x, y, bg)
		}
	}
	ctx3 := &EvalContext{Rects: ctx.Rects, Snapshot: img3}
	mustFail(t, &AssertionV2{Kind: "inkBand", Anchor: "div", Index: 0}, ctx3, "无墨迹")

	// headless 无帧 → Skip
	mustSkip(t, &AssertionV2{Kind: "inkBand", Anchor: "div", Index: 0},
		&EvalContext{Rects: ctx.Rects}, "无快照")
}
