package application

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
)

// testRoot is a minimal RenderObject for SetRoot (RenderBox is the concrete
// box implementation in ui/rendering).
func testRoot() rendering.RenderObject {
	return rendering.NewRenderBox()
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	return New(Config{
		Name: "testapp",
		// Never create real native windows in unit tests.
		NewHost: func(opts WindowOptions) (platform.Host, error) {
			return platform.NewStubHost(opts.Width, opts.Height), nil
		},
	})
}

func TestNewDefaults(t *testing.T) {
	app := New(Config{Name: "x"})
	if app.WindowCount() != 0 {
		t.Fatal("new app should have no windows")
	}
	if app.Config().Name != "x" {
		t.Fatal("config name lost")
	}
}

func TestNewWindowRegistersAndMain(t *testing.T) {
	app := newTestApp(t)
	w1, err := app.NewWindow(WindowOptions{Title: "A", Width: 100, Height: 200})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	w2, _ := app.NewWindow(WindowOptions{Title: "B"})
	if app.WindowCount() != 2 {
		t.Fatalf("count = %d, want 2", app.WindowCount())
	}
	if !w1.Main() {
		t.Fatal("first window must be main")
	}
	if w2.Main() {
		t.Fatal("second window must not be main")
	}
	// Defaults applied.
	if w2.opts.Width != 640 || w2.opts.Height != 480 {
		t.Fatalf("default size = %dx%d", w2.opts.Width, w2.opts.Height)
	}
	if w2.opts.Title != "B" {
		t.Fatalf("title = %q", w2.opts.Title)
	}
}

func TestNewWindowDefaultTitleFromApp(t *testing.T) {
	app := newTestApp(t)
	w, err := app.NewWindow(WindowOptions{})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if w.opts.Title != "testapp" {
		t.Fatalf("title = %q, want testapp", w.opts.Title)
	}
}

func TestSetRootOnce(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	if err := w.SetRoot(testRoot()); err != nil {
		t.Fatalf("SetRoot: %v", err)
	}
	if err := w.SetRoot(testRoot()); err == nil {
		t.Fatal("second SetRoot should error")
	}
}

func TestSetRootNil(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	if err := w.SetRoot(nil); err == nil {
		t.Fatal("SetRoot(nil) should error")
	}
}

func TestRunNoWindows(t *testing.T) {
	app := newTestApp(t)
	if err := app.Run(); err != nil {
		t.Fatalf("Run with no windows: %v", err)
	}
}

func TestRunRequiresRoot(t *testing.T) {
	app := newTestApp(t)
	_, _ = app.NewWindow(WindowOptions{Title: "A"})
	if err := app.Run(); err == nil {
		t.Fatal("Run without SetRoot should error")
	}
}

func TestWindowCloseIdempotent(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	_ = w.SetRoot(testRoot())
	w.Close()
	w.Close()
	if !w.Closed() {
		t.Fatal("window should be closed")
	}
	// Hosts from StubHost are still usable after wrap-close (no native teardown).
	if app.WindowCount() != 1 {
		t.Fatalf("closed window still registered: %d", app.WindowCount())
	}
}

func TestAppCloseClosesAll(t *testing.T) {
	app := newTestApp(t)
	w1, _ := app.NewWindow(WindowOptions{Title: "A"})
	w2, _ := app.NewWindow(WindowOptions{Title: "B"})
	_ = w1.SetRoot(testRoot())
	_ = w2.SetRoot(testRoot())
	app.Close()
	if !w1.Closed() || !w2.Closed() {
		t.Fatal("app.Close should close all windows")
	}
}

func TestQuitBeforeRun(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	_ = w.SetRoot(testRoot())
	app.Quit()
	app.Quit() // idempotent, no panic
	if !app.quit.Load() {
		t.Fatal("quit flag not set")
	}
}

func TestWindowNilSafety(t *testing.T) {
	var w *Window
	if w.Main() || w.Host() != nil || w.IME() != nil || w.Clipboard() != nil || w.Platform() != nil {
		t.Fatal("nil window should return zero values")
	}
	if !w.Closed() {
		t.Fatal("nil window.Closed should be true")
	}
	w.Close() // no panic
	w.ScheduleFrame()
	if w.Pipeline() != nil {
		t.Fatal("nil window Pipeline should be nil")
	}
	w.SetEventObserver(nil) // no panic
}

