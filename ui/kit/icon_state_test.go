package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
)

func TestIcon_PRD_State(t *testing.T) {
	resetIconSources()
	// ICO-05 spin advances (phase is the State-owned accumulator; the tick
	// computation is pure — IconPhaseAfter).
	ctx := scope.DefaultCtx()
	sp := DefaultIconProps("sync")
	sp.Spin = true
	motion := scope.MotionConfig{Enabled: true}
	if !IconSpins(sp, motion) {
		t.Fatal("spinning icon must demand frames")
	}
	phase := IconPhaseAfter(0, 0.45)
	if phase == 0 {
		t.Fatal("spin tick should advance phase")
	}
	// ICO-06 reduced motion freezes (no ticker, no phase advance).
	rm := motion
	rm.ReducedMotion = true
	if IconSpins(sp, rm) {
		t.Fatal("reduced motion must not spin")
	}
	if IconPhaseAfter(phase, 0.45) == phase {
		t.Fatal("phase computation must advance independent of motion gate")
	}
	// ICO-07 rotate 180 participates.
	rp := DefaultIconProps("check")
	rp.Rotate = 180
	ri := BuildIcon(ctx, rp)
	if ri.Rotate != 180 {
		t.Fatalf("rotate angle=%v want 180", ri.Rotate)
	}
	// ICO-09 decorative defaults: no tab, hit defer, no role.
	d := NewIcon("check")
	if d.TabStop {
		t.Fatalf("pure icon must not take tab")
	}
	if !d.HitDefer {
		t.Fatalf("decorative icon must hit-defer")
	}
	if IconRole(DefaultIconProps("check")) != "" {
		t.Fatalf("decorative icon role must be empty")
	}
	// ICO-18 labeled icon exposes img role.
	lp := DefaultIconProps("home")
	lp.AriaLabel = "home icon"
	li := BuildIcon(ctx, lp)
	if IconRole(lp) != "img" {
		t.Fatalf("labeled icon must be img")
	}
	if li.HitDefer {
		t.Fatalf("labeled icon must not defer hit (§6.6 labeled = meaningful)")
	}
	// Idle tick: no spin means no phase demand (hosts drop the ticker).
	idle := NewIcon("check")
	if idle.Spin {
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
	if st.phase == 0 {
		t.Fatalf("spin phase = %v", st.phase)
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
	if !IconSpins(props, scope.MotionConfig{Enabled: true}) {
		t.Fatal("spinning icon must demand frames")
	}
	phase := IconPhaseAfter(0, 0.25)
	if phase < 0.2499 || phase > 0.2501 {
		t.Fatalf("spin phase after 0.25s = %v, want 0.25 (1s/rev)", phase)
	}
	phase = IconPhaseAfter(phase, 0.75)
	if phase > 1e-6 {
		t.Fatalf("spin phase after 1.0s total = %v, want full revolution wrapped to 0", phase)
	}
}

// ICO-02 (PRD §6.9): a known registered name reports Known, lays out the
// default square, and resolves a painter.
func TestIcon_PRD_ICO02_KnownName(t *testing.T) {
	resetIconSources()
	in := NewIcon("home")
	if !in.Known {
		t.Fatal("home must be known in the official registry")
	}
	if in.Size != DefaultIconSize {
		t.Fatalf("size = %v, want %v", in.Size, DefaultIconSize)
	}
	if IconPainterForSpec(ResolveIconPaintSpec(in)) == nil {
		t.Fatal("known icon must resolve a painter")
	}
}

// ICO-03 (PRD §6.9): an unknown name never panics, reports Known=false,
// and still produces a valid layout.
func TestIcon_PRD_ICO03_UnknownName(t *testing.T) {
	resetIconSources()
	in := NewIcon("no-such-icon-xyz")
	if in.Known {
		t.Fatal("no-such-icon-xyz must not be known")
	}
	if in.Size != DefaultIconSize {
		t.Fatalf("unknown icon still lays out %v", in.Size)
	}
	_ = ResolveIconPaintSpec(in) // must not panic
}
