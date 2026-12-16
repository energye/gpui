// Command kit_f0_content is the F0-3 content real window: single/multi/
// ellipsis/rich text plus icon row plus the picture three-state machine.
//
// RUN_SECONDS=15 go run ./examples/kit/f0-content
//
// Window: 1200x800 baseline, user-resizable with one scripted resize excursion.
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/kit"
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
		os.Exit(runF0ContentSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-content")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_content — label rich picture icon", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	ctx := kit.DefaultScopeCtx()
	tok := ctx.Theme
	textColor := tok.ColorText

	shell := wrkit.NewShell(winW, winH, "F0-3 content — text is real, picture has 3 states", []string{
		"single: one-line label",
		"multi: wrapped two lines",
		"ellipsis: maxLines 2 + …",
		"rich: two spans, two colors",
		"icons: 12/16/20 follow Ctx",
		"picture: idle->ready->error",
		"resize once, restore baseline",
	})

	face := wrkit.FaceAt(14)
	mkLabel := func(s string, size float64, maxW float64, maxLines int, ellipsis bool) *rendering.RenderText {
		lb := kit.PrimNewLabel(kit.PrimLabelProps{
			Text: s, MaxWidth: maxW, MaxLines: maxLines, Ellipsis: ellipsis,
			Seed: tok, Face: face,
			Style: kit.PrimTextStyle{FontSize: size, Color: textColor, HasColor: true, LineMult: tok.LineHeight},
		})
		if face == nil {
			lb.SetFace(nil)
		} else {
			wrkit.ApplyFace(lb, size)
		}
		lb.SetRepaintBoundary(true)
		return lb
	}

	single := mkLabel("F0-3 single line label", 14, 0, 0, false)
	shell.Body.Place(single, 8, 28)
	shell.Body.Box.Place(wrkit.Label("single", 11, 0.62, 0.72, 0.85), 8, 8)

	multi := mkLabel("F0-3 wrapped text band shows two lines of real glyphs", 14, 220, 0, false)
	shell.Body.Place(multi, 8, 90)
	shell.Body.Box.Place(wrkit.Label("multi", 11, 0.62, 0.72, 0.85), 8, 70)

	ellipsis := mkLabel("F0-3 ellipsis band line one line two line three line four", 14, 220, 2, true)
	shell.Body.Place(ellipsis, 8, 190)
	shell.Body.Box.Place(wrkit.Label("ellipsis maxLines=2", 11, 0.62, 0.72, 0.85), 8, 170)

	rich := kit.PrimNewRichLabel(kit.PrimRichProps{
		Spans: []kit.PrimSpan{
			{Text: "F0-3 rich ", Style: kit.PrimTextStyle{FontSize: 14, Color: textColor, HasColor: true}},
			{Text: "two colors", Style: kit.PrimTextStyle{FontSize: 14, Color: tok.ColorPrimary, HasColor: true}},
		},
		Seed: tok,
	})
	if face != nil {
		wrkit.ApplyFace(rich, 14)
		for _, r := range rich.Runs {
			_ = r
		}
		if len(rich.Runs) == 2 {
			runs := rich.Runs
			runs[0].Face = wrkit.FaceAt(14)
			runs[1].Face = wrkit.FaceAt(14)
			rich.SetRuns(runs)
		}
	}
	rich.SetRepaintBoundary(true)
	rich.SetDebugName("f0-rich")
	shell.Body.Place(rich, 280, 28)
	shell.Body.Box.Place(wrkit.Label("rich two spans", 11, 0.62, 0.72, 0.85), 280, 8)

	// Icon row: three boxes sized by Ctx tier (12/16/20).
	iconSpecs := []kit.PrimIconSpec{
		kit.PrimResolveIcon(ctx.WithSize(kit.ScopeSizeSmall), tok),
		kit.PrimResolveIcon(ctx.WithSize(kit.ScopeSizeMedium), tok),
		kit.PrimResolveIcon(ctx.WithSize(kit.ScopeSizeLarge), tok),
	}
	iconX := 280.0
	for i, spec := range iconSpecs {
		bx := kit.PrimIconBoxSize(spec)
		chip := rendering.NewRenderColorBox(bx.Width, bx.Height, spec.Color.R, spec.Color.G, spec.Color.B, spec.Color.A)
		chip.SetRepaintBoundary(true)
		chip.SetDebugName(fmt.Sprintf("f0-icon-%d", i))
		shell.Body.Place(chip, iconX, 90)
		iconX += bx.Width + 12
	}
	shell.Body.Box.Place(wrkit.Label("icons 12/16/20", 11, 0.62, 0.72, 0.85), 280, 70)

	// Picture band: placeholder now; ticker drives ready then error.
	picSpec := kit.PrimResolvePicture(220, 140, tok)
	pic := kit.PrimNewPicture(picSpec)
	pic.SetDebugName("f0-picture")
	pic.SetRepaintBoundary(true)
	picX, picY := 560.0, 28.0
	shell.Body.Place(pic, picX, picY)
	shell.Body.Box.Place(wrkit.Label("picture idle->ready->error", 11, 0.62, 0.72, 0.85), picX, 8)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_content: close (%s)\n", win.Backend())
			case platform.EventResize:
				if ev.Width > 0 && ev.Height > 0 {
					resizeEvents++
					shell.Resize(float64(ev.Width), float64(ev.Height))
				}
			}
		},
	})
	app.SetPresentPolicy(scheduler.PresentPolicyFullPaint)

	phaseReady, phaseError := false, false
	var elapsed float64
	resizeDone, resizeBack := false, false
	// A small solid buffer stands in for decoded pixels: Picture only
	// drives the state machine, never real IO.
	readyBuf := render.ImageBufFromImage(solidImage(8, 8, 70, 150, 255))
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
		if !phaseReady && elapsed >= 5.0 {
			phaseReady = true
			pic.SetImageShared(readyBuf)
		}
		if phaseReady && !phaseError && elapsed >= 9.0 {
			phaseError = true
			pic.SetError()
		}
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip > 0 && snapH.PaintCount > 0
		shell.UpdateHUD("F0-content", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("resize=%d pic=%d t=%.1f", resizeEvents, int(kit.PrimPicturePhase(pic)), elapsed))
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
	fmt.Fprintf(os.Stderr, "kit_f0_content: run done presents=%d elapsed=%.1fs\n",
		app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}

func solidImage(w, h int, r, g, b uint8) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = r, g, b, 255
		}
	}
	return img
}
