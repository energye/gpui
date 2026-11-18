//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"errors"
	"sync"
	"time"

	"github.com/energye/gpui/ui/application"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/theme"
)

// WindowOptions is the application-layer window configuration.
type WindowOptions = application.WindowOptions

// Point is a logical screen position.
type Point = application.Point

// AppConfig configures a kit application.
type AppConfig struct {
	Name     string
	Theme    theme.Tokens // zero = theme.DefaultTokens()
	Face     Face         // zero = system UI font
	Size     SizeType     // zero = medium
	Dir      Direction    // zero = ltr
	Disabled bool
	Motion   MotionConfig // zero = motion on
	Locale   string       // zero = zh-CN
	Backend  platform.DisplayBackend

	// NewHost injects a Host (tests/embedding). Nil = native window.
	NewHost func(WindowOptions) (platform.Host, error)

	OnReady func(*App)
	OnExit  func(*App)
	OnError func(error)

	// Measurement options (examples/acceptance; product default zero).
	ClearR, ClearG, ClearB, ClearA float64
	WarmUp                         bool
	MaxFrames                      int64
	RunFor                         time.Duration
	SnapshotPath                   string
}

// App is the kit user-facing application shell.
type App struct {
	cfg   AppConfig
	app   *application.App
	scope scope.Ctx
	mu    sync.Mutex
	wins  []*Window
}

// NewApp creates an App. No window exists until NewWindow.
func NewApp(cfg AppConfig) *App {
	if cfg.Theme.FontSize <= 0 {
		cfg.Theme = theme.DefaultTokens()
	}
	if cfg.Size == "" {
		cfg.Size = scope.SizeMedium
	}
	if cfg.Dir == "" {
		cfg.Dir = scope.DirLTR
	}
	if cfg.Motion == (scope.MotionConfig{}) {
		cfg.Motion = scope.DefaultMotionConfig()
	}
	if cfg.Locale == "" {
		cfg.Locale = "zh-CN"
	}
	if cfg.Face == nil {
		cfg.Face = prim.LoadSystemFace(14)
	}

	a := &App{cfg: cfg}
	a.scope = scope.DefaultCtx()
	a.scope.Theme = cfg.Theme
	a.scope.Size = cfg.Size
	a.scope.Disabled = cfg.Disabled
	a.scope.Dir = cfg.Dir
	a.scope.Motion = cfg.Motion
	a.scope.Locale = cfg.Locale

	a.app = application.New(application.Config{
		Name:         cfg.Name,
		Backend:      cfg.Backend,
		NewHost:      cfg.NewHost,
		ClearR:       cfg.ClearR,
		ClearG:       cfg.ClearG,
		ClearB:       cfg.ClearB,
		ClearA:       cfg.ClearA,
		WarmUp:       cfg.WarmUp,
		MaxFrames:    cfg.MaxFrames,
		RunFor:       cfg.RunFor,
		SnapshotPath: cfg.SnapshotPath,
		OnReady: func(*application.App) {
			if cfg.OnReady != nil {
				cfg.OnReady(a)
			}
		},
		OnExit: func(*application.App) {
			if cfg.OnExit != nil {
				cfg.OnExit(a)
			}
		},
		OnError: cfg.OnError,
	})
	return a
}

// NewWindow creates a window with root content and attaches the kit tree.
// The window is registered immediately; Run starts its event loop.
func (a *App) NewWindow(opts WindowOptions, root Widget) (*Window, error) {
	if a == nil || a.app == nil {
		return nil, errors.New("kit: nil app")
	}
	aw, err := a.app.NewWindow(opts)
	if err != nil {
		return nil, err
	}
	w, err := newKitWindow(a, aw, root)
	if err != nil {
		aw.Close()
		return nil, err
	}
	a.mu.Lock()
	a.wins = append(a.wins, w)
	a.mu.Unlock()
	return w, nil
}

// Run starts all window loops and blocks until they exit.
func (a *App) Run() error {
	if a == nil || a.app == nil {
		return errors.New("kit: nil app")
	}
	return a.app.Run()
}

// Quit asks all windows to exit.
func (a *App) Quit() {
	if a != nil && a.app != nil {
		a.app.Quit()
	}
}

// Close tears down every window and the application.
func (a *App) Close() {
	if a == nil {
		return
	}
	a.mu.Lock()
	wins := append([]*Window{}, a.wins...)
	a.mu.Unlock()
	for _, w := range wins {
		w.Close()
	}
	if a.app != nil {
		a.app.Close()
	}
}

// Windows returns a snapshot of registered windows.
func (a *App) Windows() []*Window {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]*Window{}, a.wins...)
}

// Theme returns the current theme.
func (a *App) Theme() theme.Tokens {
	if a == nil {
		return theme.DefaultTokens()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Theme
}

// SetTheme swaps the theme and rebuilds every window.
func (a *App) SetTheme(t theme.Tokens) {
	if a == nil {
		return
	}
	if t.FontSize <= 0 {
		t = theme.DefaultTokens()
	}
	a.mu.Lock()
	a.cfg.Theme = t
	a.scope.Theme = t
	ctx := a.scope
	face := a.cfg.Face
	wins := append([]*Window{}, a.wins...)
	a.mu.Unlock()
	for _, w := range wins {
		w.applyScopePreservingScroll(ctx, face)
	}
}

// SetFace swaps the app font and rebuilds every window.
func (a *App) SetFace(face Face) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.cfg.Face = face
	ctx := a.scope
	wins := append([]*Window{}, a.wins...)
	a.mu.Unlock()
	for _, w := range wins {
		w.applyScopePreservingScroll(ctx, face)
	}
}

func (a *App) setScope(fn func(*scope.Ctx)) {
	if a == nil {
		return
	}
	a.mu.Lock()
	fn(&a.scope)
	a.cfg.Size = a.scope.Size
	a.cfg.Dir = a.scope.Dir
	a.cfg.Disabled = a.scope.Disabled
	a.cfg.Motion = a.scope.Motion
	a.cfg.Locale = a.scope.Locale
	ctx := a.scope
	face := a.cfg.Face
	wins := append([]*Window{}, a.wins...)
	a.mu.Unlock()
	for _, w := range wins {
		w.applyScopePreservingScroll(ctx, face)
	}
}

// SetSize switches the global size tier.
func (a *App) SetSize(s SizeType) { a.setScope(func(c *scope.Ctx) { c.Size = s }) }

// SetDisabled toggles subtree disable for every window.
func (a *App) SetDisabled(v bool) { a.setScope(func(c *scope.Ctx) { c.Disabled = v }) }

// SetDir switches LTR/RTL.
func (a *App) SetDir(d Direction) { a.setScope(func(c *scope.Ctx) { c.Dir = d }) }

// SetMotion switches motion on/off.
func (a *App) SetMotion(m MotionConfig) { a.setScope(func(c *scope.Ctx) { c.Motion = m }) }

// SetLocale switches locale-sensitive copy.
func (a *App) SetLocale(locale string) { a.setScope(func(c *scope.Ctx) { c.Locale = locale }) }

// Post queues fn on the UI thread of the first open window.
func (a *App) Post(fn func()) {
	if a != nil && a.app != nil {
		a.app.Post(fn)
	}
}

// RunApp is the one-line entry: create app + main window + content + Run.
func RunApp(cfg AppConfig, opts WindowOptions, root Widget) error {
	app := NewApp(cfg)
	if _, err := app.NewWindow(opts, root); err != nil {
		app.Close()
		return err
	}
	defer app.Close()
	return app.Run()
}
