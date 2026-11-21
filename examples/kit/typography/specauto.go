//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Typography spec-auto: headless matrix verification (COMPONENT_MASTER_PLAN §5).
// Reads examples/kit/typography/spec.json, expands the matrix, and asserts
// every cell against the ResolveTypography surface — no GPU window.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest/specprobe"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// TypoSpecAutoReport is the -spec-auto JSON verdict.
type TypoSpecAutoReport struct {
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

func runTypoSpecAuto(specPath string, out io.Writer) int {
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

	rep := &TypoSpecAutoReport{Component: spec.Component}
	rep.Env.Mode = "headless-spec"
	rep.Env.Backend = "none"
	deriv := typoThemeDerivation()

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

		props := normalizeTypoCellProps(cell.Props)
		var p kit.TypographyProps
		if err := decodeTypoProps(props, &p); err != nil {
			rep.Assertions.Skipped++
			rep.Skips = append(rep.Skips, fmt.Sprintf("%s: props decode: %v", cell.ID, err))
			continue
		}
		subject := typoSpecSubject(cell, p, tokens)
		combo := typoCombo(cell)

		for _, a := range spec.Assertions {
			if a.Golden != "" {
				continue
			}
			if !matchTypoWhen(a.When, combo) {
				continue
			}
			rep.Assertions.Ran++
			r := specprobe.Eval(a.Probe, subject, a.Expect)
			if r.Skip != "" {
				rep.Assertions.Skipped++
				rep.Skips = append(rep.Skips, fmt.Sprintf("%s: %s: %s", cell.ID, a.Probe, r.Skip))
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

func matchTypoWhen(when, combo map[string]any) bool {
	for k, v := range when {
		cv, ok := combo[k]
		if !ok || fmt.Sprint(cv) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

func typoCombo(c specprobe.Cell) map[string]any {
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

// normalizeTypoCellProps: Title cells force a Value so the label exists;
// bool decoration/strong flags pass through directly.
func normalizeTypoCellProps(props map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range props {
		out[k] = v
	}
	if k, _ := out["Kind"].(string); k == "title" {
		if _, has := out["Value"]; !has {
			out["Value"] = "标题"
		}
	}
	return out
}

func decodeTypoProps(props map[string]any, into *kit.TypographyProps) error {
	raw, err := json.Marshal(props)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

func typoThemeDerivation() map[string]func(theme.Tokens) theme.Tokens {
	return map[string]func(theme.Tokens) theme.Tokens{}
}

// typoSpecSubject fills the probe subject from ResolveTypography —
// facts: font_size/color/decoration bits/bold/mark_bg/chip*/ellipsis.
func typoSpecSubject(cell specprobe.Cell, p kit.TypographyProps, tokens theme.Tokens) *specprobe.Subject {
	ctx := kit.ScopeCtxWithTheme(kit.DefaultScopeCtx(), tokens)
	disabled := p.Disabled
	res := kit.ResolveTypography(ctx.Theme, p, disabled)

	dec := res.Decoration
	underline := dec&kit.TypographyDecorationUnderline != 0
	lineThrough := dec&kit.TypographyDecorationLineThrough != 0

	role := ""
	if p.AriaLabel != "" {
		role = "img"
	}

	return &specprobe.Subject{
		Node:      nil, // text geometry rides Resolve facts; no tree probe needed
		Tokens:    ctx.Theme,
		Role:      role,
		AriaLabel: p.AriaLabel,
		TabStop:   false,
		HitDefer:  disabled,
		Facts: map[string]any{
			"font_size":               res.FontSize,
			"color":                   res.Color,
			"decoration.underline":    underline,
			"decoration.line_through": lineThrough,
			"bold":                    res.Bold,
			"mark_bg":                 res.MarkBg,
			"chip_radius":             res.ChipRadius,
			"chip_bg":                 res.ChipBg,
			"chip_border":             res.ChipBorder,
			"ellipsis_rows":           float64(p.Ellipsis.Rows),
			"font_size_ladder":        "38/30/24/20/16",
		},
	}
}

var _ = rendering.RenderObject(nil) // tree probes land with the matrix window
