package prim

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func TestIcon_AntdLibrary(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "icon_antd_cases.json"))
	if err != nil {
		// prim testdata lives one level up for shared cases.
		raw, err = os.ReadFile(filepath.Join("..", "..", "testdata", "icon_antd_cases.json"))
		if err != nil {
			t.Skipf("antd cases missing: %v", err)
		}
	}
	var wrap struct {
		Cases []struct {
			ID       string   `json:"id"`
			Total    int      `json:"total"`
			Outlined int      `json:"outlined"`
			Filled   int      `json:"filled"`
			Twotone  int      `json:"twotone"`
			Key      string   `json:"key"`
			Name     string   `json:"name"`
			Theme    string   `json:"theme"`
			Paths    int      `json:"paths"`
			Fills    []string `json:"fills"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		t.Fatalf("decode antd cases: %v", err)
	}
	for _, c := range wrap.Cases {
		switch c.ID {
		case "ANT-COUNT":
			if AntdIconCount() != c.Total {
				t.Errorf("total=%d want %d", AntdIconCount(), c.Total)
			}
			got := map[string]int{}
			for i := range IconAntdEntries {
				got[IconAntdEntries[i].Theme]++
			}
			if got["outlined"] != c.Outlined || got["filled"] != c.Filled || got["twotone"] != c.Twotone {
				t.Errorf("themes=%v want o%d f%d t%d", got, c.Outlined, c.Filled, c.Twotone)
			}
		case "ANT-CHECK", "ANT-HOME-F", "ANT-ALERT":
			e := LookupAntdIcon(c.Name, c.Theme)
			if e == nil {
				t.Errorf("%s: missing %s|%s", c.ID, c.Name, c.Theme)
				continue
			}
			if len(e.Paths) != c.Paths {
				t.Errorf("%s: paths=%d want %d", c.ID, len(e.Paths), c.Paths)
			}
		case "ANT-SMILE":
			e := LookupAntdIcon(c.Name, c.Theme)
			if e == nil {
				t.Errorf("%s: missing", c.ID)
				continue
			}
			if len(e.Paths) != c.Paths {
				t.Errorf("%s: paths=%d want %d", c.ID, len(e.Paths), c.Paths)
				continue
			}
			for i, want := range c.Fills {
				if e.Paths[i].Fill != want {
					t.Errorf("%s: path %d fill=%q want %q", c.ID, i, e.Paths[i].Fill, want)
				}
			}
		}
	}
	// Every entry must parse to at least one path.
	bad := 0
	for k, list := range parsedAntdPaths() {
		if len(list) == 0 {
			t.Errorf("parsed empty: %s", k)
			bad++
		}
	}
	if got := len(parsedAntdPaths()); got != AntdIconCount() {
		t.Errorf("parsed=%d want %d", got, AntdIconCount())
	}
}

// TestIcon_AntdViewBoxes pins the official per-icon viewBox: 32 of the 848
// files are authored in "0 0 1024 1024" (loading, shopping-cart, bars, ...)
// while the rest use "64 64 896 896". Painting them all with the 896 crop
// over-scales those 32 by 1024/896 and clips their right/bottom edges.
func TestIcon_AntdViewBoxes(t *testing.T) {
	if got := parseAntdViewBox(""); got != (antdViewBoxRect{X: 64, Y: 64, W: 896, H: 896}) {
		t.Fatalf("default viewBox=%+v", got)
	}
	if got := parseAntdViewBox("0 0 1024 1024"); got != (antdViewBoxRect{X: 0, Y: 0, W: 1024, H: 1024}) {
		t.Fatalf("1024 viewBox=%+v", got)
	}
	if got := parseAntdViewBox("bogus"); got.W != 896 || got.H != 896 {
		t.Fatalf("invalid viewBox must fall back to 896, got %+v", got)
	}
	wide := 0
	for i := range IconAntdEntries {
		if IconAntdEntries[i].ViewBox == "0 0 1024 1024" {
			wide++
		}
	}
	if wide != 32 {
		t.Fatalf("1024-viewBox icons=%d want 32", wide)
	}
	parsedAntdPaths()
	for i := range IconAntdEntries {
		e := &IconAntdEntries[i]
		key := e.Name + "|" + e.Theme
		vb, ok := antdViewBox[key]
		if !ok {
			t.Fatalf("missing viewBox parse for %s", key)
		}
		if e.ViewBox == "" && vb.W != 896 {
			t.Fatalf("%s: default viewBox=%+v", key, vb)
		}
		if e.ViewBox == "0 0 1024 1024" && vb.W != 1024 {
			t.Fatalf("%s: 1024 viewBox=%+v", key, vb)
		}
	}
}

// TestIcon_AntdBarsHonorsViewBox is the pixel proof: BarsOutlined is authored
// in the 1024 system and its ink spans 64..960, i.e. a 4px margin at a 64px
// box. The old fixed 896 crop stretched it edge-to-edge (0..64).
func TestIcon_AntdBarsHonorsViewBox(t *testing.T) {
	const size = 64
	dc := render.NewContext(size, size)
	defer dc.Close()
	dc.BeginFrame()
	dc.ClearWithColor(render.White)
	pc := rendering.NewPaintContext(dc, 1)
	black := theme.Color{R: 0, G: 0, B: 0, A: 1}
	if !PaintAntdIcon(pc, size, "bars", "outlined", black, black, false) {
		t.Fatal("bars not painted")
	}
	img := dc.Image()
	x0, y0, x1, y1 := size, size, -1, -1
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r < 0xf000 || g < 0xf000 || b < 0xf000 {
				if x < x0 {
					x0 = x
				}
				if y < y0 {
					y0 = y
				}
				if x > x1 {
					x1 = x
				}
				if y > y1 {
					y1 = y
				}
			}
		}
	}
	if x0 < 2 || y0 < 2 || x1 > size-3 || y1 > size-3 {
		t.Fatalf("bars bbox=(%d,%d)-(%d,%d): 1024 viewBox must leave the official ~4px margin", x0, y0, x1, y1)
	}
}

// TestIcon_AntdAllGlyphsPaint guards the whole official set: every entry must
// put ink inside its box. A wrong viewBox or a dropped path shows up as an
// empty (or edge-clipped) render, which the catalog would show as a blank cell.
func TestIcon_AntdAllGlyphsPaint(t *testing.T) {
	const size = 24
	black := theme.Color{R: 0, G: 0, B: 0, A: 1}
	empty := make([]string, 0)
	for i := range IconAntdEntries {
		e := &IconAntdEntries[i]
		dc := render.NewContext(size, size)
		dc.BeginFrame()
		dc.ClearWithColor(render.White)
		ok := PaintAntdIcon(rendering.NewPaintContext(dc, 1), size, e.Name, e.Theme, black, black, false)
		img := dc.Image()
		ink := 0
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r < 0xf000 || g < 0xf000 || b < 0xf000 {
					ink++
				}
			}
		}
		if !ok || ink == 0 {
			empty = append(empty, e.Key)
		}
		dc.Close()
	}
	if len(empty) > 0 {
		t.Fatalf("%d official glyphs paint nothing: %v", len(empty), empty[:min(10, len(empty))])
	}
}
