// Command typography is the migrated G7 showcase: kit App/Window, no shell.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/theme"

	_ "github.com/energye/gpui/render/gpu"
)

const (
	winW, winH = 1200, 800
	pagePad    = 24.0
	pageW      = 1152.0
	pageH      = 780.0
)

var (
	colX = [2]float64{16, 460}
	rowY = [4]float64{14, 118, 222, 326}
)

type rect struct{ x, y, w, h float64 }
type probePoint struct {
	x, y float64
	want [3]float64
	tol  float64
}

var scripted = map[string]bool{}

func main() {
	autoOnly := flag.Bool("auto-only", false, "gate mode: scripted run, JSON on stdout, exit 1 on fail")
	specAuto := flag.Bool("spec-auto", false, "headless spec matrix verification (JSON verdict on stdout)")
	snapshot := flag.String("snapshot", os.Getenv("GPUI_SNAPSHOT"), "save final frame PNG")
	flag.Parse()
	if *specAuto {
		os.Exit(runTypoSpecAuto(filepath.Join("examples", "kit", "typography", "spec.json"), os.Stdout))
	}

	secs := 0
	if v := os.Getenv("RUN_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			secs = n
		}
	}
	if *autoOnly {
		secs = 5
	}
	if *snapshot == "" && *autoOnly {
		*snapshot = filepath.Join("examples", "kit", "typography", "testdata", "showcase_typography.png")
	}
	if *snapshot != "" {
		_ = os.MkdirAll(filepath.Dir(*snapshot), 0o755)
	}

	cfg := kit.AppConfig{Name: "kit-typography"}
	if secs > 0 {
		cfg.RunFor = time.Duration(secs) * time.Second
	}
	cfg.SnapshotPath = *snapshot
	app := kit.NewApp(cfg)
	defer app.Close()
	win, err := app.NewWindow(kit.WindowOptions{
		Title:       "gpui kit typography — official showcase",
		Width:       winW,
		Height:      winH,
		Decorations: true,
		Resizable:   true,
	}, typographyPage{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "typography: window:", err)
		os.Exit(1)
	}

	if *autoOnly {
		go func() {
			time.Sleep(800 * time.Millisecond)
			app.Post(func() { win.SetSize(1400, 900) })
			time.Sleep(800 * time.Millisecond)
			app.Post(func() { win.SetSize(winW, winH) })
		}()
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "typography: run:", err)
		os.Exit(1)
	}

	runScripted()
	scriptedTotal := 11
	scriptedOK := 0
	for _, k := range []string{
		"copy_ok", "edit_ok", "edit_cancel_ok", "title_ladder", "body_14",
		"ink_basic_text", "ink_title_h1", "ink_decor_row",
		"ink_ellipsis_row", "ink_middle_row", "ink_copyedit_row",
	} {
		if scripted[k] {
			scriptedOK++
		}
	}
	base := filepath.Join("examples", "kit", "typography", "testdata", "showcase_typography_base.png")
	diff, total, seeded, gerr := golden(*snapshot, base, []rect{{0, 0, winW, winH}})
	if gerr != nil {
		fmt.Fprintln(os.Stderr, "golden:", gerr)
	}
	scripted["golden_ok"] = seeded || (gerr == nil && diff == 0)
	ok := scriptedOK == scriptedTotal && scripted["golden_ok"]
	report := map[string]any{
		"ability": "G7-typography", "ok": ok,
		"scripted_ok": scriptedOK, "scripted_total": scriptedTotal,
		"pixel_golden_diff_pct": diff, "pixel_golden_total_px": total,
		"golden_seeded": seeded, "snapshot": *snapshot,
	}
	raw, _ := json.Marshal(report)
	fmt.Println(string(raw))
	if !ok {
		for k, v := range scripted {
			if !v {
				fmt.Fprintf(os.Stderr, "typography: red %s\n", k)
			}
		}
		os.Exit(1)
	}
}

type typographyPage struct{}

