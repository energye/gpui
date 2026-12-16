// Command tour-mask is the G3 real window: guided tour mask plus hole plus panel.
//
// RUN_SECONDS=5 go run ./examples/kit/tour-mask
//
// Window: 1200x800 baseline, user-resizable. One scripted resize excursion
// restores the baseline.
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
	clearBG  = [3]float64{0.08, 0.09, 0.11}
	noteBG   = [3]float64{0.10, 0.11, 0.13}
	anchorBG = [3]float64{0.16, 0.20, 0.28}
)

// panelCard builds the guided panel. Colors come from resolved tour theme.
func panelCard(title string, bg theme.Color, w, h float64) *rendering.AbsoluteBox {
	card := rendering.NewAbsoluteBox(w, h)
	card.Background = &rendering.Color{R: bg.R, G: bg.G, B: bg.B, A: 1}
	card.SetDebugName("g3-tour-" + title)
	card.SetRepaintBoundary(true)
	card.Place(wrkit.Label(title, 12, 0.12, 0.14, 0.16), 12, 10)
	return card
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runG3SpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G3-tour-mask")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit tour-mask — G3 hole+panel", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real tour: three steps, first two carry host-written targets.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	props := kit.DefaultTourMaskProps()
	props.Open = true
	steps := []kit.TourMaskStep{
		{Title: "step 1", Description: "highlight follows target", Target: kit.TourMaskRect{X: 584, Y: 210, W: 200, H: 80}, TargetSet: true},
		{Title: "step 2", Description: "panel re-anchors", Target: kit.TourMaskRect{X: 700, Y: 420, W: 160, H: 90}, TargetSet: true},
		{Title: "step 3", Description: "no target centers"},
	}
	tour := kit.BuildTourMask(baseCtx, props, steps)
	skinTour := kit.BuildTourMask(skinCtx, props, steps[:1])

	resolved := kit.ResolveTourMask(baseCtx.Theme)
	resolvedSkin := kit.ResolveTourMask(skinCtx.Theme)
	mask := kit.TourMaskMaskColor(baseCtx.Theme, props)
	hole := kit.ComputeTourMaskHole(steps[0].Target, kit.DefaultTourMaskGap())
	panel := kit.ComputeTourMaskPanel(winW, winH, hole, steps[0].Target, kit.TourMaskPlacementBottom, kit.ResolveTourMaskZ(props))

	shell := wrkit.NewShell(winW, winH, "G3 tour mask — hole follows target", []string{
		"anchor: host-written target",
		"hole: target plus gap 6 r2",
		"panel: bottom 520 z1001",
		"far right: reskinned holder",
		"bottom: mask strip merged",
		"resize once, restore baseline",
		"5s run window",
	})

	// Anchor mirrors the host-written step0 target in body-local coords.
	anchor := rendering.NewAbsoluteBox(200, 80)
	anchor.Background = &rendering.Color{R: anchorBG[0], G: anchorBG[1], B: anchorBG[2], A: 1}
	anchor.SetDebugName("g3-tour-anchor")
	anchor.SetRepaintBoundary(true)
	anchor.Place(wrkit.Label("target step 1", 12, 0.75, 0.82, 0.92), 12, 10)
	shell.Body.Place(anchor, 300, 150)
	// Hole frame visualizes the expanded highlight (border tone via label).
	holeBox := rendering.NewAbsoluteBox(hole.W, hole.H)
	holeBox.Background = &rendering.Color{R: anchorBG[0], G: anchorBG[1], B: anchorBG[2], A: 1}
	holeBox.SetDebugName("g3-tour-hole")
	holeBox.SetRepaintBoundary(true)
	holeBox.Place(wrkit.Label("hole gap6 r2", 10, 0.55, 0.72, 0.95), 8, 8)
	shell.Body.Place(holeBox, 300-6, 150-6)
	// Panel placed from the pure geometry helper (viewport -> body local).
	bodyOX, bodyOY := 284.0, 60.0
	panelLX, panelLY := panel.X-bodyOX, panel.Y-bodyOY
	if panelLX < 8 {
		panelLX = 8
	}
	if panelLY < 8 {
		panelLY = 8
	}
	if panelLX+panel.W > 896 {
		panelLX = 896 - panel.W
	}
	if panelLY+panel.H > 648 {
		panelLY = 648 - panel.H
	}
	card := panelCard("step 1 bottom", resolved.PanelBg, panel.W, 120)
	shell.Body.Place(card, panelLX, panelLY)
	card.Place(wrkit.Label("1 / 3  Previous Next", 10, 0.30, 0.32, 0.40), 12, 60)
	cS := panelCard("reskin static #722ed1", resolvedSkin.PanelBg, 220, 110)
	shell.Body.Place(cS, 660, 480)
	cS.Place(wrkit.Label(skinTour.HolderContent(), 10, 0.30, 0.22, 0.55), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.30, 0.32, 0.40), 12, 58)
	maskStrip := rendering.NewRenderColorBox(600, 36, mask.R, mask.G, mask.B, mask.A)
	maskStrip.SetRepaintBoundary(true)
	maskStrip.SetDebugName("g3-tour-mask")
	shell.Body.Place(maskStrip, 140, 440)
	capNote := rendering.NewAbsoluteBox(200, 120)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.Place(wrkit.Label("hole blocks, mask closes", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("esc traps focus in panel", 10, 0.55, 0.65, 0.78), 8, 30)
	shell.Body.Place(capNote, 24, 300)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit tour-mask: close (%s)\n", win.Backend())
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
		gateOK := snapH.BoundarySkip >= 0 && snapH.PaintCount > 0
		shell.UpdateHUD("G3-tour-mask", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d open=%v cur=%d", snapH.PaintCount, app.PresentCount(), tour.IsOpen(), tour.Current()),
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

	fmt.Fprintf(os.Stderr, "kit tour-mask: OK presents=%d elapsed=%.1fs\n", app.PresentCount(), time.Since(t0).Seconds())
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
