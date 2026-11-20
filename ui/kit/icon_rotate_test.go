package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// iconRaster renders one IconBox at its layout size into a white square.
func iconRaster(t *testing.T, props IconProps) *render.Context {
	t.Helper()
	box := BuildIconBox(scope.DefaultCtx(), props, 0, "")
	box.Outer.Layout(rendering.Tight(DefaultIconSize, DefaultIconSize))
	dc := render.NewContext(int(DefaultIconSize), int(DefaultIconSize))
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	box.Outer.Paint(rendering.NewPaintContext(dc, 1))
	return dc
}

func rasterDiff(a, b *render.Context) int {
	ia, ib := a.Image(), b.Image()
	w, h := ia.Bounds().Dx(), ia.Bounds().Dy()
	diff := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r1, g1, b1, _ := ia.At(x, y).RGBA()
			r2, g2, b2, _ := ib.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				diff++
			}
		}
	}
	return diff
}

// TestIcon_StaticRotateAppliedOnce: static Rotate lives in the inner glyph
// recording and the outer transform carries only the spin phase. When both
// layers applied Rotate, rotate=180 became 360 and the glyph looked upright.
func TestIcon_StaticRotateAppliedOnce(t *testing.T) {
	base := DefaultIconProps("smile")
	base.Variant = "outlined"
	baseDC := iconRaster(t, base)
	defer baseDC.Close()

	rot := base
	rot.Rotate = 180
	rotDC := iconRaster(t, rot)
	defer rotDC.Close()
	if diff := rasterDiff(baseDC, rotDC); diff == 0 {
		t.Fatal("rotate=180 produced identical pixels: static rotate was applied twice")
	}

	// The outer transform must stay at zero for a static rotation ...
	box := BuildIconBox(scope.DefaultCtx(), rot, 0, "")
	if got := box.Outer.Rotation; math.Abs(got) > 1e-9 {
		t.Fatalf("static rotate leaked into outer transform: %v rad", got)
	}
	// ... and carry only the spin phase when spinning.
	spin := base
	spin.Spin = true
	spinBox := BuildIconBox(scope.DefaultCtx(), spin, 0, "")
	// State-owned phase at 0.25 (headless simulation); transform sync is pure.
	spinBox.SyncIconTransform(0.25)
	if got, want := spinBox.Outer.Rotation, math.Pi/2; math.Abs(got-want) > 1e-9 {
		t.Fatalf("outer spin rotation=%v want %v", got, want)
	}
}
