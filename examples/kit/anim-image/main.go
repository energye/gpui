//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// kit anim-image 真窗：动图组件（kit.BuildAnimatedImage）的原子验证窗。
//
// 只用组件公开 API 与控制动词（Play/Pause/SeekFrame/SetSpeed），组件行为一概
// 不在示例里实现。三张卡各摆一份循环档位不同的演示数据（无限循环 / 额外一轮 /
// 播完即停），覆盖容器的三种循环真值；键盘是控制面板（空格=全体播放/暂停，
// s=全体回到第 0 帧，x=全体 1x/2x 倍速切换）。
//
// RUN_SECONDS=N：真窗跑 N 秒后正常退出，键盘控制面板照常可用。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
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

const (
	winW, winH = 1280.0, 800.0
	// 素材正本（批 1b 网格片）：真窗运行目录是仓库根。
	sampleDir = "render/testdata/imgfmt"
)

var clearBG = [3]float64{0.08, 0.09, 0.11}

type ticker struct{ on func(dt float64) }

func (t *ticker) Tick(dt float64) bool {
	if t.on != nil {
		t.on(dt)
	}
	return true
}

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runanimimageSpecAuto(*themeName, os.Stdout))
	}
	secs, secsSet := wrkit.RunSecondsOpt()
	if secsSet {
		wrkit.RequireMinRun(secs, "G5-anim-image")
	}
	if _, _, errFace := wrkit.EnsureUIFace(); errFace != nil {
		fmt.Fprintln(os.Stderr, "wrkit: font:", errFace)
	}

	var proc scheduler.ProcessTracker
	proc.Start()

	win, err := platform.Open(platform.Options{Width: winW, Height: winH,
		Title: "gpui kit anim-image — G5 paced playback", Decorations: true, Resizable: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: window open (needs_gpu_window):", err)
		os.Exit(1)
	}
	host := win.Host()
	ctl := win.Controls()

	ctx := kit.DefaultScopeCtx()
	// 演示数据：三种循环档（容器真值），组件不改写循环语义。
	cards := map[string]*demoCard{}
	for _, spec := range []struct {
		key, file, title string
	}{
		{"keep", "gif_keep.gif", "loop forever (repetition<0)"},
		{"prev", "gif_restore_prev.gif", "restore-previous, 2 plays"},
		{"once", "gif_once.gif", "play once (repetition=0)"},
	} {
		anim, err := render.LoadAnimatedImage(filepath.Join(sampleDir, spec.file))
		if err != nil {
			fmt.Fprintln(os.Stderr, "FAIL: animated sample:", spec.file, err)
			os.Exit(1)
		}
		cards[spec.key] = newDemoCard(ctx, spec.title, anim, len(cards))
	}

	shell := wrkit.NewShell(winW, winH, "G5 anim-image — paced playback", []string{
		"left: keep (loop forever)",
		"mid: restore-previous (2 plays)",
		"right: once (single play)",
		"keys: space=play/pause s=seek0 x=speed",
	})

	for _, c := range []*demoCard{cards["keep"], cards["prev"], cards["once"]} {
		shell.Body.Place(c.panel, c.slotX, 60)
	}

	// 逻辑探针：运行期内 keep 卡推进过、once 卡播完自停（组件契约的可观察面）。
	keepMaxFrame, oncePlaying := 0, false
	started := false
	speed2x := false

	app := embedder.NewPipelineApp(host, shell.Root, embedder.PipelineOptions{
		ClearR: clearBG[0], ClearG: clearBG[1], ClearB: clearBG[2], ClearA: 1,
		RunFor: time.Duration(secs) * time.Second,
		WarmUp: true,
		OnEvent: func(ev platform.Event) {
			switch ev.Type {
			case platform.EventClose:
				fmt.Fprintf(os.Stderr, "kit anim-image: close (%s)\n", win.Backend())
			case platform.EventKey:
				// 控制面板：键盘 → 组件控制动词（不实现任何组件行为）；
				// 人工窗把收到的真控制动词打进日志并改标题显示状态。
				switch string(ev.Rune) {
				case " ":
					toggleAll(cards)
					fmt.Fprintln(os.Stderr, "kit anim-image: key space → play/pause all")
				case "s":
					seekAll(cards, 0)
					fmt.Fprintln(os.Stderr, "kit anim-image: key s → seek all to frame 0")
				case "x":
					speed2x = !speed2x
					v := 1.0
					if speed2x {
						v = 2.0
					}
					for _, c := range cards {
						c.box.Inst.SetSpeed(v)
					}
					fmt.Fprintf(os.Stderr, "kit anim-image: key x → speed %vx\n", int(v))
				}
				if ctl != nil {
					kf := cards["keep"].box.Inst
					sp := 1
					if speed2x {
						sp = 2
					}
					ctl.SetTitle(fmt.Sprintf("anim-image playing=%v keep=%d once=%d speed=%dx",
						kf.Playing(), kf.FrameIndex(), cards["once"].box.Inst.FrameIndex(), sp))
				}
			}
		},
	})
	app.SetPresentPolicy(scheduler.PresentPolicyFullPaint)

	var elapsed float64
	app.Scheduler().Tickers().Add(&ticker{on: func(dt float64) {
		elapsed += dt
		// 启动后自动播放（一次性——反复 Play 会把播完自停的卡复活）。
		if !started && elapsed >= 0.2 {
			started = true
			for _, c := range cards {
				c.box.Inst.Play()
			}
		}
		if keep := cards["keep"].box.Inst.FrameIndex(); keep > keepMaxFrame {
			keepMaxFrame = keep
		}
		oncePlaying = cards["once"].box.Inst.Playing()
		app.ScheduleFrame()
		proc.Sample()
		shell.NoteHUDTick(dt)
		snapH := app.Metrics().Snapshot()
		gateOK := snapH.BoundarySkip >= 0 && snapH.PaintCount > 0
		shell.UpdateHUD("G5-anim-image", wrkit.PhaseSteady, app, gateOK,
			fmt.Sprintf("paint=%d presents=%d keep_frame=%d once_playing=%v",
				snapH.PaintCount, app.PresentCount(), keepMaxFrame, oncePlaying),
			fmt.Sprintf("speed2x=%v t=%.1f", speed2x, elapsed))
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
	// 释放组件借宿主装上的解码器（资源谁建谁放）。
	for _, c := range cards {
		c.box.Inst.Release()
	}
	fmt.Fprintf(os.Stderr, "kit anim-image: run done presents=%d keep_frame=%d elapsed=%.1fs\n",
		app.PresentCount(), keepMaxFrame, elapsedSec)
}

const (
	titleOff  = 26.0
	cardW     = 240.0
	cardImgH  = 180.0
	cardSlotW = 60.0
)

// demoCard 是一张演示卡：卡底板 + 标题 + 组件宿主。卡与标题是窗的摆法；
// 行为全部在组件里。
type demoCard struct {
	panel *rendering.AbsoluteBox
	box   *kit.AnimatedImageBox
	slotX float64
}

func newDemoCard(ctx kit.ScopeCtx, title string, anim *render.AnimatedImage, slot int) *demoCard {
	w, h := anim.Canvas()
	scale := cardImgH / float64(h)
	imgW := float64(w) * scale
	box := kit.BuildAnimatedImage(ctx, anim, kit.DefaultAnimatedImageProps(imgW, cardImgH))

	panel := rendering.NewAbsoluteBox(cardW, titleOff+cardImgH+30)
	panel.Background = &rendering.Color{R: 0.12, G: 0.13, B: 0.16, A: 1}
	panel.SetDebugName("g5-anim-card")
	panel.SetRepaintBoundary(true)
	panel.Place(wrkit.Label(title, 11, 0.62, 0.72, 0.85), 8, 7)
	panel.Place(box.Node, (cardW-imgW)/2, titleOff)
	return &demoCard{panel: panel, box: box, slotX: cardSlotW + float64(slot)*(cardW+cardSlotW)}
}

// toggleAll / seekAll 是控制动词的扇出：示例只调组件公开 API。
func toggleAll(cards map[string]*demoCard) {
	for _, c := range cards {
		if c.box.Inst.Playing() {
			c.box.Inst.Pause()
		} else {
			c.box.Inst.Play()
		}
	}
}

func seekAll(cards map[string]*demoCard, i int) {
	for _, c := range cards {
		_ = c.box.Inst.SeekFrame(i)
	}
}
