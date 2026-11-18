package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

type boxWidget struct{ w, h float64 }

func (b boxWidget) Render(ctx BuildContext) rendering.RenderObject {
	return rendering.NewRenderColorBox(b.w, b.h, 1, 1, 1, 1)
}

func layoutTree(t *testing.T, root Widget, c rendering.Constraints) rendering.RenderObject {
	t.Helper()
	tree := newElementTree(scope.DefaultCtx(), root)
	ro := tree.RenderObject()
	if ro == nil {
		t.Fatal("tree produced no render object")
	}
	ro.Layout(c)
	return ro
}

func TestWidgetColumnLayout(t *testing.T) {
	ro := layoutTree(t, Column(boxWidget{10, 20}, boxWidget{30, 40}),
		rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	flex, ok := ro.(*rendering.RenderFlex)
	if !ok {
		t.Fatalf("root = %T, want *rendering.RenderFlex", ro)
	}
	if got, want := flex.Size(), (rendering.Size{Width: 30, Height: 200}); got != want {
		t.Fatalf("size = %+v, want %+v", got, want)
	}
	kids := flex.Children()
	if len(kids) != 2 {
		t.Fatalf("children = %d", len(kids))
	}
	if off := kids[0].Offset(); off.X != 0 || off.Y != 0 {
		t.Fatalf("child0 offset = %+v", off)
	}
	if off := kids[1].Offset(); off.X != 0 || off.Y != 20 {
		t.Fatalf("child1 offset = %+v", off)
	}
}

type counterWidget struct {
	onState func(*counterState)
}

func (w counterWidget) CreateState() State {
	s := &counterState{}
	if w.onState != nil {
		w.onState(s)
	}
	return s
}

type counterState struct {
	StateBase
	n      int
	builds int
}

func (s *counterState) Build(ctx BuildContext) Widget {
	s.builds++
	return boxWidget{float64(s.n) + 1, 1}
}

type observerWidget struct{ builds *int }

func (w observerWidget) Build(ctx BuildContext) Widget {
	*w.builds++
	return boxWidget{4, 4}
}

func TestWidgetStateSetStateOnlyRebuildsSubtree(t *testing.T) {
	var state *counterState
	observerBuilds := 0
	tree := newElementTree(scope.DefaultCtx(), Column(
		counterWidget{onState: func(s *counterState) { state = s }},
		observerWidget{builds: &observerBuilds},
	))
	tree.Flush()
	if state == nil {
		t.Fatal("state was not created")
	}
	if state.builds != 1 || observerBuilds != 1 {
		t.Fatalf("initial builds state=%d observer=%d", state.builds, observerBuilds)
	}
	state.SetState(func() { state.n = 7 })
	tree.Flush()
	if state.builds != 2 {
		t.Fatalf("state builds = %d, want 2", state.builds)
	}
	if observerBuilds != 1 {
		t.Fatalf("sibling rebuilt: %d", observerBuilds)
	}
	if !state.Mounted() {
		t.Fatal("state should stay mounted")
	}
	ro := tree.RenderObject()
	flex, ok := ro.(*rendering.RenderFlex)
	if !ok {
		t.Fatalf("root = %T", ro)
	}
	flex.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	first := flex.Children()[0]
	if first.Size().Width != 8 {
		t.Fatalf("first child width = %v, want 8", first.Size().Width)
	}
}

type keyedCounterWidget struct {
	key     Key
	onState func(*counterState)
}

func (w keyedCounterWidget) WidgetKey() Key { return w.key }

func (w keyedCounterWidget) CreateState() State {
	s := &counterState{}
	if w.onState != nil {
		w.onState(s)
	}
	return s
}

func TestWidgetKeyedStateMoves(t *testing.T) {
	var a, b *counterState
	mk := func(key Key, slot **counterState) keyedCounterWidget {
		return keyedCounterWidget{key: key, onState: func(s *counterState) { *slot = s }}
	}
	tree := newElementTree(scope.DefaultCtx(), Column(
		mk("a", &a), mk("b", &b),
	))
	tree.Flush()
	a.SetState(func() { a.n = 1 })
	b.SetState(func() { b.n = 2 })
	tree.Flush()

	tree.SetRoot(Column(mk("b", &b), mk("a", &a)))
	tree.Flush()
	flex := tree.RenderObject().(*rendering.RenderFlex)
	flex.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	kids := flex.Children()
	if kids[0].Size().Width != 3 || kids[1].Size().Width != 2 {
		t.Fatalf("sizes = %v/%v, want 3/2 (B/A)", kids[0].Size().Width, kids[1].Size().Width)
	}
	if b.builds < 2 || a.builds < 2 {
		t.Fatalf("states were recreated: a=%d b=%d", a.builds, b.builds)
	}
}

type lifecycleState struct {
	StateBase
	init, dispose int
}

func (s *lifecycleState) InitState()                    { s.init++ }
func (s *lifecycleState) Dispose()                      { s.dispose++ }
func (s *lifecycleState) Build(ctx BuildContext) Widget { return boxWidget{2, 2} }

type lifecycleWidget struct{ state **lifecycleState }

func (w lifecycleWidget) CreateState() State {
	s := &lifecycleState{}
	if w.state != nil {
		*w.state = s
	}
	return s
}

func TestWidgetLifecycle(t *testing.T) {
	var state *lifecycleState
	tree := newElementTree(scope.DefaultCtx(), Column(lifecycleWidget{state: &state}))
	tree.Flush()
	if state == nil || state.init != 1 || !state.Mounted() {
		t.Fatalf("state init=%v mounted=%v", state, state.Mounted())
	}
	tree.SetRoot(Column())
	tree.Flush()
	if state.dispose != 1 {
		t.Fatalf("dispose = %d", state.dispose)
	}
	if state.Mounted() {
		t.Fatal("state should be unmounted")
	}
}

type themeProbe struct{ got *float64 }

func (w themeProbe) Build(ctx BuildContext) Widget {
	*w.got = ctx.Theme().FontSize
	return boxWidget{3, 3}
}

func TestWidgetContextTheme(t *testing.T) {
	var got float64
	tree := newElementTree(scope.DefaultCtx(), themeProbe{got: &got})
	tree.Flush()
	if got != 14 {
		t.Fatalf("font size = %v, want 14", got)
	}
	next := scope.DefaultCtx()
	next.Theme.FontSize = 20
	tree.SetCtx(next)
	tree.Flush()
	if got != 20 {
		t.Fatalf("font size after SetCtx = %v, want 20", got)
	}
}

func TestWidgetNestedContainerRefresh(t *testing.T) {
	var state *counterState
	tree := newElementTree(scope.DefaultCtx(), Padding(EdgeInsetsAll(2), Column(
		counterWidget{onState: func(s *counterState) { state = s }},
	)))
	tree.Flush()
	if state == nil {
		t.Fatal("state was not created")
	}
	state.SetState(func() { state.n = 4 })
	tree.Flush()
	ro := tree.RenderObject()
	p, ok := ro.(*rendering.RenderPadding)
	if !ok {
		t.Fatalf("root = %T, want *rendering.RenderPadding", ro)
	}
	p.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 100})
	col := p.Children()[0]
	if got := col.Children()[0].Size().Width; got != 5 {
		t.Fatalf("nested counter width = %v, want 5", got)
	}
}

