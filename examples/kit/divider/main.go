// Command divider is the F1 Divider showcase window: the eight non-debug
// antd demos, each with title/description/usage/demo, in one scroll page.
//
//	go run ./examples/kit/divider
//	GPUI_SNAPSHOT=tmp/divider.png RUN_SECONDS=5 go run ./examples/kit/divider
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"

	_ "github.com/energye/gpui/render/gpu"
)

const windowW, windowH = 1200, 800

func main() {
	auto := flag.Bool("auto-only", false, "gate mode: 6s, JSON on stdout")
	specAuto := flag.Bool("spec-auto", false, "headless spec matrix verification (JSON verdict on stdout)")
	snapshot := flag.String("snapshot", os.Getenv("GPUI_SNAPSHOT"), "save final frame PNG")
	flag.Parse()
	if *specAuto {
		os.Exit(runSpecAuto(filepath.Join("examples", "kit", "divider", "spec.json"), os.Stdout))
	}
	if *auto && *snapshot == "" {
		*snapshot = filepath.Join("examples", "kit", "divider", "testdata", "showcase_divider.png")
	}
	secs := 0
	if *auto {
		secs = 6
	} else if v := os.Getenv("RUN_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			secs = n
		}
	}
	cfg := kit.AppConfig{Name: "kit-divider", Theme: themeFor(os.Getenv("THEME"))}
	if secs > 0 {
		cfg.RunFor = time.Duration(secs) * time.Second
	}
	if *snapshot != "" {
		cfg.SnapshotPath = *snapshot
	}
	var finalStats kit.FrameStats
	var winRef *kit.Window
	cfg.OnExit = func(*kit.App) {
		if winRef != nil {
			finalStats = winRef.FrameStats()
		}
	}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit divider — 8 official demos",
		Width:       windowW,
		Height:      windowH,
		Decorations: true,
		Resizable:   true,
	}, dividerPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "divider: window:", err)
		os.Exit(1)
	}
	winRef = win
	if *auto {
		go func() { autoIdle <- probeIdleFrames(win, 1500*time.Millisecond, 1000*time.Millisecond) }()
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "divider: run:", err)
		os.Exit(1)
	}
	if *auto {
		ev := runEvidence(*snapshot)
		if finalStats.Frames == 0 && finalStats.Presents == 0 && finalStats.Schedules == 0 {
			finalStats = win.FrameStats()
		}
		ev.Frames, ev.Presents, ev.Schedules = finalStats.Frames, finalStats.Presents, finalStats.Schedules
		select {
		case idle := <-autoIdle:
			ev.IdleFrames, ev.IdlePresents, ev.IdleSchedules = idle.frames, idle.presents, idle.schedules
			if idle.frames != 0 || idle.presents != 0 || idle.schedules != 0 {
				ev.OK = false
			}
		case <-time.After(2 * time.Second):
			ev.OK = false
		}
		raw, _ := json.Marshal(ev)
		fmt.Println(string(raw))
		if !ev.OK {
			os.Exit(1)
		}
		return
	}
	raw, _ := json.Marshal(map[string]any{"ability": "F1-divider", "ok": true, "demos": 8})
	fmt.Println(string(raw))
}

func themeFor(name string) theme.Tokens {
	switch name {
	case "dark":
		t := theme.DefaultTokens()
		t.ColorBgContainer = theme.Hex("#141414")
		t.ColorText = theme.RGBA(255, 255, 255, 0.85)
		t.ColorTextHeading = theme.RGBA(255, 255, 255, 0.92)
		t.ColorTextSecondary = theme.RGBA(255, 255, 255, 0.65)
		t.ColorTextTertiary = theme.RGBA(255, 255, 255, 0.45)
		t.ColorBorderSecondary = theme.RGBA(255, 255, 255, 0.12)
		t.ColorSplit = theme.RGBA(255, 255, 255, 0.12)
		t.ColorLink = theme.Hex("#69b1ff")
		t.ColorFillTertiary = theme.RGBA(255, 255, 255, 0.04)
		return t
	case "compact":
		t := theme.DefaultTokens()
		t.FontSize = 12
		t.FontSizeLG = 14
		t.Margin = 12
		t.MarginLG = 18
		t.MarginXS = 6
		return t
	default:
		return theme.DefaultTokens()
	}
}

