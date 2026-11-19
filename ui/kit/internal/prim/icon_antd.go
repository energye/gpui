//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package prim

import (
	"strconv"
	"strings"
	"sync"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Data lives in icon_antd_paths.go (generated); this file parses
// once, caches, and paints through rendering.FillPath.

var (
	antdIndexOnce sync.Once
	antdIndex     map[string]*IconAntdEntry
	antdParseOnce sync.Once
	antdParsed    map[string][]antdParsedPath
	antdViewBox   map[string]antdViewBoxRect
)

// antdViewBoxRect is a parsed svg viewBox in user units.
type antdViewBoxRect struct{ X, Y, W, H float64 }

// DefaultAntdViewBox is the viewBox antd writes on most official icons.
const DefaultAntdViewBox = "64 64 896 896"

// parseAntdViewBox parses "minX minY width height"; invalid input falls back
// to DefaultAntdViewBox so a typo cannot silently drop a glyph.
func parseAntdViewBox(s string) antdViewBoxRect {
	def := antdViewBoxRect{X: 64, Y: 64, W: 896, H: 896}
	if s == "" {
		return def
	}
	fields := strings.Fields(s)
	if len(fields) != 4 {
		return def
	}
	var v [4]float64
	for i, f := range fields {
		n, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return def
		}
		v[i] = n
	}
	if v[2] <= 0 || v[3] <= 0 {
		return def
	}
	return antdViewBoxRect{X: v[0], Y: v[1], W: v[2], H: v[3]}
}

type antdParsedPath struct {
	path *render.Path
	fill string
}

func buildAntdIndex() {
	antdIndex = make(map[string]*IconAntdEntry, len(IconAntdEntries))
	for i := range IconAntdEntries {
		e := &IconAntdEntries[i]
		antdIndex[e.Name+"|"+e.Theme] = e
	}
}

// AntdIconThemes lists the three official themes.
func AntdIconThemes() []string { return []string{"outlined", "filled", "twotone"} }

// AntdIconCount reports the official total (848).
func AntdIconCount() int { return len(IconAntdEntries) }

// LookupAntdIcon finds name+theme (theme case-insensitive, default outlined).
func LookupAntdIcon(name, iconTheme string) *IconAntdEntry {
	antdIndexOnce.Do(buildAntdIndex)
	th := strings.ToLower(strings.TrimSpace(iconTheme))
	if th == "" {
		th = "outlined"
	}
	if e, ok := antdIndex[name+"|"+th]; ok {
		return e
	}
	return nil
}

// IsKnownAntdIcon reports official coverage for name+theme.
func IsKnownAntdIcon(name, iconTheme string) bool { return LookupAntdIcon(name, iconTheme) != nil }

// AntdIconNames returns all official keys (Name|Theme) sorted by file order.
func AntdIconNames() []string {
	out := make([]string, 0, len(IconAntdEntries))
	for i := range IconAntdEntries {
		out = append(out, IconAntdEntries[i].Name+"|"+IconAntdEntries[i].Theme)
	}
	return out
}

func parsedAntdPaths() map[string][]antdParsedPath {
	antdParseOnce.Do(func() {
		antdIndexOnce.Do(buildAntdIndex)
		antdParsed = make(map[string][]antdParsedPath, len(IconAntdEntries))
		antdViewBox = make(map[string]antdViewBoxRect, len(IconAntdEntries))
		for i := range IconAntdEntries {
			e := &IconAntdEntries[i]
			key := e.Name + "|" + e.Theme
			var list []antdParsedPath
			for _, p := range e.Paths {
				parsed, err := render.ParseSVGPath(p.D)
				if err != nil || parsed == nil {
					continue
				}
				list = append(list, antdParsedPath{path: parsed, fill: p.Fill})
			}
			if len(list) > 0 {
				antdParsed[key] = list
				antdViewBox[key] = parseAntdViewBox(e.ViewBox)
			}
		}
	})
	return antdParsed
}

// PaintAntdIcon draws the official glyph in a size x size local box.
// Returns false when the icon is unknown (caller falls back).
// Colors: no-fill paths use main; primaryColor->main;
// secondaryColor->explicit second, else generate(main)[0] (official
// getSecondaryColor, opaque — never translucent primary).
//
// NOTE (E6 atlas attempt, reverted 2026-09-21): a pixel-level glyph atlas
// (rasterize once to ImageBuf, blit thereafter) FAILED pixel-identity:
// offscreen raster bytes are bit-correct, but the DrawImage blit shifts
// edge RGB (68->42 at equal alpha) — the FillPath-write and DrawImage-write
// paths disagree on alpha/gamma conventions somewhere inside the image
// pipeline. Fixing that is engine-wide image surgery, disproportionate to
// the need (human-speed scroll is already green, see window README).
// Kept: direct vector paint (correct everywhere). If the image pipeline
// conventions are ever unified, reintroduce the atlas behind this door.
func PaintAntdIcon(pc *rendering.PaintContext, size float64, name, iconTheme string, main, second theme.Color, hasSecond bool) bool {
	if pc == nil || size <= 0 {
		return false
	}
	th := strings.ToLower(strings.TrimSpace(iconTheme))
	if th == "" {
		th = "outlined"
	}
	return paintAntdVector(pc, size, name, th, main, second, hasSecond)
}

// paintAntdVector fills the parsed SVG paths through rendering.FillPath.
func paintAntdVector(pc *rendering.PaintContext, size float64, name, th string, main, second theme.Color, hasSecond bool) bool {
	list, ok := parsedAntdPaths()[name+"|"+th]
	if !ok || len(list) == 0 {
		return false
	}
	vb, ok := antdViewBox[name+"|"+th]
	if !ok || vb.W <= 0 || vb.H <= 0 {
		vb = antdViewBoxRect{X: 64, Y: 64, W: 896, H: 896}
	}
	scale := size / vb.W
	base := render.Translate(-vb.X*scale, -vb.Y*scale).Multiply(render.Scale(scale, scale))
	for _, pp := range list {
		var r, g, b, a float64
		switch pp.fill {
		case "primaryColor":
			r, g, b, a = main.R, main.G, main.B, main.A
		case "secondaryColor":
			if hasSecond {
				r, g, b, a = second.R, second.G, second.B, second.A
			} else {
				derived := AntdSecondaryForMain(main)
				r, g, b, a = derived.R, derived.G, derived.B, derived.A
			}
		default:
			r, g, b, a = main.R, main.G, main.B, main.A
		}
		if a <= 0 {
			continue
		}
		tp := pp.path.Transform(base)
		rendering.FillPath(pc, tp, r, g, b, a)
	}
	return true
}
