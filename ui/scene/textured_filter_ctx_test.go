package scene_test

import (
	"image"
	"testing"

	"github.com/energye/gpui/render"
	_ "github.com/energye/gpui/render/filters"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/render/recording"
	"github.com/energye/gpui/ui/scene"
)

func filterCtxRecording(r image.Rectangle) *recording.Recording {
	rec := recording.NewRecorder(r.Max.X, r.Max.Y)
	rec.SetRGBA(0.5, 0.5, 0.5, 1)
	rec.DrawRectangle(float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()))
	_ = rec.Fill()
	return rec.FinishRecording()
}

// TestFilterCacheMissClosesTempContext pins the temp-Context lifecycle in the
// filtered-subtree composite path: every filter cache miss builds a scratch
// render.Context to rasterize + filter the subtree. That context must be
// closed after export — before the fix it stayed registered in the process
// GPU context registry (and kept its pixmap/software renderer alive) forever,
// one leaked context per miss.
func TestFilterCacheMissClosesTempContext(t *testing.T) {
	dc := render.NewContext(1200, 800)
	defer dc.Close()
	dc.BeginFrame()
	tex := scene.NewPictureTextureCache(dc, 0)
	defer tex.Close()

	base := render.GPUContextCount()
	for i := 0; i < 8; i++ {
		cf := scene.NewGrayscaleColorFilterLayer()
		cf.CacheKey = uint64(1000 + i) // fresh key each frame → cache miss
		pic := scene.NewPictureLayer()
		pic.CacheKey = uint64(2000 + i)
		pic.Recording = filterCtxRecording(image.Rect(100, 100, 400, 300))
		cf.Add(pic)
		cont := &scene.ContainerLayer{}
		cont.Add(cf)
		pkt := &scene.FramePacket{FrameID: uint64(i + 1), DPR: 1, Width: 1200, Height: 800, Root: cont}
		pkt.Seal()
		scene.CompositeFramePacketTextured(pkt, dc, tex)
	}
	if got := render.GPUContextCount(); got != base {
		t.Fatalf("filter cache misses leaked %d temp render.Contexts (GPUContextCount %d -> %d)",
			got-base, base, got)
	}
}
