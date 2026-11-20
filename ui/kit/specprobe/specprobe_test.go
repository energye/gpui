//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

import (
	"image"
	"image/color"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// dividerSubject builds a laid-out divider cell and fills a Subject from the
// component's public resolve/tree surface — the template every component
// follows to feed the executor.
func dividerSubject(t *testing.T, p kit.DividerProps, w, h float64, snap image.Image) *Subject {
	t.Helper()
	ctx := scope.DefaultCtx()
	ro := kit.BuildDividerNode(ctx, p)
	ro.Layout(rendering.Constraints{MaxWidth: w, MaxHeight: h})
	sem := map[string]rendering.RenderObject{}
	collectSemantic("root", ro, sem)
	res := kit.ResolveDivider(ctx.Theme, p)
	return &Subject{
		Node:     ro,
		Bounds:   image.Rect(0, 0, int(w), int(h)),
		Snapshot: snap,
		Tokens:   ctx.Theme,
		Role:     roleOf(p),
		TabStop:  false,
		HitDefer: true,
		Text: TextFacts{
			FontSize: res.TitleFontSize,
			Weight:   float64(res.TitleWeight),
			Color:    res.TitleColor,
		},
		Semantics: sem,
		Facts: map[string]any{
			"root.margin_block":      res.MarginBlock,
			"line.color":             res.LineColor,
			"line.thickness":         res.LineWidth,
			"rail_start.width_ratio": railRatio(res, true),
			"rail_end.width_ratio":   railRatio(res, false),
			"vertical.height":        res.VerticalHeight,
			"vertical.offset_y":      res.VerticalOffset,
			"vertical.margin_inline": res.VerticalMarginInline,
			"text.padding_inline":    res.TitlePadLeft,
			"text.lines":             1,
		},
	}
}

func railRatio(res kit.DividerResolved, start bool) float64 {
	total := res.RailStartFlex + res.RailEndFlex
	if total == 0 {
		return 0
	}
	if start {
		return float64(res.RailStartFlex) / float64(total)
	}
	return float64(res.RailEndFlex) / float64(total)
}

func roleOf(p kit.DividerProps) string {
	if p.AriaLabel != "" {
		return "separator"
	}
	return ""
}

func collectSemantic(name string, n rendering.RenderObject, out map[string]rendering.RenderObject) {
	out[name] = n
	for i, c := range n.Children() {
		collectSemantic(name+"."+string(rune('a'+i)), c, out)
	}
}

func withTitle(p kit.DividerProps) kit.DividerProps {
	p.Children = "设计原则"
	return p
}

func withSize(p kit.DividerProps, sz kit.DividerSize) kit.DividerProps {
	p.Size = sz
	return p
}

// geometry from component facts: margin tiers (24/16/8) per size and title.
func TestEvalFactMarginTiers(t *testing.T) {
	cases := []struct {
		name string
		p    kit.DividerProps
		want float64
	}{
		{"unset-no-title", kit.DefaultDividerProps(), 24},
		{"unset-with-title", withTitle(kit.DefaultDividerProps()), 16},
		{"small", withSize(kit.DefaultDividerProps(), kit.DividerSizeSmall), 8},
		{"medium", withSize(kit.DefaultDividerProps(), kit.DividerSizeMedium), 16},
		{"large", withSize(kit.DefaultDividerProps(), kit.DividerSizeLarge), 24},
	}
	for _, c := range cases {
		s := dividerSubject(t, c.p, 400, 60, nil)
		r := Eval("fact:root.margin_block", s, c.want)
		if r.Skip != "" {
			t.Fatalf("%s: skip %q", c.name, r.Skip)
		}
		if !r.OK {
			t.Fatalf("%s: margin=%v want %v", c.name, r.Value, c.want)
		}
	}
}

// token and geometry probes against the theme seed.
func TestEvalTokenAndGeometry(t *testing.T) {
	s := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	if r := Eval("token:colorSplit.a", s, s.Tokens.ColorSplit.A); !r.OK || r.Skip != "" {
		t.Fatalf("token:colorSplit.a = %v skip=%q", r.Value, r.Skip)
	}
	if r := Eval("token:lineWidth", s, 1); !r.OK {
		t.Fatalf("token:lineWidth = %v", r.Value)
	}
	// Geometry via the laid-out tree: 24+24 margins + 1px rule = 49 tall
	// under a 400x60 constraint.
	if r := Eval("geometry:root.size", s, "400x49"); !r.OK {
		t.Fatalf("geometry:root.size = %v skip=%q", r.Value, r.Skip)
	}
	if r := Eval("geometry:nope.size", s, "1x1"); r.Skip == "" {
		t.Fatal("unknown semantic target must Skip, not fail")
	}
}

// text facts through the resolve surface.
func TestEvalText(t *testing.T) {
	p := withTitle(kit.DefaultDividerProps())
	s := dividerSubject(t, p, 400, 60, nil)
	if r := Eval("text:.fontSize", s, 16); !r.OK {
		t.Fatalf("fontSize=%v", r.Value)
	}
	if r := Eval("text:.weight", s, 500); !r.OK {
		t.Fatalf("weight=%v", r.Value)
	}
	plain := p
	plain.Plain = true
	sp := dividerSubject(t, plain, 400, 60, nil)
	if r := Eval("text:.fontSize", sp, 14); !r.OK {
		t.Fatalf("plain fontSize=%v", r.Value)
	}
}

// a11y surface.
func TestEvalA11y(t *testing.T) {
	s := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	if r := Eval("a11y:role", s, ""); !r.OK {
		t.Fatalf("role=%v skip=%q", r.Value, r.Skip)
	}
	labeled := kit.DefaultDividerProps()
	labeled.AriaLabel = "top"
	sl := dividerSubject(t, labeled, 400, 60, nil)
	if r := Eval("a11y:role", sl, "separator"); !r.OK {
		t.Fatalf("labeled role=%v", r.Value)
	}
	if r := Eval("a11y:tab_stop", sl, false); !r.OK {
		t.Fatalf("tab_stop=%v", r.Value)
	}
}

// state bits (divider is stateless: every bit reads false).
func TestEvalState(t *testing.T) {
	s := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	for _, bit := range []string{"hover", "pressed", "focused", "disabled", "loading", "selected"} {
		if r := Eval("state:"+bit, s, false); !r.OK || r.Skip != "" {
			t.Fatalf("state:%s = %v skip=%q", bit, r.Value, r.Skip)
		}
	}
	if r := Eval("state:nope", s, false); r.Skip == "" {
		t.Fatal("unknown bit must Skip")
	}
}

// alternative-set expect: "a|b|c" means in-set.
func TestEvalAlternatives(t *testing.T) {
	s := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	if r := Eval("fact:line.thickness", s, "1|2|3"); !r.OK {
		t.Fatalf("thickness %v in {1,2,3} must hold", r.Value)
	}
	if r := Eval("fact:line.thickness", s, "2|3"); r.OK {
		t.Fatalf("thickness 1 must not be in {2,3}")
	}
}

// pixel probes sample the snapshot; without one they Skip (never fail).
func TestEvalPixelSkipAndSample(t *testing.T) {
	noSnap := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	if r := Eval("pixel:(2,2).ink", noSnap, true); r.Skip == "" {
		t.Fatal("pixel without snapshot must Skip")
	}
	// A tiny synthetic snapshot: transparent everywhere, one red pixel.
	// Ink = alpha coverage: the red pixel inks, transparency does not.
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	s := &Subject{Bounds: image.Rect(0, 0, 8, 8), Snapshot: img, Tokens: theme.DefaultTokens()}
	if r := Eval("pixel:(1,1).ink", s, true); !r.OK {
		t.Fatalf("inked pixel = %v skip=%q", r.Value, r.Skip)
	}
	if r := Eval("pixel:(4,4).ink", s, false); !r.OK {
		t.Fatalf("transparent pixel = %v skip=%q", r.Value, r.Skip)
	}
	if r := Eval("pixel:(99,99).ink", s, true); r.Skip == "" {
		t.Fatal("out-of-bounds pixel must Skip")
	}
}

// structure probe reads the child type sequence of the root.
func TestEvalStructure(t *testing.T) {
	s := dividerSubject(t, kit.DefaultDividerProps(), 400, 60, nil)
	val, skip := Read("structure:children", s)
	if skip != "" {
		t.Fatalf("structure skip %q", skip)
	}
	if val == "" {
		t.Fatal("root must have children")
	}
}
