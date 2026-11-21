//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Package application is the L1 application shell for multi-window apps.
//
// It glues the L0 platform window layer (ui/platform.Window) with the
// per-window rendering pipeline (ui/embedder.PipelineApp):
//
//	app := application.New(application.Config{Name: "myapp"})
//	win, _ := app.NewWindow(application.WindowOptions{Title: "A", Width: 1200, Height: 800})
//	win.SetRoot(rootRenderObject) // kit 控件树
//	app.Run() // 每窗独立事件泵，主窗关闭 → 全部退出
//
// Windows can also be opened while Run is in progress:
//
//	win, err := app.SpawnWindow(application.WindowOptions{Title: "B"}, rootB)
//	// Run returns after the last window's loop exits.
//
// Each window owns its platform.Window + PipelineApp and pumps events on its
// own goroutine (X11/Wayland/Win32 open per-window native connections, so
// this is thread-safe by construction). The App coordinates lifecycle: the
// first created window is the main window; its close quits the whole app.
package application

import (
	"errors"
	"fmt"
	"image"
	"sync"
	"sync/atomic"
	"time"

	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
)

// Config configures the App (application-level, shared by all windows).
type Config struct {
	// Name is the application name; used as the default window title.
	Name string
	// Backend selects the display backend for framework-created windows
	// (DisplayAuto = detection).
	Backend platform.DisplayBackend

	// NewHost overrides window host creation (tests / embedding hosts).
	// When nil, platform.Open creates a real native window. This lets tests
	// inject a StubHost and embedding hosts reuse an existing Host.
	NewHost func(opts WindowOptions) (platform.Host, error)

	// Clear color (0–1). Default dark gray-blue.
	ClearR, ClearG, ClearB, ClearA float64
	// WarmUp runs one full paint before the loop (F11).
	WarmUp bool
	// MaxFrames / RunFor stop conditions (per window).
	MaxFrames int64
	RunFor    time.Duration
	// SnapshotPath (optional) saves a GPU readback PNG of each window's
	// final frame before its loop exits. Single-window verification runs
	// use it; multi-window runs share the path (last window wins), so
	// snapshot verification stays single-window.
	SnapshotPath string
	// OnEvent is called for each platform event (all windows) before
	// default handling.
	OnEvent func(ev platform.Event)

	// OnReady runs once before the first window loop starts.
	OnReady func(*App)
	// OnExit runs once after all window loops exit (also when Run returns
	// an error).
	OnExit func(*App)
	// OnError receives the first window-loop error and non-fatal window
	// control failures (e.g. unsupported always-on-top).
	OnError func(error)
}

// Point is a window position in logical screen pixels.
type Point struct{ X, Y int }

// WindowOptions configures one window.
type WindowOptions struct {
	Width, Height int
	Title         string
	// Decorations enables the standard window frame (title bar + borders).
	// false (default) is a frameless plain window; pass true for standard
	// decorations (Wayland CSD / X11 WM frame).
	Decorations bool
	// Resizable controls whether the user can resize the window
	// (min==max size hints when false). Pass true for resizable windows.
	Resizable bool

	// Position is the desired initial top-left (X11 only; Wayland cannot
	// position windows). nil = window manager decides.
	Position *Point
	// MinWidth/MinHeight and MaxWidth/MaxHeight are logical-pixel size
	// constraints (0 = unconstrained).
	MinWidth, MinHeight int
	MaxWidth, MaxHeight int
	// Visible controls initial visibility. nil = visible (default).
	Visible *bool
	// Fullscreen requests a fullscreen window at creation.
	Fullscreen bool
	// Maximized requests a maximized window at creation.
	Maximized bool
	// AlwaysOnTop pins the window after creation. Unsupported platforms
	// report through Config.OnError and keep the window open.
	AlwaysOnTop bool
}

