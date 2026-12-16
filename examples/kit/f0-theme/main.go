// Command kit_f0_theme is the F0 theme-switch real window: one button row
// under three token sets (default/skinned/compact), one global switch,
// whole-tree disable and size switch.
//
// THEME=default|skinned|compact RUN_SECONDS=10 go run ./examples/kit/f0-theme
//
// Every run starts on the default set, then applies $THEME once via a
// single theme.Default.SetBase call. All three buttons re-resolve from
// the provider; no component code changes per theme (re-skinning by
// editing component code is a FAIL per F0 §5.6).
//
// Window: 1200x800 baseline, user-resizable. One scripted resize excursion
// exercises resizing and restores the baseline.
package main

import (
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

var clearBG = [3]float64{0.08, 0.09, 0.11}

// themeSets builds the three token sets. Default is the shipped seed;
// skinned swaps the primary family (purple); compact shrinks type and
// control height. All values flow through the provider; components only
// read theme.Default.Current().
func themeSets() map[string]theme.Tokens {
	base := theme.DefaultTokens()
	skinned := base
	purple := theme.Hex("#722ed2")
	skinned.ColorPrimary = purple
	skinned.ColorPrimaryHover = theme.Hex("#9254de")
	skinned.ColorPrimaryActive = theme.Hex("#531dab")
	skinned.ColorPrimaryBorder = theme.Hex("#d3adf7")
	compact := base
	compact.FontSize = 12
	compact.ControlHeight = 24
	compact.ControlHeightSM = 16
	compact.Padding = 12
	return map[string]theme.Tokens{
		"default": base,
		"skinned": skinned,
		"compact": compact,
	}
}

func main() {
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-theme")
	}
	themeName := os.Getenv("THEME")
	sets := themeSets()
	if _, ok := sets[themeName]; !ok {
		themeName = "default"
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_theme — " + themeName, Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	shell := wrkit.NewShell(winW, winH, "F0 theme — one switch, whole tree follows ("+themeName+")", []string{
		"3 buttons x 1 global theme",
		"switch = single SetBase",
		"whole-tree disable switch",
		"size switch follows tokens",
		"resize once, restore baseline",
	})

	cur := theme.DefaultTokens()
	normalH := cur.ControlHeight
	setBox := func(b *rendering.RenderColorBox, c theme.Color) {
		b.R, b.G, b.B, b.A = c.R, c.G, c.B, 1
		b.MarkNeedsPaint()
	}

	// One behavior machine per button: disabled must swallow taps.
	btns := make([]*kit.BehaviorInteractive, 3)
	boxes := make([]*rendering.RenderColorBox, 3)
	btnX := []float64{16, 252, 488}
	const btnY, btnW = 40.0, 220.0
	for i := range btns {
		btns[i] = kit.NewBehaviorInteractive(kit.BehaviorInteractiveConfig{Focusable: false, Label: fmt.Sprintf("btn%d", i)})
		boxes[i] = rendering.NewRenderColorBox(btnW, normalH, cur.ColorPrimary.R, cur.ColorPrimary.G, cur.ColorPrimary.B, 1)
		boxes[i].SetRepaintBoundary(true)
		boxes[i].SetDebugName(fmt.Sprintf("f0-theme-btn%d", i))
		shell.Body.Place(boxes[i], btnX[i], btnY)
	}
	shell.Body.Box.Place(wrkit.Label("same button x 3, one global theme", 11, 0.62, 0.72, 0.85), 16, 20)

	face := wrkit.FaceAt(14)
	infoLabel := func(s string) *rendering.RenderText {
		t := wrkit.Label(s, 13, 0.88, 0.92, 0.96)
		if face != nil {
			wrkit.ApplyFace(t, 13)
		}
		t.SetRepaintBoundary(true)
		return t
	}
	themeText := infoLabel("theme: default")
	themeText.SetDebugName("f0-theme-name")
	shell.Body.Place(themeText, 760, 40)
	stateText := infoLabel("state: enabled")
	stateText.SetDebugName("f0-theme-state")
	shell.Body.Place(stateText, 760, 90)
	sizeText := infoLabel(fmt.Sprintf("size: %.0f", normalH))
	sizeText.SetDebugName("f0-theme-size")
	shell.Body.Place(sizeText, 760, 140)
	shell.Body.Box.Place(wrkit.Label("theme disable size", 11, 0.62, 0.72, 0.85), 760, 20)

	var elapsed float64
	resizeEvents := 0
	resizeDone, resizeBack := false, false
	phTheme, phDisable, phEnable, phSmall, phRestore := false, false, false, false, false
	var app *embedder.PipelineApp
	app = embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_theme: close (%s)\n", win.Backend())
			case platform.EventResize:
				if ev.Width > 0 && ev.Height > 0 {
					resizeEvents++
					shell.Resize(float64(ev.Width), float64(ev.Height))
				}
			case platform.EventPointer:
				if ev.Pointer == platform.PointerUp {
					for _, b := range btns {
						b.DirectTap()
					}
					fmt.Fprintf(os.Stderr, "kit_f0_theme: pointer up taps=%d\n", btns[0].Clicks())
				}
				app.ScheduleFrame()
			}
		},
	})
	app.SetPresentPolicy(scheduler.PresentPolicyFullPaint)

	// setHeight resizes a box the runtime-safe way: field write plus
	// layout and paint dirty flags (absolute children never relayout
	// themselves).
	setHeight := func(b *rendering.RenderColorBox, h float64) {
		b.Height = h
		b.MarkNeedsLayout()
		b.MarkNeedsPaint()
	}

	// reResolve reads the provider once and applies it to the whole tree.
	// This is the only theme path: no per-button constants anywhere.
	// Colors and control height both follow; size-switch phases run
	// later and override height until restore.
	reResolve := func() {
		tok := theme.Default.Current()
		for i := range boxes {
			if btns[i].States().Has(kit.ScopeStateDisabled) {
				setBox(boxes[i], tok.ColorBgContainerDisabled)
			} else {
				setBox(boxes[i], tok.ColorPrimary)
			}
			setHeight(boxes[i], tok.ControlHeight)
		}
	}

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
		if !phTheme && elapsed >= 4.0 {
			phTheme = true
			// The single global switch: one SetBase, whole tree follows.
			theme.Default.SetBase(sets[themeName])
			reResolve()
			themeText.SetText("theme: " + themeName)
		}
		if phTheme && !phDisable && elapsed >= 6.0 {
			phDisable = true
			for _, b := range btns {
				b.SetDisabled(true)
			}
			reResolve()
			stateText.SetText("state: disabled")
			for _, b := range btns {
				b.DirectTap()
			}
		}
		if phDisable && !phEnable && elapsed >= 7.0 {
			phEnable = true
			for _, b := range btns {
				b.SetDisabled(false)
			}
			reResolve()
			stateText.SetText("state: enabled")
			btns[0].DirectTap()
		}
		if phEnable && !phSmall && elapsed >= 8.0 {
			phSmall = true
			tok := theme.Default.Current()
			for _, b := range boxes {
				setHeight(b, tok.ControlHeightSM)
			}
			sizeText.SetText(fmt.Sprintf("size: %.0f", tok.ControlHeightSM))
		}
		if phSmall && !phRestore && elapsed >= 9.0 {
			phRestore = true
			tok := theme.Default.Current()
			for _, b := range boxes {
				setHeight(b, tok.ControlHeight)
			}
			sizeText.SetText(fmt.Sprintf("size: %.0f", tok.ControlHeight))
		}
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip > 0 && snapH.PaintCount > 0
		shell.UpdateHUD("F0-theme", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("resize=%d theme=%s t=%.1f", resizeEvents, themeName, elapsed))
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
	fmt.Fprintf(os.Stderr, "kit_f0_theme(%s): done presents=%d elapsed=%.1fs\n", themeName, app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
