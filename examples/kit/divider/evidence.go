package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/energye/gpui/examples/wrkit"
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

type probe struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type evidence struct {
	OK            bool           `json:"ok"`
	Probes        []probe        `json:"probes"`
	Golden        float64        `json:"golden_diff_pct"`
	TotalPx       int64          `json:"golden_total_px"`
	Seeded        bool           `json:"golden_seeded"`
	Ink           int            `json:"title_ink_px"`
	IdleFrames    int64          `json:"idle_frames"`
	IdlePresents  int64          `json:"idle_presents"`
	IdleSchedules int64          `json:"idle_schedules"`
	Frames        int64          `json:"frames"`
	Presents      int64          `json:"presents"`
	Schedules     int64          `json:"schedules"`
	Extra         map[string]any `json:"extra,omitempty"`
}

func runEvidence(snap string) evidence {
	ev := evidence{OK: true}
	add := func(name string, ok bool, detail string) {
		ev.Probes = append(ev.Probes, probe{Name: name, OK: ok, Detail: detail})
		if !ok {
			ev.OK = false
		}
	}

	// Logic probes: build separate instances and lay them out without a GPU.
	constraints := rendering.Constraints{MaxWidth: 1000, MaxHeight: 800}
	plainRO, plainSize := dividerSize(kit.DefaultDividerProps(), constraints)
	add("plain_height", near(plainSize.Height, 49), fmt.Sprintf("%.2f", plainSize.Height))
	add("plain_line", ruleOf(plainRO) != nil && near(ruleOf(plainRO).Thickness, 1), "thickness")

	withText, withSize := dividerSize(kit.DividerProps{Children: "Text"}, constraints)
	add("with_text_height", withSize.Height > plainSize.Height, fmt.Sprintf("%.2f", withSize.Height))
	add("with_text_rails", railCount(withText) == 2, "two rails")

	for _, tc := range []struct {
		name string
		size kit.DividerSize
		want float64
	}{
		{"small", kit.DividerSizeSmall, 17},
		{"medium", kit.DividerSizeMedium, 33},
		{"large", kit.DividerSizeLarge, 49},
	} {
		_, got := dividerSize(kit.DividerProps{Size: tc.size}, constraints)
		add("size_"+tc.name, near(got.Height, tc.want), fmt.Sprintf("%.2f", got.Height))
	}

	plain := kit.ResolveDivider(theme.DefaultTokens(), kit.DividerProps{Children: "Text", Plain: true})
	add("plain_title", near(plain.TitleFontSize, 14) && plain.TitleWeight == text.WeightRegular, fmt.Sprintf("%.2f", plain.TitleFontSize))

	startRO, _ := dividerSize(kit.DividerProps{Children: "Text", TitlePlacement: kit.DividerTitleStart}, constraints)
	startOK := false
	if pad, ok := startRO.(*rendering.RenderPadding); ok {
		if flex, ok := pad.Children()[0].(*rendering.RenderFlex); ok && len(flex.Children()) == 3 {
			startOK = flex.Children()[0].Size().Width < flex.Children()[2].Size().Width
		}
	}
	add("with_text_start", startOK, "near rail shorter")

	h60 := 60.0
	_, ch := dividerSize(kit.DividerProps{Orientation: kit.DividerVertical, Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{Height: &h60}}}, constraints)
	add("customize_height", near(ch.Height, 60), fmt.Sprintf("%.2f", ch.Height))
	_, vSize := dividerSize(kit.DividerProps{Orientation: kit.DividerVertical}, constraints)
	add("vertical_size", near(vSize.Width, 17) && near(vSize.Height, 12.6), fmt.Sprintf("%.0fx%.2f", vSize.Width, vSize.Height))

	for _, tc := range []struct {
		name string
		p    kit.DividerProps
		want rendering.RulePattern
	}{
		{"solid", kit.DividerProps{}, rendering.RuleSolid},
		{"dashed", kit.DividerProps{Variant: kit.DividerDashed}, rendering.RuleDashed},
		{"dotted", kit.DividerProps{Variant: kit.DividerDotted}, rendering.RuleDotted},
	} {
		ro, _ := dividerSize(tc.p, constraints)
		r := ruleOf(ro)
		add("variant_"+tc.name, r != nil && r.Pattern == tc.want, fmt.Sprintf("%v", r != nil))
	}

	green := theme.Hex("#7cb305")
	styled, _ := dividerSize(kit.DividerProps{Styles: kit.DividerStyles{Root: kit.DividerStyleOverride{
		LineColor: &green, LineWidth: floatPtr(2),
	}}}, constraints)
	r := ruleOf(styled)
	add("styles_line", r != nil && near(r.Thickness, 2) && colorClose(r.Color, green), "color/thickness")

	inst, _ := kit.BuildDivider(kit.DefaultScopeCtx(), kit.DefaultDividerProps())
	add("stateless", inst.DirtyClassOf(0) == 0, "DirtyNone")
	named, _ := kit.BuildDivider(kit.DefaultScopeCtx(), kit.DividerProps{AriaLabel: "section"})
	add("a11y_name", string(named.Role()) == "separator" && named.SemanticsNode() != nil, "separator")
	decor, _ := kit.BuildDivider(kit.DefaultScopeCtx(), kit.DefaultDividerProps())
	add("a11y_decorative", decor.Role() == "" && decor.SemanticsNode() == nil, "hidden")

	// Pixel probes on the real snapshot.
	lineProbe := wrkit.PixelProbe{Name: "solid_line", X: 600, Y: 174, R: 240.0 / 255, G: 240.0 / 255, B: 240.0 / 255, Tol: 4}
	bgProbe := wrkit.PixelProbe{Name: "page_bg", X: 10, Y: 10, R: 1, G: 1, B: 1, Tol: 2}
	pixelErr := wrkit.CheckPixelProbes(snap, 1200, []wrkit.PixelProbe{lineProbe, bgProbe})
	add("pixels", pixelErr == nil, errString(pixelErr))
	ev.Ink = inkPixels(snap, 24, 24, 200, 42)
	add("title_ink", ev.Ink >= 60, fmt.Sprintf("%d", ev.Ink))

	base := filepath.Join(filepath.Dir(snap), "showcase_divider_base.png")
	base = wrkit.GoldenBaselinePath(base)
	diff, total, seeded, err := wrkit.GoldenGate(snap, base, []wrkit.GoldenRect{{X: 0, Y: 0, W: 1200, H: 800}})
	ev.Golden, ev.TotalPx, ev.Seeded = diff, total, seeded
	if err != nil {
		add("golden", false, err.Error())
	} else {
		add("golden", seeded || diff == 0, fmt.Sprintf("%.4f%%", diff))
	}
	return ev
}

