// Command upload is the G6 real window: upload list plus trigger.
//
// RUN_SECONDS=5 go run ./examples/kit/upload-semantics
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
	dimBG   = [3]float64{0.13, 0.15, 0.19}
)

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runuploadSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G6-upload")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit upload — G6 list+trigger", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real upload: done + uploading + error rows, accept/pastable/maxCount
	// siblings prove the semantic matrix.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	props := kit.DefaultUploadProps()
	up := kit.BuildUpload(baseCtx, props)
	up.SelectFiles([]kit.UploadLocalFile{{Name: "a.png", Type: "image/png"}})
	up.Tick(10)
	up.SelectFiles([]kit.UploadLocalFile{{Name: "b.png", Type: "image/png"}})
	up.Tick(0.2)
	efile := up.SelectFiles([]kit.UploadLocalFile{{Name: "c.png"}})
	up.ReportError(efile[0].UID, "timeout")
	list := up.FileList()
	skinUp := kit.BuildUpload(skinCtx, props)

	resolved := kit.ResolveUpload(baseCtx.Theme)
	resolvedSkin := kit.ResolveUpload(skinCtx.Theme)
	progW := 0.0
	var firstStatus kit.UploadFileStatus
	if len(list) > 1 {
		progW = list[1].Percent / 100 * 240
		firstStatus = list[0].Status
	}

	shell := wrkit.NewShell(winW, winH, "G6 upload — list plus trigger", []string{
		"list: done plus uploading live",
		"rows: error red plus removed",
		"right: accept png plus paste",
		"far right: reskinned holder",
		"bottom: maxCount1 replace live",
		"resize once, restore baseline",
		"5s run window",
	})

	// List card: one row per live file; rows come from the instance list.
	listCard := rendering.NewAbsoluteBox(300, 150)
	listCard.Background = &rendering.Color{R: resolved.PanelBg.R, G: resolved.PanelBg.G, B: resolved.PanelBg.B, A: 1}
	listCard.SetDebugName("g6-upload-list")
	listCard.SetRepaintBoundary(true)
	listCard.Place(wrkit.Label("uploading done error", 12, 0.12, 0.14, 0.16), 12, 8)
	shell.Body.Place(listCard, 24, 24)
	for i, f := range list {
		y := 36 + float64(i)*32
		st := kit.UploadStatusColor(baseCtx.Theme, f.Status)
		listCard.Place(wrkit.Label(fmt.Sprintf("%s %s %.0f", f.Name, f.Status, f.Percent), 10, st.R, st.G, st.B), 12, y)
	}
	barBg := rendering.NewAbsoluteBox(240, 4)
	barBg.Background = &rendering.Color{R: 0.20, G: 0.22, B: 0.26, A: 1}
	listCard.Place(barBg, 12, 128)
	var progBar *rendering.AbsoluteBox
	if progW > 2 {
		progBar = rendering.NewAbsoluteBox(progW, 4)
		progBar.Background = &rendering.Color{R: resolvedSkin.Selected.R, G: resolvedSkin.Selected.G, B: resolvedSkin.Selected.B, A: 1}
		progBar.SetDebugName("g6-upload-progress")
		listCard.Place(progBar, 12, 128)
	}
	// Trigger card: accept/maxCount/paste siblings each on own host.
	trigCard := rendering.NewAbsoluteBox(280, 150)
	trigCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	trigCard.SetDebugName("g6-upload-triggers")
	trigCard.SetRepaintBoundary(true)
	shell.Body.Place(trigCard, 340, 24)
	mprops := kit.DefaultUploadProps()
	mprops.MaxCount = 1
	mhost := kit.BuildUpload(baseCtx, mprops)
	mhost.SelectFiles([]kit.UploadLocalFile{{Name: "old.png"}})
	mhost.SelectFiles([]kit.UploadLocalFile{{Name: "new.png"}})
	mlist := mhost.FileList()
	mname := "empty"
	if len(mlist) == 1 {
		mname = mlist[0].Name
	}
	pprops := kit.DefaultUploadProps()
	pprops.Accept = ".png"
	phost := kit.BuildUpload(baseCtx, pprops)
	pngOK := len(phost.SelectFiles([]kit.UploadLocalFile{{Name: "a.png"}})) == 1
	pngNo := len(phost.SelectFiles([]kit.UploadLocalFile{{Name: "b.pdf", Type: "application/pdf"}})) == 0
	sprops := kit.DefaultUploadProps()
	sprops.Pastable = true
	shost := kit.BuildUpload(baseCtx, sprops)
	pasteOK := len(shost.PasteFiles([]kit.UploadLocalFile{{Name: "clip.png"}})) == 1
	trigCard.Place(wrkit.Label("accept png maxCount paste", 11, 0.62, 0.72, 0.85), 10, 8)
	trigCard.Place(wrkit.Label(fmt.Sprintf("png in=%v pdf out=%v", pngOK, pngNo), 10, 0.55, 0.65, 0.78), 10, 32)
	trigCard.Place(wrkit.Label(fmt.Sprintf("maxCount1 keeps %s", mname), 10, 0.55, 0.65, 0.78), 10, 54)
	trigCard.Place(wrkit.Label(fmt.Sprintf("paste clip=%v", pasteOK), 10, 0.55, 0.65, 0.78), 10, 76)
	trigCard.Place(wrkit.Label(fmt.Sprintf("first=%s uploading=%d", firstStatus, up.UploadingCount()), 10, 0.55, 0.65, 0.78), 10, 98)
	_ = listCard
	cS := rendering.NewAbsoluteBox(260, 130)
	cS.Background = &rendering.Color{R: resolvedSkin.PanelBg.R, G: resolvedSkin.PanelBg.G, B: resolvedSkin.PanelBg.B, A: 1}
	cS.SetDebugName("g6-upload-reskin")
	cS.SetRepaintBoundary(true)
	cS.Place(wrkit.Label("reskin static #722ed1", 12, 0.12, 0.14, 0.16), 12, 10)
	cS.Place(wrkit.Label(skinUp.HolderContent(), 10, 0.30, 0.22, 0.55), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.30, 0.32, 0.40), 12, 58)
	cS.Place(wrkit.Label(fmt.Sprintf("list=%d done=1", len(list)), 10, 0.30, 0.32, 0.40), 12, 80)
	shell.Body.Place(cS, 640, 24)
	capNote := rendering.NewAbsoluteBox(280, 130)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.SetDebugName("g6-upload-cap")
	capNote.Place(wrkit.Label("beforeUpload skip ignore live", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("customRequest callbacks live", 10, 0.55, 0.65, 0.78), 8, 30)
	capNote.Place(wrkit.Label("controlled ghost events drop", 10, 0.55, 0.65, 0.78), 8, 52)
	capNote.Place(wrkit.Label(fmt.Sprintf("files=%d error timeout", len(list)), 10, 0.55, 0.65, 0.78), 8, 74)
	shell.Body.Place(capNote, 640, 170)

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit upload: close (%s)\n", win.Backend())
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
		up.Tick(dt)
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip >= 0 && snapH.PaintCount > 0
		shell.UpdateHUD("G6-upload", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d files=%d", snapH.PaintCount, app.PresentCount(), len(up.FileList())),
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

	fmt.Fprintf(os.Stderr, "kit upload: OK presents=%d elapsed=%.1fs\n", app.PresentCount(), time.Since(t0).Seconds())
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