func TestSpawnRegistersBeforeRun(t *testing.T) {
	app := newTestApp(t)
	if app.Running() {
		t.Fatal("app should not be running before Run")
	}
	w1, err := app.SpawnWindow(WindowOptions{Title: "A"}, testRoot())
	if err != nil {
		t.Fatalf("SpawnWindow: %v", err)
	}
	w2, err := app.SpawnWindow(WindowOptions{Title: "B"}, testRoot())
	if err != nil {
		t.Fatalf("SpawnWindow: %v", err)
	}
	if app.WindowCount() != 2 {
		t.Fatalf("count = %d, want 2", app.WindowCount())
	}
	if !w1.Main() || w2.Main() {
		t.Fatal("only the first window is main")
	}
	if w1.Pipeline() == nil || w2.Pipeline() == nil {
		t.Fatal("spawned windows should have pipelines after SetRoot")
	}
	if app.Running() {
		t.Fatal("SpawnWindow must not start loops before Run")
	}
}

func TestSpawnNilRoot(t *testing.T) {
	app := newTestApp(t)
	if _, err := app.SpawnWindow(WindowOptions{Title: "A"}, nil); err == nil {
		t.Fatal("SpawnWindow(nil root) should error")
	}
	if app.WindowCount() != 0 {
		t.Fatal("failed spawn must not register a window")
	}
}

func TestSpawnAfterQuit(t *testing.T) {
	app := newTestApp(t)
	if _, err := app.SpawnWindow(WindowOptions{Title: "A"}, testRoot()); err != nil {
		t.Fatalf("SpawnWindow: %v", err)
	}
	app.Quit()
	if _, err := app.SpawnWindow(WindowOptions{Title: "B"}, testRoot()); err == nil {
		t.Fatal("SpawnWindow after Quit should error")
	}
}

func TestSetEventObserver(t *testing.T) {
	app := newTestApp(t)
	w, err := app.NewWindow(WindowOptions{Title: "A"})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := w.SetRoot(testRoot()); err != nil {
		t.Fatalf("SetRoot: %v", err)
	}
	w.SetEventObserver(func(ev platform.Event) {})
	w.SetEventObserver(nil) // clear, no panic
	var nilWin *Window
	nilWin.SetEventObserver(nil) // no panic
}

func TestPipelineNilBeforeRoot(t *testing.T) {
	app := newTestApp(t)
	w, err := app.NewWindow(WindowOptions{Title: "A"})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if w.Pipeline() != nil {
		t.Fatal("Pipeline should be nil before SetRoot")
	}
}

// TestRunClosesExitedWindows: every window whose loop exits must be
// destroyed right away — a closed secondary window must not stay mapped
// while the main window keeps running. StubHost loops end via Quit;
// GPU absence surfaces as loop error, which must not skip the close.
func TestRunClosesExitedWindows(t *testing.T) {
	app := newTestApp(t)
	w1, _ := app.NewWindow(WindowOptions{Title: "A"})
	w2, _ := app.NewWindow(WindowOptions{Title: "B"})
	_ = w1.SetRoot(testRoot())
	_ = w2.SetRoot(testRoot())
	// Quit from another goroutine once both loops are up.
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if app.Running() {
				time.Sleep(200 * time.Millisecond)
				app.Quit()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Run did not return after Quit")
	}
	if !w1.Closed() || !w2.Closed() {
		t.Fatalf("exited loops must destroy windows: w1=%v w2=%v", w1.Closed(), w2.Closed())
	}
	// Closed windows stay registered (never resurrected, never double freed).
	if app.WindowCount() != 2 {
		t.Fatalf("count = %d, want 2", app.WindowCount())
	}
	app.Close() // idempotent after per-loop closes
}

// TestWindowCloseReleasesContents: Close keeps the registration (never
// resurrected, never double freed) but releases the heavy contents
// (pipeline, scene root, input router, observer) so closed windows retain
// only their shell. Registration count is unchanged by this.
func TestWindowCloseReleasesContents(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	_ = w.SetRoot(testRoot())
	if w.Pipeline() == nil {
		t.Fatal("Pipeline should exist after SetRoot")
	}
	w.Close()
	if !w.Closed() {
		t.Fatal("window should be closed")
	}
	if w.Pipeline() != nil {
		t.Fatal("Pipeline should be released after Close")
	}
	if app.WindowCount() != 1 {
		t.Fatalf("count = %d, want 1 (registration retained)", app.WindowCount())
	}
	w.Close() // idempotent, no panic
}

