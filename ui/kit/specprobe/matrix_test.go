//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The real divider spec expands to the exact expected cell count: horizontal
// keeps all 7 dims (1×3×4×4×2×3×2 = 576) and vertical drops
// titlePlacement/size/plain (3×3×2 = 18) → 594 unique cells.
func TestExpandDividerMatrix(t *testing.T) {
	raw, err := os.ReadFile("../../examples/kit/divider/spec.json")
	if err != nil {
		t.Skipf("divider spec missing: %v", err)
	}
	var spec struct {
		Variants []MatrixDim `json:"variants"`
		Matrix   struct {
			Exclude []MatrixExclude `json:"exclude"`
		} `json:"matrix"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse divider spec: %v", err)
	}
	cells, err := ExpandMatrix(MatrixSpec{Variants: spec.Variants, Matrix: spec.Matrix})
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(cells) != 594 {
		t.Fatalf("cells = %d, want 594 (576 horizontal + 18 vertical)", len(cells))
	}

	// Determinism: expansion is id-stable.
	again, _ := ExpandMatrix(MatrixSpec{Variants: spec.Variants, Matrix: spec.Matrix})
	for i := range cells {
		if cells[i].ID != again[i].ID {
			t.Fatalf("cell %d id unstable: %q vs %q", i, cells[i].ID, again[i].ID)
		}
	}

	// Vertical cells carry no dropped dimensions; environment keys ride along.
	verticalProps := 0
	for _, c := range cells {
		if _, has := c.Props["Orientation"]; !has {
			continue
		}
		if c.Props["Orientation"] == "vertical" {
			verticalProps++
			for _, banned := range []string{"TitlePlacement", "Size", "Plain"} {
				if _, has := c.Props[banned]; has {
					t.Fatalf("vertical cell %q must drop %s", c.ID, banned)
				}
			}
		}
	}
	if verticalProps == 0 {
		t.Fatal("no vertical cells found")
	}

	// Environment dims: every cell has a theme, rtl toggles, and neither
	// leaks into props.
	themed := 0
	for _, c := range cells {
		if c.Theme == "" {
			t.Fatalf("cell %q lost its theme dim", c.ID)
		}
		if _, has := c.Props["theme"]; has {
			t.Fatalf("cell %q leaked theme into props", c.ID)
		}
		if _, has := c.Props["rtl"]; has {
			t.Fatalf("cell %q leaked rtl into props", c.ID)
		}
		if c.Theme == "light" {
			themed++
		}
	}
	if themed == 0 {
		t.Fatal("no light-theme cells")
	}

	// IDs are filename-safe and unique.
	seen := map[string]bool{}
	for _, c := range cells {
		if seen[c.ID] {
			t.Fatalf("duplicate cell id %q", c.ID)
		}
		seen[c.ID] = true
		if strings.ContainsAny(c.ID, "|/\\:*?\"<>") || strings.HasSuffix(c.ID, "_") {
			t.Fatalf("id %q is not filename-safe", c.ID)
		}
	}
}

// Exclude must carry an official reason in the spec (schema requires why);
// expansion respects the match semantics: partial matches do not drop.
func TestExcludeMatchIsExact(t *testing.T) {
	m := MatrixSpec{
		Variants: []MatrixDim{
			{Key: "orientation", Values: []any{"horizontal", "vertical"}},
			{Key: "size", Values: []any{"unset", "small"}},
		},
		Matrix: struct {
			Exclude []MatrixExclude `json:"exclude"`
		}{Exclude: []MatrixExclude{
			{When: map[string]any{"orientation": "vertical"}, Drop: []string{"size"}, Why: "size 仅水平"},
		}},
	}
	cells, err := ExpandMatrix(m)
	if err != nil {
		t.Fatal(err)
	}
	// horizontal×2 + vertical×1(size dropped collapses unset/small) = 3
	if len(cells) != 3 {
		t.Fatalf("cells = %d, want 3", len(cells))
	}
	for _, c := range cells {
		if c.Props["orientation"] == "vertical" {
			if _, has := c.Props["size"]; has {
				t.Fatalf("vertical cell must drop size: %q", c.ID)
			}
		} else if _, has := c.Props["size"]; !has {
			t.Fatalf("horizontal cell %q must keep size", c.ID)
		}
	}
}

// Zero-dimension and empty-value specs error out.
func TestExpandValidation(t *testing.T) {
	if _, err := ExpandMatrix(MatrixSpec{}); err == nil {
		t.Fatal("empty variants must error")
	}
	if _, err := ExpandMatrix(MatrixSpec{Variants: []MatrixDim{{Key: "x"}}}); err == nil {
		t.Fatal("empty values must error")
	}
}
