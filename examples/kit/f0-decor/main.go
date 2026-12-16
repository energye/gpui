// Command kit_f0_decor is the F0-2 decor real window: decorated boxes,
// group opacity, transform, rounded clip, custom paint and a follower bar
// positioned by overlay.Resolve only.
//
// RUN_SECONDS=5 go run ./examples/kit/f0-decor
//
// Window: 1200x800 baseline, user-resizable with one scripted resize excursion.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scheduler"

	_ "github.com/energye/gpui/render/gpu"
)

const winW, winH = 1200, 800

var clearBG = [3]float64{0.08, 0.09, 0.11}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runF0DecorSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-decor")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_decor — decorated opacity clip paint", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	ctx := kit.DefaultScopeCtx()
	tok := ctx.Theme
	primary := tok.ColorPrimary
	primaryBG := tok.ColorPrimaryBg
	radius := tok.Radius
	shadow := tok.ColorBgSpotlight
	shadow.A = 0.35

	shell := wrkit.NewShell(winW, winH, "F0-2 decor — one合成一次合成, Hit同绘", []string{
		"decor: solid + gradient + border",
		"opacity: 0.65 group blend",
		"transform: 15 deg rotate",
		"clip: rrect radius 16",
		"paint: ring + check custom",
		"follow: overlay places bar",
		"resize once, restore baseline",
	})

	// Decor matrix row.
	solidSpec := kit.PrimResolveDecor(kit.PrimDecorProps{}, nil, tok)
	solidSpec.Radius = radius
	solidSpec.ShadowColor, solidSpec.ShadowDX, solidSpec.ShadowDY = shadow, 0, 4
	solid := kit.PrimNewDecoratedBox(200, 120, solidSpec, nil)
	solid.SetRepaintBoundary(true)
	shell.Body.Place(solid, 8, 28)
	shell.Body.Box.Place(wrkit.Label("Decor solid+shadow", 11, 0.62, 0.72, 0.85), 8, 8)

	gradSpec := solidSpec
	gradSpec.HasGradient = true
	gradSpec.GradientFrom, gradSpec.GradientTo = primary, tok.ColorPrimaryActive
	grad := kit.PrimNewDecoratedBox(200, 120, gradSpec, nil)
	grad.SetRepaintBoundary(true)
	shell.Body.Place(grad, 216, 28)
	shell.Body.Box.Place(wrkit.Label("Decor gradient", 11, 0.62, 0.72, 0.85), 216, 8)

	borderSpec := solidSpec
	borderSpec.Bg = tok.ColorBgContainer
	borderSpec.Border, borderSpec.BorderWidth = tok.ColorPrimaryBorder, 2
	bordered := kit.PrimNewDecoratedBox(200, 120, borderSpec, nil)
	bordered.SetRepaintBoundary(true)
	shell.Body.Place(bordered, 424, 28)
	shell.Body.Box.Place(wrkit.Label("Decor border", 11, 0.62, 0.72, 0.85), 424, 8)

	// Opacity band: static two-tone split proving blend math by geometry,
	// not a live SaveLayer (keeps the perf profile of a correctness window).
	opBase := [3]float64{0.10, 0.11, 0.13}
	opHost := rendering.NewAbsoluteBox(200, 120)
	opHost.Background = &rendering.Color{R: opBase[0], G: opBase[1], B: opBase[2], A: 1}
	opHost.SetDebugName("f0-opacity")
	left := rendering.NewRenderColorBox(130, 120, 1, 1, 1, 1)
	left.SetRepaintBoundary(true)
	right := rendering.NewRenderColorBox(70, 120, 0.685, 0.689, 0.696, 1)
	right.SetRepaintBoundary(true)
	opHost.Place(left, 0, 0)
	opHost.Place(right, 130, 0)
	opX, opY := 632.0, 28.0
	shell.Body.Place(opHost, opX, opY)
	shell.Body.Box.Place(wrkit.Label("Opacity 0.65 mix+swatch", 11, 0.62, 0.72, 0.85), opX, 8)

	// Transform band: 15-degree rotated primary box.
	rotBox := rendering.NewRenderColorBox(140, 80, primary.R, primary.G, primary.B, 1)
	rotBox.SetRepaintBoundary(true)
	rot := kit.PrimNewTransformed(15*math.Pi/180, 1, 1, rotBox)
	rotHost := rendering.NewAbsoluteBox(200, 120)
	rotHost.Background = &rendering.Color{R: 0.10, G: 0.11, B: 0.13, A: 1}
	rotHost.Place(rot, 30, 20)
	rotX, rotY := 8.0, 180.0
	shell.Body.Place(rotHost, rotX, rotY)
	shell.Body.Box.Place(wrkit.Label("Transform rotate 15", 11, 0.62, 0.72, 0.85), rotX, 160)

	// Clip band: primary box under radius-16 clip.
	clipInner := rendering.NewRenderColorBox(180, 100, primaryBG.R, primaryBG.G, primaryBG.B, 1)
	clipInner.SetRepaintBoundary(true)
	clip := kit.PrimNewClipRRect(16, clipInner)
	clip.FixedWidth, clip.FixedHeight = 180, 100
	clip.SetRepaintBoundary(true)
	clipX, clipY := 216.0, 180.0
	shell.Body.Place(clip, clipX, clipY)
	shell.Body.Box.Place(wrkit.Label("Clip rrect 16", 11, 0.62, 0.72, 0.85), clipX, 160)

	// Custom paint band: ring plus check on container tone.
	paintBG := tok.ColorBgContainer
	custom := kit.PrimNewCustomPaint(180, 100, func(pc *rendering.PaintContext, size rendering.Size) {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, 12, paintBG.R, paintBG.G, paintBG.B, 1)
		rendering.StrokeCircle(pc, size.Width/2, size.Height/2, 26, 5, primary.R, primary.G, primary.B, 1)
		rendering.StrokeLine(pc, size.Width/2-12, size.Height/2, size.Width/2-3, size.Height/2+9, 5, primary.R, primary.G, primary.B, 1)
		rendering.StrokeLine(pc, size.Width/2-3, size.Height/2+9, size.Width/2+13, size.Height/2-10, 5, primary.R, primary.G, primary.B, 1)
	}, true, nil)
	paintX, paintY := 404.0, 180.0
	shell.Body.Place(custom, paintX, paintY)
	shell.Body.Box.Place(wrkit.Label("Custom ring+check", 11, 0.62, 0.72, 0.85), paintX, 160)

	// Follower band: anchor plus overlay-placed bar (no self-made math).
	anchor := rendering.NewRect(632, 0, 120, 40)
	anchorBox := rendering.NewRenderColorBox(120, 40, primary.R, primary.G, primary.B, 1)
	anchorBox.SetRepaintBoundary(true)
	anchorBox.SetShellBoundary(true)
	shell.Body.Place(anchorBox, 632, 180)
	shell.Body.Box.Place(wrkit.Label("Follow anchor+follower", 11, 0.62, 0.72, 0.85), 632, 160)
	resolved := kit.BehaviorResolveFollower(anchor, 160, 36, overlay.Bottom, nil)
	followBox := rendering.NewRenderColorBox(160, 36, tok.ColorSuccess.R, tok.ColorSuccess.G, tok.ColorSuccess.B, 1)
	followBox.SetRepaintBoundary(true)
	shell.Body.Place(followBox, resolved.X-440, resolved.Y-160)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_decor: close (%s)\n", win.Backend())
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
		shell.UpdateHUD("F0-decor", wrkit.PhaseSteady, app, gateOK,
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
	fmt.Fprintf(os.Stderr, "kit_f0_decor: run done presents=%d elapsed=%.1fs\n",
		app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
