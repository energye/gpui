package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
)

func TestIcon_PRD_State(t *testing.T) {
	resetIconSources()
	// ICO-05 spin advances.
	ctx := scope.DefaultCtx()
	sp := DefaultIconProps("sync")
	sp.Spin = true
	in := BuildIcon(ctx, sp)
	a0 := in.EffectiveAngle()
	if !in.Tick(0.45) {
		t.Fatalf("spin tick should advance")
	}
	if in.EffectiveAngle() == a0 {
		t.Fatalf("angle did not advance")
	}
	// ICO-06 reduced motion freezes.
	rm := ctx.WithMotion(scope.MotionConfig{Enabled: true, ReducedMotion: true})
	fr := BuildIcon(rm, sp)
	fa := fr.EffectiveAngle()
	if fr.Tick(0.45) {
		t.Fatalf("reduced-motion tick must return false")
	}
	if fr.EffectiveAngle() != fa {
		t.Fatalf("reduced-motion angle moved")
	}
	// ICO-07 rotate 180 participates.
	rp := DefaultIconProps("check")
	rp.Rotate = 180
	ri := BuildIcon(ctx, rp)
	if ri.EffectiveAngle() != 180 {
		t.Fatalf("rotate angle=%v want 180", ri.EffectiveAngle())
	}
	// ICO-09 decorative defaults: no tab, hit defer, no role.
	d := NewIcon("check")
	if d.TabStop() {
		t.Fatalf("pure icon must not take tab")
	}
	if !d.HitDefer() {
		t.Fatalf("decorative icon must hit-defer")
	}
	if d.Role() != "" {
		t.Fatalf("decorative icon role must be empty")
	}
	// ICO-18 labeled icon exposes img role.
	lp := DefaultIconProps("home")
	lp.AriaLabel = "home icon"
	li := BuildIcon(ctx, lp)
	if li.Role() != "img" || li.HitDefer() {
		t.Fatalf("labeled icon must be img without defer")
	}
	// Idle tick returns false so hosts drop it.
	idle := NewIcon("check")
	if idle.Tick(0.1) {
		t.Fatalf("idle tick must return false")
	}
}

func TestIconSpinTickerAdvancesAndMarksPaint(t *testing.T) {
	props := DefaultIconProps("sync")
	props.Spin = true
	st := &iconState{props: props}
	st.box = BuildIconBox(scope.DefaultCtx(), props, 0, "test-spin")
	tk := &iconSpinTicker{state: st}
	if !tk.Tick(0.45) {
		t.Fatal("spin ticker stopped")
	}
	if st.box.Inst.SpinPhase() == 0 {
		t.Fatalf("spin phase = %v", st.box.Inst.SpinPhase())
	}
	if !st.box.Outer.NeedsPaint() {
		t.Fatal("spin tick did not mark paint")
	}
}

// TestIconSpinPeriodMatchesAntd pins the rotation period at 1s/revolution,
// linear — the official .anticon-spin (components/style/index.tsx
// animationDuration '1s'). A 0.25s sample must advance exactly a quarter
// of the phase.
func TestIconSpinPeriodMatchesAntd(t *testing.T) {
	props := DefaultIconProps("sync")
	props.Spin = true
	in := BuildIcon(scope.DefaultCtx(), props)
	if !in.Tick(0.25) {
		t.Fatal("spin tick stopped")
	}
	if got := in.SpinPhase(); got < 0.2499 || got > 0.2501 {
		t.Fatalf("spin phase after 0.25s = %v, want 0.25 (1s/rev)", got)
	}
	in.Tick(0.75)
	if got := in.SpinPhase(); got > 1e-6 {
		t.Fatalf("spin phase after 1.0s total = %v, want full revolution wrapped to 0", got)
	}
}

// ICO-02 (PRD §6.9): a known registered name reports Known, lays out the
// default square, and resolves a painter.
func TestIcon_PRD_ICO02_KnownName(t *testing.T) {
	resetIconSources()
	in := NewIcon("home")
	if !in.Known() {
		t.Fatal("home must be known in the official registry")
	}
	if in.EffectiveSize() != DefaultIconSize {
		t.Fatalf("size = %v, want %v", in.EffectiveSize(), DefaultIconSize)
	}
	if IconPainterForSpec(in.ResolveIconPaintSpec()) == nil {
		t.Fatal("known icon must resolve a painter")
	}
}

// ICO-03 (PRD §6.9): an unknown name never panics, reports Known=false,
// and still produces a valid layout.
func TestIcon_PRD_ICO03_UnknownName(t *testing.T) {
	resetIconSources()
	in := NewIcon("no-such-icon-xyz")
	if in.Known() {
		t.Fatal("no-such-icon-xyz must not be known")
	}
	if in.EffectiveSize() != DefaultIconSize {
		t.Fatalf("unknown icon still lays out %v", in.EffectiveSize())
	}
	_ = in.ResolveIconPaintSpec() // must not panic
}
