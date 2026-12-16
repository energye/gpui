// Command notice-queue is the G2 real window: shared message top queue
// plus notification six-corner pools.
//
// RUN_SECONDS=5 go run ./examples/kit/notice-queue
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
	clearBG = [3]float64{0.08, 0.09, 0.11}
	noteBG  = [3]float64{0.10, 0.11, 0.13}
)

// tipBar builds one message bar. Colors come from resolved queue theme.
func tipBar(title string, bg theme.Color, w, h float64) *rendering.AbsoluteBox {
	bar := rendering.NewAbsoluteBox(w, h)
	bar.Background = &rendering.Color{R: bg.R, G: bg.G, B: bg.B, A: 1}
	bar.SetDebugName("g2-message-" + title)
	bar.SetRepaintBoundary(true)
	bar.Place(wrkit.Label(title, 12, 0.12, 0.14, 0.16), 12, 10)
	return bar
}

// noticeCard builds one notification card. Colors come from resolved theme.
func noticeCard(title string, bg theme.Color, w, h float64) *rendering.AbsoluteBox {
	card := rendering.NewAbsoluteBox(w, h)
	card.Background = &rendering.Color{R: bg.R, G: bg.G, B: bg.B, A: 1}
	card.SetDebugName("g2-notice-" + title)
	card.SetRepaintBoundary(true)
	card.Place(wrkit.Label(title, 12, 0.12, 0.14, 0.16), 12, 10)
	return card
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runG2SpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G2-notice-queue")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit notice-queue — G2 message+pools", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real queue: two stacked tips plus two corner pools prove independence.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	queue := kit.BuildNoticeQueue(baseCtx, kit.DefaultNoticeQueueProps())
	persist := func(v float64) (float64, bool) { return v, true }
	d10, s10 := persist(10)
	mk := func(key, content string, t kit.NoticeQueueMessageType) kit.NoticeQueueMessageConfig {
		cfg := kit.DefaultNoticeQueueMessageConfig()
		cfg.Key, cfg.Content, cfg.Type = key, content, t
		cfg.Duration, cfg.DurationSet = d10, s10
		return cfg
	}
	queue.OpenMessage(mk("m1", "success tip", kit.NoticeQueueMessageSuccess))
	queue.OpenMessage(mk("m2", "info tip", kit.NoticeQueueMessageInfo))
	nk := func(key, title, pl string, t kit.NoticeQueueNotificationType) kit.NoticeQueueNotificationConfig {
		cfg := kit.DefaultNoticeQueueNotificationConfig()
		cfg.Key, cfg.Title, cfg.Description, cfg.Type = key, title, "corner pool stays independent", t
		cfg.Duration, cfg.DurationSet = d10, s10
		cfg.ShowProgress = true
		if pl != "" {
			cfg.Placement, cfg.PlacementSet = kit.NoticeQueuePlacement(pl), true
		}
		return cfg
	}
	queue.OpenNotification(nk("n1", "topRight card", "topRight", kit.NoticeQueueNotificationSuccess))
	queue.OpenNotification(nk("n2", "topRight second", "topRight", kit.NoticeQueueNotificationInfo))
	queue.OpenNotification(nk("n3", "bottomLeft card", "bottomLeft", kit.NoticeQueueNotificationWarning))
	// Remaining pools: top, bottom, topLeft, bottomRight each hold one.
	queue.OpenNotification(nk("n4", "top card", "top", kit.NoticeQueueNotificationInfo))
	queue.OpenNotification(nk("n5", "bottom card", "bottom", kit.NoticeQueueNotificationInfo))
	queue.OpenNotification(nk("n6", "topLeft card", "topLeft", kit.NoticeQueueNotificationWarning))
	queue.OpenNotification(nk("n7", "bottomRight card", "bottomRight", kit.NoticeQueueNotificationError))
	skinQueue := kit.BuildNoticeQueue(skinCtx, kit.DefaultNoticeQueueProps())
	skinQueue.OpenNotification(nk("s1", "reskin static", "topRight", kit.NoticeQueueNotificationInfo))

	resolved := kit.ResolveNoticeQueue(baseCtx.Theme)
	resolvedSkin := kit.ResolveNoticeQueue(skinCtx.Theme)
	progress := resolved.Progress

	shell := wrkit.NewShell(winW, winH, "G2 notice queue — top tips plus corner pools", []string{
		"top center: two stacked tips",
		"right: topRight pool x2 cards",
		"left bottom: bottomLeft pool",
		"row: top bottom topLeft bottomRight live",
		"stack 5 over 3 shows 1 folds 4",
		"far right: reskinned holder",
		"bottom: progress strip frozen",
		"resize once, restore baseline",
		"5s run window",
	})

	// Visual bars mirror queue order; geometry helpers keep centers honest.
	msgW := 520.0
	msgH := 40.0
	bar1 := tipBar("success tip", resolved.MessageBg, msgW, msgH)
	bar2 := tipBar("info tip", resolved.MessageBg, msgW, msgH)
	shell.Body.Place(bar1, 190, 8)
	shell.Body.Place(bar2, 190, 56)
	cardW, cardH := 300.0, 110.0
	cA := noticeCard("topRight card", resolved.NoticeBg, cardW, cardH)
	cB := noticeCard("topRight second", resolved.NoticeBg, cardW, cardH)
	cC := noticeCard("bottomLeft card", resolved.NoticeBg, cardW, cardH)
	cS := noticeCard("reskin static #722ed1", resolvedSkin.NoticeBg, 220, cardH)
	shell.Body.Place(cA, 560, 120)
	shell.Body.Place(cB, 560, 246)
	shell.Body.Place(cC, 24, 440)
	shell.Body.Place(cS, 640, 440)
	cS.Place(wrkit.Label(skinQueue.HolderContent("notification"), 10, 0.30, 0.22, 0.55), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.30, 0.32, 0.40), 12, 58)
	progStrip := rendering.NewRenderColorBox(300, 6, progress.R, progress.G, progress.B, 1)
	progStrip.SetRepaintBoundary(true)
	progStrip.SetDebugName("g2-notice-progress")
	shell.Body.Place(progStrip, 190, 110)
	capNote := rendering.NewAbsoluteBox(200, 120)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.Place(wrkit.Label("destroy one keeps rest", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("hover freezes clock", 10, 0.55, 0.65, 0.78), 8, 30)
	shell.Body.Place(capNote, 24, 200)
	// Pool row: the four unshown pools, each with its live card.
	poolNames := []string{"top pool", "bottom pool", "topLeft pool", "bottomRight pool"}
	for i, name := range poolNames {
		mini := noticeCard(name, resolved.NoticeBg, 150, 64)
		shell.Body.Place(mini, 24+float64(i)*160, 332)
	}
	vis, folded := kit.NoticeQueueVisibleCount(5, true, 3)
	stackLine := rendering.NewAbsoluteBox(320, 24)
	stackLine.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	stackLine.Place(wrkit.Label(fmt.Sprintf("stack 5 over 3 shows %d folds %d", vis, folded), 10, 0.55, 0.65, 0.78), 8, 4)
	shell.Body.Place(stackLine, 24, 404)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit notice-queue: close (%s)\n", win.Backend())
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
		shell.UpdateHUD("G2-notice-queue", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d msg=%d ntf=%d", snapH.PaintCount, app.PresentCount(), queue.MessageCount(), queue.NotificationCount()),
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

	fmt.Fprintf(os.Stderr, "kit notice-queue: OK presents=%d elapsed=%.1fs\n", app.PresentCount(), time.Since(t0).Seconds())
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