func TestWidgetPaddingAndStack(t *testing.T) {
	p := layoutTree(t, Padding(EdgeInsetsAll(5), boxWidget{10, 10}),
		rendering.Constraints{MaxWidth: 100, MaxHeight: 100})
	if got, want := p.Size(), (rendering.Size{Width: 20, Height: 20}); got != want {
		t.Fatalf("padding size = %+v, want %+v", got, want)
	}
	if off := p.Children()[0].Offset(); off.X != 5 || off.Y != 5 {
		t.Fatalf("padding child offset = %+v", off)
	}

	s := layoutTree(t, Stack(
		PositionedSize(10, 20, 30, 40, boxWidget{5, 5}),
		boxWidget{50, 50},
	), rendering.Constraints{MaxWidth: 100, MaxHeight: 100})
	stack, ok := s.(*rendering.RenderStack)
	if !ok {
		t.Fatalf("stack root = %T", s)
	}
	if got, want := stack.Size(), (rendering.Size{Width: 50, Height: 50}); got != want {
		t.Fatalf("stack size = %+v, want %+v", got, want)
	}
	if off := stack.Children()[0].Offset(); off.X != 10 || off.Y != 20 {
		t.Fatalf("positioned offset = %+v", off)
	}
	if got := stack.Children()[0].Size(); got.Width != 30 || got.Height != 40 {
		t.Fatalf("positioned size = %+v, want 30x40", got)
	}
}