func dividerSize(p kit.DividerProps, c rendering.Constraints) (rendering.RenderObject, rendering.Size) {
	inst, _ := kit.BuildDivider(kit.DefaultScopeCtx(), p)
	ro := inst.Node()
	if ro == nil {
		return nil, rendering.Size{}
	}
	return ro, ro.Layout(c)
}

func ruleOf(ro rendering.RenderObject) *rendering.RenderRule {
	pad, ok := ro.(*rendering.RenderPadding)
	if !ok || len(pad.Children()) == 0 {
		return nil
	}
	ch := pad.Children()[0]
	if flex, ok := ch.(*rendering.RenderFlex); ok && len(flex.Children()) > 0 {
		ch = flex.Children()[0]
	}
	r, _ := ch.(*rendering.RenderRule)
	return r
}

func railCount(ro rendering.RenderObject) int {
	pad, ok := ro.(*rendering.RenderPadding)
	if !ok || len(pad.Children()) == 0 {
		return 0
	}
	flex, ok := pad.Children()[0].(*rendering.RenderFlex)
	if !ok {
		return 0
	}
	n := 0
	for _, ch := range flex.Children() {
		if _, ok := ch.(*rendering.RenderRule); ok {
			n++
		}
	}
	return n
}

func inkPixels(path string, x0, y0, x1, y1 int) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		return 0
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, _ := im.At(x, y).RGBA()
			if r>>8 < 200 || g>>8 < 200 || b>>8 < 200 {
				n++
			}
		}
	}
	return n
}

func colorClose(a rendering.Color, b theme.Color) bool {
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B) && near(a.A, b.A)
}

type idleSample struct {
	frames, presents, schedules int64
}

// probeIdleFrames measures a quiet interval. A static window must not request
// frames, present, or schedule while the pointer is outside and nothing moves.
func probeIdleFrames(win *kit.Window, warm, interval time.Duration) idleSample {
	time.Sleep(warm)
	before := win.FrameStats()
	time.Sleep(interval)
	after := win.FrameStats()
	return idleSample{
		frames:    after.Frames - before.Frames,
		presents:  after.Presents - before.Presents,
		schedules: after.Schedules - before.Schedules,
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
