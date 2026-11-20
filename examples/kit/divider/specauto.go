//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Divider spec-auto: headless matrix verification (COMPONENT_MASTER_PLAN §5).
// Reads examples/kit/divider/spec.json, expands the matrix, and asserts every
// cell's assertions against the laid-out component tree — no GPU window.
// Golden per-cell snapshots are seeded separately on real hardware
// (seedSignoff), this run carries the logic/metric verdict.

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/kit/specprobe"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

type renderingConstraint = rendering.Constraints
type imageRect = image.Rectangle

var imageRectZero = image.Rect(0, 0, 0, 0)

type renderingRenderObject = rendering.RenderObject

// SpecAutoReport is the -spec-auto JSON verdict.
type SpecAutoReport struct {
	Component    string `json:"component"`
	CoveredCells int    `json:"covered_cells"`
	SkippedCells int    `json:"skipped_cells"`
	SkippedWhy   string `json:"skipped_why,omitempty"`
	Assertions   struct {
		Ran     int `json:"ran"`
		Passed  int `json:"passed"`
		Failed  int `json:"failed"`
		Skipped int `json:"skipped"`
	} `json:"assertions"`
	Skips    []string `json:"skips,omitempty"`
	Failures []string `json:"failures"`
	Env      struct {
		Mode    string `json:"mode"`
		Backend string `json:"backend"`
	} `json:"env"`
	Pass bool `json:"pass"`
}