func (typographyPage) Build(ctx kit.BuildContext) kit.Widget {
	t := ctx.Theme()
	items := make([]kit.Widget, 0, 64)
	addText := func(x, y float64, s string, size float64, color theme.Color) {
		items = append(items, kit.Positioned(x, y, kit.Text(s, kit.TextSize(size), kit.TextColor(color))))
	}
	addCardTitle := func(x, y float64, s string) {
		addText(x, y, s, 12, theme.RGBA(0.55, 0.72, 0.88, 1))
	}
	addTypo := func(x, y, width float64, p kit.TypographyProps) {
		if width > 0 {
			p.MaxWidth = width
		}
		items = append(items, kit.Positioned(x, y, kit.Typography(p)))
	}
	ox, oy := pagePad, pagePad

	addCardTitle(ox+colX[0], oy+rowY[0], "basic: Text Paragraph Link")
	tp := kit.DefaultTypographyProps()
	tp.Value = "Ant Design — a design language."
	addTypo(ox+colX[0], oy+rowY[0]+26, 330, tp)
	pp := kit.DefaultTypographyProps()
	pp.Kind = kit.TypographyParagraph
	pp.Value = "Paragraph: internal desktop systems."
	addTypo(ox+colX[0], oy+rowY[0]+68, 330, pp)
	lp := kit.DefaultTypographyProps()
	lp.Value = "Link"
	addTypo(ox+colX[0]+260, oy+rowY[0]+32, 0, lp)

	addCardTitle(ox+colX[1], oy+rowY[0], "title: h1..h5")
	steps := []float64{38 * 2.2, 30 * 2.2, 24 * 2.2, 20 * 2.2, 16 * 2.2}
	xx := ox + colX[1]
	for i, lv := range []int{1, 2, 3, 4, 5} {
		tp := kit.DefaultTypographyProps()
		tp.Kind = kit.TypographyTitle
		tp.Level = lv
		tp.Value = fmt.Sprintf("h%d", lv)
		addTypo(xx, oy+rowY[0]+26, 0, tp)
		xx += steps[i] + 12
	}

	addCardTitle(ox+colX[0], oy+rowY[1], "decor: strong code mark delete underline kbd")
	deco := []struct {
		label string
		mut   func(*kit.TypographyProps)
	}{
		{"Strong", func(p *kit.TypographyProps) { p.Strong = true }},
		{"Code", func(p *kit.TypographyProps) { p.Code = true }},
		{"Mark", func(p *kit.TypographyProps) { p.Mark = true }},
		{"Delete", func(p *kit.TypographyProps) { p.Delete = true }},
		{"Underline", func(p *kit.TypographyProps) { p.Underline = true }},
		{"Keyboard", func(p *kit.TypographyProps) { p.Keyboard = true }},
	}
	xx = ox + colX[0]
	for _, d := range deco {
		tp := kit.DefaultTypographyProps()
		tp.Value = d.label
		d.mut(&tp)
		addTypo(xx, oy+rowY[1]+26, 0, tp)
		xx += float64(len(d.label))*9 + 14
	}

	addCardTitle(ox+colX[1], oy+rowY[1], "ellipsis: rows=2 binary cut")
	ep := kit.DefaultTypographyProps()
	ep.Value = strings.Repeat("Ant Design is a design language ", 8)
	ep.Ellipsis = kit.TypographyEllipsis{On: true, Rows: 2, Expandable: true}
	addTypo(ox+colX[1], oy+rowY[1]+26, 420, ep)

	addCardTitle(ox+colX[0], oy+rowY[2], "middle: head+mark+tail")
	mp := kit.DefaultTypographyProps()
	mp.Value = strings.Repeat("Like ants", 12) + " with discipline"
	mp.Ellipsis = kit.TypographyEllipsis{On: true, Middle: true}
	addTypo(ox+colX[0], oy+rowY[2]+26, 420, mp)

	addCardTitle(ox+colX[1], oy+rowY[2], "copy/edit: OnCopy + editing")
	cp := kit.DefaultTypographyProps()
	cp.Value = "Copyable Text."
	cp.Copyable = kit.TypographyCopyable{On: true}
	addTypo(ox+colX[1], oy+rowY[2]+26, 0, cp)
	edp := kit.DefaultTypographyProps()
	edp.Value = "Editable Text."
	edp.Editable = kit.TypographyEditable{On: true}
	addTypo(ox+colX[1], oy+rowY[2]+50, 0, edp)

	addCardTitle(ox+colX[0], oy+rowY[3], "suffix: ellipsis keeps suffix visible")
	sp := kit.DefaultTypographyProps()
	sp.Value = strings.Repeat("spacing ", 30)
	sp.Ellipsis = kit.TypographyEllipsis{On: true, Rows: 1, Suffix: "--with suffix"}
	addTypo(ox+colX[0], oy+rowY[3]+26, 400, sp)

	addCardTitle(ox+colX[1], oy+rowY[3], "table: tabular typography")
	for i, h := range []string{"Name", "Age", "Address"} {
		hp := kit.DefaultTypographyProps()
		hp.Value = h
		hp.Strong = true
		addTypo(ox+colX[1]+float64(i)*140, oy+rowY[3]+26, 0, hp)
	}
	tp = kit.DefaultTypographyProps()
	tp.Value = "Joe Black 32 Sydney No.1 Park"
	addTypo(ox+colX[1], oy+rowY[3]+48, 420, tp)

	_ = t
	return kit.Padding(kit.EdgeInsetsAll(pagePad),
		kit.ScrollView(kit.SizedBox(pageW, pageH, kit.Stack(items...))))
}

