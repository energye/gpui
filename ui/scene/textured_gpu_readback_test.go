//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package scene_test

import (
	"testing"

	"github.com/energye/gpui/render"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scene"
)

// TestCompositeTexturedGPUBlitToPixmap pins K1-②: a cached picture layer
// blitted as a GPU texture quad must land in the context pixmap on Image().
// The historical hole counted BlitsIssued but read back all-white because the
// flushed view was never materialized into the pixmap (fixed by the view-
// leading marker in the present/flush path). GPU-less environments skip.
func TestCompositeTexturedGPUBlitToPixmap(t *testing.T) {
	if render.Accelerator() == nil {
		t.Skip("no GPU accelerator registered")
	}
	root := rendering.NewRenderBox()
	root.FixedWidth, root.FixedHeight = 300, 100
	root.OnPaint = func(pc *rendering.PaintContext, size rendering.Size) {
		pc.DC.SetRGBA(1, 0, 0, 1)
		pc.DC.DrawRectangle(10, 10, 100, 50)
		_ = pc.DC.Fill()
	}
	root.Layout(rendering.Tight(300, 100))
	pkt := rendering.BuildLayerTree(root).BuildPacket(7, 1, 300, 100)
	if pkt == nil || pkt.Root == nil {
		t.Fatal("nil packet/root")
	}

	dc := render.NewContextWithScale(300, 100, 1)
	defer dc.Close()
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	tex := scene.NewPictureTextureCache(dc, 0)
	st := scene.CompositeFramePacketTextured(pkt, dc, tex)
	if st.BlitsIssued == 0 || st.RasterLayerCount == 0 {
		t.Fatalf("no texture blit issued: raster=%d blits=%d ops=%d", st.RasterLayerCount, st.BlitsIssued, st.ReplayedOps)
	}
	img := dc.Image()
	if img == nil {
		t.Fatal("nil image readback")
	}
	r, g, b, a := img.At(50, 30).RGBA()
	if r>>8 < 240 || g>>8 > 20 || b>>8 > 20 || a>>8 < 240 {
		t.Fatalf("texture blit did not land in pixmap: px=(%d,%d,%d,%d) path=%s",
			r>>8, g>>8, b>>8, a>>8, dc.RenderPathStats().LogLine())
	}
	if dc.RenderPathStats().GPUOps == 0 {
		t.Fatalf("blit took the CPU path, GPU readback not exercised: %s", dc.RenderPathStats().LogLine())
	}
}
