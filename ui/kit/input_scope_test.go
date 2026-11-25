package kit

import (
	"math"
	"testing"

	"github.com/energye/gpui/ui/theme"
)

// TestInputScopePrecedence proves「显式 props > ConfigProvider ctx > 默认」for
// Input size via laid-out heights (headless geometry).
func TestInputScopePrecedence(t *testing.T) {
	seed := theme.DefaultTokens()

	mk := func(id string, p InputProps, sizeCtx SizeType, sizeSet bool) Widget {
		cp := ConfigProviderProps{Child: Input(p)}
		if sizeSet {
			cp.Size, cp.SizeSet = sizeCtx, true
		}
		return TrackedRect(id, ConfigProvider(cp))
	}
	// ctx large (Input size unset → follow ctx); explicit small under ctx large
	// (props wins); plain default.
	big := mk("in-big", InputProps{Width: 200}, SizeType("large"), true)
	small := mk("in-small", InputProps{Width: 200, Size: InputSizeSmall}, SizeType("large"), true)
	plain := mk("in-plain", InputProps{Width: 200}, "", false)

	ro, release := HeadlessTreeWithTheme(ColumnSpacing(8, big, small, plain), seed, 400, 600)
	defer release()
	rects := TrackedRects(ro)
	h := func(id string) float64 {
		r, ok := rects[id]
		if !ok {
			t.Fatalf("rect %q missing", id)
		}
		return r.Max.Y - r.Min.Y
	}
	hb, hs, hp := h("in-big"), h("in-small"), h("in-plain")

	if math.Abs(hb-seed.ControlHeightLG) > 0.6 {
		t.Fatalf("ctx large height = %.2f want %.2f", hb, seed.ControlHeightLG)
	}
	if math.Abs(hs-seed.ControlHeightSM) > 0.6 {
		t.Fatalf("explicit small (props wins over ctx) height = %.2f want %.2f", hs, seed.ControlHeightSM)
	}
	if math.Abs(hp-seed.ControlHeight) > 0.6 {
		t.Fatalf("default height = %.2f want %.2f", hp, seed.ControlHeight)
	}
	if !(hb > hp && hp > hs) {
		t.Fatalf("height order broken big=%.1f plain=%.1f small=%.1f", hb, hp, hs)
	}
}