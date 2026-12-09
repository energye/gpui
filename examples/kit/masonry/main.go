//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

// Masonry 示例窗：doc 标准窗 + 5 官方非 debug demo 卡 + 审计接线。
//
//	go run ./examples/kit/masonry [-spec-auto|--audit|-fp baseline|check] [-theme ...]

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/internal/doc"
	"github.com/energye/gpui/render"
	_ "github.com/energye/gpui/render/gpu"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
	"github.com/energye/gpui/uitest"
	"github.com/energye/gpui/uitest/fingerprint"
)

const windowW, windowH = 1200, 800

const (
	msBasic      = "基础用法"
	msResponsive = "响应式"
	msImage      = "图片"
	msDynamic    = "动态更新"
	msFresh      = "持续监听"
)

var (
	msDynamicCount = 6
	msRespBreak    = "lg"
	msLayoutSig    = ""
	msFreshGrow    bool
	msPlacements   = map[string][]kit.MasonryPlacement{}
)

func msGradient(w, h int, r1, g1, b1, r2, g2, b2 float64) *render.ImageBuf {
	buf, err := render.NewImageBuf(w, h, render.FormatRGBA8)
	if err != nil {
		return nil
	}
	data := buf.Data()
	stride := buf.Stride()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w-1)
			off := y*stride + x*4
			data[off] = byte((r1 + (r2-r1)*t) * 255)
			data[off+1] = byte((g1 + (g2-g1)*t) * 255)
			data[off+2] = byte((b1 + (b2-b1)*t) * 255)
			data[off+3] = 255
		}
	}
	return buf
}

func msHeights(n int) []float64 {
	base := []float64{120, 90, 150, 80, 110, 140, 70, 100, 130, 60, 160, 95}
	out := make([]float64, n)
	for i := range out {
		out[i] = base[i%len(base)]
	}
	return out
}

func msItems(id string, n int, render func(i int, h float64) kit.Widget) []kit.MasonryItem {
	hs := msHeights(n)
	items := make([]kit.MasonryItem, 0, n)
	for i := 0; i < n; i++ {
		idx, h := i, hs[i]
		items = append(items, kit.MasonryItem{Key: fmt.Sprintf("%s-%d", id, i+1), Height: h,
			Render: func(it kit.MasonryItem) kit.Widget {
				return kit.TrackedRect("ms-"+id+"#item-"+(itoa(idx+1)), render(idx, h))
			}})
	}
	return items
}

func itoa(i int) string { return fmt.Sprintf("%d", i) }

func msTile(ctx kit.BuildContext, label string, h float64) kit.Widget {
	return kit.DecoratedBox(kit.PrimDecorSpec{Bg: ctx.Theme().ColorFillAlter, Border: ctx.Theme().ColorBorderSecondary, BorderWidth: 1},
		kit.Center(kit.Text(label, kit.TextSize(14), kit.TextColor(ctx.Theme().ColorText))))
}

func msPageMeta(ctx kit.BuildContext) doc.Meta {
	return doc.Meta{
		ID: "masonry", Title: "Masonry 瀑布流",
		What: []string{
			"瀑布流布局（对齐 antd Masonry 6.5.1：最短列分配 + gutter + 断点列 + onLayoutChange）",
			"项高度显式（官方自动测量 + ResizeObserver 挂账 DIFF-002）；item.column 可强制列",
			"纯 Widget 组合（Stack+Positioned），无新引擎节点；列宽 = (width - gapX×(n-1))/n",
			"未实现：fresh 尺寸监听/classNames/styles（C11）",
		},
		Demos: []doc.Demo{
			{Title: msBasic, Note: "官方 basic：3 列 12 项最短列分配。", Build: func(ctx kit.BuildContext) kit.Widget {
				return msMount{fn: func(ctx kit.BuildContext, refresh func()) kit.Widget { return msRow(ctx, msBasic) }}
			}},
			{Title: msResponsive, Note: "官方 responsive：断点切换列数（md/lg）。", Build: func(ctx kit.BuildContext) kit.Widget { return msMount{fn: msResp} }},
			{Title: msImage, Note: "官方 image：图片项（内存缓冲）。", Build: func(ctx kit.BuildContext) kit.Widget {
				return msMount{fn: func(ctx kit.BuildContext, refresh func()) kit.Widget { return msImg(ctx) }}
			}},
			{Title: msDynamic, Note: "官方 dynamic：按钮新增项（列高重排）。", Build: func(ctx kit.BuildContext) kit.Widget { return msMount{fn: msDyn} }},
			{Title: msFresh, Note: "官方 fresh：自动测高 + 点击增高后重新测量重排。", Build: func(ctx kit.BuildContext) kit.Widget { return msMount{fn: msFreshDemo} }},
		},
		API: masonryAPITable(),
	}
}

