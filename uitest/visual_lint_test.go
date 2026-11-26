//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package uitest

import (
	"image"
	"image/color"
	"testing"

	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/uitest/audit"
)

// whiteFrame returns a blank white frame for the probe tests.
func whiteFrame(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	return img
}

func newScan(img *image.RGBA) *visualScan {
	b := img.Bounds()
	return &visualScan{
		img: img,
		bounds: rendering.Rect{
			Min: rendering.Point{X: 0, Y: 0},
			Max: rendering.Point{X: float64(b.Dx()), Y: float64(b.Dy())},
		},
		rep: &audit.LintReport{},
	}
}

func TestVisualLint_TextInvisible(t *testing.T) {
	txt := rendering.NewRenderText("hello")
	txt.SetColor(0, 0, 0, 1)
	txt.Layout(rendering.Tight(60, 16))
	s := newScan(whiteFrame(200, 100))
	s.checkText(txt, 10, 10, s.bounds)
	if got := len(s.rep.Findings); got != 1 {
		t.Fatalf("blank region: findings=%d, want 1 (text-invisible)", got)
	}
	if s.rep.Findings[0].Kind != "text-invisible" {
		t.Fatalf("kind=%q", s.rep.Findings[0].Kind)
	}
}

func TestVisualLint_TextVisible(t *testing.T) {
	txt := rendering.NewRenderText("hello")
	txt.SetColor(0, 0, 0, 1)
	txt.Layout(rendering.Tight(60, 16))
	img := whiteFrame(200, 100)
	// 一条深色墨迹行（宽 38/60 > 2% 阈值）。
	for x := 12; x < 50; x++ {
		img.Set(x, 17, color.RGBA{0, 0, 0, 255})
	}
	s := newScan(img)
	s.checkText(txt, 10, 10, s.bounds)
	if got := len(s.rep.Findings); got != 0 {
		t.Fatalf("inked region: findings=%d, want 0", got)
	}
	if s.rep.CheckedTexts != 1 {
		t.Fatalf("checked=%d, want 1", s.rep.CheckedTexts)
	}
}

func TestVisualLint_MostlyClippedSkipped(t *testing.T) {
	txt := rendering.NewRenderText("hello")
	txt.SetColor(0, 0, 0, 1)
	s := newScan(whiteFrame(200, 100))
	txt.Layout(rendering.Tight(60, 16))
	// 可见高度 2px（16px 中只露出 2px）→ 判不了"不可见"，跳过不报。
	s.checkText(txt, 10, -14, s.bounds)
	if got := len(s.rep.Findings); got != 0 {
		t.Fatalf("clipped: findings=%d, want 0 (skip)", got)
	}
	if s.rep.CheckedTexts != 0 {
		t.Fatalf("clipped: checked=%d, want 0", s.rep.CheckedTexts)
	}
}
