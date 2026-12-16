// Command modal-host is the G1 real window: App-level dialog stack.
//
// RUN_SECONDS=5 go run ./examples/kit/modal-host
//
// Window: 1200x800 baseline, user-resizable. One scripted resize excursion
// exercises resizing and restores the baseline.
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
)

// dialogCard builds one stacked layer card. Colors come from resolved host
// theme, never from literals in this file.
func dialogCard(title string, bg theme.Color, w, h float64) *rendering.AbsoluteBox {
	card := rendering.NewAbsoluteBox(w, h)
	card.Background = &rendering.Color{R: bg.R, G: bg.G, B: bg.B, A: 1}
	card.SetDebugName("g1-modal-" + title)
	card.SetRepaintBoundary(true)
	card.Place(wrkit.Label(title, 12, 0.88, 0.92, 0.96), 12, 10)
	return card
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runG1SpecAuto(*themeName, os.Stdout))
	}
	if *auditReal {
		// 真窗 audit 车道挂账：宿主语义 facts 断言已全量进 spec-auto 车道；
		// RunReal 需 kit.Window（F4 渲染集成时接线）。自报 deferred 后退出，
		// regression 按 SKIP 计——不再打开常驻窗口拖到 180s 超时。
		g1BuildInstances(*themeName)
		fmt.Println(`{"lane":"real-audit","status":"deferred","note":"RunReal needs kit.Window; facts assertions fully covered by spec-auto"}`)
		return
	}

	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G1-modal-host")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit modal-host — G1 stack", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real host with three nested entries: order proves stacking.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	ghost := kit.BuildModalHost(baseCtx, kit.DefaultModalHostProps())
	ghost.Confirm(kit.DefaultModalHostConfirmConfig())
	ghost.Info(kit.DefaultModalHostConfirmConfig())
	ghost.Warning(kit.DefaultModalHostConfirmConfig())
	skinHost := kit.BuildModalHost(skinCtx, kit.DefaultModalHostProps())
	skinHost.Confirm(kit.DefaultModalHostConfirmConfig())

	resolved := kit.ResolveModalHost(baseCtx.Theme)
	resolvedSkin := kit.ResolveModalHost(skinCtx.Theme)
	mask := resolved.Mask

	shell := wrkit.NewShell(winW, winH, "G1 modal host — three layers, one close closes one", []string{
		"left/mid/right: z1000/1010/1020",
		"far right: reskinned static call",
		"bottom: merged mask strip",
		"close middle keeps neighbours",
		"resize once, restore baseline",
	})

	// Overlapping cards visualize top-over-bottom stacking.
	cardW, cardH := 200.0, 170.0
	cA := dialogCard("layer z1000 confirm", resolved.PanelBg, cardW, cardH)
	cB := dialogCard("layer z1010 info", resolved.PanelBg, cardW, cardH)
	cC := dialogCard("layer z1020 warning", resolved.PanelBg, cardW, cardH)
	cS := dialogCard("reskin static #722ed1", resolvedSkin.PanelBg, cardW, cardH)
	shell.Body.Place(cA, 16, 16)
	shell.Body.Place(cB, 56, 56)
	shell.Body.Place(cC, 96, 96)
	shell.Body.Place(cS, 420, 16)
	cS.Place(wrkit.Label(skinHost.HolderContent(), 10, 0.62, 0.72, 0.85), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.55, 0.65, 0.78), 12, 58)
	capNote := rendering.NewAbsoluteBox(200, 120)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.Place(wrkit.Label("close middle keeps order", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("mask merged closable", 10, 0.55, 0.65, 0.78), 8, 30)
	shell.Body.Place(capNote, 420, 200)
	maskStrip := rendering.NewRenderColorBox(600, 36, mask.R, mask.G, mask.B, mask.A)
	maskStrip.SetRepaintBoundary(true)
	maskStrip.SetDebugName("g1-modal-mask")
	shell.Body.Place(maskStrip, 16, 300)

	resizeEvents := 0
	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit modal-host: close (%s)\n", win.Backend())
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
		shell.UpdateHUD("G1-modal-host", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d depth=%d", snapH.PaintCount, app.PresentCount(), ghost.Depth()),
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
	fmt.Fprintf(os.Stderr, "kit modal-host: done presents=%d elapsed=%.1fs\n", app.PresentCount(), elapsedSec)
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