type msMount struct {
	fn func(ctx kit.BuildContext, refresh func()) kit.Widget
}

func (m msMount) CreateState() kit.State { return &msMountState{m: m} }

type msMountState struct {
	kit.StateBase
	m msMount
}

func (s *msMountState) Build(ctx kit.BuildContext) kit.Widget {
	refresh := func() { s.SetState(func() {}) }
	msRefresh = refresh
	if s.m.fn == nil {
		return kit.SizedBox(0, 0, nil)
	}
	return s.m.fn(ctx, refresh)
}

func msRow(ctx kit.BuildContext, demo string) kit.Widget {
	p := kit.DefaultMasonryProps()
	p.Columns = 4 // 官方 basic：4 列
	p.GapX, p.GapY = 16, 16
	p.Width = 1136 // 官方 basic 容器宽（colW=(1136-48)/4=272）
	p.Items = msItems("basic", 12, func(i int, h float64) kit.Widget {
		return msTile(ctx, fmt.Sprintf("Item %d", i+1), h)
	})
	p.OnLayoutChange = func(ps []kit.MasonryPlacement) { msPlacements["basic"] = ps }
	return kit.TrackedRect("ms-basic", kit.Masonry(p))
}

func msResp(ctx kit.BuildContext, refresh func()) kit.Widget {
	p := kit.DefaultMasonryProps()
	p.ResponsiveColumns = map[string]int{"xs": 1, "sm": 2, "md": 3, "lg": 4}
	p.Breakpoint = msRespBreak
	p.GapX, p.GapY = 12, 12
	p.Width = 900
	p.Items = msItems("resp", 8, func(i int, h float64) kit.Widget {
		return msTile(ctx, fmt.Sprintf("Resp %d", i+1), h)
	})
	setBp := func(bp string) kit.Widget {
		return kit.TrackedRect("ms-resp#bp-"+bp, kit.Button(kit.ButtonProps{Title: bp, Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
			OnTap: func() { msRespBreak = bp; refresh() }}))
	}
	return kit.ColumnSpacing(8, kit.RowSpacing(8, setBp("xs"), setBp("md"), setBp("lg")),
		kit.TrackedRect("ms-resp", kit.Masonry(p)))
}

var msRefresh func() = func() {}

func msImg(ctx kit.BuildContext) kit.Widget {
	p := kit.DefaultMasonryProps()
	p.Columns = 3
	p.GapX, p.GapY = 16, 16
	p.Width = 900
	colors := [][3]float64{{0.4, 0.6, 1}, {1, 0.5, 0.3}, {0.3, 0.9, 0.5}, {0.9, 0.8, 0.2}, {0.6, 0.3, 0.9}, {0.2, 0.8, 0.8}}
	p.Items = msItems("img", 6, func(i int, h float64) kit.Widget {
		c := colors[i%len(colors)]
		ip := kit.DefaultImageProps()
		ip.SrcBuf = msGradient(160, int(h), c[0], c[1], c[2], c[0]*0.6, c[1]*0.6, c[2]*0.6)
		ip.Width = 280
		ip.TrackID = "ms-img#" + itoa(i+1)
		return kit.SizedBox(280, h, kit.Image(ip))
	})
	p.OnLayoutChange = func(ps []kit.MasonryPlacement) { msPlacements["img"] = ps }
	return kit.TrackedRect("ms-img", kit.Masonry(p))
}

func msDyn(ctx kit.BuildContext, refresh func()) kit.Widget {
	p := kit.DefaultMasonryProps()
	p.Columns = 3
	p.GapX, p.GapY = 16, 16
	p.Width = 900
	n := msDynamicCount
	p.Items = msItems("dyn", n, func(i int, h float64) kit.Widget { return msTile(ctx, fmt.Sprintf("Dyn %d", i+1), h) })
	p.OnLayoutChange = func(ps []kit.MasonryPlacement) { msPlacements["dyn"] = ps }
	btn := kit.TrackedRect("ms-dyn#add", kit.Button(kit.ButtonProps{Title: "Add item", Size: kit.ButtonSizeSmall, Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid,
		OnTap: func() { msDynamicCount++; refresh() }}))
	return kit.ColumnSpacing(8, kit.RowMin(btn), kit.TrackedRect("ms-dyn", kit.Masonry(p)))
}

