package rendering_test

import (
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/rendering"
)

// TestRenderText_WeightKeepsAdvance: 合成加粗永不移动布局(measure==layout,
// advance 与 regular 逐位相同)。2026-11-21 字重链装族后双分支: 系统字体有
// 真切档时 700 选真实 Bold cut——advance 按真切度量(与 regular 可不同,
// 这正是装族的目的, CSS/Flutter 语义); 无真切时走合成, 保持 advance 不变。
func TestRenderText_WeightKeepsAdvance(t *testing.T) {
	face := loadTestFace(t, 16)
	plain := rendering.NewRenderText("AB")
	plain.SetFace(face)
	plain.SetFontSize(16)
	_ = plain.Layout(rendering.Loose(400, 80))
	plainW := spacedLineWidth(t, plain)

	bold := rendering.NewRenderText("AB")
	bold.SetFace(face)
	bold.SetFontSize(16)
	bold.SetFontWeight(text.WeightBold)
	_ = bold.Layout(rendering.Loose(400, 80))
	boldW := spacedLineWidth(t, bold)

	if m := bold.MeasureWidth("AB"); m != boldW {
		t.Fatalf("bold measure=%v layout=%v want equal", m, boldW)
	}
	// 与 RenderText.effectiveFace 同构的派生: SetFace(face)+WeightBold → DeriveFace
	if boldFace := text.DeriveFace(face, 16, text.WeightBold); boldFace != nil && boldFace.Embolden() {
		// 合成加粗分支: advance 逐位不变
		if boldW != plainW {
			t.Fatalf("synthetic bold width=%v plain=%v want equal (advance unchanged)", boldW, plainW)
		}
	} else {
		// 真切分支: 与 regular 可不同(DejaVu Bold advance 更宽是正常度量)
		t.Logf("real Bold cut selected: bold=%v plain=%v (family assembly active)", boldW, plainW)
	}
}

// TestRenderText_WeightPaintAddsInk: bold paint covers at least as many dark
// pixels as regular on the same text.
func TestRenderText_WeightPaintAddsInk(t *testing.T) {
	face := loadTestFace(t, 16)
	ink := func(w text.FontWeight) int {
		txt := rendering.NewRenderText("H")
		txt.SetFace(face)
		txt.SetFontSize(32)
		txt.R, txt.G, txt.B, txt.A = 0, 0, 0, 1
		if w != 0 {
			txt.SetFontWeight(w)
		}
		_ = txt.Layout(rendering.Loose(200, 80))
		dc := render.NewContext(120, 60)
		defer dc.Close()
		dc.BeginFrame()
		dc.ClearWithColor(render.White)
		txt.Paint(rendering.NewPaintContext(dc, 1))
		img := dc.Image()
		n := 0
		for x := 0; x < 120; x++ {
			for y := 0; y < 60; y++ {
				r, g, b := sampleRGB(img.At(x, y))
				if r < 0x8000 && g < 0x8000 && b < 0x8000 {
					n++
				}
			}
		}
		return n
	}
	plain, bold := ink(0), ink(text.WeightBold)
	if plain <= 0 || bold <= 0 {
		t.Fatal("no ink painted in one path")
	}
	if bold < plain {
		t.Fatalf("bold ink=%d plain ink=%d want bold>=plain", bold, plain)
	}
}

// TestRenderText_WeightInvalidatesParentCache: changing weight must
// re-record the parent boundary, not replay stale regular pixels.
func TestRenderText_WeightInvalidatesParentCache(t *testing.T) {
	face := loadTestFace(t, 16)
	cache := rendering.NewBoundaryCache()
	root := rendering.NewAbsoluteBox(200, 60)
	root.SetRepaintBoundary(true)
	child := rendering.NewRenderText("AB")
	child.SetFace(face)
	child.SetFontSize(16)
	root.Place(child, 10, 10)
	root.Layout(rendering.Tight(200, 60))

	paint := func() {
		dc := render.NewContext(200, 60)
		defer dc.Close()
		dc.BeginFrame()
		dc.ClearWithColor(render.White)
		pc := rendering.NewPaintContext(dc, 1)
		pc.BoundaryCache, pc.UseBoundaryCache = cache, true
		cache.BeginFrame()
		root.Paint(pc)
	}
	paint()
	rr, skip := cache.Stats().FrameRerecord, cache.Stats().FrameSkip
	if rr != 1 || skip != 0 || !cache.HasValid(root) {
		t.Fatalf("first paint rr=%d skip=%d valid=%v want 1/0/true", rr, skip, cache.HasValid(root))
	}
	paint()
	if st := cache.Stats(); st.FrameRerecord != 0 || st.FrameSkip != 1 {
		t.Fatalf("clean repaint rr=%d skip=%d want 0/1", st.FrameRerecord, st.FrameSkip)
	}
	child.SetFontWeight(text.WeightBold)
	paint()
	if rr := cache.Stats().FrameRerecord; rr != 1 {
		t.Fatalf("weight change must re-record, rr=%d", rr)
	}
	if !cache.HasValid(root) {
		t.Fatal("parent must hold the re-recorded bold picture")
	}
}