var autoIdle = make(chan idleSample, 1)

type dividerPage struct{}

func (dividerPage) Build(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	w := windowW
	if win := ctx.Window(); win != nil {
		if cw, _ := win.Size(); cw > 0 {
			w = cw
		}
	}
	pageW := float64(w) - 48
	if pageW < 200 {
		pageW = 200
	}
	body := kit.ColumnSpacing(22,
		dividerSection(t, "水平分割线",
			"默认为水平分割线，可在中间加入文字。",
			`kit.Divider(kit.DefaultDividerProps())`,
			kit.ColumnSpacing(8,
				paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
				kit.Divider(kit.DefaultDividerProps()),
				paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
				kit.Divider(kit.DividerProps{Variant: kit.DividerDashed}),
				paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
			)),
		dividerSection(t, "带文字的分割线",
			"分割线中带有文字，可以用 titlePlacement 指定文字位置。",
			`kit.Divider(kit.DividerProps{Children: "Text"})`,
			withTextDemo(t)),
		dividerSection(t, "设置分割线的间距大小",
			"间距的大小。",
			`kit.Divider(kit.DividerProps{Size: kit.DividerSizeSmall})`,
			sizeDemo(t)),
		dividerSection(t, "分割文字使用正文样式",
			"使用 plain 可以设置为更轻量的分割文字样式。",
			`kit.Divider(kit.DividerProps{Children: "Text", Plain: true})`,
			plainDemo(t)),
		dividerSection(t, "垂直分割线",
			"使用 orientation=\"vertical\" 或者 vertical 设置为行内的垂直分割线。",
			`kit.Divider(kit.DividerProps{Orientation: kit.DividerVertical})`,
			verticalDemo(t)),
		dividerSection(t, "样式自定义",
			"测试一些 style 修改样式的行为。",
			`kit.Divider(kit.DividerProps{Styles: kit.DividerStyles{Root: ...}})`,
			customizeDemo(t)),
		dividerSection(t, "变体",
			"分隔线默认为 solid（实线）变体。您可以将其更改为 dashed（虚线）或 dotted（点线）。",
			`kit.Divider(kit.DividerProps{Variant: kit.DividerDotted})`,
			variantDemo(t)),
		dividerSection(t, "自定义语义结构的样式和类",
			"通过 classNames 和 styles 传入对象/函数可以自定义分割线的语义化结构样式。",
			`kit.Divider(kit.DividerProps{Styles: ..., ClassNames: ...})`,
			styleClassDemo(t)),
	)
	return kit.Padding(kit.EdgeInsetsAll(24),
		kit.ScrollView(kit.SizedBox(pageW, 0, body)),
	)
}

func dividerSection(t theme.Tokens, title, desc, code string, demo kit.Widget) kit.Widget {
	return kit.ColumnSpacing(6,
		kit.Text(title, kit.TextSize(13), kit.TextColor(t.ColorTextHeading)),
		kit.Text(desc, kit.TextSize(11), kit.TextColor(t.ColorTextSecondary)),
		codeBlock(t, code),
		demo,
	)
}

func codeBlock(t theme.Tokens, code string) kit.Widget {
	return kit.DecoratedBox(kit.PrimDecorSpec{
		Bg:          t.ColorFillTertiary,
		Border:      t.ColorBorderSecondary,
		BorderWidth: 1,
		Radius:      4,
	}, kit.Padding(kit.EdgeInsetsSymmetric(6, 4),
		kit.Text(code, kit.TextSize(11), kit.TextFamily("monospace"), kit.TextColor(t.ColorTextSecondary)),
	))
}

func paragraph(t theme.Tokens, s string) kit.Widget {
	return kit.Text(s, kit.TextSize(14), kit.TextColor(t.ColorText))
}

func withTextDemo(t theme.Tokens) kit.Widget {
	margin0 := 0.0
	margin50 := 50.0
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Text"}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Left Text", TitlePlacement: kit.DividerTitleStart}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Right Text", TitlePlacement: kit.DividerTitleEnd}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Left Text margin with 0", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Content: kit.DividerStyleOverride{ContentMargin: &margin0}}}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Right Text margin with 50px", TitlePlacement: kit.DividerTitleEnd,
			Styles: kit.DividerStyles{Content: kit.DividerStyleOverride{ContentMargin: &margin50}}}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	)
}