func msFreshDemo(ctx kit.BuildContext, refresh func()) kit.Widget {
	p := kit.DefaultMasonryProps()
	p.Columns = 2
	p.GapX, p.GapY = 12, 12
	p.Width = 600
	p.Fresh = true
	hs := msHeights(6)
	if msFreshGrow {
		hs[0] += 60
	}
	items := make([]kit.MasonryItem, 0, len(hs))
	for i, h := range hs {
		i, h := i, h
		items = append(items, kit.MasonryItem{Key: fmt.Sprintf("fresh-%d", i+1),
			Render: func(it kit.MasonryItem) kit.Widget {
				// 内容高度显式，但 MasonryItem.Height=0 → 走自动测量链。
				return kit.SizedBox(0, h, kit.TrackedRect("ms-fresh#item-"+itoa(i+1), msTile(ctx, fmt.Sprintf("Fresh %d", i+1), h)))
			}})
	}
	p.Items = items
	p.OnLayoutChange = func(ps []kit.MasonryPlacement) { msPlacements["fresh"] = ps }
	grow := kit.TrackedRect("ms-fresh#grow", kit.Button(kit.ButtonProps{Title: "Grow item 1", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
		OnTap: func() { msFreshGrow = !msFreshGrow; refresh() }}))
	return kit.ColumnSpacing(8, kit.RowMin(grow), kit.TrackedRect("ms-fresh", kit.Masonry(p)))
}

func namespacedFacts(tokens theme.Tokens) map[string]any {
	out := map[string]any{}
	add := func(id string, p kit.MasonryProps) {
		cols := kit.MasonryColumns(p)
		out["ms."+id+".columns"] = cols
		out["ms."+id+".count"] = len(p.Items) + len(p.Children)
		pls, h := kit.MasonryLayout(p.Items, cols, p.GapX, p.GapY, kit.MasonryWidth(p))
		out["ms."+id+".height"] = h
		sig := ""
		for _, pl := range pls {
			if sig != "" {
				sig += ";"
			}
			sig += fmt.Sprintf("%s:%d", pl.Key, pl.Column)
		}
		out["ms."+id+".sig"] = sig
	}
	add("basic", msBasicProps(tokens))
	add("resp", msRespProps())
	add("img", msImgProps())
	add("dyn", msDynProps())
	add("fresh", msFreshProps())
	return out
}

func msBasicProps(tokens theme.Tokens) kit.MasonryProps {
	p := kit.DefaultMasonryProps()
	p.Columns = 4
	p.GapX, p.GapY = 16, 16
	p.Width = 1136
	p.Items = msItems("basic", 12, func(i int, h float64) kit.Widget { return kit.SizedBox(0, h, nil) })
	return p
}
func msRespProps() kit.MasonryProps {
	p := kit.DefaultMasonryProps()
	p.ResponsiveColumns = map[string]int{"xs": 1, "sm": 2, "md": 3, "lg": 4}
	p.Breakpoint = msRespBreak
	p.GapX, p.GapY = 12, 12
	p.Width = 900
	p.Items = msItems("resp", 8, func(i int, h float64) kit.Widget { return kit.SizedBox(0, h, nil) })
	return p
}
func msImgProps() kit.MasonryProps {
	p := kit.DefaultMasonryProps()
	p.Columns = 3
	p.GapX, p.GapY = 16, 16
	p.Width = 900
	p.Items = msItems("img", 6, func(i int, h float64) kit.Widget { return kit.SizedBox(0, h, nil) })
	return p
}
func msDynProps() kit.MasonryProps {
	p := kit.DefaultMasonryProps()
	p.Columns = 3
	p.GapX, p.GapY = 16, 16
	p.Width = 900
	p.Items = msItems("dyn", msDynamicCount, func(i int, h float64) kit.Widget { return kit.SizedBox(0, h, nil) })
	return p
}
func msFreshProps() kit.MasonryProps {
	p := kit.DefaultMasonryProps()
	p.Columns = 2
	p.GapX, p.GapY = 12, 12
	p.Width = 600
	p.Fresh = true
	hs := msHeights(6)
	if msFreshGrow {
		hs[0] += 60
	}
	items := make([]kit.MasonryItem, 0, len(hs))
	for i, h := range hs {
		items = append(items, kit.MasonryItem{Key: fmt.Sprintf("fresh-%d", i+1), Height: h})
	}
	p.Items = items
	return p
}

type headlessController struct {
	tokens  theme.Tokens
	refresh func()
}

