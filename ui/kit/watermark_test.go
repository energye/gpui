//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/theme"
)

// gradientWatermarkBuf builds a tiny in-memory image (禁图资产纪律：程序生成).
func gradientWatermarkBuf(w, h int) *render.ImageBuf {
	buf, err := render.NewImageBuf(w, h, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	return buf
}

// TestComputeWatermarkTile_OfficialCase pins the antd useClips math against
// the official unit expectation: width=height=200, rotate=-22, gap=[100,100]
// → backgroundSize 720px (Math.floor) and interleaved marks at the rotated
// bounding-box offsets.
func TestComputeWatermarkTile_OfficialCase(t *testing.T) {
	tile := ComputeWatermarkTile(200, 200, -22, 100, 100)
	if tile.TileW != 720 {
		t.Fatalf("tile width = %v, want 720 (floor((cutW+gapX)*2))", tile.TileW)
	}
	// cutH = 2*(100*cos22 + 100*sin22) = 260.36; tileH = floor(cutH+gapY).
	wantCut := 200*math.Cos(22*math.Pi/180) + 200*math.Sin(22*math.Pi/180)
	if !near(tile.CutH, wantCut) {
		t.Fatalf("cut height = %v, want %v", tile.CutH, wantCut)
	}
	if tile.TileH != math.Floor(wantCut+100) {
		t.Fatalf("tile height = %v, want %v", tile.TileH, math.Floor(wantCut+100))
	}
	if !near(tile.Marks[0].X, wantCut/2) || !near(tile.Marks[0].Y, wantCut/2) {
		t.Fatalf("first mark center = (%v,%v), want (%v,%v)", tile.Marks[0].X, tile.Marks[0].Y, wantCut/2, wantCut/2)
	}
	if !near(tile.Marks[1].Y, -wantCut/2-50+tile.CutH/2) {
		t.Fatalf("second mark y = %v", tile.Marks[1].Y)
	}
}

// TestComputeWatermarkTile_NoRotateIsPlainInterleave: rotate 0 → cut = mark,
// one tile carries two marks across (x = w/2 and 3w/2) and two down (y = 0, h).
func TestComputeWatermarkTile_NoRotateIsPlainInterleave(t *testing.T) {
	tile := ComputeWatermarkTile(120, 64, 0, 100, 100)
	if tile.CutW != 120 || tile.CutH != 64 {
		t.Fatalf("cut = (%v,%v), want (120,64)", tile.CutW, tile.CutH)
	}
	if tile.TileW != 440 || tile.TileH != 164 {
		t.Fatalf("tile = (%v,%v), want (440,164)", tile.TileW, tile.TileH)
	}
	if !near(tile.Marks[0].X, 60) || !near(tile.Marks[0].Y, 32) {
		t.Fatalf("mark0 = %+v", tile.Marks[0])
	}
	if !near(tile.Marks[1].X, 280) || !near(tile.Marks[1].Y, -50) {
		t.Fatalf("mark1 = %+v", tile.Marks[1])
	}
	if !near(tile.Marks[2].X, 280) || !near(tile.Marks[2].Y, 114) {
		t.Fatalf("mark2 = %+v", tile.Marks[2])
	}
}

// TestWatermarkDefaults pins the official defaults (rotate -22, gap 100/100,
// offset gap/2, box default, font colorFill/fontSizeLG).
func TestWatermarkDefaults(t *testing.T) {
	p := DefaultWatermarkProps()
	if got := WatermarkRotate(p); got != -22 {
		t.Fatalf("rotate = %v, want -22", got)
	}
	if g := WatermarkGap(p); g != [2]float64{100, 100} {
		t.Fatalf("gap = %v, want [100 100]", g)
	}
	if o := WatermarkOffset(p); o != [2]float64{50, 50} {
		t.Fatalf("offset = %v, want [50 50]", o)
	}
	if w, h := WatermarkBox(p); w != 400 || h != 200 {
		t.Fatalf("box = (%v,%v), want (400,200)", w, h)
	}
	// 显式零值必须可表达：rotate 0 / gap 0 / offset 0。
	p.Rotate, p.RotateSet = 0, true
	p.Gap, p.GapSet = [2]float64{0, 0}, true
	p.Offset, p.OffsetSet = [2]float64{0, 0}, true
	if WatermarkRotate(p) != 0 || WatermarkGap(p) != [2]float64{0, 0} || WatermarkOffset(p) != [2]float64{0, 0} {
		t.Fatalf("explicit zero values lost: %+v", p)
	}

	seed := theme.DefaultTokens()
	r := ResolveWatermark(seed, DefaultWatermarkProps(), nil)
	if r.Color != seed.ColorFill {
		t.Fatalf("default color = %v, want colorFill %v", r.Color, seed.ColorFill)
	}
	if r.FontSize != seed.FontSizeLG {
		t.Fatalf("default font size = %v, want fontSizeLG %v", r.FontSize, seed.FontSizeLG)
	}
}

// TestResolveWatermark_LinesAndPerLineFont covers官方 content 多行 + WatermarkText
// 单行 font（后半行覆盖全局 font）+ FontStyle italic 映射 + textAlign。
func TestResolveWatermark_LinesAndPerLineFont(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultWatermarkProps()
	p.ContentLines = []WatermarkText{
		{Text: "Ant Design"},
		{Text: "Happy Working", Font: WatermarkFont{FontSize: 12, FontFamily: "serif", FontStyle: "italic"}},
	}
	p.Content = "Fallback"
	r := ResolveWatermark(seed, p, nil)
	if len(r.Lines) != 3 {
		t.Fatalf("lines = %d, want 3 (ContentLines + Content as last line)", len(r.Lines))
	}
	if r.Lines[1].FontSize != 12 || r.Lines[1].Family != "serif" || !r.Lines[1].Italic {
		t.Fatalf("line1 = %+v, want 12/serif/italic", r.Lines[1])
	}
	if r.Lines[2].FontSize != seed.FontSizeLG {
		t.Fatalf("fallback line size = %v, want default %v", r.Lines[2].FontSize, seed.FontSizeLG)
	}
	if r.Lines[0].Align != "center" {
		t.Fatalf("align = %q, want center", r.Lines[0].Align)
	}
	// Mark 尺寸由文本度量：宽 = 最大行宽、高 = 行高累计 + 行距 gap。
	if r.MarkW <= 0 || r.MarkH <= 0 {
		t.Fatalf("mark size = (%v,%v), want positive (measured)", r.MarkW, r.MarkH)
	}
	if r.MarkH < r.Lines[0].Height+r.Lines[1].Height+r.Lines[2].Height {
		t.Fatalf("mark height %v too small for stacked lines", r.MarkH)
	}
}

// TestResolveWatermark_ExplicitMarkSize: 显式 width/height 优先于度量（官方
// getMarkSize: width ?? defaultWidth）。
func TestResolveWatermark_ExplicitMarkSize(t *testing.T) {
	seed := theme.DefaultTokens()
	p := DefaultWatermarkProps()
	p.Content = "Ant Design"
	p.Width, p.Height = 200, 50
	r := ResolveWatermark(seed, p, nil)
	if r.MarkW != 200 || r.MarkH != 50 {
		t.Fatalf("mark = (%v,%v), want (200,50)", r.MarkW, r.MarkH)
	}
}

// TestResolveWatermark_ImageDefaults: 图片印默认 120×64、优先级高于文字。
func TestResolveWatermark_ImageDefaults(t *testing.T) {
	seed := theme.DefaultTokens()
	buf := gradientWatermarkBuf(4, 2)
	p := DefaultWatermarkProps()
	p.Content = "ignored text"
	p.Image = buf
	r := ResolveWatermark(seed, p, nil)
	if !r.ImageBased || r.MarkW != 120 || r.MarkH != 64 {
		t.Fatalf("image mark = (%v,%v) image=%v, want (120,64) true", r.MarkW, r.MarkH, r.ImageBased)
	}
	if len(r.Lines) != 0 {
		t.Fatalf("lines = %d, want 0 when image wins", len(r.Lines))
	}
}
// TestComputeWatermarkTile_OfficialImageDemo pins the tile to the official
// image demo (demo/image.tsx: width=130 height=30, rotate -22, gap [100,100])
// whose browser backgroundSize reading is 463px (font-independent — image
// mark, so comparable across engines). tileW=floor((cutW+100)*2)=463,
// tileH=floor(cutH+100)=176.
func TestComputeWatermarkTile_OfficialImageDemo(t *testing.T) {
	tile := ComputeWatermarkTile(130, 30, -22, 100, 100)
	if tile.TileW != 463 {
		t.Fatalf("image demo tile width = %v, want 463 (official backgroundSize)", tile.TileW)
	}
	if tile.TileH != 176 {
		t.Fatalf("image demo tile height = %v, want 176", tile.TileH)
	}
}

func TestWatermarkOnRemoveLifecycle(t *testing.T) {
	n := 0
	st := &watermarkState{props: WatermarkProps{OnRemove: func() { n++ }}}
	st.Dispose()
	st.Dispose()
	if n != 1 {
		t.Fatalf("onRemove = %d want 1", n)
	}
}
