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

import (
	"fmt"
	"math"
	"strings"
)

// fc is the internal 0..255 integer color used by the antd theme derivation
// pipeline. It mirrors @ant-design/fast-color (FastColor) channel semantics
// and rounding so derived tokens match the official runtime values bit for
// bit. The public surface stays theme.Color (0..1 floats); fc never escapes
// the derivation code.
type fc struct {
	r, g, b int
	a       float64
}

// jsRound mirrors JavaScript Math.round (floor(x+0.5)), which differs from
// math.Round on negative halves. FastColor uses Math.round everywhere.
func jsRound(x float64) int { return int(math.Floor(x + 0.5)) }

func fcLimit(v, max int) int {
	if v > max {
		return max
	}
	if v < 0 {
		return 0
	}
	return v
}

func fcHex(s string) fc {
	c := Hex(s)
	return fc{r: jsRound(c.R * 255), g: jsRound(c.G * 255), b: jsRound(c.B * 255), a: c.A}
}

func (c fc) color() Color {
	return Color{R: float64(c.r) / 255, G: float64(c.g) / 255, B: float64(c.b) / 255, A: c.a}
}

func fcFromColor(c Color) fc {
	return fc{r: jsRound(c.R * 255), g: jsRound(c.G * 255), b: jsRound(c.B * 255), a: c.A}
}

func (c fc) max() int {
	m := c.r
	if c.g > m {
		m = c.g
	}
	if c.b > m {
		m = c.b
	}
	return m
}

func (c fc) min() int {
	m := c.r
	if c.g < m {
		m = c.g
	}
	if c.b < m {
		m = c.b
	}
	return m
}

// hue mirrors FastColor.getHue (rounded to integer degrees).
func (c fc) hue() float64 {
	delta := float64(c.max() - c.min())
	if delta == 0 {
		return 0
	}
	max := c.max()
	var h float64
	switch {
	case c.r == max:
		h = 60 * ((float64(c.g-c.b) / delta) + boolFloat(c.g < c.b, 6))
	case c.g == max:
		h = 60 * ((float64(c.b-c.r) / delta) + 2)
	default:
		h = 60 * ((float64(c.r-c.g) / delta) + 4)
	}
	return float64(jsRound(h))
}

func boolFloat(b bool, v float64) float64 {
	if b {
		return v
	}
	return 0
}

// hsvS mirrors FastColor.getHSVSaturation.
func (c fc) hsvS() float64 {
	delta := float64(c.max() - c.min())
	if delta == 0 {
		return 0
	}
	return delta / float64(c.max())
}

// hslS mirrors FastColor.getHSLSaturation.
func (c fc) hslS() float64 {
	delta := float64(c.max() - c.min())
	if delta == 0 {
		return 0
	}
	l := c.lightness()
	return delta / 255 / (1 - math.Abs(2*l-1))
}

// lightness mirrors FastColor.getLightness.
func (c fc) lightness() float64 { return float64(c.max()+c.min()) / 510 }

// value mirrors FastColor.getValue.
func (c fc) value() float64 { return float64(c.max()) / 255 }

// fromHSL mirrors FastColor.fromHsl (chroma/secondComponent formulation).
func fcFromHSL(h, s, l, a float64) fc {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	if s <= 0 {
		v := jsRound(l * 255)
		return fc{r: v, g: v, b: v, a: a}
	}
	var r, g, b float64
	hp := h / 60
	chroma := (1 - math.Abs(2*l-1)) * s
	x := chroma * (1 - math.Abs(math.Mod(hp, 2)-1))
	switch {
	case hp >= 0 && hp < 1:
		r, g = chroma, x
	case hp >= 1 && hp < 2:
		r, g = x, chroma
	case hp >= 2 && hp < 3:
		g, b = chroma, x
	case hp >= 3 && hp < 4:
		g, b = x, chroma
	case hp >= 4 && hp < 5:
		r, b = x, chroma
	case hp >= 5 && hp < 6:
		r, b = chroma, x
	}
	m := l - chroma/2
	return fc{r: jsRound((r + m) * 255), g: jsRound((g + m) * 255), b: jsRound((b + m) * 255), a: a}
}

