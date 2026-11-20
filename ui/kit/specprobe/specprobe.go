//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Package specprobe is the unified probe executor for component specs
// (COMPONENT_MASTER_PLAN §3, SPEC_PRIMITIVES.md). A spec assertion names a
// probe path and an expected value; this package resolves the path against a
// Subject and compares. Components fill the Subject (generic tree/pixel/a11y
// fields plus component-specific Facts); the executor owns parsing and
// comparison so the per-primitive logic exists exactly once.
//
// Expression grammar (kind prefix, see SPEC_PRIMITIVES.md):
//
//	fact:<key>[.field]            component-provided facts (e.g. fact:root.margin_block)
//	geometry:<node>[.size|.pos|.width_ratio]  tree geometry (node = root or a semantic name)
//	pixel:(x,y).ink|.color[.r|.g|.b|.a]       snapshot sampling (Skip when no snapshot)
//	state:<bit>                   hover|pressed|focused|disabled|loading|checked
//	a11y:role|.label|.tab_stop|.hit_defer
//	token:<name>[.r|.g|.b|.a]     Theme token read (e.g. token:colorSplit)
//	structure:children            child type sequence of the root
//	text:.fontSize|.weight|.color|.lines
package specprobe

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Result is one probe evaluation.
type Result struct {
	Value any    // resolved value (before comparison)
	OK    bool   // comparison outcome (path+expect form)
	Skip  string // non-empty when the probe cannot run (e.g. no snapshot)
}

// Subject is the probe target for one matrix cell.
type Subject struct {
	// Node is the laid-out render tree root of the cell.
	Node rendering.RenderObject
	// Bounds is the cell rectangle in snapshot coordinates.
	Bounds image.Rectangle
	// Snapshot is the rendered pixels; nil disables pixel probes (Skip).
	Snapshot image.Image
	// Tokens is the active theme seed.
	Tokens theme.Tokens
	// States carries the widget state bits (hover/pressed/...).
	States scope.WidgetState
	// Role/AriaLabel/TabStop/HitDefer mirror the a11y surface.
	Role, AriaLabel   string
	TabStop, HitDefer bool
	// Text carries resolved text facts of the cell's primary label.
	Text TextFacts
	// Semantics maps spec.semanticDom node names to laid-out nodes.
	Semantics map[string]rendering.RenderObject
	// Facts are component-specific probe values; keys use dotted paths
	// rooted at the component (e.g. "root.margin_block", "rail_start.width_ratio").
	Facts map[string]any
}

// TextFacts is the resolved text surface for text:* probes.
type TextFacts struct {
	FontSize float64
	Weight   float64 // 400/500/700
	Color    theme.Color
	Lines    float64
}

// Eval resolves a probe path and compares it with expect. expect may be a
// scalar (== with numeric tolerance 1e-6), an "a|b|c" alternative set
// (in semantics), or a "token:<name>" reference resolved against the
// Subject's seed. Returns Skip when the probe cannot run in this Subject.
func Eval(expr string, s *Subject, expect any) Result {
	if s == nil {
		return Result{Skip: "nil subject"}
	}
	val, skip := resolvePath(expr, s)
	if skip != "" {
		return Result{Skip: skip}
	}
	if es, isStr := expect.(string); isStr && strings.HasPrefix(es, "token:") {
		tv, tskip := readToken(strings.TrimPrefix(es, "token:"), s)
		if tskip != "" {
			return Result{Skip: tskip}
		}
		expect = tv
	}
	ok := compare(val, expect)
	return Result{Value: val, OK: ok}
}

// Read resolves a probe path without comparison (for behavior chaining).
func Read(expr string, s *Subject) (any, string) {
	if s == nil {
		return nil, "nil subject"
	}
	return resolvePath(expr, s)
}

// resolvePath dispatches on the kind prefix.
func resolvePath(expr string, s *Subject) (any, string) {
	expr = strings.TrimSpace(expr)
	kind, rest, found := strings.Cut(expr, ":")
	if !found {
		// Bare fact key convenience: "root.margin_block" == "fact:root.margin_block".
		kind, rest = "fact", expr
	}
	switch kind {
	case "fact":
		return readFact(rest, s)
	case "geometry":
		return readGeometry(rest, s)
	case "pixel":
		return readPixel(rest, s)
	case "state":
		return readState(rest, s)
	case "a11y":
		return readA11y(rest, s)
	case "token":
		return readToken(rest, s)
	case "structure":
		return readStructure(rest, s)
	case "text":
		return readText(rest, s)
	}
	return nil, fmt.Sprintf("unknown probe kind %q (want fact:geometry:pixel:state:a11y:token:structure:text:)", kind)
}