// App is the multi-window application shell.
type App struct {
	cfg Config
	mu  sync.Mutex
	// windows holds every registered window (closed ones stay listed).
	windows []*Window
	// phaseSeq hands out per-window pacing phase slots (see
	// scheduler.SetPhaseSeq): window N staggers its frame boundary within
	// the display period so N windows sharing one display/queue submit
	// spread out instead of colliding on the same grid point. First window
	// gets slot 0 = legacy grid (single-window behavior unchanged).
	phaseSeq atomic.Int64
	quit     atomic.Bool
	// running is true while Run owns the window loops. active counts live
	// loops. notifyCh (capacity 1) wakes the Run waiter on each loop exit.
	// running/active/notifyCh are guarded by mu. firstErr keeps the first
	// window loop error (guarded by errMu).
	running  bool
	active   int
	notifyCh chan struct{}
	errMu    sync.Mutex
	firstErr error
}

// New creates an App. No windows are created until NewWindow.
func New(cfg Config) *App {
	if cfg.ClearA == 0 && cfg.ClearR == 0 && cfg.ClearG == 0 && cfg.ClearB == 0 {
		cfg.ClearR, cfg.ClearG, cfg.ClearB, cfg.ClearA = 0.10, 0.12, 0.16, 1
	}
	return &App{cfg: cfg}
}

// reportError forwards a non-fatal error to Config.OnError (nil-safe).
func (a *App) reportError(err error) {
	if err == nil || a == nil || a.cfg.OnError == nil {
		return
	}
	a.cfg.OnError(err)
}

// Config returns the app configuration (immutable snapshot).
func (a *App) Config() Config {
	if a == nil {
		return Config{}
	}
	return a.cfg
}

// NewWindow creates a platform window (or adopts the injected host) and
// registers it. The first window is the main window: closing it quits the
// whole app. Call SetRoot before Run.
func (a *App) NewWindow(opts WindowOptions) (*Window, error) {
	if a == nil {
		return nil, errors.New("application: nil app")
	}
	if opts.Width < 1 {
		opts.Width = 640
	}
	if opts.Height < 1 {
		opts.Height = 480
	}
	if opts.Title == "" {
		opts.Title = a.cfg.Name
		if opts.Title == "" {
			opts.Title = "gpui"
		}
	}

	var plat *platform.Window
	if a.cfg.NewHost != nil {
		h, err := a.cfg.NewHost(opts)
		if err != nil {
			return nil, fmt.Errorf("application: new host: %w", err)
		}
		plat = platform.WrapHost(h)
	} else {
		var pos *platform.Point
		if opts.Position != nil {
			pos = &platform.Point{X: opts.Position.X, Y: opts.Position.Y}
		}
		p, err := platform.Open(platform.Options{
			Width:       opts.Width,
			Height:      opts.Height,
			Title:       opts.Title,
			Backend:     a.cfg.Backend,
			Decorations: opts.Decorations,
			Resizable:   opts.Resizable,
			MinWidth:    opts.MinWidth,
			MinHeight:   opts.MinHeight,
			MaxWidth:    opts.MaxWidth,
			MaxHeight:   opts.MaxHeight,
			Position:    pos,
			Visible:     opts.Visible,
			Fullscreen:  opts.Fullscreen,
			Maximized:   opts.Maximized,
		})
		if err != nil {
			return nil, fmt.Errorf("application: open window: %w", err)
		}
		plat = p
	}

	if opts.AlwaysOnTop {
		if ctl := plat.Controls(); ctl != nil {
			if err := ctl.SetAlwaysOnTop(true); err != nil {
				a.reportError(fmt.Errorf("application: always-on-top: %w", err))
			}
		} else {
			a.reportError(fmt.Errorf("application: always-on-top: %w", platform.ErrUnsupported))
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	seq := int(a.phaseSeq.Add(1)) - 1
	w := &Window{
		app:      a,
		plat:     plat,
		opts:     opts,
		main:     len(a.windows) == 0,
		phaseSeq: seq,
	}
	a.windows = append(a.windows, w)
	return w, nil
}

// Windows returns a snapshot of the registered windows.
func (a *App) Windows() []*Window {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*Window, len(a.windows))
	copy(out, a.windows)
	return out
}

// WindowCount returns the number of registered windows.
func (a *App) WindowCount() int {
	if a == nil {
		return 0
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.windows)
}

// Run starts every window's event loop and blocks until all windows finish
// (main window close quits the rest, or Quit was called). Windows must have
// SetRoot called first; otherwise Run returns an error without starting.
// Windows spawned while Run is in progress (SpawnWindow) join the same wait:
// Run returns after the last window's loop exits. Concurrent Run calls on
// the same App are rejected.
func (a *App) Run() error {
	if a == nil {
		return errors.New("application: nil app")
	}
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return errors.New("application: Run already in progress")
	}
	if len(a.windows) == 0 {
		a.mu.Unlock()
		return nil
	}
	// Guard: every window needs a root before Run.
	for _, w := range a.windows {
		w.mu.Lock()
		noroot := w.pipe == nil
		title := w.opts.Title
		w.mu.Unlock()
		if noroot {
			a.mu.Unlock()
			return fmt.Errorf("application: window %q has no root (call SetRoot before Run)", title)
		}
	}
	if a.notifyCh == nil {
		a.notifyCh = make(chan struct{}, 1)
	} else {
		// Drop a stale wakeup from a previous Run so the waiter below
		// only sees this generation's completions.
		select {
		case <-a.notifyCh:
		default:
		}
	}
	a.running = true
	a.mu.Unlock()
	defer func() {
		if a.cfg.OnExit != nil {
			a.cfg.OnExit(a)
		}
	}()
	if a.cfg.OnReady != nil {
		a.cfg.OnReady(a)
	}

	// Drive initial plus late-registered windows until none remain alive.
	// Each loop runs on its own goroutine; every exit wakes this waiter,
	// which also picks up windows registered mid-run.
	for {
		for _, w := range a.Windows() {
			a.startWindow(w)
		}
		a.mu.Lock()
		if a.active == 0 {
			a.running = false
			for _, w := range a.windows {
				w.mu.Lock()
				w.started = false
				w.mu.Unlock()
			}
			a.mu.Unlock()
			break
		}
		ch := a.notifyCh
		a.mu.Unlock()
		<-ch
	}
	a.errMu.Lock()
	defer a.errMu.Unlock()
	return a.firstErr
}

