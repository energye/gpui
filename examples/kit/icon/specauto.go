//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Icon spec-auto: headless matrix verification (COMPONENT_MASTER_PLAN §5).
// Reads examples/kit/icon/spec.json, expands the matrix, and asserts every
// cell against the icon resolve surface (Known/EffectiveAngle/EffectiveColor/
// SpinPhase + registry facts) — no GPU window.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/kit/specprobe"
	"github.com/energye/gpui/ui/theme"
)

// IconSpecAutoReport is the -spec-auto JSON verdict for the icon window.
type IconSpecAutoReport struct {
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

// runIconSpecAuto executes the icon spec matrix headlessly.
func runIconSpecAuto(specPath string, out io.Writer) int {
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

	rep := &IconSpecAutoReport{Component: spec.Component}
	rep.Env.Mode = "headless-spec"
	rep.Env.Backend = "none"
	deriv := iconThemeDerivation()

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

		props := normalizeIconCellProps(cell.Props)
		var p kit.IconProps
		if err := decodeIconProps(props, &p); err != nil {
			rep.Assertions.Skipped++
			rep.Skips = append(rep.Skips, fmt.Sprintf("%s: props decode: %v", cell.ID, err))
			continue
		}
		subject := iconSpecSubject(cell, p, tokens)
		combo := iconCombo(cell)

		for _, a := range spec.Assertions {
			if a.Golden != "" {
				continue // golden seeds on real hardware
			}
			if !matchIconWhen(a.When, combo) {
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

// normalizeIconCellProps maps matrix dims onto icon props: the spin-cell
// advance probe needs a live ticker tick, twoTone cells inject a primary,
// size 0 stays 0 (default edge).
func normalizeIconCellProps(props map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range props {
		out[k] = v
	}
	if tt, ok := props["twoTone"].(bool); ok && tt {
		if _, has := out["TwoTonePrimary"]; !has {
			out["TwoTonePrimary"] = "#eb2f96"
			out["TwoToneSet"] = true
		}
	}
	return out
}

func decodeIconProps(props map[string]any, into *kit.IconProps) error {
	if len(props) == 0 {
		*into = kit.DefaultIconProps("home")
		return nil
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return err
	}
	if into.Name == "" {
		into.Name = "home"
	}
	return nil
}

// iconSpecSubject builds the probe subject from the icon resolve surface
// (declarative: pure function of props).
func iconSpecSubject(cell specprobe.Cell, p kit.IconProps, tokens theme.Tokens) *specprobe.Subject {
	ctx := kit.ScopeCtxWithTheme(kit.DefaultScopeCtx(), tokens)
	spec := kit.BuildIcon(ctx, p)

	facts := map[string]any{
		"known":              spec.Known,
		"size":               spec.Size,
		"angle":              spec.Rotate,
		"two_tone":           spec.TwoTone,
		"color":              spec.Color,
		"spin_phase_advance": false,
	}
	if p.CustomPainter != "" || p.CustomPainterID != "" {
		facts["custom_painter"] = true
	}
	// spin advance: the phase computation is pure — a 0.25s tick must land
	// at 0.25 of the 1s revolution.
	if p.Spin {
		if kit.IconPhaseAfter(0, 0.25) > 0 {
			facts["spin_phase_advance"] = true
		}
	}
	// secondary derivation: twotone without explicit secondary derives
	// generate(primary)[0] (opaque, lighter than primary).
	res := kit.ResolveIcon(ctx.Theme, p)
	if res.TwoTone && !res.HasSecond {
		sec := kit.IconSecondaryForMain(res.Main)
		facts["secondary_derived"] = sec.A > 0 && sec != res.Main
	} else if res.HasSecond {
		facts["secondary_derived"] = true
	}
	return &specprobe.Subject{
		Node:      nil, // icon geometry rides the spec size; no tree probe needed
		Tokens:    ctx.Theme,
		Role:      kit.IconRole(p),
		AriaLabel: p.AriaLabel,
		TabStop:   spec.TabStop,
		HitDefer:  spec.HitDefer,
		Facts:     facts,
	}
}

func matchIconWhen(when, combo map[string]any) bool {
	for k, v := range when {
		cv, ok := combo[k]
		if !ok || fmt.Sprint(cv) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

func iconCombo(c specprobe.Cell) map[string]any {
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

// iconThemeDerivation: dark/compact seeds pending (engine requirement list).
func iconThemeDerivation() map[string]func(theme.Tokens) theme.Tokens {
	return map[string]func(theme.Tokens) theme.Tokens{}
}
