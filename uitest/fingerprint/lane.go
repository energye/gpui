//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package fingerprint

// lane.go — 通用指纹基线车道（DEV_MODE §10.1）：真窗帧缓冲内存读回 →
// 三数字表 → 基线落盘（mode=baseline）或数值 diff（mode=check）。窗口
// 生命周期由调用方接线（app.Run 前起 goroutine，报 JSON 退出码=红）。
// 位图只在管道内消化，落盘只有 JSON。

import (
	"encoding/json"
	"fmt"
	"image"
	"time"

	"github.com/energye/gpui/ui/kit"
)

// Lane runs one fingerprint capture/check against a live window.
// exit=red count（0=绿）；首采 mode=baseline。
func Lane(win *kit.Window, mode, path string) int {
	var rep map[string]any
	ready := false
	for i := 0; i < 100; i++ {
		if win.RootNode() != nil && win.FrameStats().Presents >= 1 {
			ready = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ready {
		rep = map[string]any{"pass": false, "fail": "window never presented"}
	} else {
		time.Sleep(300 * time.Millisecond) // settle（静态窗 retained，静置即稳）
		img, ok := win.SnapshotImage()
		if !ok {
			rep = map[string]any{"pass": false, "fail": "snapshot readback failed"}
		} else {
			rep = laneTables(mode, path, img)
		}
	}
	raw, _ := json.Marshal(rep)
	fmt.Println(string(raw))
	if v, ok := rep["pass"].(bool); !ok || !v {
		return 1
	}
	return 0
}

func laneTables(mode, path string, img image.Image) map[string]any {
	b := img.Bounds()
	corner := func(x, y int) [3]float64 {
		r, g, bl, _ := img.At(x, y).RGBA()
		return [3]float64{float64(r >> 8), float64(g >> 8), float64(bl >> 8)}
	}
	c1, c2 := corner(2, 2), corner(b.Dx()-3, 2)
	bg := [3]float64{(c1[0] + c2[0]) / 2, (c1[1] + c2[1]) / 2, (c1[2] + c2[2]) / 2}
	tbl := Extract(img, 16, bg, 24, 0.005)
	if mode == "baseline" {
		if err := WriteBaseline(path, tbl); err != nil {
			return map[string]any{"pass": false, "fail": err.Error()}
		}
		return map[string]any{"pass": true, "mode": "baseline", "path": path,
			"ink_bands": len(tbl.InkBands), "grid_cells": tbl.Grid.Cells,
			"bg": fmt.Sprintf("#%02x%02x%02x", int(bg[0]), int(bg[1]), int(bg[2]))}
	}
	base, err := LoadBaseline(path)
	if err != nil {
		return map[string]any{"pass": false, "fail": "baseline missing: " + err.Error()}
	}
	lines, red := Diff(base, tbl, 8, 3)
	return map[string]any{"pass": red == 0, "mode": "check", "red": red, "lines": lines}
}
