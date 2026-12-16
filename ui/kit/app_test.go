package kit

import (
	"errors"
	"testing"
	"time"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func testAppConfig() AppConfig {
	return AppConfig{
		Name: "kit-test",
		NewHost: func(opts WindowOptions) (platform.Host, error) {
			host := platform.NewStubHost(opts.Width, opts.Height)
			host.SetNativeSurface(platform.NativeSurface{})
			return host, nil
		},
	}
}

func TestAppWindowContentAndState(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	var state *counterState
	win, err := app.NewWindow(WindowOptions{Title: "A", Width: 100, Height: 100}, Column(
		counterWidget{onState: func(s *counterState) { state = s }},
	))
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if win.Content() == nil {
		t.Fatal("content is nil")
	}
	if state == nil {
		t.Fatal("state was not created")
	}
	state.SetState(func() { state.n = 3 })
	ro := win.tree.RenderObject()
	flex, ok := ro.(*rendering.RenderFlex)
	if !ok {
		t.Fatalf("root = %T", ro)
	}
	flex.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 200})
	if got := flex.Children()[0].Size().Width; got != 4 {
		t.Fatalf("counter width = %v, want 4", got)
	}
	if win.content != ro {
		t.Fatal("stable root was not updated")
	}
}

type contextProbe struct {
	win  **Window
	app  **App
	seen bool
}

func (p contextProbe) Build(ctx BuildContext) Widget {
	*p.win = ctx.Window()
	*p.app = ctx.App()
	p.seen = true
	return boxWidget{1, 1}
}

func TestBuildContextWindowApp(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	var gotWin *Window
	var gotApp *App
	win, err := app.NewWindow(WindowOptions{Title: "A"}, contextProbe{win: &gotWin, app: &gotApp})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if gotWin != win || gotApp != app {
		t.Fatalf("context window/app = %p/%p, want %p/%p", gotWin, gotApp, win, app)
	}
}

type themeProbe2 struct{ got *float64 }

func (p themeProbe2) Build(ctx BuildContext) Widget {
	*p.got = ctx.Theme().FontSize
	return boxWidget{1, 1}
}

func TestAppSetThemeRebuilds(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	var got float64
	win, err := app.NewWindow(WindowOptions{Title: "A"}, themeProbe2{got: &got})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if got != 14 {
		t.Fatalf("font size = %v, want 14", got)
	}
	next := theme.DefaultTokens()
	next.FontSize = 20
	app.SetTheme(next)
	if got != 20 {
		t.Fatalf("font size after SetTheme = %v, want 20", got)
	}
	if win.root.Background == nil {
		t.Fatal("root background missing")
	}
}

type scopeProbe struct {
	disabled *bool
	size     *scope.SizeType
}

func (p scopeProbe) Build(ctx BuildContext) Widget {
	*p.disabled = ctx.Disabled()
	*p.size = ctx.Size()
	return boxWidget{1, 1}
}

func TestAppSetDisabledAndSize(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	var disabled bool
	var size scope.SizeType
	if _, err := app.NewWindow(WindowOptions{Title: "A"}, scopeProbe{disabled: &disabled, size: &size}); err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	app.SetDisabled(true)
	app.SetSize(scope.SizeSmall)
	if !disabled || size != scope.SizeSmall {
		t.Fatalf("disabled=%v size=%v", disabled, size)
	}
}

func TestScrollViewWheel(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, ScrollView(ColumnMin(boxWidget{100, 1000})))
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if len(win.scrollables) != 1 {
		t.Fatalf("scrollables = %d, want 1", len(win.scrollables))
	}
	ro := win.tree.RenderObject()
	ro.Layout(rendering.Constraints{MaxWidth: 300, MaxHeight: 300})
	win.dispatchPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 120})
	scrollY := win.scrollables[0].Viewport.ScrollOffset().Y
	if scrollY <= 0 {
		t.Fatalf("scrollY = %v, want > 0", scrollY)
	}
}

func TestWindowFrameStats(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, boxWidget{10, 10})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	before := win.FrameStats()
	win.Invalidate()
	after := win.FrameStats()
	if after.Schedules <= before.Schedules {
		t.Fatalf("schedules = %d -> %d, want increase", before.Schedules, after.Schedules)
	}
	if after.Built != before.Built || after.Completed != before.Completed {
		t.Fatalf("built/completed changed without frames: %+v -> %+v", before, after)
	}
}

