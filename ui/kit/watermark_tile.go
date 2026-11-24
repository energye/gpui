//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "math"

// watermark_tile.go — 印平铺数学（官方 useClips.getClips verbatim）：
// 先把单枚印旋转，取旋转包围盒（含原点，官方 left/right/top/bottom 以 0
// 起算）为单页；一页横排两份、竖排两份交错 = 最终背景块。背景块尺寸
// 向下取整（官方 backgroundSize Math.floor）。

// WatermarkMark is one mark center offset inside a repeat tile.
type WatermarkMark struct{ X, Y float64 }

// WatermarkTile is the resolved repeat geometry of one watermark pattern.
type WatermarkTile struct {
	MarkW, MarkH float64 // 单枚印尺寸
	CutW, CutH   float64 // 旋转后包围盒
	TileW, TileH float64 // 背景块（repeat 单元）
	RotateRad    float64
	Marks        [3]WatermarkMark // 一页内的三枚印中心（相对页左上）
}

// ComputeWatermarkTile mirrors antd useClips: rotate the mark, take the
// rotated bounding box, then interleave two marks across and two down.
func ComputeWatermarkTile(markW, markH, rotateDeg, gapX, gapY float64) WatermarkTile {
	t := WatermarkTile{MarkW: markW, MarkH: markH, RotateRad: rotateDeg * math.Pi / 180}
	rad := t.RotateRad
	cos, sin := math.Cos(rad), math.Sin(rad)
	// 官方以 0 起算的 min/max：包围盒恒包含原点。
	left, right, top, bottom := 0.0, 0.0, 0.0, 0.0
	halfW, halfH := markW/2, markH/2
	for _, pt := range [4][2]float64{{-halfW, -halfH}, {halfW, -halfH}, {halfW, halfH}, {-halfW, halfH}} {
		x := pt[0]*cos - pt[1]*sin
		y := pt[0]*sin + pt[1]*cos
		left, right = math.Min(left, x), math.Max(right, x)
		top, bottom = math.Min(top, y), math.Max(bottom, y)
	}
	t.CutW, t.CutH = right-left, bottom-top
	t.TileW = math.Floor((t.CutW+gapX)*2 + 1e-9)
	t.TileH = math.Floor(t.CutH + gapY + 1e-9)
	// 页内三枚印中心：剪影页原点对应旋转前的 (left, top)，故减去 left/top。
	t.Marks[0] = WatermarkMark{X: -left, Y: -top}
	t.Marks[1] = WatermarkMark{X: t.CutW + gapX - left, Y: -t.CutH/2 - gapY/2 - top}
	t.Marks[2] = WatermarkMark{X: t.CutW + gapX - left, Y: t.CutH/2 + gapY/2 - top}
	return t
}

// WatermarkTileCount counts repeat cells covering the container (facts).
func WatermarkTileCount(t WatermarkTile, boxW, boxH, offX, offY, gapX, gapY float64) int {
	if t.TileW <= 0 || t.TileH <= 0 {
		return 0
	}
	startX, startY := offX-gapX/2, offY-gapY/2
	n := 0
	for ty := startY; ty < boxH; ty += t.TileH {
		for tx := startX; tx < boxW; tx += t.TileW {
			n++
		}
	}
	return n
}