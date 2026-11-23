package rendering

import "testing"

func fixedBox(w, h float64) *RenderColorBox {
	return NewRenderColorBox(w, h, 1, 1, 1, 1)
}

func wantSize(t *testing.T, got, want Size) {
	t.Helper()
	if got != want {
		t.Fatalf("size = %+v, want %+v", got, want)
	}
}

func wantOffset(t *testing.T, ro RenderObject, x, y float64) {
	t.Helper()
	if off := ro.Offset(); off.X != x || off.Y != y {
		t.Fatalf("offset = %+v, want (%v,%v)", off, x, y)
	}
}

func TestRenderFlexRowLayout(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	got := f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	wantSize(t, got, Size{Width: 300, Height: 30})
	wantOffset(t, a, 0, 0)
	wantOffset(t, b, 48, 0)
}

func TestRenderFlexColumnLayout(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(false, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	got := f.Layout(Constraints{MaxWidth: 200, MaxHeight: 300})
	wantSize(t, got, Size{Width: 60, Height: 300})
	wantOffset(t, a, 0, 0)
	wantOffset(t, b, 0, 28)
}

func TestRenderFlexRTL(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 8, FlexAlignStart, true, []FlexItem{{Child: a}, {Child: b}})
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	wantOffset(t, b, 0, 0)
	wantOffset(t, a, 68, 0)
}

func TestRenderFlexMainMin(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(false, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.MainMin = true
	got := f.Layout(Constraints{MaxWidth: 200, MaxHeight: 300})
	wantSize(t, got, Size{Width: 60, Height: 58})
}

func TestRenderFlexUnbounded(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	got := f.Layout(Constraints{MaxWidth: Unbounded, MaxHeight: Unbounded})
	wantSize(t, got, Size{Width: 108, Height: 30})
}

func TestRenderFlexExactConstraints(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	got := f.Layout(Constraints{MinWidth: 120, MaxWidth: 120, MinHeight: 50, MaxHeight: 50})
	wantSize(t, got, Size{Width: 120, Height: 50})
}

func TestRenderFlexHitTest(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 8, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	if hit := f.HitTest(Point{X: 5, Y: 5}); hit != a {
		t.Fatalf("hit = %T, want first box", hit)
	}
	if hit := f.HitTest(Point{X: 50, Y: 5}); hit != b {
		t.Fatalf("hit = %T, want second box", hit)
	}
	if hit := f.HitTest(Point{X: 250, Y: 5}); hit != f {
		t.Fatalf("hit = %T, want flex container", hit)
	}
}

func TestRenderPaddingLayout(t *testing.T) {
	child := fixedBox(40, 20)
	p := NewRenderPadding(Insets{Left: 5, Top: 6, Right: 7, Bottom: 8}, child)
	got := p.Layout(Constraints{MaxWidth: 200, MaxHeight: 100})
	wantSize(t, got, Size{Width: 52, Height: 34})
	wantOffset(t, child, 5, 6)
}

func TestRenderStackLayout(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(30, 10)
	s := NewRenderStack([]StackItem{
		{Child: a},
		{Child: b, Positioned: true, X: 10, Y: 15, Width: 30, Height: 10},
	})
	got := s.Layout(Constraints{MaxWidth: 200, MaxHeight: 100})
	wantSize(t, got, Size{Width: 40, Height: 20})
	wantOffset(t, a, 0, 0)
	wantOffset(t, b, 10, 15)
}

func TestRenderFlexJustifyCenter(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Justify = FlexJustifyCenter
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	// used=100, free=200, offset=100.
	wantOffset(t, a, 100, 0)
	wantOffset(t, b, 140, 0)
}

func TestRenderFlexJustifyEnd(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Justify = FlexJustifyEnd
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	wantOffset(t, a, 200, 0)
	wantOffset(t, b, 240, 0)
}

func TestRenderFlexJustifySpaceBetween(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Justify = FlexJustifySpaceBetween
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	// free=200, gap=200/(2-1)=200.
	wantOffset(t, a, 0, 0)
	wantOffset(t, b, 240, 0)
}

func TestRenderFlexJustifySpaceAround(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Justify = FlexJustifySpaceAround
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	// free=200, unit=200/2=100, offset=50, between extra=100.
	wantOffset(t, a, 50, 0)
	wantOffset(t, b, 190, 0)
}

func TestRenderFlexJustifySpaceEvenly(t *testing.T) {
	a, b := fixedBox(40, 20), fixedBox(60, 30)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}})
	f.Justify = FlexJustifySpaceEvenly
	f.Layout(Constraints{MaxWidth: 300, MaxHeight: 100})
	// free=200, unit=200/(2+1)=66.67, offset=66.67.
	wantOffset(t, a, 200.0/3.0, 0)
	wantOffset(t, b, 200.0/3.0+40+200.0/3.0, 0)
}

func TestRenderFlexWrap(t *testing.T) {
	a, b, c := fixedBox(40, 20), fixedBox(40, 20), fixedBox(40, 20)
	f := NewRenderFlex(true, 0, FlexAlignStart, false, []FlexItem{{Child: a}, {Child: b}, {Child: c}})
	f.Wrap = true
	got := f.Layout(Constraints{MaxWidth: 100, MaxHeight: 200})
	// 3×40=120 > 100 → two runs (2 + 1); height=40.
	wantSize(t, got, Size{Width: 100, Height: 40})
	wantOffset(t, a, 0, 0)
	wantOffset(t, b, 40, 0)
	wantOffset(t, c, 0, 20)
}
