// Command kit_f0_scope is the F0-1 real-window: theme plus scope.
//
// RUN_SECONDS=5 go run ./examples/kit/f0-scope
//
// Window: 1200x800 baseline, user-resizable. The run performs one
// scripted resize excursion and restores the baseline, so layout
// follows real EventResize traffic.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scheduler"
	"github.com/energye/gpui/ui/theme"

	_ "github.com/energye/gpui/render/gpu"
)

const winW, winH = 1200, 800

var (
	clearBG = [3]float64{0.08, 0.09, 0.11}
	panelBG = [3]float64{0.10, 0.11, 0.13}
	noteBG  = [3]float64{0.10, 0.11, 0.13}
)

// themeColumn builds one vertical theme column: title, resolved swatch,
// disabled swatch, and a text-density caption. Colors come from the
// Ctx passed in, never from literals in this file.
func themeColumn(ctx kit.ScopeCtx, title string, bg theme.Color) *rendering.AbsoluteBox {
	col := rendering.NewAbsoluteBox(288, 560)
	col.Background = &rendering.Color{R: panelBG[0], G: panelBG[1], B: panelBG[2], A: 1}
	col.SetDebugName("f0-scope-" + title)
	col.Place(wrkit.Label(title, 12, 0.75, 0.85, 0.95), 12, 8)

	sw := rendering.NewRenderColorBox(264, 150, bg.R, bg.G, bg.B, 1)
	sw.SetRepaintBoundary(true)
	sw.SetDebugName("f0-scope-swatch-" + title)
	col.Place(sw, 12, 34)

	// Disabled row: white base plus the container-disabled token as a
	// translucent overlay, so the GPU blends it for real.
	white := rendering.NewRenderColorBox(264, 90, 1, 1, 1, 1)
	white.SetRepaintBoundary(true)
	white.SetDebugName("f0-scope-disabled-base-" + title)
	col.Place(white, 12, 196)
	d := ctx.Theme.ColorBgContainerDisabled
	dim := rendering.NewRenderColorBox(264, 90, d.R, d.G, d.B, d.A)
	dim.SetRepaintBoundary(true)
	dim.SetDebugName("f0-scope-disabled-" + title)
	col.Place(dim, 12, 196)

	capNote := rendering.NewAbsoluteBox(264, 250)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.Place(wrkit.Label(title+" theme resolves", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("props > ctx theme > seed", 10, 0.55, 0.65, 0.78), 8, 30)
	capNote.Place(wrkit.Label("size "+string(ctx.Size)+" dir "+string(ctx.Dir), 10, 0.55, 0.65, 0.78), 8, 52)
	col.Place(capNote, 12, 298)
	return col
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runF0ScopeSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-scope")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_scope — theme plus scope", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Three Ctx values, one per column: default, reskinned, compact.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	compactCtx := baseCtx.WithSize(kit.ScopeSizeSmall)

	shell := wrkit.NewShell(winW, winH, "F0-1 theme plus scope — one switch, whole tree", []string{
		"left: default seed theme",
		"mid: reskinned primary",
		"right: compact size tier",
		"disable-all: whole tree dims",
		"resize once, restore baseline",
	})

	colA := themeColumn(baseCtx, "default", baseCtx.Theme.ColorPrimaryBg)
	colB := themeColumn(skinCtx, "reskin", skinCtx.Theme.ColorPrimaryBg)
	colC := themeColumn(compactCtx, "compact", compactCtx.Theme.ColorBgContainer)
	shell.Body.Place(colA, 8, 8)
	shell.Body.Place(colB, 304, 8)
	shell.Body.Place(colC, 600, 8)

	resizeEvents := 0
	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_scope: close (%s)\n", win.Backend())
			case platform.EventResize:
				if ev.Width > 0 && ev.Height > 0 {
					resizeEvents++
					shell.Resize(float64(ev.Width), float64(ev.Height))
				}
			}
		},
	})
	app.SetPresentPolicy(scheduler.PresentPolicyFullPaint)

	var elapsed float64
	resizeDone, resizeBack := false, false
	app.Scheduler().Tickers().Add(&ticker{on: func(dt float64) {
		elapsed += dt
		// Scripted resize excursion: leave baseline, then restore it.
		if ctl != nil && !resizeDone && elapsed >= 2.0 {
			resizeDone = true
			ctl.SetSize(1400, 900)
		}
		if ctl != nil && resizeDone && !resizeBack && elapsed >= 3.0 {
			resizeBack = true
			ctl.SetSize(winW, winH)
		}
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip > 0 && snapH.PaintCount > 0
		shell.UpdateHUD("F0-scope", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("resize=%d t=%.1f", resizeEvents, elapsed))
	}})
	app.Scheduler().SetMode(scheduler.ModePersistent)

	if err := app.Open(); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: open:", err)
		os.Exit(1)
	}
	t0 := time.Now()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: run:", err)
		os.Exit(1)
	}
	proc.Stop()
	app.Close()
	win.Close()
	proc.NoteAfterClose()
	proc.Apply(app.Metrics())

	elapsedSec := time.Since(t0).Seconds()
	fmt.Fprintf(os.Stderr, "kit_f0_scope: done presents=%d elapsed=%.1fs\n", app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