func TestWindowOptionsPassThrough(t *testing.T) {
	var got WindowOptions
	app := New(Config{Name: "x", NewHost: func(opts WindowOptions) (platform.Host, error) {
		got = opts
		return platform.NewStubHost(opts.Width, opts.Height), nil
	}})
	visible := false
	w, err := app.NewWindow(WindowOptions{
		Width: 10, Height: 20, Title: "T",
		Position: &Point{X: 3, Y: 4},
		MinWidth: 1, MinHeight: 2, MaxWidth: 300, MaxHeight: 400,
		Visible: &visible, Fullscreen: true, Maximized: true,
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if got.Position == nil || got.Position.X != 3 || got.Position.Y != 4 {
		t.Fatalf("position not passed: %+v", got.Position)
	}
	if got.MinWidth != 1 || got.MinHeight != 2 || got.MaxWidth != 300 || got.MaxHeight != 400 {
		t.Fatalf("min/max not passed: %+v", got)
	}
	if got.Visible == nil || *got.Visible {
		t.Fatalf("visible not passed: %+v", got.Visible)
	}
	if !got.Fullscreen || !got.Maximized {
		t.Fatalf("fullscreen/maximized not passed: %+v", got)
	}
	opts := w.Options()
	if opts.Position == nil || opts.Position.X != 3 || opts.Position.Y != 4 {
		t.Fatalf("window options position = %+v", opts.Position)
	}
	if opts.Visible == nil || *opts.Visible {
		t.Fatalf("window options visible = %+v", opts.Visible)
	}
}

func TestAlwaysOnTopUnsupportedReports(t *testing.T) {
	var reported error
	app := New(Config{Name: "x", OnError: func(err error) { reported = err }, NewHost: func(opts WindowOptions) (platform.Host, error) {
		return platform.NewStubHost(opts.Width, opts.Height), nil
	}})
	if _, err := app.NewWindow(WindowOptions{AlwaysOnTop: true}); err != nil {
		t.Fatalf("window should stay open: %v", err)
	}
	if !errors.Is(reported, platform.ErrUnsupported) {
		t.Fatalf("reported = %v, want ErrUnsupported", reported)
	}
}

func TestWindowControlsNilSafe(t *testing.T) {
	app := newTestApp(t)
	w, err := app.NewWindow(WindowOptions{Title: "A"})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	w.SetTitle("renamed")
	if w.Title() != "renamed" {
		t.Fatalf("title = %q", w.Title())
	}
	w.SetSize(10, 10) // no controller: memory unchanged
	if width, height := w.Size(); width != 640 || height != 480 {
		t.Fatalf("size = %dx%d", width, height)
	}
	if _, _, ok := w.Position(); ok {
		t.Fatal("position should be unavailable")
	}
	if err := w.SetPosition(1, 2); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("SetPosition = %v", err)
	}
	if err := w.SetDecorations(false); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("SetDecorations = %v", err)
	}
	if err := w.Show(); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("Show = %v", err)
	}
	if err := w.Hide(); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("Hide = %v", err)
	}
	if err := w.Focus(); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("Focus = %v", err)
	}
	if err := w.SetAlwaysOnTop(true); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("SetAlwaysOnTop = %v", err)
	}
	if err := w.RequestMove(); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("RequestMove = %v", err)
	}
	if err := w.RequestResize(platform.WindowEdge(0)); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("RequestResize = %v", err)
	}
	w.SetMinSize(10, 10)
	w.SetMaxSize(100, 100)
	w.SetResizable(true)
	w.Minimize()
	w.Maximize()
	w.Unmaximize()
	w.SetFullscreen(true)
	w.SetCursor(platform.CursorDefault)
	if w.IsFullscreen() {
		t.Fatal("fullscreen memory should stay false")
	}
	if !w.IsVisible() {
		t.Fatal("visible default should be true")
	}
}