// startWindow starts w's loop when the App is running and w is startable
// (has a root, not closed, not already started, app not quitting).
// Reports whether the loop was started.
func (a *App) startWindow(w *Window) bool {
	if a == nil || w == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.running || a.quit.Load() {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.started || w.closed || w.pipe == nil {
		return false
	}
	w.started = true
	a.active++
	go a.runWindow(w)
	return true
}

// runWindow pumps one window's loop, then destroys that window, records
// its error, and wakes Run. The loop exit (close/timeout/error) always
// destroys the native window right away: otherwise a closed secondary
// window would stay mapped on screen while the main window keeps running
// (only App.Close after Run would remove it). Close is idempotent, and
// startWindow refuses closed windows, so this never restarts or double
// frees. It never holds App.mu while the loop runs or the window closes.
func (a *App) runWindow(w *Window) {
	w.mu.Lock()
	pipe := w.pipe
	title := w.opts.Title
	w.mu.Unlock()
	var err error
	if pipe != nil {
		err = pipe.Run()
	} else {
		err = fmt.Errorf("window %q has no root", title)
	}
	// The loop is done: drop this window's own surface/frame resources
	// now (snapshot already saved inside pipe.Run before it returned).
	w.Close()
	// Main-window exit (close, RunFor, error) ends the whole app: secondary
	// windows must not stay mapped after the main window is gone.
	if w.main {
		a.Quit()
	}
	if err != nil {
		var report error
		a.errMu.Lock()
		if a.firstErr == nil {
			a.firstErr = fmt.Errorf("window %q: %w", title, err)
			report = a.firstErr
		}
		a.errMu.Unlock()
		a.reportError(report)
	}
	a.mu.Lock()
	a.active--
	ch := a.notifyCh
	a.mu.Unlock()
	if ch != nil {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// SpawnWindow creates a window, attaches root, and joins it to the App.
// Before Run it only registers (Run starts it with the rest); during Run it
// starts immediately on its own goroutine. Only the first window is main, so
// spawned windows never are: closing one closes just itself.
// Resource exhaustion (more windows than the card holds) surfaces as a clean
// error from window creation or the GPU downgrade chain — never a black
// window. A spawn refused by shutdown still returns the registered window
// with an explaining error.
func (a *App) SpawnWindow(opts WindowOptions, root rendering.RenderObject) (*Window, error) {
	if a == nil {
		return nil, errors.New("application: nil app")
	}
	if root == nil {
		return nil, errors.New("application: nil root")
	}
	if a.quit.Load() {
		return nil, errors.New("application: app quitting")
	}
	w, err := a.NewWindow(opts)
	if err != nil {
		return nil, err
	}
	if err := w.SetRoot(root); err != nil {
		w.Close()
		return nil, err
	}
	if !a.Running() {
		return w, nil
	}
	if !a.startWindow(w) {
		return w, errors.New("application: app stopping, window registered but not started")
	}
	return w, nil
}

// Running reports whether Run currently owns the window loops.
func (a *App) Running() bool {
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.running
}

// Post queues fn to run on the UI thread of the first open window. Safe
// from any goroutine; dropped when no window is open.
func (a *App) Post(fn func()) {
	if a == nil || fn == nil {
		return
	}
	for _, w := range a.Windows() {
		if w != nil && !w.Closed() {
			w.Post(fn)
			return
		}
	}
}

// Quit requests all windows to exit their event loops. Safe to call from any
// goroutine (e.g. an event handler). Idempotent.
func (a *App) Quit() {
	if a == nil {
		return
	}
	a.quit.Store(true)
	for _, w := range a.Windows() {
		if w == nil {
			continue
		}
		w.mu.Lock()
		pipe := w.pipe
		w.mu.Unlock()
		if pipe != nil {
			pipe.Quit()
		}
	}
}

// Close tears down every window (GPU present target first, then native
// window). Safe after Run returns or to abort before Run.
func (a *App) Close() {
	if a == nil {
		return
	}
	for _, w := range a.Windows() {
		w.Close()
	}
}

// Window is one engine window: platform window + per-window rendering
// pipeline. Create via App.NewWindow; set content via SetRoot.
type Window struct {
	app  *App
	plat *platform.Window
	opts WindowOptions
	main bool
	// phaseSeq is the pacing phase slot assigned at spawn (see App.phaseSeq
	// and scheduler.SetPhaseSeq): the pipeline feeds it to its scheduler
	// so windows sharing one display submit spread out.
	phaseSeq int

	mu     sync.Mutex
	pipe   *embedder.PipelineApp
	root   rendering.RenderObject
	input  *embedder.InputRouter
	closed bool
	// started marks a loop started at least once since Run began
	// (guarded by App.mu; touched with Window.mu held).
	started bool
	// onEvent is the per-window raw event observer (guarded by Window.mu).
	onEvent func(ev platform.Event)
	// onCloseRequested decides whether a close request may proceed
	// (nil = allow). Returning false keeps the window open.
	onCloseRequested func() bool
	// Common per-window callbacks (guarded by Window.mu).
	onResize  func(width, height float64)
	onScale   func(scale float64)
	onKey     func(input.KeyEvent)
	onPointer func(input.PointerEvent)
	// posted holds UI-thread functions queued by Post; drained at the top
	// of every event dispatch (guarded by Window.mu).
	posted []func()
	// inputWrapped marks the router observers as installed so SetInput is
	// idempotent for the same router.
	inputWrapped bool
}

// Main reports whether this is the first (main) window.
func (w *Window) Main() bool {
	return w != nil && w.main
}

// Platform returns the underlying L0 platform window.
func (w *Window) Platform() *platform.Window {
	if w == nil {
		return nil
	}
	return w.plat
}

// Host returns the platform Host (event pump / size / scale).
func (w *Window) Host() platform.Host {
	if w == nil || w.plat == nil {
		return nil
	}
	return w.plat.Host()
}

// IME returns the window's input-method capability (nil = unsupported).
func (w *Window) IME() platform.IME {
	if w == nil || w.plat == nil {
		return nil
	}
	return w.plat.IME()
}

// Clipboard returns the window's clipboard capability (nil = unsupported).
func (w *Window) Clipboard() platform.Clipboard {
	if w == nil || w.plat == nil {
		return nil
	}
	return w.plat.Clipboard()
}

// Options returns a copy of the window creation options.
func (w *Window) Options() WindowOptions {
	if w == nil {
		return WindowOptions{}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	opts := w.opts
	if opts.Position != nil {
		p := *opts.Position
		opts.Position = &p
	}
	if opts.Visible != nil {
		v := *opts.Visible
		opts.Visible = &v
	}
	return opts
}

// SetRoot attaches the render-object tree (kit content) to the window and
// builds its rendering pipeline. Call once before Run. The root must not be
// nil.
func (w *Window) SetRoot(root rendering.RenderObject) error {
	if w == nil || w.plat == nil {
		return errors.New("application: nil window")
	}
	if root == nil {
		return errors.New("application: nil root")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pipe != nil {
		return errors.New("application: root already set")
	}
	w.root = root
	cfg := w.app.cfg
	w.pipe = embedder.NewPipelineAppWithPhase(w.plat.Host(), root, w.phaseSeq, embedder.PipelineOptions{
		ClearR:         cfg.ClearR,
		ClearG:         cfg.ClearG,
		ClearB:         cfg.ClearB,
		ClearA:         cfg.ClearA,
		WarmUp:         cfg.WarmUp,
		MaxFrames:      cfg.MaxFrames,
		RunFor:         cfg.RunFor,
		Input:          w.input,
		IME:            w.plat.IME(),
		SnapshotPath:   cfg.SnapshotPath,
		CloseRequested: w.allowClose,
		OnEvent:        w.dispatchPlatformEvent,
	})
	return nil
}

// Root returns the render root attached by SetRoot (nil before SetRoot or
// after Close).
func (w *Window) Root() rendering.RenderObject {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.root
}

// SetInput installs the per-window input router. Call before SetRoot so the
// pipeline is wired with it; the router's hit-test is bound to this window's
// HitTestPointer automatically by NewPipelineApp. OnKey/OnPointer observers
// registered on the window are chained after any existing router callback.
// Snapshot writes the most recent retained composite to path (PNG). Audit
// frame capture (DEV_MODE §1#6); safe to call from non-UI threads — the
// pipeline queues the readback on the raster thread.
func (w *Window) Snapshot(path string) bool {
	if w == nil || w.pipe == nil {
		return false
	}
	return w.pipe.RetainedSnapshot(path)
}

// SnapshotImage returns the most recent retained composite frame IN MEMORY
// (no image file — V1 数字证据通道; audit/诊断一律内存读回数字输出,
// 2026-11-21 用户裁决). Safe to call from non-UI threads.
func (w *Window) SnapshotImage() (image.Image, bool) {
	if w == nil || w.pipe == nil {
		return nil, false
	}
	return w.pipe.RetainedSnapshotImage()
}

// CompositeSurfaceImage returns the window's render-owned composite surface
// (the pixels actually presented) IN MEMORY — present-surface numeric
// evidence channel (V1: no image files). Raster-confined.
func (w *Window) CompositeSurfaceImage() (image.Image, bool) {
	if w == nil || w.pipe == nil {
		return nil, false
	}
	return w.pipe.CompositeSurfaceImage()
}

// SurfaceImage returns the presented back buffer IN MEMORY (post-blit) —
// resize-time rendering quality verification channel (V1: no image files).
func (w *Window) SurfaceImage() (image.Image, bool) {
	if w == nil || w.pipe == nil {
		return nil, false
	}
	return w.pipe.SurfaceImage()
}

func (w *Window) SetInput(r *embedder.InputRouter) {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.input == r && w.inputWrapped {
		w.mu.Unlock()
		return
	}
	if w.pipe != nil {
		w.pipe.SetInputRouter(r)
	}
	w.input = r
	w.mu.Unlock()
	if r == nil {
		return
	}
	prevKey := r.OnKey
	r.OnKey = func(ev input.KeyEvent) {
		if prevKey != nil {
			prevKey(ev)
		}
		w.emitKey(ev)
	}
	prevPointer := r.OnPointer
	r.OnPointer = func(ev input.PointerEvent, target rendering.RenderObject) {
		if prevPointer != nil {
			prevPointer(ev, target)
		}
		w.emitPointer(ev)
	}
	w.mu.Lock()
	w.inputWrapped = true
	w.mu.Unlock()
}

// ScheduleFrame requests a frame on this window.
func (w *Window) ScheduleFrame() {
	if w == nil {
		return
	}
	w.mu.Lock()
	pipe := w.pipe
	w.mu.Unlock()
	if pipe == nil {
		return
	}
	pipe.ScheduleFrame()
}

// Pipeline returns the window's rendering pipeline (nil before SetRoot).
// Callers wire per-window content through it (animation tickers, present
// policy) without the shell guessing content needs.
func (w *Window) Pipeline() *embedder.PipelineApp {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pipe
}

// SetEventObserver installs a per-window event observer: it runs for every
// platform event on this window's loop, after the App-wide Config.OnEvent.
// Nil clears it. The observer runs on the window's event-loop goroutine, so
// it must be quick and goroutine-safe against the content it touches.
func (w *Window) SetEventObserver(fn func(ev platform.Event)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.onEvent = fn
}

// OnEvent installs a raw per-window event observer. It is the same hook as
// SetEventObserver (kept for the Flutter-style Window.OnEvent spelling).
func (w *Window) OnEvent(fn func(ev platform.Event)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onEvent = fn
	w.mu.Unlock()
}

// OnCloseRequested installs the close-request gate. Returning false keeps
// the window open (the platform close request is ignored); nil allows close.
// The callback runs on the window's UI thread.
func (w *Window) OnCloseRequested(fn func() bool) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onCloseRequested = fn
	w.mu.Unlock()
}

// OnResize installs a client-area resize callback (logical pixels).
func (w *Window) OnResize(fn func(width, height float64)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onResize = fn
	w.mu.Unlock()
}

// OnScale installs a device-pixel-ratio change callback.
func (w *Window) OnScale(fn func(scale float64)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onScale = fn
	w.mu.Unlock()
}

// OnKey installs a key observer. With an InputRouter attached the callback
// is chained after the router's own OnKey; without one it receives the raw
// platform key events.
func (w *Window) OnKey(fn func(input.KeyEvent)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onKey = fn
	w.mu.Unlock()
}

// OnPointer installs a pointer observer. With an InputRouter attached the
// callback is chained after the router's own OnPointer.
func (w *Window) OnPointer(fn func(input.PointerEvent)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onPointer = fn
	w.mu.Unlock()
}

// Post queues fn to run on this window's UI thread. Safe from any goroutine;
// it wakes the event loop. The queue is drained at the top of the next event
// dispatch, in FIFO order.
func (w *Window) Post(fn func()) {
	if w == nil || fn == nil {
		return
	}
	w.mu.Lock()
	w.posted = append(w.posted, fn)
	host := w.Host()
	w.mu.Unlock()
	if host != nil {
		host.WakeUp()
	}
}

// Invalidate requests a repaint on the next frame (thread-safe).
func (w *Window) Invalidate() {
	w.ScheduleFrame()
}

// allowClose is the PipelineOptions.CloseRequested gate: exactly one call
// per platform close request, outside the window lock.
func (w *Window) allowClose() bool {
	if w == nil {
		return true
	}
	w.mu.Lock()
	fn := w.onCloseRequested
	w.mu.Unlock()
	if fn == nil {
		return true
	}
	return fn()
}

// dispatchPlatformEvent is the single per-window event entry: drain posted
// work, run the App-wide + window observers, then the typed callbacks.
func (w *Window) dispatchPlatformEvent(ev platform.Event) {
	if w == nil {
		return
	}
	w.drainPosted()
	if w.app != nil && w.app.cfg.OnEvent != nil {
		w.app.cfg.OnEvent(ev)
	}
	w.mu.Lock()
	raw := w.onEvent
	onResize := w.onResize
	onScale := w.onScale
	onKey := w.onKey
	onPointer := w.onPointer
	hasInput := w.input != nil
	w.mu.Unlock()
	if raw != nil {
		raw(ev)
	}
	switch ev.Type {
	case platform.EventResize:
		if onResize != nil && ev.Width > 0 && ev.Height > 0 {
			onResize(float64(ev.Width), float64(ev.Height))
		}
	case platform.EventScale:
		scale := ev.Scale
		if scale <= 0 {
			if h := w.Host(); h != nil {
				scale = h.ScaleFactor()
			}
		}
		if onScale != nil && scale > 0 {
			onScale(scale)
		}
	case platform.EventKey:
		if !hasInput && onKey != nil {
			onKey(input.FromPlatform(ev, input.Modifiers{}).Key)
		}
	case platform.EventPointer:
		if !hasInput && onPointer != nil {
			onPointer(input.FromPlatform(ev, input.Modifiers{}).Pointer)
		}
	case platform.EventClose:
		// Already destroyed; cannot be intercepted. A main-window close ends
		// the app (secondary windows must not stay mapped).
		if w.main && w.app != nil {
			w.app.Quit()
		}
	case platform.EventCloseRequested:
		// Allow/deny is decided by allowClose through PipelineOptions
		// (exactly one call); this observer path must not quit on its own.
	}
}

func (w *Window) emitKey(ev input.KeyEvent) {
	if w == nil {
		return
	}
	w.mu.Lock()
	fn := w.onKey
	w.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
}

func (w *Window) emitPointer(ev input.PointerEvent) {
	if w == nil {
		return
	}
	w.mu.Lock()
	fn := w.onPointer
	w.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
}

func (w *Window) drainPosted() {
	if w == nil {
		return
	}
	w.mu.Lock()
	posted := w.posted
	w.posted = nil
	w.mu.Unlock()
	for _, fn := range posted {
		if fn != nil {
			fn()
		}
	}
}

// controls returns the platform window-control SPI (nil = unsupported).
func (w *Window) controls() platform.WindowController {
	if w == nil || w.plat == nil {
		return nil
	}
	return w.plat.Controls()
}

// ---- common window controls (nil-safe; unsupported = no-op or ErrUnsupported) ----

// SetTitle updates the window title.
func (w *Window) SetTitle(title string) {
	if w == nil {
		return
	}
	if ctl := w.controls(); ctl != nil {
		ctl.SetTitle(title)
		return
	}
	w.mu.Lock()
	w.opts.Title = title
	w.mu.Unlock()
}

// Title returns the current window title.
func (w *Window) Title() string {
	if w == nil {
		return ""
	}
	if ctl := w.controls(); ctl != nil {
		return ctl.Title()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.opts.Title
}

// SetSize requests a client-area size in logical pixels.
func (w *Window) SetSize(width, height int) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetSize(width, height)
	}
}

// Size returns the client-area size in logical pixels.
func (w *Window) Size() (width, height int) {
	if ctl := w.controls(); ctl != nil {
		return ctl.Size()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.opts.Width, w.opts.Height
}

// SetMinSize sets the minimum client-area size (0 = unconstrained).
func (w *Window) SetMinSize(width, height int) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetMinSize(width, height)
	}
}

// SetMaxSize sets the maximum client-area size (0 = unconstrained).
func (w *Window) SetMaxSize(width, height int) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetMaxSize(width, height)
	}
}

