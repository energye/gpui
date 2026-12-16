// Command kit_f0_interact is the F0-4 interaction real window: pressable
// states plus field control plus overlay trigger placement.
//
// RUN_SECONDS=15 go run ./examples/kit/f0-interact
//
// Window: 1200x800 baseline, user-resizable. Focus ring is logic-driven
// (pointer never lights it, keyboard does).
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/ui/embedder"
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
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
		os.Exit(runF0InteractSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "F0-interact")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit_f0_interact — press field overlay", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()

	ctx := kit.DefaultScopeCtx()
	tok := ctx.Theme

	mgr := focus.NewManager()
	ov := overlay.New()

	// 件 3 标准链：机器组合进 InteractiveRegion（节点持手势与状态），窗侧
	// 零手写命中。region 由 router 自动 join 竞技场、自驱 hover/pressed/tap。
	clickRegion := kit.NewBehaviorInteractiveRegion(kit.BehaviorInteractiveConfig{Focusable: true, Label: "Submit"}, nil)
	click := clickRegion.Ctl()
	click.Mount(mgr)
	defer click.Unmount()
	disabledRegion := kit.NewBehaviorInteractiveRegion(kit.BehaviorInteractiveConfig{Disabled: true, Focusable: true, Label: "Disabled"}, nil)
	disabled := disabledRegion.Ctl()
	disabled.Mount(mgr)
	defer disabled.Unmount()
	loadingRegion := kit.NewBehaviorInteractiveRegion(kit.BehaviorInteractiveConfig{Loading: true, Focusable: true, Label: "Loading"}, nil)
	loading := loadingRegion.Ctl()
	loading.Mount(mgr)
	defer loading.Unmount()

	var controlledNotify []string
	controlledVal := "hello"
	uncontrolled := kit.NewBehaviorField(kit.BehaviorFieldConfig{DefaultValue: ""})
	controlled := kit.NewBehaviorField(kit.BehaviorFieldConfig{
		Value:    &controlledVal,
		OnChange: func(s string) { controlledNotify = append(controlledNotify, s) },
	})
	composing := kit.NewBehaviorField(kit.BehaviorFieldConfig{DefaultValue: ""})

	trigger := kit.NewBehaviorTrigger(kit.BehaviorTriggerConfig{
		Want:      overlay.Bottom,
		Barrier:   true,
		FocusTrap: true,
		EscCloses: true,
	}, mgr, ov)

	shell := wrkit.NewShell(winW, winH, "F0-4 interact — press field overlay", []string{
		"click: hover/press counts once",
		"disabled: taps never count",
		"loading: double tap once=none",
		"fields: controlled/uncontrolled",
		"overlay: 4 dirs + flip + esc",
		"focus: tab moves, ring keys only",
		"resize once, restore baseline",
		"slope_gate=off (15s window)",
	})

	setBox := func(b *rendering.RenderColorBox, c [3]float64) {
		b.R, b.G, b.B, b.A = c[0], c[1], c[2], 1
		b.MarkNeedsPaint()
	}
	colPrimary := [3]float64{tok.ColorPrimary.R, tok.ColorPrimary.G, tok.ColorPrimary.B}
	colHover := [3]float64{tok.ColorPrimaryHover.R, tok.ColorPrimaryHover.G, tok.ColorPrimaryHover.B}
	colActive := [3]float64{tok.ColorPrimaryActive.R, tok.ColorPrimaryActive.G, tok.ColorPrimaryActive.B}
	colDisabled := [3]float64{tok.ColorBgContainerDisabled.R, tok.ColorBgContainerDisabled.G, tok.ColorBgContainerDisabled.B}
	colLoading := [3]float64{tok.ColorFillSecondary.R, tok.ColorFillSecondary.G, tok.ColorFillSecondary.B}
	colElevated := [3]float64{tok.ColorBgElevated.R, tok.ColorBgElevated.G, tok.ColorBgElevated.B}
	colAnchor := [3]float64{tok.ColorPrimaryBorder.R, tok.ColorPrimaryBorder.G, tok.ColorPrimaryBorder.B}

	clickBox := rendering.NewRenderColorBox(220, 64, colPrimary[0], colPrimary[1], colPrimary[2], 1)
	clickBox.SetRepaintBoundary(true)
	clickBox.SetDebugName("f0-click")
	clickRegion.ReplaceChild(clickBox)
	shell.Body.Place(clickRegion, 16, 40)
	shell.Body.Box.Place(wrkit.Label("click hover/press", 11, 0.62, 0.72, 0.85), 16, 20)

	disBox := rendering.NewRenderColorBox(220, 64, colDisabled[0], colDisabled[1], colDisabled[2], 1)
	disBox.SetRepaintBoundary(true)
	disBox.SetDebugName("f0-disabled")
	disabledRegion.ReplaceChild(disBox)
	shell.Body.Place(disabledRegion, 252, 40)
	shell.Body.Box.Place(wrkit.Label("disabled taps=0", 11, 0.62, 0.72, 0.85), 252, 20)

	loadBox := rendering.NewRenderColorBox(220, 64, colLoading[0], colLoading[1], colLoading[2], 1)
	loadBox.SetRepaintBoundary(true)
	loadBox.SetDebugName("f0-loading")
	loadingRegion.ReplaceChild(loadBox)
	shell.Body.Place(loadingRegion, 488, 40)
	shell.Body.Box.Place(wrkit.Label("loading double=0", 11, 0.62, 0.72, 0.85), 488, 20)

	anchorBox := rendering.NewRenderColorBox(160, 48, colAnchor[0], colAnchor[1], colAnchor[2], 1)
	anchorBox.SetRepaintBoundary(true)
	anchorBox.SetDebugName("f0-anchor")
	const anchorBX, anchorBY = 32.0, 140.0
	shell.Body.Place(anchorBox, anchorBX, anchorBY)
	shell.Body.Box.Place(wrkit.Label("anchor overlay bottom", 11, 0.62, 0.72, 0.85), anchorBX, 120)

	overlayBox := rendering.NewRenderColorBox(200, 120, colElevated[0], colElevated[1], colElevated[2], 1)
	overlayBox.SetRepaintBoundary(true)
	overlayBox.SetDebugName("f0-overlay")
	overlayBox.MoveTo(-500, -500)
	shell.Body.Place(overlayBox, -500, -500)
	overlayHomeBX, overlayHomeBY := 12.0, 200.0

	face := wrkit.FaceAt(14)
	fieldLabel := func(s string) *rendering.RenderText {
		t := wrkit.Label(s, 13, 0.88, 0.92, 0.96)
		if face != nil {
			wrkit.ApplyFace(t, 13)
		}
		t.SetRepaintBoundary(true)
		return t
	}
	uncontrolledText := fieldLabel("uncontrolled: ")
	uncontrolledText.SetDebugName("f0-field-uncontrolled")
	shell.Body.Place(uncontrolledText, 560, 40)
	controlledText := fieldLabel("controlled: hello")
	controlledText.SetDebugName("f0-field-controlled")
	shell.Body.Place(controlledText, 560, 90)
	composingText := fieldLabel("composing: ")
	composingText.SetDebugName("f0-field-composing")
	shell.Body.Place(composingText, 560, 140)
	shell.Body.Box.Place(wrkit.Label("fields controlled/uncontrolled", 11, 0.62, 0.72, 0.85), 560, 20)
	var elapsed float64
	phPress, phTap, phField, phOverlay, phEsc, phFinal := false, false, false, false, false, false
	var app *embedder.PipelineApp
	var router *embedder.InputRouter
	app = embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		// 件 3 标准链：pointer/keyboard 走统一路由（hit-path 自动竞技场 +
		// routeKey 自动 Tab/Enter/activation），窗侧不再手写命中或喂键。
		Input: func() *embedder.InputRouter {
			router = embedder.NewInputRouter(nil, mgr)
			router.OnKey = func(ev input.KeyEvent) {
				if ev.Pressed && ev.Key == input.KeyEscape {
					if trigger.HandleKey(focus.KeyEvent{KeyCode: 0xFF1B, Pressed: true}) {
						overlayBox.MoveTo(-500, -500)
						fmt.Fprintln(os.Stderr, "kit_f0_interact: key esc closed overlay")
					}
				}
			}
			return router
		}(),
		Overlay: ov,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit_f0_interact: close (%s)\n", win.Backend())
			case platform.EventResize:
				if ev.Width > 0 && ev.Height > 0 {
					shell.Resize(float64(ev.Width), float64(ev.Height))
				}
			}
			// Pointer/key events flow through PipelineOptions.Input (件 3
			// standard chain); OnEvent never sees them, so no window-side
			// hit-testing or manual key feeding lives here anymore.
		},
	})
	app.SetPresentPolicy(scheduler.PresentPolicyFullPaint)

	app.Scheduler().Tickers().Add(&ticker{on: func(dt float64) {
		elapsed += dt
		if !phPress && elapsed >= 4.0 {
			phPress = true
			click.SetHover(true)
			click.SetPressed(true)
			setBox(clickBox, colActive)
		}
		if phPress && !phTap && elapsed >= 5.0 {
			phTap = true
			click.SetPressed(false)
			click.DirectTap()
			setBox(clickBox, colHover)
			disabled.DirectTap()
			loading.DirectTap()
			loading.DirectTap()
		}
		if phTap && !phField && elapsed >= 6.0 {
			phField = true
			uncontrolled.Input("hello")
			uncontrolledText.SetText("uncontrolled: hello")
			controlled.Input("world")
			controlledText.SetText("controlled: hello (notify world)")
			composing.SetComposing("ni")
			composing.CommitComposing()
			composingText.SetText("composing: ni")
		}
		if phField && !phOverlay && elapsed >= 7.0 {
			phOverlay = true
			bodyX, bodyY := shell.Body.Box.Offset().X, shell.Body.Box.Offset().Y
			anchor := rendering.NewRect(bodyX+anchorBX, bodyY+anchorBY, 160, 48)
			trigger.Open(anchor, 200, 120)
			ov.Layout(1200, 800)
			overlayBox.MoveTo(overlayHomeBX, overlayHomeBY)
		}
		if phOverlay && !phEsc && elapsed >= 8.0 {
			phEsc = true
			bodyX, bodyY := shell.Body.Box.Offset().X, shell.Body.Box.Offset().Y
			anchor := rendering.NewRect(bodyX+anchorBX, bodyY+anchorBY, 160, 48)
			trigger.Open(anchor, 200, 120)
			ov.Layout(1200, 800)
			overlayBox.MoveTo(overlayHomeBX, overlayHomeBY)
			if trigger.HandleKey(focus.KeyEvent{KeyCode: 0xFF1B, Pressed: true}) && !trigger.IsOpen() {
				overlayBox.MoveTo(-500, -500)
			}
		}
		if phEsc && !phFinal && elapsed >= 11.0 {
			phFinal = true
			bodyX, bodyY := shell.Body.Box.Offset().X, shell.Body.Box.Offset().Y
			anchor := rendering.NewRect(bodyX+anchorBX, bodyY+anchorBY, 160, 48)
			trigger.Open(anchor, 200, 120)
			ov.Layout(1200, 800)
			overlayBox.MoveTo(overlayHomeBX, overlayHomeBY)
		}
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip > 0 && snapH.PaintCount > 0
		shell.UpdateHUD("F0-interact", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d", snapH.PaintCount, app.PresentCount()),
			fmt.Sprintf("clicks=%d open=%v t=%.1f", click.Clicks(), trigger.IsOpen(), elapsed))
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

	fmt.Fprintf(os.Stderr, "kit_f0_interact: %d presents in %v (%s)\n",
		app.PresentCount(), time.Since(t0).Round(time.Millisecond), win.Backend())
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
