// Command color-model is the G5 real window: color value plus panel math.
//
// RUN_SECONDS=5 go run ./examples/kit/color-model
//
// Window: 1200x800 baseline, user-resizable with one scripted resize excursion.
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
	noteBG  = [3]float64{0.10, 0.11, 0.13}
	dimBG   = [3]float64{0.13, 0.15, 0.19}
)

func mustColor(s string) kit.ColorModelColor {
	c, ok := kit.ParseColorModelColor(s)
	if !ok {
		panic("bad color " + s)
	}
	return c
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runcolormodelSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G5-color-model")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit color-model — G5 value+panel", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real model: single blue #1677ff shown; gradient/stops/disabled/
	// format/clear run on sibling hosts so the probe color stays stable.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	blue := mustColor("#1677ff")
	red := mustColor("#ff0000")
	props := kit.DefaultColorModelProps()
	props.DefaultValue = kit.ColorModelValue{Single: blue}
	props.DefaultValueSet = true
	props.ShowText = true
	props.Modes = []kit.ColorModelMode{kit.ColorModelModeSingle, kit.ColorModelModeGradient}
	props.Presets = []kit.ColorModelPreset{
		{Label: "primaries", Colors: []kit.ColorModelValue{{Single: blue}, {Single: red}}},
	}
	props.AllowClear = true
	model := kit.BuildColorModel(baseCtx, props)
	skinModel := kit.BuildColorModel(skinCtx, props)

	gprops := kit.DefaultColorModelProps()
	gprops.Modes = []kit.ColorModelMode{kit.ColorModelModeSingle, kit.ColorModelModeGradient}
	ghost := kit.BuildColorModel(baseCtx, gprops)
	ghost.SetHSB(215, 0.91, 1, 1)
	ghost.SetMode(kit.ColorModelModeGradient)
	ghost.AddStop(50)

	aprops := kit.DefaultColorModelProps()
	aprops.DisabledAlpha = true
	ahost := kit.BuildColorModel(baseCtx, aprops)
	ahost.SetHSB(215, 0.9, 1, 0.3)
	alphaText := fmt.Sprintf("alpha bar off A=%.0f", ahost.CurrentColor().A)

	fprops := kit.DefaultColorModelProps()
	fprops.DefaultValue = kit.ColorModelValue{Single: blue}
	fprops.DefaultValueSet = true
	fprops.ShowText = true
	fhost := kit.BuildColorModel(baseCtx, fprops)
	fhost.SetFormat(kit.ColorModelFormatRGB)
	fmtText := fhost.DisplayText()

	clearText := fmt.Sprintf("clear empty=%v", func() bool {
		ch := kit.BuildColorModel(baseCtx, props)
		ch.Clear()
		return ch.Value().IsEmpty()
	}())

	resolved := kit.ResolveColorModel(baseCtx.Theme)
	resolvedSkin := kit.ResolveColorModel(skinCtx.Theme)
	layout := kit.ComputeColorModelPanel(false)
	hx, hy := kit.ColorModelHandleXY(blue.H, layout)
	ax, ay := kit.ColorModelAlphaXY(1, layout)

	shell := wrkit.NewShell(winW, winH, "G5 color model — value plus panel", []string{
		"panel: 234 SV plus hue alpha",
		"swatch: 16 24 32 tiers",
		"right: gradient 2 stops live",
		"far right: reskinned holder",
		"bottom: alpha format clear",
		"resize once, restore baseline",
	})

	// Panel card: title plus SV/hue/alpha boxes from the pure geometry.
	const titleOff = 26.0
	panelW, panelH := 250.0, 26.0+266.0+12.0
	panel := rendering.NewAbsoluteBox(panelW, panelH)
	panel.Background = &rendering.Color{R: resolved.PanelBg.R, G: resolved.PanelBg.G, B: resolved.PanelBg.B, A: 1}
	panel.SetDebugName("g5-color-panel")
	panel.SetRepaintBoundary(true)
	panel.Place(wrkit.Label("panel 234 sv hue alpha", 12, 0.12, 0.14, 0.16), 12, 8)
	shell.Body.Place(panel, 24, 24)
	svBox := rendering.NewAbsoluteBox(layout.SV.W, layout.SV.H)
	svBox.Background = &rendering.Color{R: float64(blue.R) / 255, G: float64(blue.G) / 255, B: float64(blue.BL) / 255, A: 1}
	svBox.SetDebugName("g5-color-sv")
	svBox.Place(wrkit.Label("SV live #1677ff", 10, 1, 1, 1), 12, 12)
	panel.Place(svBox, layout.SV.X, layout.SV.Y+titleOff)
	hueBox := rendering.NewAbsoluteBox(layout.Hue.W, layout.Hue.H)
	hueBox.Background = &rendering.Color{R: 0.16, G: 0.18, B: 0.22, A: 1}
	hueBox.SetDebugName("g5-color-hue")
	panel.Place(hueBox, layout.Hue.X, layout.Hue.Y+titleOff)
	hueHandle := rendering.NewAbsoluteBox(12, 12)
	hueHandle.Background = &rendering.Color{R: 1, G: 1, B: 1, A: 1}
	hueHandle.SetDebugName("g5-color-hue-handle")
	panel.Place(hueHandle, hx-6, hy+titleOff-6)
	alphaBox := rendering.NewAbsoluteBox(layout.Alpha.W, layout.Alpha.H)
	alphaBox.Background = &rendering.Color{R: 0.16, G: 0.18, B: 0.22, A: 1}
	alphaBox.SetDebugName("g5-color-alpha")
	panel.Place(alphaBox, layout.Alpha.X, layout.Alpha.Y+titleOff)
	alphaHandle := rendering.NewAbsoluteBox(12, 12)
	alphaHandle.Background = &rendering.Color{R: 1, G: 1, B: 1, A: 1}
	alphaHandle.SetDebugName("g5-color-alpha-handle")
	panel.Place(alphaHandle, ax-6, ay+titleOff-6)

	// Trigger card: three swatch tiers with unique side labels.
	trigCard := rendering.NewAbsoluteBox(280, 170)
	trigCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	trigCard.SetDebugName("g5-color-triggers")
	trigCard.SetRepaintBoundary(true)
	trigCard.Place(wrkit.Label("triggers 16 24 32", 11, 0.62, 0.72, 0.85), 10, 8)
	shell.Body.Place(trigCard, 300, 24)
	smallC := mustColor("#ff0000")
	largeC := mustColor("#22aa55")
	type swRow struct {
		size  float64
		color kit.ColorModelColor
		label string
		y     float64
	}
	for _, row := range []swRow{
		{kit.ColorModelSwatchSize(kit.ColorModelSizeSmall), smallC, "sw small red", 34},
		{kit.ColorModelSwatchSize(kit.ColorModelSizeMedium), blue, "sw med blue #1677ff", 66},
		{kit.ColorModelSwatchSize(kit.ColorModelSizeLarge), largeC, "sw large green", 106},
	} {
		box := rendering.NewAbsoluteBox(row.size, row.size)
		box.Background = &rendering.Color{R: float64(row.color.R) / 255, G: float64(row.color.G) / 255, B: float64(row.color.BL) / 255, A: 1}
		box.SetDebugName("g5-" + row.label)
		trigCard.Place(box, 12, row.y)
		trigCard.Place(wrkit.Label(row.label, 10, 0.55, 0.65, 0.78), 52, row.y+4)
	}
	// Gradient card: solid first-stop bar plus live stop/css lines.
	gradCard := rendering.NewAbsoluteBox(280, 130)
	gradCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	gradCard.SetDebugName("g5-color-gradient")
	gradCard.SetRepaintBoundary(true)
	gradCard.Place(wrkit.Label("gradient live 3 stops", 11, 0.62, 0.72, 0.85), 10, 8)
	shell.Body.Place(gradCard, 300, 206)
	gradBar := rendering.NewAbsoluteBox(210, 24)
	gradBar.Background = &rendering.Color{R: float64(blue.R) / 255, G: float64(blue.G) / 255, B: float64(blue.BL) / 255, A: 1}
	gradBar.SetDebugName("g5-color-gradbar")
	gradCard.Place(gradBar, 12, 32)
	gradCard.Place(wrkit.Label(fmt.Sprintf("stops=%d sorted", len(ghost.Value().Stops)), 10, 0.55, 0.65, 0.78), 12, 64)
	gradCard.Place(wrkit.Label("css blue to red 50 mid", 10, 0.55, 0.65, 0.78), 12, 86)
	// Reskin card.
	cS := rendering.NewAbsoluteBox(260, 130)
	cS.Background = &rendering.Color{R: resolvedSkin.PanelBg.R, G: resolvedSkin.PanelBg.G, B: resolvedSkin.PanelBg.B, A: 1}
	cS.SetDebugName("g5-color-reskin")
	cS.SetRepaintBoundary(true)
	cS.Place(wrkit.Label("reskin static #722ed1", 12, 0.12, 0.14, 0.16), 12, 10)
	cS.Place(wrkit.Label(skinModel.HolderContent(), 10, 0.30, 0.22, 0.55), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.30, 0.32, 0.40), 12, 58)
	cS.Place(wrkit.Label(model.DisplayText(), 10, 0.30, 0.32, 0.40), 12, 80)
	shell.Body.Place(cS, 600, 24)
	capNote := rendering.NewAbsoluteBox(280, 130)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.SetDebugName("g5-color-cap")
	capNote.Place(wrkit.Label(alphaText, 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label(fmtText, 10, 0.55, 0.65, 0.78), 8, 30)
	capNote.Place(wrkit.Label(clearText, 10, 0.55, 0.65, 0.78), 8, 52)
	capNote.Place(wrkit.Label(fmt.Sprintf("handles h=%.0f a=1", blue.H), 10, 0.55, 0.65, 0.78), 8, 74)
	shell.Body.Place(capNote, 600, 170)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit color-model: close (%s)\n", win.Backend())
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
		shell.UpdateHUD("G5-color-model", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d hex=%s", snapH.PaintCount, app.PresentCount(), model.Value().Single.ToHexString()),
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
	fmt.Fprintf(os.Stderr, "kit color-model: run done presents=%d elapsed=%.1fs\n",
		app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