// SetResizable toggles user resizing.
func (w *Window) SetResizable(resizable bool) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetResizable(resizable)
	}
}

// IsResizable reports the effective resizable state.
func (w *Window) IsResizable() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsResizable()
	}
	return false
}

// SetDecorations toggles system/title-bar chrome (Wayland may reject it).
func (w *Window) SetDecorations(decorated bool) error {
	if ctl := w.controls(); ctl != nil {
		return ctl.SetDecorations(decorated)
	}
	return platform.ErrUnsupported
}

// IsDecorated reports the effective decoration state.
func (w *Window) IsDecorated() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsDecorated()
	}
	return false
}

// Position returns the client-area top-left in screen coordinates.
func (w *Window) Position() (x, y int, ok bool) {
	if ctl := w.controls(); ctl != nil {
		return ctl.Position()
	}
	return 0, 0, false
}

// SetPosition moves the window (X11; Wayland returns ErrUnsupported).
func (w *Window) SetPosition(x, y int) error {
	if ctl := w.controls(); ctl != nil {
		return ctl.SetPosition(x, y)
	}
	return platform.ErrUnsupported
}

// Minimize iconifies the window.
func (w *Window) Minimize() {
	if ctl := w.controls(); ctl != nil {
		ctl.Minimize()
	}
}

