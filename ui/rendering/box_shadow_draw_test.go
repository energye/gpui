package rendering_test

import (
	"testing"

	"github.com/energye/gpui/render"
	_ "github.com/energye/gpui/render/filters"
	"github.com/energye/gpui/ui/rendering"
)

func TestDrawBoxShadow_OffsetBlurSpread(t *testing.T) {
	const W, H = 160, 160
	paint := func(shadow bool) *render.Context {
		dc := render.NewContext(W, H)
		dc.BeginFrame()
		dc.ClearWithColor(render.Transparent)
		pc := rendering.NewPaintContext(dc, 1)
		if shadow {
			rendering.DrawBoxShadow(pc, 40, 40, 60, 40, 6, 0, 4, 8, 2, 0, 0, 0, 0.35)
		}
		return dc
	}
	a := paint(false)
	defer a.Close()
	b := paint(true)
	defer b.Close()
	ia, ib := a.Image(), b.Image()
	if ia == nil || ib == nil {
		t.Fatal("nil image")
	}
	changed := 0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			_, _, _, aa := ia.At(x, y).RGBA()
			_, _, _, ab := ib.At(x, y).RGBA()
			if aa != ab {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("DrawBoxShadow changed no pixels")
	}
	// Shadow spreads beyond the box (spread+blur+offset) below the bottom edge.
	found := false
	for y := 84; y < 100 && !found; y++ {
		for x := 45; x < 95; x++ {
			_, _, _, al := ib.At(x, y).RGBA()
			if al > 0x0800 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no shadow alpha outside box")
	}
	// Far corner stays transparent.
	if _, _, _, al := ib.At(150, 150).RGBA(); al != 0 {
		t.Fatalf("far corner alpha = %#x", al)
	}
}
