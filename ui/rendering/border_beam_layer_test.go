package rendering

import (
	"testing"

	"github.com/energye/gpui/ui/scene"
)

// countPictures walks a packet and returns the picture-layer count and total
// recorded paint ops.
func countPictures(pkt *scene.FramePacket) (picCount, ops int) {
	if pkt == nil {
		return 0, 0
	}
	scene.Walk(pkt.Root, func(l scene.Layer) {
		if pl, ok := l.(*scene.PictureLayer); ok {
			picCount++
			if pl.Recording != nil {
				ops += pl.Recording.PaintOpCount()
			}
		}
	})
	return picCount, ops
}

func buildBeamPacket(visible bool) (picCount, ops int) {
	const w, h = 200.0, 60.0
	beam := NewRenderBorderBeam()
	beam.LineWidth = 2
	beam.BeamLen = 80
	beam.Radius = 8
	beam.Outset = 0
	beam.Phase = 0.25
	beam.Visible = visible
	beam.Stops = []BeamStop{{Pos: 0, R: 0.6, G: 0.5, B: 1, A: 1}, {Pos: 1, A: 0}}
	beam.SetChild(NewRenderColorBox(w, h, 1, 0.5, 0.2, 1))
	beam.Layout(Tight(w, h))

	b := BuildLayerTree(beam)
	pkt := b.BuildPacket(1, 1, w, h)
	return countPictures(pkt)
}

// TestBorderBeamOverlayRecorded proves the post-child beam is emitted into the
// retained layer packet (the P2 hole: before the fix the beam's own post-child
// paint was absent from the packet → present/retained snapshot missed it).
func TestBorderBeamOverlayRecorded(t *testing.T) {
	visPics, visOps := buildBeamPacket(true)
	hidPics, hidOps := buildBeamPacket(false)

	if visPics <= hidPics {
		t.Fatalf("visible beam layers=%d, hidden=%d — overlay picture not emitted (want visible > hidden)", visPics, hidPics)
	}
	if visOps <= hidOps {
		t.Fatalf("visible ops=%d, hidden=%d — beam ops not recorded into packet", visOps, hidOps)
	}
}