func sizeDemo(t theme.Tokens) kit.Widget {
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Size: kit.DividerSizeSmall}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Size: kit.DividerSizeMedium}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Size: kit.DividerSizeLarge}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	)
}

func plainDemo(t theme.Tokens) kit.Widget {
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Text", Plain: true}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Left Text", Plain: true, TitlePlacement: kit.DividerTitleStart}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Right Text", Plain: true, TitlePlacement: kit.DividerTitleEnd}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	)
}

func verticalDemo(t theme.Tokens) kit.Widget {
	return kit.RowSpacing(8,
		kit.Text("Text", kit.TextSize(14), kit.TextColor(t.ColorText)),
		kit.Divider(kit.DividerProps{Orientation: kit.DividerVertical}),
		kit.Text("Link", kit.TextSize(14), kit.TextColor(t.ColorLink)),
		kit.Divider(kit.DividerProps{Vertical: true, VerticalSet: true}),
		kit.Text("Link", kit.TextSize(14), kit.TextColor(t.ColorLink)),
	)
}

func customizeDemo(t theme.Tokens) kit.Widget {
	green := theme.Hex("#7cb305")
	bg := theme.RGBA(0, 255, 0, 0.05)
	h60 := 60.0
	return kit.ColumnSpacing(8,
		kit.Divider(kit.DividerProps{Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{
			LineColor: &green, LineWidth: floatPtr(2)}}}),
		kit.Divider(kit.DividerProps{Variant: kit.DividerDashed,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}),
		kit.Divider(kit.DividerProps{Children: "Text", Variant: kit.DividerDashed,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}),
		kit.RowSpacing(8,
			kit.Divider(kit.DividerProps{Orientation: kit.DividerVertical,
				Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green, Height: &h60}}}),
			kit.Divider(kit.DividerProps{Orientation: kit.DividerVertical, Variant: kit.DividerDashed,
				Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green, Height: &h60}}}),
		),
		kit.Divider(kit.DividerProps{Children: "Text", TitlePlacement: kit.DividerTitleStart,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{Background: &bg}}}),
	)
}

func variantDemo(t theme.Tokens) kit.Widget {
	green := theme.Hex("#7cb305")
	return kit.ColumnSpacing(8,
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Solid",
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Dotted", Variant: kit.DividerDotted,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
		kit.Divider(kit.DividerProps{Children: "Dashed", Variant: kit.DividerDashed, Dashed: true,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{LineColor: &green}}}),
		paragraph(t, "Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	)
}

func styleClassDemo(t theme.Tokens) kit.Widget {
	blue := theme.Hex("#1677ff")
	opacity := 0.85
	smallOpacity := 0.6
	smallBg := theme.Hex("#fafafa")
	smallBorder := theme.Hex("#d9d9d9")
	return kit.ColumnSpacing(8,
		kit.Divider(kit.DividerProps{Children: "classNames Object",
			ClassNames: map[string]string{"root": "demo-divider-root", "content": "demo-divider-content", "rail": "demo-divider-rail"}}),
		kit.Divider(kit.DividerProps{Children: "classNames Function", TitlePlacement: kit.DividerTitleStart,
			ClassNames: map[string]string{"root": "demo-divider-root--start"}}),
		kit.Divider(kit.DividerProps{Children: "styles Object",
			Styles: kit.DividerStyles{
				Root:    kit.DividerStyleOverride{LineColor: &blue, LineWidth: floatPtr(2), LineStyle: variantPtr(kit.DividerDashed)},
				Content: kit.DividerStyleOverride{ContentColor: &blue},
				Rail:    kit.DividerStyleOverride{Opacity: &opacity},
			}}),
		kit.Divider(kit.DividerProps{Children: "styles Function", Size: kit.DividerSizeSmall,
			Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{
				Background: &smallBg, LineColor: &smallBorder, Opacity: &smallOpacity}}}),
	)
}

func floatPtr(v float64) *float64 { return &v }

func variantPtr(v kit.DividerVariant) *kit.DividerVariant { return &v }
