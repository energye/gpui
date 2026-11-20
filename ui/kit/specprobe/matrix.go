//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Matrix expansion: variants × matrix.exclude → the exhaustive cell list a
// spec window renders (one cell per combination, id-stable for golden
// per-cell snapshots). Reserved environment keys ("theme", "rtl") become
// render-time concerns (tokens / text direction), not component props.

import (
	"fmt"
	"sort"
	"strings"
)

// MatrixDim mirrors spec.json variants[] (schema.json).
type MatrixDim struct {
	Key    string `json:"key"`
	Values []any  `json:"values"`
}

// MatrixExclude mirrors spec.json matrix.exclude[].
type MatrixExclude struct {
	When map[string]any `json:"when"`
	Drop []string       `json:"drop"`
	Why  string         `json:"why"`
}

// MatrixSpec is the spec.json variants+matrix block.
type MatrixSpec struct {
	Variants []MatrixDim `json:"variants"`
	Matrix   struct {
		Exclude []MatrixExclude `json:"exclude"`
	} `json:"matrix"`
}

// Reserved environment dimension keys: they steer the renderer (tokens /
// text direction) and never enter component props.
const (
	EnvTheme = "theme"
	EnvRTL   = "rtl"
)

// Cell is one expanded combination.
type Cell struct {
	ID    string         // deterministic, filename-safe: key=value_key=value...
	Props map[string]any // component props dimensions only
	Theme string         // environment dimension ("" → light default)
	RTL   bool           // environment dimension
}

// ExpandMatrix returns the exhaustive, deduplicated, id-stable cell list.
// exclude rules matching a combination drop the named dimension keys from
// that combination (the component default takes over — e.g. vertical
// dividers have no title/size/plain).
func ExpandMatrix(m MatrixSpec) ([]Cell, error) {
	if len(m.Variants) == 0 {
		return nil, fmt.Errorf("matrix needs at least one variant")
	}
	for _, d := range m.Variants {
		if len(d.Values) == 0 {
			return nil, fmt.Errorf("variant %q has no values", d.Key)
		}
	}

	// Cartesian product in declaration order.
	cells := []map[string]any{{}}
	for _, d := range m.Variants {
		var next []map[string]any
		for _, combo := range cells {
			for _, v := range d.Values {
				c := make(map[string]any, len(combo)+1)
				for k, e := range combo {
					c[k] = e
				}
				c[d.Key] = v
				next = append(next, c)
			}
		}
		cells = next
	}

	// Apply excludes: when a combination matches all `when` pairs, drop the
	// named keys (component defaults take over).
	for _, combo := range cells {
		for _, ex := range m.Matrix.Exclude {
			match := true
			for k, v := range ex.When {
				cv, has := combo[k]
				if !has || fmt.Sprint(cv) != fmt.Sprint(v) {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			for _, k := range ex.Drop {
				delete(combo, k)
			}
		}
	}

	// Materialize cells with stable ids; dedup (dropped dims can collapse
	// distinct combos onto the same props set).
	seen := map[string]bool{}
	var out []Cell
	for _, combo := range cells {
		keys := make([]string, 0, len(combo))
		for k := range combo {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		props := map[string]any{}
		cell := Cell{Props: props}
		var idParts []string
		for _, k := range keys {
			v := combo[k]
			switch k {
			case EnvTheme:
				tv, _ := v.(string)
				cell.Theme = tv
				idParts = append(idParts, k+"="+safeID(tv))
			case EnvRTL:
				b, _ := v.(bool)
				cell.RTL = b
				idParts = append(idParts, k+"="+fmt.Sprint(b))
			default:
				props[k] = v
				idParts = append(idParts, k+"="+safeID(fmt.Sprint(v)))
			}
		}
		cell.ID = strings.Join(idParts, "_")
		if seen[cell.ID] {
			continue
		}
		seen[cell.ID] = true
		out = append(out, cell)
	}
	return out, nil
}

// safeID sanitizes a value for a golden filename segment.
func safeID(s string) string {
	r := strings.NewReplacer(
		"|", "_", " ", "_", "/", "_", "\\", "_", ":", "_",
		"*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "=", "eq_",
	)
	return strings.ToLower(r.Replace(s))
}