func readFact(path string, s *Subject) (any, string) {
	if s.Facts == nil {
		return nil, "subject has no facts"
	}
	v, ok := s.Facts[path]
	if !ok {
		return nil, fmt.Sprintf("fact %q not provided by the component", path)
	}
	return v, ""
}

func nodeFor(name string, s *Subject) rendering.RenderObject {
	if name == "root" || name == "" {
		return s.Node
	}
	return s.Semantics[name]
}

func readGeometry(rest string, s *Subject) (any, string) {
	target, field, _ := strings.Cut(rest, ".")
	n := nodeFor(target, s)
	if n == nil {
		return nil, fmt.Sprintf("geometry target %q not found (missing semantic mapping?)", target)
	}
	sz := n.Size()
	switch field {
	case "", "size":
		return fmt.Sprintf("%gx%g", sz.Width, sz.Height), ""
	case "width":
		return sz.Width, ""
	case "height":
		return sz.Height, ""
	case "pos":
		// Absolute position needs the paint walk (layout stores relative
		// offsets on parents); supported via Snapshot-based probes for now.
		return nil, "pos needs a paint walk; use pixel probes for placement"
	case "width_ratio":
		if s.Bounds.Dx() == 0 {
			return nil, "bounds unset for ratio probes"
		}
		return sz.Width / float64(s.Bounds.Dx()), ""
	case "height_ratio":
		if s.Bounds.Dy() == 0 {
			return nil, "bounds unset for ratio probes"
		}
		return sz.Height / float64(s.Bounds.Dy()), ""
	case "margin.block":
		// Margin lives on component facts; geometry dispatches for symmetry.
		return readFact(target+".margin_block", s)
	}
	return nil, fmt.Sprintf("unknown geometry field %q", field)
}

func readPixel(rest string, s *Subject) (any, string) {
	if s.Snapshot == nil {
		return nil, "no snapshot (pixel probes need a rendered cell)"
	}
	// forms: "(x,y).ink" | "(x,y).color[.r|.g|.b|.a]"
	coord, field, _ := strings.Cut(rest, ".")
	coord = strings.Trim(coord, "()")
	xy := strings.Split(coord, ",")
	if len(xy) != 2 {
		return nil, fmt.Sprintf("bad pixel coord %q", coord)
	}
	x, err1 := strconv.Atoi(strings.TrimSpace(xy[0]))
	y, err2 := strconv.Atoi(strings.TrimSpace(xy[1]))
	if err1 != nil || err2 != nil {
		return nil, fmt.Sprintf("bad pixel coord %q", coord)
	}
	if x < s.Bounds.Min.X || x >= s.Bounds.Max.X || y < s.Bounds.Min.Y || y >= s.Bounds.Max.Y {
		return nil, fmt.Sprintf("pixel (%d,%d) outside bounds %v", x, y, s.Bounds)
	}
	r, g, b, a := s.Snapshot.At(x, y).RGBA()
	switch field {
	case "", "color":
		return fmt.Sprintf("#%02x%02x%02x%02x", r>>8, g>>8, b>>8, a>>8), ""
	case "ink":
		// Ink = alpha coverage (any opaque pixel, including white backgrounds).
		// Transparency is the only "no ink".
		return a > 0, ""
	case "r":
		return float64(r) / 65535.0, ""
	case "g":
		return float64(g) / 65535.0, ""
	case "b":
		return float64(b) / 65535.0, ""
	case "a":
		return float64(a) / 65535.0, ""
	}
	return nil, fmt.Sprintf("unknown pixel field %q", field)
}

var stateBits = map[string]scope.WidgetState{
	"hover":    scope.StateHover,
	"pressed":  scope.StatePressed,
	"focused":  scope.StateFocused,
	"disabled": scope.StateDisabled,
	"loading":  scope.StateLoading,
	"selected": scope.StateSelected,
}

func readState(bit string, s *Subject) (any, string) {
	b, ok := stateBits[bit]
	if !ok {
		return nil, fmt.Sprintf("unknown state bit %q (want hover|pressed|focused|disabled|loading|checked)", bit)
	}
	return s.States.Has(b), ""
}

