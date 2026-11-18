package rendering_test

import (
	"testing"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
)

func TestScrollableInputOnlyDemandsFrameOnVisualChange(t *testing.T) {
	content := rendering.NewRenderColorBox(100, 1000, 0.2, 0.4, 0.6, 1)
	vp := rendering.NewRenderViewport(content)
	owner := rendering.NewPipelineOwner(vp)
	owner.FlushLayout(rendering.Size{Width: 100, Height: 100}, true)
	sc := rendering.NewScrollable(vp)

	if sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerDown, X: 10, Y: 10}) {
		t.Fatal("pointer down on inert content must not demand a frame")
	}
	if sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerUp, X: 10, Y: 10}) {
		t.Fatal("pointer up on inert content must not demand a frame")
	}
	if !sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 1}) {
		t.Fatal("wheel that changes offset must demand a frame")
	}
	if vp.ScrollOffset().Y <= 0 {
		t.Fatalf("scroll offset = %v", vp.ScrollOffset().Y)
	}
	// At the clamps a wheel notch changes nothing and must not demand a frame.
	vp.SetScrollOffset(0, vp.MaxScrollY())
	if sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 1}) {
		t.Fatal("wheel at the clamp must not demand a frame")
	}
}