// IsMinimized reports the minimized state.
func (w *Window) IsMinimized() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsMinimized()
	}
	return false
}

// Maximize maximizes the window.
func (w *Window) Maximize() {
	if ctl := w.controls(); ctl != nil {
		ctl.Maximize()
	}
}

// Unmaximize restores a maximized window.
func (w *Window) Unmaximize() {
	if ctl := w.controls(); ctl != nil {
		ctl.Unmaximize()
	}
}

// IsMaximized reports the maximized state.
func (w *Window) IsMaximized() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsMaximized()
	}
	return false
}

// SetFullscreen enters or exits fullscreen.
func (w *Window) SetFullscreen(fullscreen bool) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetFullscreen(fullscreen)
	}
}

// IsFullscreen reports the fullscreen state.
func (w *Window) IsFullscreen() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsFullscreen()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.opts.Fullscreen
}

// Show maps the window.
func (w *Window) Show() error {
	if ctl := w.controls(); ctl != nil {
		return ctl.Show()
	}
	return platform.ErrUnsupported
}

// Hide unmaps the window.
func (w *Window) Hide() error {
	if ctl := w.controls(); ctl != nil {
		return ctl.Hide()
	}
	return platform.ErrUnsupported
}

// IsVisible reports the mapped state.
func (w *Window) IsVisible() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsVisible()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.opts.Visible == nil || *w.opts.Visible
}

