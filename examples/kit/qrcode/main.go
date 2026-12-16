// Command qrcode is the G7 real window: QR matrix plus covers.
//
// RUN_SECONDS=5 go run ./examples/kit/qrcode
//
// Window: 1200x800 baseline, user-resizable. One scripted resize excursion
// restores the baseline.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/render"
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

// rasterizeQRCode paints the raw matrix into one image buffer at
// pxPerModule pixels per module (margin included, quiet zone white).
func rasterizeQRCode(matrix [][]bool, margin int, fg, bg theme.Color, pxPerModule int) *render.ImageBuf {
	n := len(matrix)
	total := n + margin*2
	buf, err := render.NewImageBuf(total*pxPerModule, total*pxPerModule, render.FormatRGBA8)
	if err != nil || buf == nil {
		return nil
	}
	fr, fg8, fb8 := toU8(fg), toU8g(fg), toU8b(fg)
	br, bg8, bb8 := toU8(bg), toU8g(bg), toU8b(bg)
	for y := 0; y < total*pxPerModule; y++ {
		for x := 0; x < total*pxPerModule; x++ {
			mr, mc := y/pxPerModule-margin, x/pxPerModule-margin
			dark := mr >= 0 && mr < n && mc >= 0 && mc < n && matrix[mr][mc]
			if dark {
				_ = buf.SetRGBA(x, y, fr, fg8, fb8, 255)
			} else {
				_ = buf.SetRGBA(x, y, br, bg8, bb8, 255)
			}
		}
	}
	return buf
}