func (c headlessController) Facts() map[string]any            { return namespacedFacts(c.tokens) }
func (c headlessController) ScrollY() float64                 { return 0 }
func (c headlessController) InjectPointer(input.PointerEvent) {}
func (c headlessController) InjectKey(input.KeyEvent)         {}

type realController struct {
	win    *kit.Window
	tokens theme.Tokens
}

func (c realController) Facts() map[string]any               { return namespacedFacts(c.tokens) }
func (c realController) ScrollY() float64                    { return c.win.PageScrollY() }
func (c realController) InjectPointer(ev input.PointerEvent) { c.win.InjectPointer(ev) }
func (c realController) InjectKey(ev input.KeyEvent)         { c.win.InjectKey(ev) }

type msPage struct{}

func (msPage) Build(ctx kit.BuildContext) kit.Widget { return doc.Page(msPageMeta(ctx)) }

func main() {
	specAuto := flag.Bool("spec-auto", false, "headless audit (JSON)")
	auditReal := flag.Bool("audit", false, "real-window audit (JSON)")
	fpMode := flag.String("fp", "", "fingerprint lane: baseline|check")
	themeName := flag.String("theme", "default", "theme lane")
	flag.Parse()
	specPath := filepath.Join("examples", "kit", "masonry", "spec.json")
	if *fpMode != "" {
		fpPath := "examples/kit/masonry/testdata/spec_golden/masonry_frame.json"
		if *themeName != "" && *themeName != "default" {
			fpPath = "examples/kit/masonry/testdata/spec_golden/masonry_frame_" + *themeName + ".json"
		}
		switch *fpMode {
		case "baseline", "check":
			fpRunMasonry(*fpMode, fpPath, *themeName)
			return
		default:
			fmt.Fprintln(os.Stderr, "-fp: want baseline|check")
			os.Exit(2)
		}
	}
	if *specAuto {
		os.Exit(uitest.RunHeadless(headlessController{tokens: uitest.ThemeTokens(*themeName)},
			func() (rendering.RenderObject, func()) {
				return kit.HeadlessTreeWithTheme(msPage{}, uitest.ThemeTokens(*themeName), windowW, 9000)
			}, specPath, *themeName, os.Stdout))
	}
	cfg := kit.AppConfig{Name: "kit-masonry", Theme: uitest.ThemeTokens(*themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit masonry — 5 official demos + API 表", Width: windowW, Height: windowH,
		Decorations: true, Resizable: true,
	}, msPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "masonry: window:", err)
		os.Exit(1)
	}
	reportPath := ""
	if *auditReal {
		if d, err := os.MkdirTemp("", "gpui-ms-audit"); err == nil {
			reportPath = filepath.Join(d, "audit_report.json")
		} else {
			reportPath = filepath.Join(os.TempDir(), "audit_report.json")
		}
		go func() {
			for i := 0; i < 100; i++ {
				if win.RootNode() != nil && win.FrameStats().Frames >= 1 {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			rep, err := uitest.RunReal(win, realController{win: win, tokens: uitest.ThemeTokens(*themeName)}, specPath, reportPath, *themeName)
			if err != nil {
				fmt.Fprintln(os.Stderr, "audit:", err)
				os.Exit(2)
			}
			fmt.Printf("real-window audit: pass=%v failed=%d skipped=%d warn=%d report=%s\n",
				rep.Pass, rep.Failed, rep.Skipped, rep.Warn, reportPath)
			app.Quit()
		}()
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "masonry: run:", err)
		os.Exit(1)
	}
	if *auditReal {
		raw, err := os.ReadFile(reportPath)
		if err != nil {
			os.Exit(2)
		}
		fmt.Println(string(raw))
		var rep struct {
			Pass   bool `json:"pass"`
			Failed int  `json:"failed"`
		}
		if json.Unmarshal(raw, &rep) != nil || !rep.Pass {
			os.Exit(1)
		}
		return
	}
	raw, _ := json.Marshal(map[string]any{"ability": "F5-masonry", "ok": true, "demos": 5, "spec": "v2"})
	fmt.Println(string(raw))
}

func fpRunMasonry(mode, fpPath, themeName string) {
	cfg := kit.AppConfig{Name: "kit-masonry-fp", Theme: uitest.ThemeTokens(themeName)}
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title: "gpui kit masonry — fingerprint", Width: windowW, Height: windowH,
		Decorations: false, Resizable: false,
	}, msPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "masonry fp: window:", err)
		os.Exit(1)
	}
	go func() { os.Exit(fingerprint.Lane(win, mode, fpPath)) }()
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "masonry fp: run:", err)
		os.Exit(1)
	}
}