// fromHSV mirrors FastColor.fromHsv (p/q/t formulation).
func fcFromHSV(h, s, v, a float64) fc {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	vv := jsRound(v * 255)
	out := fc{r: vv, g: vv, b: vv, a: a}
	if s <= 0 {
		return out
	}
	hh := h / 60
	i := int(math.Floor(hh))
	ff := hh - float64(i)
	p := jsRound(v * (1 - s) * 255)
	q := jsRound(v * (1 - s*ff) * 255)
	t := jsRound(v * (1 - s*(1-ff)) * 255)
	switch i {
	case 0:
		out.g, out.b = t, p
	case 1:
		out.r, out.b = q, p
	case 2:
		out.r, out.b = p, t
	case 3:
		out.r, out.g = p, q
	case 4:
		out.r, out.g = t, p
	default:
		out.g, out.b = p, q
	}
	return out
}

// lighten mirrors FastColor.lighten. Note: official passes the HSV
// saturation into the HSL constructor (getSaturation is deprecated alias of
// getHSVSaturation); kept verbatim — neutral bases (#000/#fff) have s=0 so
// the quirk is inert for the theme pipeline.
func (c fc) lighten(amount float64) fc {
	l := c.lightness() + amount/100
	if l > 1 {
		l = 1
	}
	return fcFromHSL(c.hue(), c.hsvS(), l, c.a)
}

// darken mirrors FastColor.darken (same saturation quirk as lighten).
func (c fc) darken(amount float64) fc {
	l := c.lightness() - amount/100
	if l < 0 {
		l = 0
	}
	return fcFromHSL(c.hue(), c.hsvS(), l, c.a)
}

// mix mirrors FastColor.mix: RGB linear interpolation, channels rounded,
// alpha rounded to 2 decimals.
func (c fc) mix(other fc, amount float64) fc {
	p := amount / 100
	calc := func(a, b int) int { return jsRound((float64(b)-float64(a))*p + float64(a)) }
	return fc{
		r: calc(c.r, other.r),
		g: calc(c.g, other.g),
		b: calc(c.b, other.b),
		a: float64(jsRound((c.a+(other.a-c.a)*p)*100)) / 100,
	}
}

// setA mirrors FastColor.setA = limitRange(value, 1): clamp only, no rounding.
func (c fc) setA(a float64) fc {
	if a > 1 {
		a = 1
	}
	if a < 0 {
		a = 0
	}
	c.a = a
	return c
}

// hexString mirrors FastColor.toHexString (lowercase, alpha suffix only
// when 0 <= a < 1).
func (c fc) hexString() string {
	s := fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
	if c.a >= 0 && c.a < 1 {
		s += fmt.Sprintf("%02x", jsRound(c.a*255))
	}
	return s
}

// rgbString mirrors FastColor.toRgbString.
func (c fc) rgbString() string {
	if c.a != 1 {
		return fmt.Sprintf("rgba(%d,%d,%d,%s)", c.r, c.g, c.b, trimNum(c.a))
	}
	return fmt.Sprintf("rgb(%d,%d,%d)", c.r, c.g, c.b)
}

// trimNum renders a float like JavaScript number→string for the alpha
// channel (shortest round-trip form, no trailing zeros).
func trimNum(v float64) string {
	s := fmt.Sprintf("%v", v)
	return s
}

// parseColor parses the color string forms the theme pipeline produces and
// consumes: #rgb / #rrggbb / #rrggbbaa / rgb(...) / rgba(...).
func parseColor(s string) fc {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		get2 := func(i int) int {
			var v int
			fmt.Sscanf(h[i:i+2], "%02x", &v)
			return v
		}
		switch len(h) {
		case 3:
			get1 := func(i int) int {
				var v int
				fmt.Sscanf(h[i:i+1], "%x", &v)
				return v * 17
			}
			return fc{r: get1(0), g: get1(1), b: get1(2), a: 1}
		case 6:
			return fc{r: get2(0), g: get2(1), b: get2(2), a: 1}
		case 8:
			return fc{r: get2(0), g: get2(1), b: get2(2), a: float64(get2(6)) / 255}
		}
		return fc{}
	}
	if strings.HasPrefix(s, "rgb") {
		inner := s[strings.Index(s, "(")+1 : strings.LastIndex(s, ")")]
		parts := strings.Split(inner, ",")
		var nums [4]float64
		nums[3] = 1
		for i := 0; i < len(parts) && i < 4; i++ {
			fmt.Sscanf(strings.TrimSpace(parts[i]), "%g", &nums[i])
		}
		return fc{r: fcLimit(jsRound(nums[0]), 255), g: fcLimit(jsRound(nums[1]), 255), b: fcLimit(jsRound(nums[2]), 255), a: nums[3]}
	}
	return fc{}
}