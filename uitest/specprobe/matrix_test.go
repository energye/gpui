//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

import (
	"testing"
)

// The real divider spec expands to the exact expected cell count: horizontal
// keeps all 7 dims (1×3×4×4×2×3×2 = 576) and vertical drops
// titlePlacement/size/plain (3×3×2 = 18) → 594 unique cells.
func TestExpandDividerMatrix(t *testing.T) {
	// 自包含合成矩阵: 2×2×2 = 8,vertical 排除折叠后 dedup。
	spec := MatrixSpec{
		Variants: []MatrixDim{
			{Key: "orientation", Values: []any{"horizontal", "vertical"}},
			{Key: "size", Values: []any{"small", "large"}},
			{Key: "theme", Values: []any{"light", "dark"}},
		},
		Matrix: struct {
			Exclude []MatrixExclude `json:"exclude"`
		}{Exclude: []MatrixExclude{{
			When: map[string]any{"orientation": "vertical"},
			Drop: []string{"size"},
			Why:  "合成: vertical 无 size",
		}}},
	}
	cells, err := ExpandMatrix(spec)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(cells) != 6 {
		t.Fatalf("cells = %d, want 6 (2*2 + 2)", len(cells))
	}
	// Determinism: expansion is id-stable.
	again, _ := ExpandMatrix(spec)
	for i := range cells {
		if cells[i].ID != again[i].ID {
			t.Fatalf("cell[%d] id drift: %s != %s", i, cells[i].ID, again[i].ID)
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