func readA11y(field string, s *Subject) (any, string) {
	switch field {
	case "role", "":
		return s.Role, ""
	case "label":
		return s.AriaLabel, ""
	case "tab_stop":
		return s.TabStop, ""
	case "hit_defer":
		return s.HitDefer, ""
	}
	return nil, fmt.Sprintf("unknown a11y field %q", field)
}

func readToken(path string, s *Subject) (any, string) {
	cur := any(s.Tokens)
	for _, part := range strings.Split(path, ".") {
		switch cv := cur.(type) {
		case theme.Tokens:
			m, ok := tokenField(cv, part)
			if !ok {
				return nil, fmt.Sprintf("unknown token %q", part)
			}
			cur = m
		case theme.Color:
			f, ok := colorField(cv, part)
			if !ok {
				return nil, fmt.Sprintf("unknown color field %q", part)
			}
			cur = f
		default:
			return nil, fmt.Sprintf("cannot descend into %T at %q", cur, part)
		}
	}
	return cur, ""
}

func tokenField(t theme.Tokens, name string) (any, bool) {
	switch name {
	case "colorSplit":
		return t.ColorSplit, true
	case "colorText":
		return t.ColorText, true
	case "colorTextHeading":
		return t.ColorTextHeading, true
	case "colorTextDisabled":
		return t.ColorTextDisabled, true
	case "colorPrimary":
		return t.ColorPrimary, true
	case "fontSize":
		return t.FontSize, true
	case "fontSizeLG":
		return t.FontSizeLG, true
	case "lineWidth":
		return t.LineWidth, true
	case "marginXS":
		return t.MarginXS, true
	case "margin":
		return t.Margin, true
	case "marginLG":
		return t.MarginLG, true
	case "colorTextSecondary":
		return t.ColorTextSecondary, true
	case "colorSuccess":
		return t.ColorSuccess, true
	case "colorWarning":
		return t.ColorWarning, true
	case "colorError":
		return t.ColorError, true
	case "colorLink":
		return t.ColorLink, true
	case "colorFillSecondary":
		return t.ColorFillSecondary, true
	case "colorBorderSecondary":
		return t.ColorBorderSecondary, true
	case "colorBgContainer":
		return t.ColorBgContainer, true
	}
	return nil, false
}

func colorField(c theme.Color, name string) (any, bool) {
	switch name {
	case "r":
		return c.R, true
	case "g":
		return c.G, true
	case "b":
		return c.B, true
	case "a":
		return c.A, true
	}
	return nil, false
}

func readStructure(field string, s *Subject) (any, string) {
	if field != "children" {
		return nil, fmt.Sprintf("unknown structure field %q", field)
	}
	if s.Node == nil {
		return nil, "no node"
	}
	var out []string
	for _, c := range s.Node.Children() {
		out = append(out, typeName(c))
	}
	return strings.Join(out, ","), ""
}

func typeName(n rendering.RenderObject) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*rendering.")
}

func readText(field string, s *Subject) (any, string) {
	switch strings.TrimPrefix(field, ".") {
	case "fontSize":
		return s.Text.FontSize, ""
	case "weight":
		return s.Text.Weight, ""
	case "color":
		return s.Text.Color, ""
	case "lines":
		return s.Text.Lines, ""
	}
	return nil, fmt.Sprintf("unknown text field %q", strings.TrimPrefix(field, "."))
}

// compare implements the expect semantics: scalar equality with numeric
// tolerance, "a|b|c" alternative sets, and float64 slices for tuples.
func compare(got, want any) bool {
	if ws, isStr := want.(string); isStr {
		if alt := strings.Split(ws, "|"); len(alt) > 1 {
			gotStr := fmt.Sprint(got)
			for _, a := range alt {
				if strings.TrimSpace(a) == gotStr {
					return true
				}
			}
			return false
		}
	}
	if wf, ok := toFloat(want); ok {
		if gf, ok2 := toFloat(got); ok2 {
			return math.Abs(gf-wf) <= 1e-6
		}
		// bools compare as 0/1.
		if gb, ok3 := got.(bool); ok3 {
			bv := 0.0
			if gb {
				bv = 1
			}
			return math.Abs(bv-wf) <= 1e-6
		}
		return false
	}
	return fmt.Sprint(got) == fmt.Sprint(want)
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}