func toU8(c theme.Color) uint8  { return uint8(math.Round(c.R * 255)) }
func toU8g(c theme.Color) uint8 { return uint8(math.Round(c.G * 255)) }
func toU8b(c theme.Color) uint8 { return uint8(math.Round(c.B * 255)) }

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runqrcodeSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G7-qrcode")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit qrcode — G7 matrix+covers", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	// Real code: antd home URL, boosted H, bordered 160.
	baseCtx := kit.DefaultScopeCtx()
	skinTokens := baseCtx.Theme
	skinTokens.ColorPrimary = theme.Hex("#722ed1")
	skinCtx := baseCtx.WithTheme(skinTokens)
	props := kit.DefaultQRCodeProps()
	props.Value = "https://ant.design"
	qr := kit.BuildQRCode(baseCtx, props)
	skinQR := kit.BuildQRCode(skinCtx, props)

	// Sibling hosts prove covers/icon/color.
	eprops := kit.DefaultQRCodeProps()
	eprops.Value = "https://ant.design"
	eprops.Status = kit.QRCodeStatusExpired
	expiredQR := kit.BuildQRCode(baseCtx, eprops)
	expiredQR.SetOnRefresh(func() {})
	lprops := kit.DefaultQRCodeProps()
	lprops.Value = "https://ant.design"
	lprops.Status = kit.QRCodeStatusLoading
	loadingQR := kit.BuildQRCode(baseCtx, lprops)
	sprops := kit.DefaultQRCodeProps()
	sprops.Value = "https://ant.design"
	sprops.Status = kit.QRCodeStatusScanned
	scannedQR := kit.BuildQRCode(baseCtx, sprops)
	iprops := kit.DefaultQRCodeProps()
	iprops.Value = "https://ant.design"
	iprops.Icon = "https://example.com/logo.png"
	iconQR := kit.BuildQRCode(baseCtx, iprops)
	cprops := kit.DefaultQRCodeProps()
	cprops.Value = "hi"
	cprops.Color, cprops.ColorSet = "#ff0000", true
	cprops.BgColor, cprops.BgColorSet = "#ffff00", true
	colorQR := kit.BuildQRCode(baseCtx, cprops)

	resolved := kit.ResolveQRCode(baseCtx.Theme, "", "")
	resolvedSkin := kit.ResolveQRCode(skinCtx.Theme, "", "")
	edge := kit.ResolveQRCodeSize(props)
	lay := kit.ComputeQRCodeLayout(edge, kit.ResolveQRCodePadding(true), true, 40, 40, iconQR.HasIcon())
	matrix := qr.Matrix()
	white := theme.Hex("#ffffff")
	img := rasterizeQRCode(matrix, 0, resolved.Module, white, 4)

	shell := wrkit.NewShell(winW, winH, "G7 qrcode — matrix plus covers", []string{
		"matrix: 25 modules finder ok",
		"boost: M lifts to H live",
		"right: expired loading scanned",
		"far right: reskinned holder",
		"bottom: icon color size live",
		"resize once, restore baseline",
		"5s run window",
	})

	// Main card: bordered 160 panel, matrix image, title.
	panel := rendering.NewAbsoluteBox(184, 210)
	panel.Background = &rendering.Color{R: resolved.RootBg.R, G: resolved.RootBg.G, B: resolved.RootBg.B, A: 1}
	panel.SetDebugName("g7-qr-panel")
	panel.SetRepaintBoundary(true)
	panel.Place(wrkit.Label("qrcode 160 bordered M", 12, 0.12, 0.14, 0.16), 12, 8)
	shell.Body.Place(panel, 24, 24)
	if img != nil {
		node := rendering.NewRenderImage(lay.Content.W, lay.Content.H)
		node.SetImage(img)
		node.SetDebugName("g7-qr-matrix")
		panel.Place(node, lay.Content.X, lay.Content.Y+26)
	}
	// Solid module swatch: exact module color (scaled matrix blurs).
	swatch := rendering.NewAbsoluteBox(24, 24)
	swatch.Background = &rendering.Color{R: resolved.Module.R, G: resolved.Module.G, B: resolved.Module.B, A: 1}
	swatch.SetDebugName("g7-qr-swatch")
	panel.Place(swatch, 12, 178)
	panel.Place(wrkit.Label(fmt.Sprintf("modules=%d level=%s", qr.Modules(), qr.UsedLevel()), 10, 0.30, 0.32, 0.40), 44, 184)
	// Cover cards: expired/loading/scanned each on its own host.
	coverCard := rendering.NewAbsoluteBox(280, 150)
	coverCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	coverCard.SetDebugName("g7-qr-covers")
	coverCard.SetRepaintBoundary(true)
	shell.Body.Place(coverCard, 224, 24)
	coverCard.Place(wrkit.Label("covers expired loading scanned", 11, 0.62, 0.72, 0.85), 10, 8)
	coverCard.Place(wrkit.Label("expired: "+expiredQR.CoverText(), 10, 0.55, 0.65, 0.78), 10, 32)
	coverCard.Place(wrkit.Label(fmt.Sprintf("loading spin=%.0f cover=%v", loadingQR.SpinAngle(), loadingQR.HasCover()), 10, 0.55, 0.65, 0.78), 10, 54)
	coverCard.Place(wrkit.Label("scanned: "+scannedQR.CoverText(), 10, 0.55, 0.65, 0.78), 10, 76)
	coverCard.Place(wrkit.Label(fmt.Sprintf("refresh once=%v", expiredQR.ClickRefresh()), 10, 0.55, 0.65, 0.78), 10, 98)
	_ = loadingQR
	// Icon + color + size card.
	featCard := rendering.NewAbsoluteBox(280, 150)
	featCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	featCard.SetDebugName("g7-qr-feats")
	featCard.SetRepaintBoundary(true)
	shell.Body.Place(featCard, 224, 186)
	featCard.Place(wrkit.Label("icon color size live", 11, 0.62, 0.72, 0.85), 10, 8)
	featCard.Place(wrkit.Label(fmt.Sprintf("icon=%v 40x40", iconQR.HasIcon()), 10, 0.55, 0.65, 0.78), 10, 32)
	featCard.Place(wrkit.Label(fmt.Sprintf("color modules=%d", colorQR.Modules()), 10, 0.55, 0.65, 0.78), 10, 54)
	featCard.Place(wrkit.Label("size 160 pad 12 r8", 10, 0.55, 0.65, 0.78), 10, 76)
	featCard.Place(wrkit.Label(fmt.Sprintf("empty=0 values=%d", len(iconQR.Values())), 10, 0.55, 0.65, 0.78), 10, 98)
	cS := rendering.NewAbsoluteBox(260, 130)
	cS.Background = &rendering.Color{R: resolvedSkin.RootBg.R, G: resolvedSkin.RootBg.G, B: resolvedSkin.RootBg.B, A: 1}
	cS.SetDebugName("g7-qr-reskin")
	cS.SetRepaintBoundary(true)
	cS.Place(wrkit.Label("reskin static #722ed1", 12, 0.12, 0.14, 0.16), 12, 10)
	cS.Place(wrkit.Label(skinQR.HolderContent(), 10, 0.30, 0.22, 0.55), 12, 36)
	cS.Place(wrkit.Label("static eats theme", 10, 0.30, 0.32, 0.40), 12, 58)
	cS.Place(wrkit.Label(fmt.Sprintf("skin modules=%d", skinQR.Modules()), 10, 0.30, 0.32, 0.40), 12, 80)
	shell.Body.Place(cS, 524, 24)
	capNote := rendering.NewAbsoluteBox(280, 130)
	capNote.Background = &rendering.Color{R: noteBG[0], G: noteBG[1], B: noteBG[2], A: 1}
	capNote.SetDebugName("g7-qr-cap")
	capNote.Place(wrkit.Label("skip2 backend swappable", 11, 0.62, 0.72, 0.85), 8, 8)
	capNote.Place(wrkit.Label("finder dark white dark", 10, 0.55, 0.65, 0.78), 8, 30)
	capNote.Place(wrkit.Label("same value same code", 10, 0.55, 0.65, 0.78), 8, 52)
	capNote.Place(wrkit.Label(fmt.Sprintf("backend=%s", qr.Generate().Name()), 10, 0.55, 0.65, 0.78), 8, 74)
	shell.Body.Place(capNote, 524, 170)
	// Margin + excavate card: margin-2 raster and icon-dug raster prove
	// the draw-layer helpers on live matrices.
	marginCard := rendering.NewAbsoluteBox(300, 190)
	marginCard.Background = &rendering.Color{R: dimBG[0], G: dimBG[1], B: dimBG[2], A: 1}
	marginCard.SetDebugName("g7-qr-margin")
	marginCard.SetRepaintBoundary(true)
	shell.Body.Place(marginCard, 24, 250)
	marginCard.Place(wrkit.Label("margin 2 excavate live", 11, 0.62, 0.72, 0.85), 10, 8)
	helloMatrix, _ := kit.DefaultQRCodeGenerateConfig().Encode("hello", kit.QRErrorLevelM)
	if len(helloMatrix) > 0 {
		mimg := rasterizeQRCode(helloMatrix, 2, resolved.Module, white, 3)
		if mimg != nil {
			mnode := rendering.NewRenderImage(75, 75)
			mnode.SetImage(mimg)
			mnode.SetDebugName("g7-qr-margin-img")
			marginCard.Place(mnode, 12, 32)
		}
		marginCard.Place(wrkit.Label(fmt.Sprintf("margin2 edge=%d", kit.QRCodePaddedSize(len(helloMatrix), 2)), 10, 0.55, 0.65, 0.78), 95, 40)
		marginCard.Place(wrkit.Label("origin shifts 2mod", 10, 0.55, 0.65, 0.78), 95, 62)
		dug := kit.ExcavateQRCodeIcon(helloMatrix, (63-15)/2, (63-15)/2, 15, 15, 3)
		dimg := rasterizeQRCode(dug, 0, resolved.Module, white, 3)
		if dimg != nil {
			dnode := rendering.NewRenderImage(63, 63)
			dnode.SetImage(dimg)
			dnode.SetDebugName("g7-qr-dug-img")
			marginCard.Place(dnode, 12, 115)
		}
		cleared := 0
		for r := range dug {
			for c := range dug[r] {
				if helloMatrix[r][c] && !dug[r][c] {
					cleared++
				}
			}
		}
		marginCard.Place(wrkit.Label(fmt.Sprintf("dug 5x5 clears %d", cleared), 10, 0.55, 0.65, 0.78), 85, 125)
		marginCard.Place(wrkit.Label("finder survives", 10, 0.55, 0.65, 0.78), 85, 147)
	}

	resizeEvents := 0

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit qrcode: close (%s)\n", win.Backend())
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
		shell.UpdateHUD("G7-qrcode", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d modules=%d", snapH.PaintCount, app.PresentCount(), qr.Modules()),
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

	fmt.Fprintf(os.Stderr, "kit qrcode: OK presents=%d elapsed=%.1fs\n", app.PresentCount(), time.Since(t0).Seconds())
}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}