func TestResizePreservesScroll(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, ScrollView(ColumnMin(boxWidget{100, 1000})))
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	win.tree.RenderObject().Layout(rendering.Constraints{MaxWidth: 1000, MaxHeight: 700})
	win.dispatchPointer(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 3})
	y0 := win.scrollables[0].Viewport.ScrollOffset().Y
	if y0 <= 0 {
		t.Fatalf("initial scroll = %v", y0)
	}
	win.handleResize(1000, 700)
	if len(win.scrollables) != 1 {
		t.Fatalf("scrollables after resize = %d", len(win.scrollables))
	}
	win.tree.RenderObject().Layout(rendering.Constraints{MaxWidth: 1000, MaxHeight: 700})
	y1 := win.scrollables[0].Viewport.ScrollOffset().Y
	if y1 != y0 {
		t.Fatalf("scroll after resize = %v, want %v", y1, y0)
	}
}

func TestWindowRequestsInitialFrame(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, boxWidget{1, 1})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	p := win.aw.Pipeline()
	if p == nil {
		t.Fatal("pipeline is nil")
	}
	if !p.Scheduler().Pending() {
		t.Fatal("initial frame was not requested")
	}
}

func TestWindowSetContent(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, boxWidget{1, 1})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := win.SetContent(Column(boxWidget{2, 2}, boxWidget{3, 3})); err != nil {
		t.Fatalf("SetContent: %v", err)
	}
	ro := win.tree.RenderObject()
	if _, ok := ro.(*rendering.RenderFlex); !ok {
		t.Fatalf("root = %T, want RenderFlex", ro)
	}
}

func TestWindowControlsNilSafe(t *testing.T) {
	app := NewApp(testAppConfig())
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "A"}, boxWidget{1, 1})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := win.SetPosition(1, 2); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("SetPosition = %v", err)
	}
	if err := win.Show(); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("Show = %v", err)
	}
	if _, _, ok := win.Position(); ok {
		t.Fatal("position should be unavailable")
	}
	win.SetTitle("renamed")
	if win.Title() != "renamed" {
		t.Fatalf("title = %q", win.Title())
	}
}

func TestWidgetAdapters(t *testing.T) {
	tree := newElementTree(scope.DefaultCtx(), GestureDetector(GestureDetectorProps{
		OnTap: func() {},
	}, boxWidget{10, 10}))
	ro := tree.RenderObject()
	region, ok := ro.(*behavior.InteractiveRegion)
	if !ok {
		t.Fatalf("gesture root = %T", ro)
	}
	if region.OnTap == nil {
		t.Fatal("OnTap not wired")
	}
	region.Layout(rendering.Constraints{MaxWidth: 100, MaxHeight: 100})
	if got := region.Size(); got.Width != 10 || got.Height != 10 {
		t.Fatalf("gesture size = %+v", got)
	}

	icon := newElementTree(scope.DefaultCtx(), Icon(DefaultIconProps("home")))
	if icon.RenderObject() == nil {
		t.Fatal("icon render object is nil")
	}
	typo := newElementTree(scope.DefaultCtx(), Typography(TypographyProps{Kind: TypographyText, Value: "hi"}))
	if typo.RenderObject() == nil {
		t.Fatal("typography render object is nil")
	}
	deco := newElementTree(scope.DefaultCtx(), DecoratedBox(PrimDecorSpec{}, boxWidget{5, 5}))
	if deco.RenderObject() == nil {
		t.Fatal("decorated box render object is nil")
	}
	paint := newElementTree(scope.DefaultCtx(), CustomPaint(10, 10, func(*rendering.PaintContext, rendering.Size) {}, false, nil))
	if paint.RenderObject() == nil {
		t.Fatal("custom paint render object is nil")
	}
}

func TestAppLifecycleCallbacks(t *testing.T) {
	ready, exited := 0, 0
	cfg := testAppConfig()
	cfg.RunFor = 50 * time.Millisecond
	cfg.OnReady = func(*App) { ready++ }
	cfg.OnExit = func(*App) { exited++ }
	app := NewApp(cfg)
	if _, err := app.NewWindow(WindowOptions{Title: "A"}, boxWidget{1, 1}); err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
	}
	if ready != 1 || exited != 1 {
		t.Fatalf("ready=%d exited=%d", ready, exited)
	}
	app.Close()
}
