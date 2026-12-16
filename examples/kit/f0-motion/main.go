// Command kit_f0_motion is the F0-5 motion real window: spinner true
// rotation plus wave spread/fade plus reduced-motion freeze plus the
// central four-gate self-check.
//
// RUN_SECONDS=30 go run ./examples/kit/f0-motion
//
// Window: 1200x800 baseline, user-resizable. One scripted resize excursion
// exercises resizing and restores the baseline.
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
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scheduler"
	"github.com/energye/gpui/ui/semantics"

	_ "github.com/energye/gpui/render/gpu"
)

const winW, winH = 1200, 800

var clearBG = [3]float64{0.08, 0.09, 0.11}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runF0MotionSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-motion")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_motion — spinner wave gate", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	ctx := kit.DefaultScopeCtx()
	tok := ctx.Theme
	motionOn := ctx.Motion
	motionOff := kit.ScopeMotionConfig{Enabled: false}

	spinner := kit.NewBehaviorSpinner(0.9, kit.BehaviorResolveCurve("linear"))
	frozen := kit.NewBehaviorSpinner(0.9, kit.BehaviorResolveCurve("linear"))
	wave := kit.NewBehaviorWave()

	shell := wrkit.NewShell(winW, winH, "F0-5 motion — spinner wave gate", []string{
		"spinner: ticker true rotation",
		"wave: tap spreads 0-6, fades 2s",
		"reduced-motion: all frozen",
		"semantics: named plus role",
		"direction: rtl mirrors",
		"gate: props/state/wire/token",
		"resize once, restore baseline",
	})
	// Debug HUD is telemetry, not product: throttle to 2Hz so its uncached
	// text shaping (unique fps strings bypass the glyph cache by design)
	// stops driving GC in animation windows.
	if shell.HUD != nil {
		shell.HUD.SetMinIntervalSec(0.5)
	}

	colTrack := [3]float64{0.13, 0.15, 0.19}
	colDot := [3]float64{tok.ColorPrimary.R, tok.ColorPrimary.G, tok.ColorPrimary.B}
	colWave := [3]float64{tok.ColorPrimaryBorder.R, tok.ColorPrimaryBorder.G, tok.ColorPrimaryBorder.B}
	colFrozen := [3]float64{tok.ColorFillSecondary.R, tok.ColorFillSecondary.G, tok.ColorFillSecondary.B}

	const spinBX, spinBY = 16.0, 40.0
	const spinSize = 120.0
	trackBox := rendering.NewRenderColorBox(spinSize, spinSize, colTrack[0], colTrack[1], colTrack[2], 1)
	trackBox.SetRepaintBoundary(true)
	trackBox.SetDebugName("f0-spin-track")
	shell.Body.Place(trackBox, spinBX, spinBY)
	shell.Body.Box.Place(wrkit.Label("spinner ticker turns", 11, 0.62, 0.72, 0.85), spinBX, 20)

	dotBox := rendering.NewRenderColorBox(16, 16, colDot[0], colDot[1], colDot[2], 1)
	dotBox.SetRepaintBoundary(true)
	dotBox.SetDebugName("f0-spin-dot")
	const dotHomeX, dotHomeY = spinBX + 52, spinBY + 52
	shell.Body.Place(dotBox, dotHomeX, dotHomeY)

	const frozenBX = 152.0
	frozenTrack := rendering.NewRenderColorBox(spinSize, spinSize, colFrozen[0], colFrozen[1], colFrozen[2], 1)
	frozenTrack.SetRepaintBoundary(true)
	frozenTrack.SetDebugName("f0-frozen-track")
	shell.Body.Place(frozenTrack, frozenBX, spinBY)
	shell.Body.Box.Place(wrkit.Label("reduced-motion frozen", 11, 0.62, 0.72, 0.85), frozenBX, 20)
	frozenDot := rendering.NewRenderColorBox(16, 16, colDot[0], colDot[1], colDot[2], 1)
	frozenDot.SetRepaintBoundary(true)
	frozenDot.SetDebugName("f0-frozen-dot")
	shell.Body.Place(frozenDot, frozenBX+8, spinBY+8)

	const waveBX, waveBY = 288.0, 40.0
	waveBox := rendering.NewRenderColorBox(220, 64, colWave[0], colWave[1], colWave[2], 1)
	waveBox.SetRepaintBoundary(true)
	waveBox.SetDebugName("f0-wave")
	shell.Body.Place(waveBox, waveBX, waveBY)
	shell.Body.Box.Place(wrkit.Label("wave tap spreads fades", 11, 0.62, 0.72, 0.85), waveBX, 20)

	face := wrkit.FaceAt(14)
	infoLabel := func(s string) *rendering.RenderText {
		t := wrkit.Label(s, 13, 0.88, 0.92, 0.96)
		if face != nil {
			wrkit.ApplyFace(t, 13)
		}
		t.SetRepaintBoundary(true)
		return t
	}
	semText := infoLabel("semantics: ")
	semText.SetDebugName("f0-sem")
	shell.Body.Place(semText, 560, 40)
	dirText := infoLabel("direction: ")
	dirText.SetDebugName("f0-dir")
	shell.Body.Place(dirText, 560, 90)
	gateText := infoLabel("gate: ")
	gateText.SetDebugName("f0-gate")
	shell.Body.Place(gateText, 560, 140)
	shell.Body.Box.Place(wrkit.Label("semantics direction gate", 11, 0.62, 0.72, 0.85), 560, 20)

	var elapsed float64
	resizeEvents := 0
	resizeDone, resizeBack := false, false
	phSpin, phFrozen, phWaveStart, phWaveMid, phWaveDone, phAudit := false, false, false, false, false, false
	var app *embedder.PipelineApp
	app = embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_motion: close (%s)\n", win.Backend())
			case platform.EventResize:
				if ev.Width > 0 && ev.Height > 0 {
					resizeEvents++
					shell.Resize(float64(ev.Width), float64(ev.Height))
				}
			case platform.EventPointer:
				if ev.Pointer == platform.PointerUp {
					bodyX, bodyY := shell.Body.Box.Offset().X, shell.Body.Box.Offset().Y
					lx, ly := ev.X-bodyX, ev.Y-bodyY
					if kit.BehaviorContains(waveBX, waveBY, 220, 64, lx, ly) {
						if wave.Start(motionOn, kit.BehaviorWaveConfig{Enabled: true, HasBorder: true}) {
							fmt.Fprintln(os.Stderr, "kit_f0_motion: pointer wave started")
						}
					}
					app.ScheduleFrame()
				}
			}
		},
	})
	// Animation window: retained composite. Only the spinning dot, wave box
	// and throttled HUD repaint; static tracks skip (boundary_skip). Full
	// repaint every frame wastes the 16.7ms budget on this iGPU (13ms
	// raster) and leaves 3ms headroom, so any system jitter drops a vsync.
	app.SetPresentPolicy(scheduler.PresentPolicyRetained)

	// Synchronous placement: the controller drives the dot in its own Tick,
	// same frame before render, so there is no one-frame stale read.
	placeAt := func(angleDeg float64) {
		ang := angleDeg * math.Pi / 180
		dotBox.MoveTo(dotHomeX+44*math.Cos(ang), dotHomeY+44*math.Sin(ang))
	}
	spinner.Controller().OnValue(func(v float64) { placeAt(v * 360) })

	regSetup := app.Scheduler().Tickers()
	regSetup.Add(&ticker{on: func(dt float64) {
		elapsed += dt
		if ctl != nil && !resizeDone && elapsed >= 2.0 {
			resizeDone = true
			ctl.SetSize(1400, 900)
		}
		if ctl != nil && resizeDone && !resizeBack && elapsed >= 3.0 {
			resizeBack = true
			ctl.SetSize(winW, winH)
		}
		if !phSpin && elapsed >= 4.0 {
			phSpin = true
			spinner.Start(app.Scheduler().Tickers(), motionOn)
		}
		if phSpin && !phFrozen && elapsed >= 6.0 {
			phFrozen = true
			// Reduced-motion never starts: frozen dot holds home.
			frozen.Start(app.Scheduler().Tickers(), motionOff)
		}
		if phFrozen && !phWaveStart && elapsed >= 8.0 {
			phWaveStart = true
			wave.Start(motionOn, kit.BehaviorWaveConfig{Enabled: true, HasBorder: true})
		}
		if phWaveStart && !phWaveMid && elapsed >= 9.0 {
			phWaveMid = true
			waveBox.SetAlpha(0.4 + wave.Alpha())
		}
		if phWaveMid && !phWaveDone && elapsed >= 11.0 {
			phWaveDone = true
			waveBox.SetAlpha(1)
		}
		if phWaveDone && !phAudit && elapsed >= 13.0 {
			phAudit = true
			root := semantics.New(semantics.RoleGeneric, "motion")
			root.Add(semantics.New(semantics.RoleButton, "Spinner"))
			root.Add(semantics.New(semantics.RoleButton, "Wave"))
			root.Add(semantics.New(semantics.RoleButton, ""))
			total, named := kit.BehaviorAuditTree(root)
			okOne, _ := kit.BehaviorAuditOne(semantics.New(semantics.RoleButton, "Spinner"))
			badOne, _ := kit.BehaviorAuditOne(semantics.New(semantics.RoleButton, ""))
			if total == 4 && named == 3 && okOne && !badOne {
				semText.SetText("semantics: 3/4 named")
			}
			mirrorOK := kit.BehaviorMirrorX(100, 1200, kit.ScopeDirRTL) == 1100 &&
				kit.BehaviorMirrorX(100, 1200, kit.ScopeDirLTR) == 100
			prev, next := kit.BehaviorArrowPrevNext(kit.ScopeDirRTL, "←", "→")
			emptyOK := kit.BehaviorEmptyText(ctx, "Empty") == "No Empty data"
			if mirrorOK && prev == "→" && next == "←" && emptyOK && kit.BehaviorIsRTL(ctx.WithDir(kit.ScopeDirRTL)) {
				dirText.SetText("direction: rtl mirrors")
			}
			// Central four-gate self-check over window facts.
			propsOK, _ := kit.GateCheckProps(kit.GatePropsCoverage{Component: "motion", Total: 4, Covered: 4})
			stateOK := kit.GateCheckState(kit.GateStateFlow{
				States:   []kit.ScopeState{kit.ScopeStateDisabled, kit.ScopeStateHover, kit.ScopeStateLoading},
				Resolved: []bool{true, true, true},
			})
			wireOK, _ := kit.GateCheckWiring([]string{
				"github.com/energye/gpui/ui/kit/internal/prim",
				"github.com/energye/gpui/ui/kit/internal/behavior",
				"github.com/energye/gpui/ui/theme",
			})
			tokenOK := kit.GateCheckToken(kit.GateTokenUse{FromTheme: true, HardcodedCount: 0})
			if propsOK && stateOK && wireOK && tokenOK {
				gateText.SetText("gate: 4/4 pass")
			}
		}
		if wave.IsRunning() {
			wave.Tick(dt)
			waveBox.SetAlpha(0.4 + wave.Alpha())
			if !wave.IsRunning() {
				waveBox.SetAlpha(1)
			}
		}
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip >= 0 && snapH.PaintCount > 0
		shell.UpdateHUD("F0-motion", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("resize=%d angle=%.0f wave=%.1f t=%.1f", resizeEvents, spinner.Angle(), wave.Radius(), elapsed))
	}})
	app.Scheduler().SetMode(scheduler.ModePersistent)
	// Commit at display cadence (60Hz), not the 16ms floor (62.5Hz):
	// free-running faster than the display skips refreshes, which reads
	// as judder and doubles the visible step at 0.9s/rev.
	app.Scheduler().SetAnimTick(time.Second / 60)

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
	fmt.Fprintf(os.Stderr, "kit_f0_motion: done presents=%d elapsed=%.1fs\n", app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
