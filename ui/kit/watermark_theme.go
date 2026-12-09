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

import (
	"math"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// watermark_theme.go — Watermark 默认值/token（官方 Font 默认 colorFill /
// fontSizeLG / sans-serif / center；rotate -22；gap [100,100]；offset gap/2；
// 图片印 120×64；多行行距 FontGap=3）。

// watermarkFontGap is the官方 useClips.FontGap (3).
const watermarkFontGap = 3

// WatermarkLine is one resolved content line.
type WatermarkLine struct {
	Text     string
	FontSize float64
	Weight   int
	Family   string
	Italic   bool
	Align    string
	Color    theme.Color
	Width    float64 // 实测行宽（无字面值时按估计）
	Height   float64 // 实测行高（布局行盒）
}

// WatermarkResolved carries the resolved watermark geometry + style.
type WatermarkResolved struct {
	Lines      []WatermarkLine
	FontSize   float64
	Color      theme.Color
	RotateDeg  float64
	GapX, GapY float64
	OffX, OffY float64
	MarkW      float64
	MarkH      float64
	BoxW, BoxH float64
	ImageBased bool
	ZIndex     float64
	MarkBelow  bool
	ImageBuf   *render.ImageBuf
	Seed       theme.Tokens
	Tile       WatermarkTile
}

// resolveWatermarkFont overlays one font level over another, then the seed
// defaults (官方 mergedFont: colorFill / fontSizeLG / sans-serif / center).
func resolveWatermarkFont(base, override WatermarkFont, seed theme.Tokens) WatermarkFont {
	out := base
	if override.Color != nil {
		out.Color = override.Color
	}
	if override.FontSize > 0 {
		out.FontSize = override.FontSize
	}
	if override.FontWeight != "" {
		out.FontWeight = override.FontWeight
	}
	if override.FontWeightNum > 0 {
		out.FontWeightNum = override.FontWeightNum
	}
	if override.FontFamily != "" {
		out.FontFamily = override.FontFamily
	}
	if override.FontStyle != "" {
		out.FontStyle = override.FontStyle
	}
	if override.TextAlign != "" {
		out.TextAlign = override.TextAlign
	}
	if out.FontSize <= 0 {
		out.FontSize = seed.FontSizeLG
	}
	if out.Color == nil {
		c := seed.ColorFill
		out.Color = &c
	}
	if out.TextAlign == "" {
		out.TextAlign = "center"
	}
	return out
}

// watermarkWeight maps官方 fontWeight (relative keywords/number).
func watermarkWeight(f WatermarkFont) int {
	if f.FontWeightNum > 0 {
		return f.FontWeightNum
	}
	switch f.FontWeight {
	case "lighter":
		return 300
	case "bold", "bolder": // CSS 相对关键字：父级 normal(400) 下 bold/bolder 均为 700
		return 700
	}
	return 400
}

// ResolveWatermark resolves one watermark (lines measured with face; nil face
// uses the estimate path).
func ResolveWatermark(seed theme.Tokens, p WatermarkProps, face Face) WatermarkResolved {
	r := WatermarkResolved{
		RotateDeg: WatermarkRotate(p),
		ZIndex:    WatermarkZIndex(p, seed),
		Seed:      seed,
		ImageBuf:  p.Image,
	}
	r.MarkBelow = r.ZIndex < 0
	r.GapX, r.GapY = WatermarkGap(p)[0], WatermarkGap(p)[1]
	r.OffX, r.OffY = WatermarkOffset(p)[0], WatermarkOffset(p)[1]
	r.BoxW, r.BoxH = WatermarkBox(p)
	base := resolveWatermarkFont(WatermarkFont{}, p.Font, seed)
	r.FontSize = base.FontSize
	r.Color = *base.Color

	if p.Image != nil {
		r.ImageBased = true
		r.MarkW, r.MarkH = p.Width, p.Height
		if r.MarkW <= 0 {
			r.MarkW = 120
		}
		if r.MarkH <= 0 {
			r.MarkH = 64
		}
		r.Tile = ComputeWatermarkTile(r.MarkW, r.MarkH, r.RotateDeg, r.GapX, r.GapY)
		return r
	}

	content := make([]WatermarkText, 0, len(p.ContentLines)+1)
	content = append(content, p.ContentLines...)
	if p.Content != "" {
		content = append(content, WatermarkText{Text: p.Content})
	}
	for _, c := range content {
		f := resolveWatermarkFont(base, c.Font, seed)
		lbl := prim.NewLabel(prim.LabelProps{
			Text: c.Text,
			Style: prim.TextStyle{
				FontSize: f.FontSize, Color: *f.Color, HasColor: true,
				Weight: prim.FontWeight(watermarkWeight(f)), Family: f.FontFamily,
			},
			Face: face, Seed: seed,
		})
		line := WatermarkLine{
			Text: c.Text, FontSize: f.FontSize, Weight: watermarkWeight(f),
			Family: f.FontFamily, Align: f.TextAlign, Color: *f.Color,
			Width: lbl.MeasureWidth(c.Text), Height: lbl.LineHeight(),
		}
		if f.FontStyle == "italic" || f.FontStyle == "oblique" {
			line.Italic = true
		}
		r.Lines = append(r.Lines, line)
	}
	r.MarkW, r.MarkH = p.Width, p.Height
	if r.MarkW <= 0 {
		for _, l := range r.Lines {
			r.MarkW = math.Max(r.MarkW, l.Width)
		}
		r.MarkW = math.Ceil(r.MarkW)
	}
	if r.MarkH <= 0 {
		h := 0.0
		for i, l := range r.Lines {
			h += l.Height
			if i > 0 {
				h += watermarkFontGap
			}
		}
		r.MarkH = math.Ceil(h)
	}
	r.Tile = ComputeWatermarkTile(r.MarkW, r.MarkH, r.RotateDeg, r.GapX, r.GapY)
	return r
}
