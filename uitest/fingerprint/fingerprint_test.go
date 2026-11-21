package fingerprint

// 原子验证：合成图像→三表→基线→对账闭环（无图落盘，数字进数字出）。

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestExtractGridAndBands(t *testing.T) {
	img := solid(100, 100, color.RGBA{255, 255, 255, 255})
	// 一条黑带 y=[40,50)（模拟文本行）
	for y := 40; y < 50; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{20, 20, 20, 255})
		}
	}
	tbl := Extract(img, 4, [3]float64{255, 255, 255}, 24, 0.05)
	if tbl.Grid.Cells != 4 {
		t.Fatalf("cells = %d", tbl.Grid.Cells)
	}
	// 带覆盖黑带行（[40,50) 含在某个 band 内）
	found := false
	for _, b := range tbl.InkBands {
		if b.Start <= 40 && b.End >= 50 {
			found = true
		}
	}
	if !found {
		t.Fatalf("ink band [40,50) not captured: %+v", tbl.InkBands)
	}
}

func TestBaselineRoundtripAndDiff(t *testing.T) {
	img := solid(64, 64, color.RGBA{240, 240, 240, 255})
	for y := 20; y < 24; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{10, 10, 10, 255})
		}
	}
	tbl := Extract(img, 2, [3]float64{240, 240, 240}, 24, 0.05)
	path := filepath.Join(t.TempDir(), "fp.json")
	if err := WriteBaseline(path, tbl); err != nil {
		t.Fatal(err)
	}
	base, err := LoadBaseline(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("baseline missing")
	}
	lines, red := Diff(base, tbl, 8, 2)
	if red != 0 {
		t.Fatalf("identical frames must diff clean: %v", lines)
	}

	// 平移 5px 的带：bandTol=2 → 红
	img2 := solid(64, 64, color.RGBA{240, 240, 240, 255})
	for y := 25; y < 29; y++ {
		for x := 0; x < 64; x++ {
			img2.Set(x, y, color.RGBA{10, 10, 10, 255})
		}
	}
	tbl2 := Extract(img2, 2, [3]float64{240, 240, 240}, 24, 0.05)
	_, red = Diff(base, tbl2, 8, 2)
	if red == 0 {
		t.Fatal("5px band shift must be red")
	}
}