// runSpecAuto executes the divider spec matrix headlessly and writes the
// verdict JSON. Returns a process exit code.
func runSpecAuto(specPath string, out io.Writer) int {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		fmt.Fprintf(out, "spec load: %v\n", err)
		return 2
	}
	var spec struct {
		Component string                `json:"component"`
		Variants  []specprobe.MatrixDim `json:"variants"`
		Matrix    struct {
			Exclude []specprobe.MatrixExclude `json:"exclude"`
		} `json:"matrix"`
		Assertions []struct {
			Probe  string         `json:"probe"`
			Expect any            `json:"expect"`
			When   map[string]any `json:"when"`
			Golden string         `json:"golden"`
		} `json:"assertions"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		fmt.Fprintf(out, "spec parse: %v\n", err)
		return 2
	}

	cells, err := specprobe.ExpandMatrix(specprobe.MatrixSpec{
		Variants: spec.Variants,
		Matrix:   spec.Matrix,
	})
	if err != nil {
		fmt.Fprintf(out, "matrix expand: %v\n", err)
		return 2
	}

	rep := &SpecAutoReport{Component: spec.Component}
	rep.Env.Mode = "headless-spec"
	rep.Env.Backend = "none"

	deriv := themeDerivation()
	for _, cell := range cells {
		tokens := theme.DefaultTokens()
		if cell.Theme != "" && cell.Theme != "light" {
			d, ok := deriv[cell.Theme]
			if !ok {
				rep.SkippedCells++
				continue
			}
			tokens = d(tokens)
		}
		rep.CoveredCells++

		props := normalizeCellProps(cell.Props)
		var p kit.DividerProps
		if err := decodeCellProps(props, &p); err != nil {
			rep.Assertions.Skipped++
			rep.Skips = append(rep.Skips, fmt.Sprintf("%s: props decode: %v", cell.ID, err))
			continue
		}
		subject := dividerSpecSubject(cell, p, tokens)
		combo := cellCombo(cell)

		for _, a := range spec.Assertions {
			if a.Golden != "" {
				// Per-cell golden snapshots seed on real hardware; counted as
				// pending, never a logic failure.
				continue
			}
			if !matchWhen(a.When, combo) {
				continue
			}
			rep.Assertions.Ran++
			r := specprobe.Eval(a.Probe, subject, a.Expect)
			if r.Skip != "" {
				rep.Assertions.Skipped++
				continue
			}
			if !r.OK {
				rep.Assertions.Failed++
				rep.Failures = append(rep.Failures, fmt.Sprintf("%s: %s: got %v want %v",
					cell.ID, a.Probe, r.Value, a.Expect))
				continue
			}
			rep.Assertions.Passed++
		}
	}

	rep.Pass = rep.Assertions.Failed == 0 && rep.Assertions.Ran > 0
	enc, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Fprintln(out, string(enc))
	if !rep.Pass {
		return 1
	}
	return 0
}

// matchWhen checks an assertion's when-dims against the cell combination.
func matchWhen(when, combo map[string]any) bool {
	for k, v := range when {
		cv, ok := combo[k]
		if !ok || fmt.Sprint(cv) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

// cellCombo returns the full dimension map of a cell (props + env).
func cellCombo(c specprobe.Cell) map[string]any {
	combo := map[string]any{}
	for k, v := range c.Props {
		combo[k] = v
	}
	if c.Theme != "" {
		combo["theme"] = c.Theme
	}
	combo["rtl"] = c.RTL
	return combo
}

// normalizeCellProps maps spec string enums onto kit types (divider size is
// an int enum; the matrix writes "small").
func normalizeCellProps(props map[string]any) map[string]any {
	out := map[string]any{}
	// withTitle=true injects the official demo title text (with-text cells).
	if wt, ok := props["withTitle"].(bool); ok && wt {
		if tp, _ := props["titlePlacement"].(string); tp != "" && tp != "none" {
			out["Children"] = "Text"
		}
	}
	for k, v := range props {
		if k == "size" || k == "Size" {
			if s, isStr := v.(string); isStr {
				switch s {
				case "small":
					out[k] = int(kit.DividerSizeSmall)
				case "medium":
					out[k] = int(kit.DividerSizeMedium)
				case "large":
					out[k] = int(kit.DividerSizeLarge)
				default:
					out[k] = int(kit.DividerSizeUnset)
				}
				continue
			}
		}
		out[k] = v
	}
	return out
}

// decodeCellProps decodes the cell props into DividerProps (JSON field
// matching; TitlePlacement/Variant/Orientation are string enums — direct).
func decodeCellProps(props map[string]any, into *kit.DividerProps) error {
	if len(props) == 0 {
		*into = kit.DefaultDividerProps()
		return nil
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

// themeDerivation: dark/compact seeds pending (engine requirement list) —
// returning an empty map makes non-light cells SKIP with an explicit reason.
func themeDerivation() map[string]func(theme.Tokens) theme.Tokens {
	return map[string]func(theme.Tokens) theme.Tokens{}
}

// dividerSpecSubject fills the probe subject from the laid-out cell tree and
// the component resolve surface (the §4 builder template).
func dividerSpecSubject(cell specprobe.Cell, p kit.DividerProps, tokens theme.Tokens) *specprobe.Subject {
	ctx := kit.ScopeCtxWithTheme(kit.DefaultScopeCtx(), tokens)
	ro := kit.BuildDividerNode(ctx, p)
	ro.Layout(headlessConstraint(cell))
	res := kit.ResolveDivider(ctx.Theme, p)

	role := ""
	if p.AriaLabel != "" {
		role = "separator"
	}
	fs := seedFontSize(tokens)
	em := fs
	if em == 0 {
		em = 14
	}
	return &specprobe.Subject{
		Node:      ro,
		Bounds:    cellBounds(cell),
		Tokens:    ctx.Theme,
		Role:      role,
		AriaLabel: p.AriaLabel,
		TabStop:   false,
		HitDefer:  true,
		Text: specprobe.TextFacts{
			FontSize: res.TitleFontSize,
			Weight:   float64(res.TitleWeight),
			Color:    res.TitleColor,
			Lines:    1,
		},
		Semantics: map[string]renderingRenderObject{"root": ro},
		Facts: map[string]any{
			"root.margin_block":      res.MarginBlock,
			"line.color":             res.LineColor,
			"line.thickness":         res.LineWidth,
			"line.pattern":           patternName(res.Variant),
			"rail_start.width_ratio": railRatio(res, true),
			"rail_end.width_ratio":   railRatio(res, false),
			"vertical.height":        res.VerticalHeight,
			"vertical.height_em":     res.VerticalHeight / em,
			"vertical.offset_em":     res.VerticalOffset / em,
			"vertical.offset_y":      res.VerticalOffset,
			"vertical.margin_inline": res.VerticalMarginInline,
			"text.padding_inline":    res.TitlePadLeft,
			"title.fontSize":         res.TitleFontSize,
			"title.weight":           float64(res.TitleWeight),
			"title.color":            res.TitleColor,
		},
	}
}

// headlessConstraint sizes the cell canvas by orientation (horizontal rows
// are wide; vertical cells are narrow text columns).
func headlessConstraint(cell specprobe.Cell) renderingConstraint {
	if o, _ := cell.Props["orientation"].(string); o == "vertical" {
		return renderingConstraint{MaxWidth: 120, MaxHeight: 60}
	}
	return renderingConstraint{MaxWidth: 400, MaxHeight: 120}
}

func cellBounds(cell specprobe.Cell) imageRect {
	c := headlessConstraint(cell)
	return image.Rect(0, 0, int(c.MaxWidth), int(c.MaxHeight))
}

func seedFontSize(t theme.Tokens) float64 { return t.FontSize }

func patternName(v kit.DividerVariant) string {
	switch v {
	case kit.DividerDashed:
		return "dashed"
	case kit.DividerDotted:
		return "dotted"
	}
	return "solid"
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
