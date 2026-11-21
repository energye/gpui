//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package theme

import "math"

// Palette generation mirrors @ant-design/colors generate() (the algorithm
// behind antd's color palettes). Light: 5 lighter steps + base + 4 darker
// steps on HSV ladders. Dark: the light pattern remixed toward #141414 per
// the official darkColorMap table.

const (
	hueStep         = 2    // 色相阶梯
	saturationStep  = 0.16 // 饱和度阶梯，浅色部分
	saturationStep2 = 0.05 // 饱和度阶梯，深色部分
	brightnessStep1 = 0.05 // 亮度阶梯，浅色部分
	brightnessStep2 = 0.15 // 亮度阶梯，深色部分
	lightColorCount = 5    // 浅色数量，主色上
	darkColorCount  = 4    // 深色数量，主色下
)

// darkColorMap mirrors @ant-design/colors generate.js darkColorMap.
var darkColorMap = [10]struct {
	index  int
	amount float64
}{
	{7, 15}, {6, 25}, {5, 30}, {5, 45}, {5, 65},
	{5, 85}, {4, 90}, {3, 95}, {2, 97}, {1, 98},
}

type hsv struct{ h, s, v float64 }

func (c fc) toHSV() hsv { return hsv{h: c.hue(), s: c.hsvS(), v: c.value()} }

// paletteHue mirrors getHue: cool hues (60..240) rotate one way, warm the
// other; light steps and dark steps rotate opposite.
func paletteHue(c hsv, i int, light bool) float64 {
	var hue float64
	hr := float64(jsRound(c.h))
	if hr >= 60 && hr <= 240 {
		if light {
			hue = hr - hueStep*float64(i)
		} else {
			hue = hr + hueStep*float64(i)
		}
	} else {
		if light {
			hue = hr + hueStep*float64(i)
		} else {
			hue = hr - hueStep*float64(i)
		}
	}
	if hue < 0 {
		hue += 360
	} else if hue >= 360 {
		hue -= 360
	}
	return hue
}

// paletteSaturation mirrors getSaturation.
func paletteSaturation(c hsv, i int, light bool) float64 {
	// grey color don't change saturation
	if c.h == 0 && c.s == 0 {
		return c.s
	}
	var s float64
	if light {
		s = c.s - saturationStep*float64(i)
	} else if i == darkColorCount {
		s = c.s + saturationStep
	} else {
		s = c.s + saturationStep2*float64(i)
	}
	if s > 1 {
		s = 1
	}
	// 第一格的 s 限制在 0.06-0.1 之间
	if light && i == lightColorCount && s > 0.1 {
		s = 0.1
	}
	if s < 0.06 {
		s = 0.06
	}
	return float64(jsRound(s*100)) / 100
}

// paletteValue mirrors getValue.
func paletteValue(c hsv, i int, light bool) float64 {
	var v float64
	if light {
		v = c.v + brightnessStep1*float64(i)
	} else {
		v = c.v - brightnessStep2*float64(i)
	}
	v = math.Max(0, math.Min(1, v))
	return float64(jsRound(v*100)) / 100
}

// GeneratePalette returns the 10-step antd palette for base (index 0 =
// lightest / dark theme step 1, index 5 = base color in light mode).
// dark selects the official dark-theme remix (background #141414).
func GeneratePalette(base Color, dark bool) [10]Color {
	p := fcFromColor(base)
	c := p.toHSV()
	var patterns [10]fc
	for i := lightColorCount; i > 0; i-- {
		patterns[lightColorCount-i] = fcFromHSV(
			paletteHue(c, i, true),
			paletteSaturation(c, i, true),
			paletteValue(c, i, true), 1)
	}
	patterns[5] = p
	for i := 1; i <= darkColorCount; i++ {
		patterns[5+i] = fcFromHSV(
			paletteHue(c, i, false),
			paletteSaturation(c, i, false),
			paletteValue(c, i, false), 1)
	}
	var out [10]Color
	if dark {
		bg := fcHex("#141414")
		for i, m := range darkColorMap {
			out[i] = bg.mix(patterns[m.index], m.amount).color()
		}
		return out
	}
	for i, pc := range patterns {
		out[i] = pc.color()
	}
	return out
}

// PresetBaseColors mirrors antd defaultPresetColors (themes/seed.ts).
// pink is the deprecated alias of magenta, kept for parity.
var PresetBaseColors = map[string]string{
	"blue":     "#1677FF",
	"purple":   "#722ED1",
	"cyan":     "#13C2C2",
	"green":    "#52C41A",
	"magenta":  "#EB2F96",
	"pink":     "#EB2F96",
	"red":      "#F5222D",
	"orange":   "#FA8C16",
	"yellow":   "#FADB14",
	"volcano":  "#FA541C",
	"geekblue": "#2F54EB",
	"gold":     "#FAAD14",
	"lime":     "#A0D911",
}