// Focus requests keyboard focus.
func (w *Window) Focus() error {
	if ctl := w.controls(); ctl != nil {
		return ctl.Focus()
	}
	return platform.ErrUnsupported
}

// IsFocused reports keyboard focus.
func (w *Window) IsFocused() bool {
	if ctl := w.controls(); ctl != nil {
		return ctl.IsFocused()
	}
	return false
}

// SetAlwaysOnTop pins the window above others.
func (w *Window) SetAlwaysOnTop(on bool) error {
	if ctl := w.controls(); ctl != nil {
		return ctl.SetAlwaysOnTop(on)
	}
	return platform.ErrUnsupported
}

// RequestMove starts an interactive window move (frameless windows).
func (w *Window) RequestMove() error {
	if ctl := w.controls(); ctl != nil {
		return ctl.RequestMove()
	}
	return platform.ErrUnsupported
}

// RequestResize starts an interactive edge resize (frameless windows).
func (w *Window) RequestResize(edge platform.WindowEdge) error {
	if ctl := w.controls(); ctl != nil {
		return ctl.RequestResize(edge)
	}
	return platform.ErrUnsupported
}

// SetCursor changes the pointer cursor for the window.
func (w *Window) SetCursor(cursor platform.Cursor) {
	if ctl := w.controls(); ctl != nil {
		ctl.SetCursor(cursor)
	}
}

// Close tears this window down: rendering pipeline (GPU present target)
// first, then the native platform window. Idempotent. The window stays
// registered (never resurrected, never double freed), but its heavy
// contents (pipeline, scene root, input router, observer) are released so
// closed windows retain only their shell.
func (w *Window) Close() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	pipe := w.pipe
	plat := w.plat
	w.pipe = nil
	w.root = nil
	w.input = nil
	w.onEvent = nil
	w.onCloseRequested = nil
	w.onResize = nil
	w.onScale = nil
	w.onKey = nil
	w.onPointer = nil
	w.posted = nil
	w.mu.Unlock()

	if pipe != nil {
		pipe.Close()
	}
	if plat != nil {
		plat.Close()
	}
}

// Closed reports whether Close has been called.
func (w *Window) Closed() bool {
	if w == nil {
		return true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.closed
}