func TestCloseRequestedGate(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	if !w.allowClose() {
		t.Fatal("nil gate should allow close")
	}
	w.OnCloseRequested(func() bool { return false })
	if w.allowClose() {
		t.Fatal("false gate must keep the window open")
	}
	w.OnCloseRequested(func() bool { return true })
	if !w.allowClose() {
		t.Fatal("true gate must allow close")
	}
	w.OnCloseRequested(nil)
	if !w.allowClose() {
		t.Fatal("cleared gate should allow close")
	}
}

func TestDispatchTypedCallbacks(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	var resized [2]float64
	var scaled float64
	var key input.KeyEvent
	var pointer input.PointerEvent
	raw := 0
	w.OnResize(func(width, height float64) { resized = [2]float64{width, height} })
	w.OnScale(func(scale float64) { scaled = scale })
	w.OnKey(func(ev input.KeyEvent) { key = ev })
	w.OnPointer(func(ev input.PointerEvent) { pointer = ev })
	w.OnEvent(func(ev platform.Event) { raw++ })

	w.dispatchPlatformEvent(platform.Event{Type: platform.EventResize, Width: 800, Height: 600})
	if resized != [2]float64{800, 600} {
		t.Fatalf("resize = %v", resized)
	}
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventScale, Scale: 2.5})
	if scaled != 2.5 {
		t.Fatalf("scale = %v", scaled)
	}
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventKey, KeyCode: 65, Rune: 'a', Pressed: true})
	if !key.Pressed || key.Rune != 'a' {
		t.Fatalf("key = %+v", key)
	}
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventPointer, Pointer: platform.PointerDown, X: 12, Y: 34, Button: 1})
	if pointer.X != 12 || pointer.Y != 34 || pointer.Button != 1 {
		t.Fatalf("pointer = %+v", pointer)
	}
	if raw != 4 {
		t.Fatalf("raw observer count = %d, want 4", raw)
	}
}

func TestDispatchCloseRequestedDoesNotQuit(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventCloseRequested})
	if app.quit.Load() {
		t.Fatal("close-requested must not quit before the gate decides")
	}
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventClose})
	if !app.quit.Load() {
		t.Fatal("destroyed main window must quit the app")
	}
}

func TestPostDrainsOnDispatch(t *testing.T) {
	app := newTestApp(t)
	w, _ := app.NewWindow(WindowOptions{Title: "A"})
	ran := false
	w.Post(func() { ran = true })
	w.dispatchPlatformEvent(platform.Event{Type: platform.EventWake})
	if !ran {
		t.Fatal("posted function did not run")
	}
	app.Post(func() {})
	app.Post(nil) // nil-safe
}

func TestOptionsCopy(t *testing.T) {
	app := newTestApp(t)
	pos := &Point{X: 1, Y: 2}
	visible := false
	w, _ := app.NewWindow(WindowOptions{Position: pos, Visible: &visible})
	opts := w.Options()
	opts.Position.X = 99
	opts.Visible = new(bool)
	got := w.Options()
	if got.Position == nil || got.Position.X != 1 || got.Position.Y != 2 {
		t.Fatalf("position was not copied: %+v", got.Position)
	}
	if got.Visible == nil || *got.Visible {
		t.Fatalf("visible was not copied: %+v", got.Visible)
	}
}

func TestLifecycleCallbacks(t *testing.T) {
	var ready, exited int32
	host := platform.NewStubHost(64, 64)
	host.SetNativeSurface(platform.NativeSurface{})
	app := New(Config{
		Name: "x",
		NewHost: func(opts WindowOptions) (platform.Host, error) {
			return host, nil
		},
		OnReady: func(*App) { atomic.AddInt32(&ready, 1) },
		OnExit:  func(*App) { atomic.AddInt32(&exited, 1) },
		RunFor:  50 * time.Millisecond,
	})
	w, err := app.NewWindow(WindowOptions{Title: "A"})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := w.SetRoot(testRoot()); err != nil {
		t.Fatalf("SetRoot: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
	}
	if atomic.LoadInt32(&ready) != 1 {
		t.Fatalf("OnReady calls = %d", ready)
	}
	if atomic.LoadInt32(&exited) != 1 {
		t.Fatalf("OnExit calls = %d", exited)
	}
	if !w.Closed() {
		t.Fatal("window should be closed after Run")
	}
}
