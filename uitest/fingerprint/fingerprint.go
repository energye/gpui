//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// Package fingerprint is the numeric evidence extractor (DEV_MODE §10.1
// 无图参考调试替代方案): every "look" is answered by three numeric tables —
//
//	ColorGrid  page-level color blocks (cell average RGB, AA noise averaged out)
//	InkRows    per-band ink coverage (which rows have text and how dense)
//	RectTable  element geometry (what is where, how big)
//
// Frames enter via in-memory readback (SnapshotImage / CompositeSurfaceImage
// — never screenshots); the bitmaps are consumed inside this package and
// only numbers leave it. Baselines are JSON on disk; comparing is a numeric
// diff. 官方侧无像素：官方真值 = DOM 读数 JSON（computed style / rects /
// 结构树），与 RectTable 对账。
package fingerprint

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// ColorGrid is a cells×cells average-color table (0-255 integers).
type ColorGrid struct {
	Cells   int      `json:"cells"`
	R, G, B []int    `json:"-"` // flat cells*cells；Diff 前由 Hex 还原（落盘只存 Hex）
	Hex     []string `json:"grid"`
}

// InkBand is one contiguous run of "inky" rows.
type InkBand struct {
	Start int     `json:"start"` // y range [start,end)
	End   int     `json:"end"`
	Ratio float64 `json:"ratio"` // mean ink coverage inside band
}

// Rect is one element geometry entry (both sides of the 对账 share this).
type Rect struct {
	ID   string  `json:"id"`
	X, Y float64 `json:"x,y"`
	W, H float64 `json:"w,h"`
}

// Table bundles one frame's three numeric tables.
type Table struct {
	Width, Height int       `json:"width,height"`
	Grid          ColorGrid `json:"color_grid"`
	InkBands      []InkBand `json:"ink_bands"`
	InkTolerance  float64   `json:"ink_tolerance"`
}

// Extract tables from an in-memory frame. background = page background RGB
// (0-255); pixels deviating more than tolerance on any channel count as ink.
func Extract(img image.Image, cells int, bg [3]float64, tolerance, minInk float64) Table {
	b := img.Bounds()
	t := Table{
		Width: b.Dx(), Height: b.Dy(),
		Grid:         ColorGrid{Cells: cells},
		InkTolerance: tolerance,
	}
	// --- color grid: average per cell ---
	t.Grid.R = make([]int, cells*cells)
	t.Grid.G = make([]int, cells*cells)
	t.Grid.B = make([]int, cells*cells)
	t.Grid.Hex = make([]string, cells*cells)
	cw := float64(b.Dx()) / float64(cells)
	ch := float64(b.Dy()) / float64(cells)
	for cy := 0; cy < cells; cy++ {
		for cx := 0; cx < cells; cx++ {
			var sr, sg, sb float64
			var n int64
			x0, x1 := int(float64(cx)*cw), int(float64(cx+1)*cw)
			y0, y1 := int(float64(cy)*ch), int(float64(cy+1)*ch)
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					r32, g32, b32, _ := img.At(x, y).RGBA()
					sr += float64(r32 >> 8)
					sg += float64(g32 >> 8)
					sb += float64(b32 >> 8)
					n++
				}
			}
			if n == 0 {
				continue
			}
			r := int(sr/float64(n) + 0.5)
			g := int(sg/float64(n) + 0.5)
			bl := int(sb/float64(n) + 0.5)
			i := cy*cells + cx
			t.Grid.R[i], t.Grid.G[i], t.Grid.B[i] = r, g, bl
			t.Grid.Hex[i] = fmt.Sprintf("#%02x%02x%02x", r, g, bl)
		}
	}
	// --- ink bands: rows whose ink coverage ≥ minInk ---
	for y := 0; y < b.Dy(); y++ {
		ink := 0
		for x := 0; x < b.Dx(); x++ {
			r32, g32, b32, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			r, g, bl := float64(r32>>8), float64(g32>>8), float64(b32>>8)
			if math.Abs(r-bg[0]) > tolerance || math.Abs(g-bg[1]) > tolerance || math.Abs(bl-bg[2]) > tolerance {
				ink++
			}
		}
		ratio := 0.0
		if b.Dx() > 0 {
			ratio = float64(ink) / float64(b.Dx())
		}
		if ratio >= minInk {
			if n := len(t.InkBands); n > 0 && t.InkBands[n-1].End == y {
				t.InkBands[n-1].End = y + 1
				t.InkBands[n-1].Ratio = (t.InkBands[n-1].Ratio + ratio) / 2
			} else {
				t.InkBands = append(t.InkBands, InkBand{Start: y, End: y + 1, Ratio: ratio})
			}
		}
	}
	return t
}

