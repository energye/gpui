package uitest

import (
	"testing"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
)

func TestUsableAnchorRect(t *testing.T) {
	if !usableAnchorRect(rendering.NewRect(10, 20, 32, 16)) {
		t.Fatal("nonzero rect must be usable")
	}
	if usableAnchorRect(rendering.NewRect(10, 20, 0, 16)) {
		t.Fatal("zero-width rect must be rejected (K29 degenerate anchor)")
	}
	if usableAnchorRect(rendering.NewRect(10, 20, 32, 0)) {
		t.Fatal("zero-height rect must be rejected")
	}
	if usableAnchorRect(rendering.NewRect(10, 20, 0, 0)) {
		t.Fatal("zero-area rect must be rejected")
	}
}

// K31: causal frame wait — a frame completed at or before the injection's
// built ID must NOT satisfy the wait (stale snapshot), only one built after.
func TestWaitForCausalFrame(t *testing.T) {
	timeout := 50 * time.Millisecond
	calls := 0
	stats := func() kit.FrameStats {
		calls++
		if calls < 3 {
			// Old in-flight frame completes: Completed advances but never past
			// builtID; must keep waiting.
			return kit.FrameStats{Built: 10, Completed: uint64(10)}
		}
		return kit.FrameStats{Built: 11, Completed: 11}
	}
	if err := waitForCausalFrame(stats, nil, 10, 500*time.Millisecond); err != nil {
		t.Fatalf("causal wait must succeed once Completed>=Built+1: %v", err)
	}
	if calls != 3 {
		t.Fatalf("polled %d times, want 3 (must ignore completed<=builtID)", calls)
	}
	// Stale completion forever → timeout with diagnostic.
	stale := func() kit.FrameStats { return kit.FrameStats{Built: 10, Completed: 10} }
	if err := waitForCausalFrame(stale, nil, 10, timeout); err == nil {
		t.Fatal("stale completion must not satisfy causal wait")
	}
}
