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

// TestWheelToScrollIntegersAreNotches pins the discrete-vs-continuous
// contract (2026-11-20 Wayland wheel-step fix): integer deltas are wheel
// notches and scale by WheelStepPx exactly like X11's ±1 buttons; fractional
// deltas are trackpad smooth-scroll pixels and pass through unscaled.
func TestWheelToScrollIntegersAreNotches(t *testing.T) {
	// wheelToScroll is unexported; exercise it through the exported input
	// path on a clamped viewport and read the offset.
	newSc := func() (*rendering.RenderViewport, *rendering.Scrollable) {
		content := rendering.NewRenderColorBox(100, 1000, 0.2, 0.4, 0.6, 1)
		vp := rendering.NewRenderViewport(content)
		owner := rendering.NewPipelineOwner(vp)
		owner.FlushLayout(rendering.Size{Width: 100, Height: 100}, true)
		return vp, rendering.NewScrollable(vp)
	}
	step := func(delta float64) float64 {
		vp, sc := newSc()
		before := vp.ScrollOffset().Y
		sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: delta})
		return vp.ScrollOffset().Y - before
	}
	// Reverse has room: start mid-content (one notch in).
	stepMid := func(delta float64) float64 {
		vp, sc := newSc()
		sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 1})
		before := vp.ScrollOffset().Y
		sc.HandleInputPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: delta})
		return vp.ScrollOffset().Y - before
	}
	if got := step(1); got != rendering.WheelStepPx {
		t.Fatalf("one notch = %v px, want %v", got, rendering.WheelStepPx)
	}
	if got := stepMid(-1); got != -rendering.WheelStepPx {
		t.Fatalf("reverse notch = %v px, want %v", got, -rendering.WheelStepPx)
	}
	if got := step(2); got != 2*rendering.WheelStepPx {
		t.Fatalf("two notches (Wayland discrete=2) = %v px, want %v", got, 2*rendering.WheelStepPx)
	}
	// Fractional = continuous trackpad pixels, unscaled.
	if got := step(10.5); got != 10.5 {
		t.Fatalf("continuous 10.5 = %v px, want 10.5 unscaled", got)
	}
	if got := step(0.25); got != 0.25 {
		t.Fatalf("continuous 0.25 = %v px, want 0.25 unscaled", got)
	}
}
