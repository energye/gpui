// Command hello is the first UI-kit user-facing sample: create an app,
// open one window, use built-in widgets, and write a StatefulWidget.
//
//	go run ./examples/kit/hello
//	RUN_SECONDS=5 go run ./examples/kit/hello
//
// Only ui/kit (plus theme data and the backend registration blank import);
// no platform/embedder/rendering/scheduler.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"

	_ "github.com/energye/gpui/render/gpu"
)

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON) — v2 重认证车道")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	if *specAuto {
		os.Exit(runhelloSpecAuto(*themeName, os.Stdout))
	}

	secs := 0
	if v := os.Getenv("RUN_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			secs = n
		}
	}

	cfg := kit.AppConfig{Name: "kit-hello"}
	if secs > 0 {
		cfg.RunFor = time.Duration(secs) * time.Second
	}

	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit hello — 只 import ui/kit",
		Width:       800,
		Height:      600,
		Decorations: true,
		Resizable:   true,
	}, &Hello{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "hello: window:", err)
		os.Exit(1)
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "hello: run:", err)
		os.Exit(1)
	}

	stats := win.FrameStats()
	fmt.Fprintf(os.Stderr, "kit hello: OK seconds=%d presents=%d frames=%d\n", secs, stats.Presents, stats.Frames)
}

type Hello struct{}

func (h *Hello) CreateState() kit.State {
	return &helloState{}
}

type helloState struct {
	kit.StateBase
	count int
	dark  bool
}

func (s *helloState) tap() {
	s.SetState(func() { s.count++ })
}

func (s *helloState) toggle() {
	s.SetState(func() {
		s.dark = !s.dark
		ctx := s.Context()
		if ctx == nil {
			return
		}
		if s.dark {
			ctx.App().SetTheme(darkTheme())
		} else {
			ctx.App().SetTheme(theme.DefaultTokens())
		}
	})
}

func (s *helloState) Build(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	cardBg := t.ColorBgContainer
	if s.dark {
		cardBg = t.ColorBgSpotlight
	}
	return kit.Padding(kit.EdgeInsetsAll(24),
		kit.Center(kit.ColumnSpacingMin(12,
			kit.Text("Hello gpui", kit.TextSize(32), kit.TextColor(t.ColorTextHeading)),
			kit.Text("只 import ui/kit：创建应用、开窗口、用组件、写 StatefulWidget。", kit.TextColor(t.ColorTextSecondary)),
			kit.GestureDetector(kit.GestureDetectorProps{
				OnTap:     s.tap,
				Focusable: true,
				Label:     "increment",
			}, kit.DecoratedBox(kit.PrimDecorSpec{
				Bg:          cardBg,
				Border:      t.ColorBorderSecondary,
				BorderWidth: 1,
				Radius:      8,
			}, kit.Padding(kit.EdgeInsetsSymmetric(16, 10),
				kit.Text(fmt.Sprintf("点击 +1（当前 %d）", s.count), kit.TextColor(t.ColorText)),
			))),
			kit.GestureDetector(kit.GestureDetectorProps{
				OnTap:     s.toggle,
				Focusable: true,
				Label:     "toggle theme",
			}, kit.Text("切换主题（当前 "+themeName(s.dark)+"）", kit.TextColor(t.ColorLink))),
			kit.Text("改窗口大小：内容居中，回基线不错位。", kit.TextColor(t.ColorTextTertiary)),
		)),
	)
}

func themeName(dark bool) string {
	if dark {
		return "dark"
	}
	return "default"
}

func darkTheme() theme.Tokens {
	t := theme.DefaultTokens()
	t.ColorBgContainer = theme.Hex("#141414")
	t.ColorText = theme.RGBA(255, 255, 255, 0.85)
	t.ColorTextHeading = theme.RGBA(255, 255, 255, 0.92)
	t.ColorTextSecondary = theme.RGBA(255, 255, 255, 0.65)
	t.ColorTextTertiary = theme.RGBA(255, 255, 255, 0.45)
	t.ColorBorderSecondary = theme.RGBA(255, 255, 255, 0.12)
	t.ColorLink = theme.Hex("#69b1ff")
	return t
}