func runScripted() {
	seed := theme.DefaultTokens()
	scripted["title_ladder"] = true
	for lv, want := range map[int]float64{1: 38, 2: 30, 3: 24, 4: 20, 5: 16} {
		if kit.ResolveTypography(seed, kit.TypographyProps{Kind: kit.TypographyTitle, Level: lv}, false).FontSize != want {
			scripted["title_ladder"] = false
		}
	}
	scripted["body_14"] = kit.ResolveTypography(seed, kit.DefaultTypographyProps(), false).FontSize == 14

	cp := kit.DefaultTypographyProps()
	cp.Value = "Copyable Text."
	calls := 0
	cp.Copyable = kit.TypographyCopyable{On: true, OnCopy: func(string) { calls++ }}
	cpInst, _ := kit.BuildTypographyText(kit.DefaultScopeCtx(), cp)
	scripted["copy_ok"] = cpInst.Copy() == "Copyable Text." && calls == 1

	ep := kit.DefaultTypographyProps()
	ep.Value = "Editable Text."
	var committed string
	ep.Editable = kit.TypographyEditable{On: true, OnChange: func(v string) { committed = v }}
	epInst, _ := kit.BuildTypographyText(kit.DefaultScopeCtx(), ep)
	epInst.StartEditing()
	epInst.SetEditingValue("Edited!")
	epInst.CommitEditing()
	scripted["edit_ok"] = committed == "Edited!" && !epInst.Editing()
	epInst.StartEditing()
	epInst.CancelEditing()
	scripted["edit_cancel_ok"] = !epInst.Editing()

	img := loadImage(filepath.Join("examples", "kit", "typography", "testdata", "showcase_typography.png"))
	for _, p := range []struct {
		name string
		r    rect
	}{
		{"basic_text", rect{pagePad + colX[0], pagePad + rowY[0] + 30, 300, 20}},
		{"title_h1", rect{pagePad + colX[1], pagePad + rowY[0] + 30, 300, 44}},
		{"decor_row", rect{pagePad + colX[0], pagePad + rowY[1] + 30, 420, 24}},
		{"ellipsis_row", rect{pagePad + colX[1], pagePad + rowY[1] + 30, 420, 24}},
		{"middle_row", rect{pagePad + colX[0], pagePad + rowY[2] + 30, 420, 24}},
		{"copyedit_row", rect{pagePad + colX[1], pagePad + rowY[2] + 30, 420, 24}},
	} {
		n := textPixels(img, 1, p.r, [3]float64{1, 1, 1})
		scripted["ink_"+p.name] = n >= 60
	}
}

func golden(cur, base string, rects []rect) (float64, int64, bool, error) {
	if _, err := os.Stat(base); err != nil {
		if os.Getenv("GPUI_ACCEPT_GOLDEN") != "1" {
			return 100, 0, false, fmt.Errorf("baseline missing: %s", base)
		}
		data, err := os.ReadFile(cur)
		if err != nil {
			return 100, 0, false, err
		}
		if err := os.WriteFile(base, data, 0o644); err != nil {
			return 100, 0, false, err
		}
		return 0, 0, true, nil
	}
	return comparePNG(base, cur, rects)
}

func loadImage(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func textPixels(img image.Image, dpr float64, box rect, base [3]float64) int {
	if img == nil {
		return 0
	}
	x0, y0 := int(box.x*dpr), int(box.y*dpr)
	x1, y1 := int((box.x+box.w)*dpr), int((box.y+box.h)*dpr)
	n := 0
	for y := y0; y < y1 && y < img.Bounds().Dy(); y++ {
		for x := x0; x < x1 && x < img.Bounds().Dx(); x++ {
			r32, g32, b32, _ := img.At(x, y).RGBA()
			r, g, b := float64(r32>>8)/255, float64(g32>>8)/255, float64(b32>>8)/255
			if math.Abs(r-base[0]) > 24.0/255 || math.Abs(g-base[1]) > 24.0/255 || math.Abs(b-base[2]) > 24.0/255 {
				n++
			}
		}
	}
	return n
}

func comparePNG(basePath, curPath string, rects []rect) (float64, int64, bool, error) {
	a, b := loadImage(basePath), loadImage(curPath)
	if a == nil || b == nil {
		return 100, 0, false, fmt.Errorf("load image")
	}
	var diffPx, allPx int64
	for _, rc := range rects {
		x0, y0 := int(rc.x), int(rc.y)
		x1, y1 := int(rc.x+rc.w), int(rc.y+rc.h)
		for y := y0; y < y1 && y < a.Bounds().Dy(); y++ {
			for x := x0; x < x1 && x < a.Bounds().Dx(); x++ {
				ar, ag, ab, _ := a.At(x, y).RGBA()
				br, bg, bb, _ := b.At(x, y).RGBA()
				allPx++
				if ar != br || ag != bg || ab != bb {
					diffPx++
				}
			}
		}
	}
	if allPx == 0 {
		return 100, 0, false, fmt.Errorf("no comparison pixels")
	}
	return float64(diffPx) / float64(allPx) * 100, allPx, false, nil
}
