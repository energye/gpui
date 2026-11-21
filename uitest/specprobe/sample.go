//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Pixel sampling helpers for the v2 assertion kinds (color/colorRatio/
// colorDelta/描边扫描线) and the text-substring collector. All sampling works
// on image.Image frames in the same logical-pixel space as anchor rects
// (real-window audit frames are rendered at logical scale).

import (
	"fmt"
	"image"

	"github.com/energye/gpui/ui/rendering"
)

func rectStr(r rendering.Rect) string {
	return fmt.Sprintf("[%.1f,%.1f %.1fx%.1f]", r.Min.X, r.Min.Y, r.Max.X-r.Min.X, r.Max.Y-r.Min.Y)
}

// colorNear compares RGB within tolerance (0-255 per channel).
func colorNear(got [3]float64, want [3]float64, tol float64) bool {
	for i := 0; i < 3; i++ {
		d := got[i] - want[i]
		if d < 0 {
			d = -d
		}
		if d > tol {
			return false
		}
	}
	return true
}

// regionAvgColor returns the mean RGB of the rect region (alpha-weighted onto
// an opaque frame assumption; fully transparent pixels count as black).
func regionAvgColor(img image.Image, r rendering.Rect) ([3]float64, bool) {
	x0, y0, x1, y1 := clampRegion(img, r)
	if x0 >= x1 || y0 >= y1 {
		return [3]float64{}, false
	}
	var sum [3]float64
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, aa := img.At(x, y).RGBA()
			if aa == 0 {
				continue
			}
			sum[0] += float64(rr >> 8)
			sum[1] += float64(gg >> 8)
			sum[2] += float64(bb >> 8)
			n++
		}
	}
	if n == 0 {
		return [3]float64{}, false
	}
	return [3]float64{sum[0] / float64(n), sum[1] / float64(n), sum[2] / float64(n)}, true
}

// regionColorRatio returns the fraction of opaque pixels near the expected
// color within tolerance.
func regionColorRatio(img image.Image, r rendering.Rect, want [3]float64, tol float64) (ratio float64, total int, ok bool) {
	x0, y0, x1, y1 := clampRegion(img, r)
	if x0 >= x1 || y0 >= y1 {
		return 0, 0, false
	}
	total = (x1 - x0) * (y1 - y0)
	hit := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, aa := img.At(x, y).RGBA()
			if aa == 0 {
				continue
			}
			got := [3]float64{float64(rr >> 8), float64(gg >> 8), float64(bb >> 8)}
			if colorNear(got, want, tol) {
				hit++
			}
		}
	}
	return float64(hit) / float64(total), total, true
}

// regionMeanAbsDelta returns the mean absolute per-channel delta (0-255) of
// two frames over the region.
func regionMeanAbsDelta(base, cur image.Image, r rendering.Rect) (float64, bool) {
	x0, y0, x1, y1 := clampRegion(cur, r)
	if x0 >= x1 || y0 >= y1 {
		return 0, false
	}
	var sum float64
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			br, bg, bb, _ := base.At(x, y).RGBA()
			cr, cg, cb, _ := cur.At(x, y).RGBA()
			d := absDiff(float64(br>>8), float64(cr>>8))
			d += absDiff(float64(bg>>8), float64(cg>>8))
			d += absDiff(float64(bb>>8), float64(cb>>8))
			sum += d / 3
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}

// scanBorderWidth measures the border thickness on one rect edge by walking
// inward and counting contiguous near-color pixels from the edge line.
// Scanning line = the edge's center line (L3: 1px 边框唯一可靠通道).
func scanBorderWidth(img image.Image, r rendering.Rect, edge string, want [3]float64, tol float64) (float64, bool) {
	x0, y0, x1, y1 := clampRegion(img, r)
	if x0 >= x1 || y0 >= y1 {
		return 0, false
	}
	walk := func(px, py, dx, dy int) int {
		n := 0
		for i := 0; i < 8; i++ { // 描边宽测量上限 8px
			x, y := px+dx*i, py+dy*i
			if x < x0 || x >= x1 || y < y0 || y >= y1 {
				break
			}
			rr, gg, bb, aa := img.At(x, y).RGBA()
			if aa == 0 {
				break
			}
			got := [3]float64{float64(rr >> 8), float64(gg >> 8), float64(bb >> 8)}
			if !colorNear(got, want, tol) {
				break
			}
			n++
		}
		return n
	}
	switch edge {
	case "top":
		return float64(walk(x0+1, y0, 0, 1)+walk((x0+x1)/2, y0, 0, 1)) / 2, true
	case "bottom":
		return float64(walk(x0+1, y1-1, 0, -1)+walk((x0+x1)/2, y1-1, 0, -1)) / 2, true
	case "left":
		return float64(walk(x0, y0+1, 1, 0)+walk(x0, (y0+y1)/2, 1, 0)) / 2, true
	case "right":
		return float64(walk(x1-1, y0+1, -1, 0)+walk(x1-1, (y0+y1)/2, -1, 0)) / 2, true
	}
	return 0, false
}

// scanBorderColor returns the mean color of the first border pixel row on the
// given edge.
func scanBorderColor(img image.Image, r rendering.Rect, edge string) ([3]float64, bool) {
	x0, y0, x1, y1 := clampRegion(img, r)
	if x0 >= x1 || y0 >= y1 {
		return [3]float64{}, false
	}
	var px, py, dx, dy int
	switch edge {
	case "top":
		px, py, dx, dy = x0+1, y0, 1, 0
	case "bottom":
		px, py, dx, dy = x0+1, y1-1, 1, 0
	case "left":
		px, py, dx, dy = x0, y0+1, 0, 1
	case "right":
		px, py, dx, dy = x1-1, y0+1, 0, 1
	default:
		return [3]float64{}, false
	}
	var sum [3]float64
	n := 0
	for i := 0; i < (x1 - x0 - 2); i++ {
		x, y := px+dx*i, py+dy*i
		rr, gg, bb, aa := img.At(x, y).RGBA()
		if aa == 0 {
			continue
		}
		sum[0] += float64(rr >> 8)
		sum[1] += float64(gg >> 8)
		sum[2] += float64(bb >> 8)
		n++
	}
	if n == 0 {
		return [3]float64{}, false
	}
	return [3]float64{sum[0] / float64(n), sum[1] / float64(n), sum[2] / float64(n)}, true
}

// collectText concatenates the Text of all RenderText nodes in the subtree.
func CollectText(n rendering.RenderObject) string {
	out := ""
	var walk func(n rendering.RenderObject)
	walk = func(n rendering.RenderObject) {
		if n == nil {
			return
		}
		if t, ok := n.(*rendering.RenderText); ok && t.Text != "" {
			out += t.Text
		}
		for _, ch := range n.Children() {
			walk(ch)
		}
	}
	walk(n)
	return out
}

func clampRegion(img image.Image, r rendering.Rect) (int, int, int, int) {
	b := img.Bounds()
	x0 := int(r.Min.X)
	y0 := int(r.Min.Y)
	x1 := int(r.Max.X)
	y1 := int(r.Max.Y)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return x0, y0, x1, y1
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}