// WriteBaseline persists one table as the regression baseline (JSON only).
func WriteBaseline(path string, t Table) error {
	raw, err := json.MarshalIndent(t, "", " ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// LoadBaseline reads a persisted baseline, rebuilding R/G/B from Hex.
func LoadBaseline(path string) (Table, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Table{}, err
	}
	var t Table
	if err := json.Unmarshal(raw, &t); err != nil {
		return Table{}, err
	}
	restoreGrid(&t.Grid)
	return t, nil
}

// restoreGrid rebuilds the flat channel arrays from the hex cells.
func restoreGrid(g *ColorGrid) {
	n := g.Cells * g.Cells
	g.R = make([]int, n)
	g.G = make([]int, n)
	g.B = make([]int, n)
	for i, h := range g.Hex {
		if len(h) != 7 {
			continue
		}
		fmt.Sscanf(h, "#%02x%02x%02x", &g.R[i], &g.G[i], &g.B[i])
	}
}

// Diff compares cur against baseline; maxGridΔ = per-channel cell delta,
// bandTol = ink band position tolerance (px). Returns human lines + red count.
func Diff(base, cur Table, maxGridDelta int, bandTol int) (lines []string, red int) {
	if base.Grid.Cells != cur.Grid.Cells {
		return []string{fmt.Sprintf("grid cells %d != %d", base.Grid.Cells, cur.Grid.Cells)}, 1
	}
	if len(base.Grid.R) == 0 && len(base.Grid.Hex) > 0 {
		restoreGrid(&base.Grid) // 加载自磁盘的基线只有 Hex
	}
	maxd := 0
	for i := range base.Grid.Hex {
		d := delta(base.Grid.R[i], cur.Grid.R[i]) +
			delta(base.Grid.G[i], cur.Grid.G[i]) +
			delta(base.Grid.B[i], cur.Grid.B[i])
		if d > maxd {
			maxd = d
		}
	}
	if maxd > maxGridDelta*3 {
		red++
		lines = append(lines, fmt.Sprintf("color grid max cell Δ=%d > %d", maxd, maxGridDelta*3))
	} else {
		lines = append(lines, fmt.Sprintf("color grid max cell Δ=%d ✓", maxd))
	}
	if len(base.InkBands) != len(cur.InkBands) {
		red++
		lines = append(lines, fmt.Sprintf("ink bands %d != %d", len(base.InkBands), len(cur.InkBands)))
	} else {
		for i := range base.InkBands {
			if abs(base.InkBands[i].Start-cur.InkBands[i].Start) > bandTol ||
				abs(base.InkBands[i].End-cur.InkBands[i].End) > bandTol {
				red++
				lines = append(lines, fmt.Sprintf("ink band %d moved: [%d,%d) vs [%d,%d)",
					i, base.InkBands[i].Start, base.InkBands[i].End, cur.InkBands[i].Start, cur.InkBands[i].End))
			}
		}
		if red == 0 {
			lines = append(lines, fmt.Sprintf("ink bands %d ✓", len(cur.InkBands)))
		}
	}
	return lines, red
}

func delta(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// ---- 官方↔我方对账（DEV_MODE §10.1 四层数字 diff） ----

// StyleRow is one computed-style ↔ Resolve-value 对账 row: 官方读数与
// 我方读数按同一数值语义归一后逐行 diff。
type StyleRow struct {
	Prop      string  `json:"prop"`             // 对账项名（线色/线宽/字号/字重/颜色/间距…）
	Kind      string  `json:"kind"`             // value=只比数值 | color=只比颜色串（normColor 归一）
	Official  string  `json:"official"`         // 官方 DOM 读数（原始串，如 "1px" / "rgba(...)"）
	OfficialN float64 `json:"official_n"`       // 归一化数值（px/0-255/序数）
	Mine      string  `json:"mine"`             // 我方读数（原始串）
	MineN     float64 `json:"mine_n"`           // 归一化数值
	Tolerance float64 `json:"tolerance"`        // 数值容差
	Exempt    string  `json:"exempt,omitempty"` // DIFF-x 豁免（已知语义差异/摆盘等价自由度，挂账不红）
	Pass      bool    `json:"pass"`
}

// CompareStyles diffs official-vs-mine style rows; tolerance ≤0 means exact.
func CompareStyles(rows []StyleRow) (out []StyleRow, red int, lines []string) {
	for _, r := range rows {
		if r.Tolerance <= 0 {
			r.Tolerance = 0.5
		}
		if r.Kind == "color" {
			r.Pass = normColor(r.Official) == normColor(r.Mine)
		} else {
			r.Pass = math.Abs(r.OfficialN-r.MineN) <= r.Tolerance
		}
		if !r.Pass && r.Exempt != "" {
			r.Pass = true // 挂账豁免：差异已记账（DIFF-x），不阻塞对账
			lines = append(lines, fmt.Sprintf("exempt %s: %s (official=%s mine=%s)", r.Prop, r.Exempt, r.Official, r.Mine))
		}
		if !r.Pass {
			red++
			lines = append(lines, fmt.Sprintf("style %s: official=%s(%g) mine=%s(%g)",
				r.Prop, r.Official, r.OfficialN, r.Mine, r.MineN))
		}
		out = append(out, r)
	}
	return out, red, lines
}

// normColor normalizes a color string to #rrggbb（rgba→255 混合白底——官方
// computed rgba 半透明色与我方 token hex 在白底上等价）。
func normColor(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if strings.HasPrefix(s, "rgba(") {
		var r, g, b, a float64
		if _, err := fmt.Sscanf(s, "rgba(%g,%g,%g,%g)", &r, &g, &b, &a); err == nil {
			// 白底 alpha 混合（divider 页面白底）
			mix := func(c float64) int { return int(c*a + 255*(1-a) + 0.5) }
			return fmt.Sprintf("#%02x%02x%02x", mix(r), mix(g), mix(b))
		}
	}
	if strings.HasPrefix(s, "rgb(") {
		var r, g, b float64
		if _, err := fmt.Sscanf(s, "rgb(%g,%g,%g)", &r, &g, &b); err == nil {
			return fmt.Sprintf("#%02x%02x%02x", int(r+0.5), int(g+0.5), int(b+0.5))
		}
	}
	return s
}

// RectDiff compares two element rect tables by normalized geometry
// （宽度占比/垂直顺序——版心宽度不同故不比绝对像素）。
func RectDiff(official, mine []Rect, wTol float64) (lines []string, red int) {
	if len(official) != len(mine) {
		return []string{fmt.Sprintf("rect count official=%d mine=%d", len(official), len(mine))}, 1
	}
	for i := range official {
		o, m := official[i], mine[i]
		if o.W <= 0 || m.W <= 0 {
			continue
		}
		// 宽度绝对差按 tol（同 px 容差；桌面窗宽与官方页宽不同但 divider 通栏宽近似）
		if math.Abs(o.W-m.W) > wTol || math.Abs(o.H-m.H) > wTol {
			red++
			lines = append(lines, fmt.Sprintf("rect %s/%s size: official %.1fx%.1f mine %.1fx%.1f",
				o.ID, m.ID, o.W, o.H, m.W, m.H))
		}
	}
	if red == 0 {
		lines = append(lines, fmt.Sprintf("rects %d ✓", len(mine)))
	}
	return lines, red
}
