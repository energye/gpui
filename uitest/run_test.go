package uitest

import (
	"testing"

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
