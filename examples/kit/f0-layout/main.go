// Command kit_f0_layout is the F0-2 layout real window: Row/Column/Stack/
// Wrap plus a virtual long-list segment, all positioned by prim math.
//
// RUN_SECONDS=5 go run ./examples/kit/f0-layout
//
// Window: 1200x800 baseline, user-resizable. One scripted resize
// excursion exercises resizing and restores the baseline.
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

	_ "github.com/energye/gpui/render/gpu"
)

const winW, winH = 1200, 800

var clearBG = [3]float64{0.08, 0.09, 0.11}

func colorBox(w, h float64, c [3]float64, name string) *rendering.RenderColorBox {
	b := rendering.NewRenderColorBox(w, h, c[0], c[1], c[2], 1)
	b.SetRepaintBoundary(true)
	b.SetDebugName(name)
	return b
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runF0LayoutSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-layout")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_layout — row column stack wrap", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	ctx := kit.DefaultScopeCtx()
	tok := ctx.Theme
	primary := [3]float64{tok.ColorPrimary.R, tok.ColorPrimary.G, tok.ColorPrimary.B}
	success := [3]float64{tok.ColorSuccess.R, tok.ColorSuccess.G, tok.ColorSuccess.B}
	warning := [3]float64{tok.ColorWarning.R, tok.ColorWarning.G, tok.ColorWarning.B}
	primaryBG := [3]float64{tok.ColorPrimaryBg.R, tok.ColorPrimaryBg.G, tok.ColorPrimaryBg.B}
	gap := tok.SizeXS

	shell := wrkit.NewShell(winW, winH, "F0-2 layout — prim math positions every band", []string{
		"row: fixed 100 + flex 1:2 + 8 gap",
		"column: three fixed rows",
		"stack: base + positioned chip",
		"wrap: chips flow two runs",
		"virtual: 1000 rows, mounts few",
		"resize once, restore baseline",
	})

	// Row band: fixed 100x48 + flex 1 + flex 2 inside 420 wide.
	rowW := 420.0
	rowItems := []kit.PrimFlexSpec{kit.PrimFixedSpec(100, 48), kit.PrimExpandedSpec(1), kit.PrimExpandedSpec(2)}
	rowGeo := kit.PrimFlexLayout(true, rowW, 64, gap, kit.PrimDirLTR, kit.PrimCrossStart, rowItems)
	rowHost := rendering.NewAbsoluteBox(rowGeo.Outer.Width, 64)
	rowHost.Background = &rendering.Color{R: 0.10, G: 0.11, B: 0.13, A: 1}
	rowHost.SetDebugName("f0-row")
	rowBox0 := colorBox(rowGeo.Boxes[0].W, 48, primary, "f0-row-fixed")
	rowHost.Place(rowBox0, rowGeo.Boxes[0].X, 8)
	rowBox1 := colorBox(rowGeo.Boxes[1].W, 48, success, "f0-row-flex1")
	rowHost.Place(rowBox1, rowGeo.Boxes[1].X, 8)
	rowBox2 := colorBox(rowGeo.Boxes[2].W, 48, warning, "f0-row-flex2")
	rowHost.Place(rowBox2, rowGeo.Boxes[2].X, 8)
	shell.Body.Place(rowHost, 8, 28)
	shell.Body.Box.Place(wrkit.Label("Row fixed+flex", 11, 0.62, 0.72, 0.85), 8, 8)

	// Column band: three fixed rows inside 190 wide.
	colItems := []kit.PrimFlexSpec{kit.PrimFixedSpec(150, 34), kit.PrimFixedSpec(120, 44), kit.PrimFixedSpec(160, 30)}
	colGeo := kit.PrimFlexLayout(false, 1e9, 190, 10, kit.PrimDirLTR, kit.PrimCrossStart, colItems)
	colHost := rendering.NewAbsoluteBox(190, colGeo.Outer.Height)
	colHost.Background = &rendering.Color{R: 0.10, G: 0.11, B: 0.13, A: 1}
	colHost.SetDebugName("f0-column")
	for i, b := range colGeo.Boxes {
		var c [3]float64
		switch i {
		case 0:
			c = primary
		case 1:
			c = success
		default:
			c = warning
		}
		cb := colorBox(b.W, b.H, c, fmt.Sprintf("f0-col-%d", i))
		colHost.Place(cb, b.X, b.Y)
	}
	shell.Body.Place(colHost, 440, 28)
	shell.Body.Box.Place(wrkit.Label("Column three rows", 11, 0.62, 0.72, 0.85), 440, 8)

	// Stack band: base 190x110 + positioned 70x34 chip.
	stackLayers := []kit.PrimStackSpec{kit.PrimStackedSpec(190, 110), kit.PrimPositionedSpec(70, 34, 24, 18, 70, 34)}
	stackGeo := kit.PrimStackLayout(rendering.Constraints{MaxWidth: 400, MaxHeight: 300}, stackLayers)
	stackHost := rendering.NewAbsoluteBox(stackGeo.Outer.Width, stackGeo.Outer.Height)
	stackHost.Background = &rendering.Color{R: 0.10, G: 0.11, B: 0.13, A: 1}
	stackHost.SetDebugName("f0-stack")
	stackBase := colorBox(190, 110, primaryBG, "f0-stack-base")
	stackHost.Place(stackBase, 0, 0)
	stackChip := colorBox(70, 34, warning, "f0-stack-chip")
	stackHost.Place(stackChip, 24, 18)
	shell.Body.Place(stackHost, 642, 28)
	shell.Body.Box.Place(wrkit.Label("Stack base+chip", 11, 0.62, 0.72, 0.85), 642, 8)

	// Wrap band: five 120x30 chips inside 420 wide.
	wrapKids := []rendering.Size{{Width: 120, Height: 30}, {Width: 120, Height: 30}, {Width: 120, Height: 30}, {Width: 120, Height: 30}, {Width: 120, Height: 30}}
	wrapGeo := kit.PrimWrapLayout(rendering.Constraints{MaxWidth: 420, MaxHeight: 400}, gap, 10, kit.PrimCrossStart, wrapKids)
	wrapHost := rendering.NewAbsoluteBox(wrapGeo.Outer.Width, wrapGeo.Outer.Height)
	wrapHost.Background = &rendering.Color{R: 0.10, G: 0.11, B: 0.13, A: 1}
	wrapHost.SetDebugName("f0-wrap")
	for i, b := range wrapGeo.Boxes {
		cb := colorBox(b.W, b.H, primary, fmt.Sprintf("f0-wrap-%d", i))
		wrapHost.Place(cb, b.X, b.Y)
	}
	wrapY := 28.0 + 64 + 36
	shell.Body.Place(wrapHost, 8, wrapY)
	shell.Body.Box.Place(wrkit.Label("Wrap flow", 11, 0.62, 0.72, 0.85), 8, wrapY-20)

	// Virtual band: 1000 rows, 32px each, 300x170 viewport.
	vb := kit.PrimNewViewportBox(1000, 32, func(i int) rendering.RenderObject {
		shade := 0.16 + 0.02*float64(i%3)
		return rendering.NewRenderColorBox(300, 32, shade, shade+0.02, shade+0.05, 1)
	})
	vb.Viewport.FixedWidth, vb.Viewport.FixedHeight = 300, 170
	virtX, virtY := 440.0, wrapY
	shell.Body.Place(vb.Viewport, virtX, virtY)
	shell.Body.Box.Place(wrkit.Label("Virtual 1000 rows", 11, 0.62, 0.72, 0.85), virtX, virtY-20)

	resizeEvents := 0
	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_layout: close (%s)\n", win.Backend())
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
		bind, total := rendering.LastVirtualBind()
		shell.UpdateHUD("F0-layout", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("resize=%d bind=%d/%d t=%.1f", resizeEvents, bind, total, elapsed))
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
	fmt.Fprintf(os.Stderr, "kit_f0_layout: done presents=%d elapsed=%.1fs\n", app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
