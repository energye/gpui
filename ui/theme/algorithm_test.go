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
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Golden baselines: testdata/tokens_*.json are node extracts of the real
// antd 6.5.1 theme algorithms (scripts/browserbase/extract_tokens.mjs).
// Every Tokens field with an official counterpart is compared verbatim.

func loadOfficialTokens(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "tokens_"+name+".json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("parse golden: %v", err)
	}
	return m
}

// colorString renders a Color the way FastColor does (hex when opaque,
// rgba() otherwise).
func colorString(c Color) string {
	f := fcFromColor(c)
	if f.a == 1 {
		return f.hexString()
	}
	return f.rgbString()
}

func normShadow(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// officialMap projects Tokens onto official antd token names.
func officialMap(t Tokens) map[string]any {
	m := map[string]any{}
	putC := func(name string, c Color) { m[name] = colorString(c) }
	putN := func(name string, v float64) { m[name] = v }
	putS := func(name string, v string) { m[name] = v }

	putC("colorPrimary", t.ColorPrimary)
	putC("colorPrimaryHover", t.ColorPrimaryHover)
	putC("colorPrimaryActive", t.ColorPrimaryActive)
	putC("colorPrimaryBg", t.ColorPrimaryBg)
	putC("colorPrimaryBgHover", t.ColorPrimaryBgHover)
	putC("colorPrimaryBorder", t.ColorPrimaryBorder)
	putC("colorPrimaryBorderHover", t.ColorPrimaryBorderHover)
	putC("colorSuccess", t.ColorSuccess)
	putC("colorSuccessHover", t.ColorSuccessHover)
	putC("colorSuccessActive", t.ColorSuccessActive)
	putC("colorSuccessBg", t.ColorSuccessBg)
	putC("colorSuccessBgHover", t.ColorSuccessBgHover)
	putC("colorSuccessBorder", t.ColorSuccessBorder)
	putC("colorError", t.ColorError)
	putC("colorErrorHover", t.ColorErrorHover)
	putC("colorErrorActive", t.ColorErrorActive)
	putC("colorErrorBg", t.ColorErrorBg)
	putC("colorErrorBgHover", t.ColorErrorBgHover)
	putC("colorErrorBgFilledHover", t.ColorErrorBgFilledHover)
	putC("colorErrorBgActive", t.ColorErrorBgActive)
	putC("colorErrorBorder", t.ColorErrorBorder)
	putC("colorWarning", t.ColorWarning)
	putC("colorWarningHover", t.ColorWarningHover)
	putC("colorWarningActive", t.ColorWarningActive)
	putC("colorWarningBg", t.ColorWarningBg)
	putC("colorWarningBgHover", t.ColorWarningBgHover)
	putC("colorWarningBorder", t.ColorWarningBorder)
	putC("colorInfo", t.ColorInfo)
	putC("colorInfoBg", t.ColorInfoBg)
	putC("colorInfoBorder", t.ColorInfoBorder)
	putC("colorLink", t.ColorLink)
	putC("colorLinkHover", t.ColorLinkHover)
	putC("colorLinkActive", t.ColorLinkActive)
	putC("colorWhite", t.ColorWhite)
	putC("colorText", t.ColorText)
	putC("colorTextSecondary", t.ColorTextSecondary)
	putC("colorTextTertiary", t.ColorTextTertiary)
	putC("colorTextQuaternary", t.ColorTextQuaternary)
	putC("colorTextPlaceholder", t.ColorTextPlaceholder)
	putC("colorTextDisabled", t.ColorTextDisabled)
	putC("colorTextHeading", t.ColorTextHeading)
	putC("colorTextDescription", t.ColorTextDescription)
	putC("colorBgBase", t.ColorBgBase)
	putC("colorBgLayout", t.ColorBgLayout)
	putC("colorBgContainer", t.ColorBgContainer)
	putC("colorBgElevated", t.ColorBgElevated)
	putC("colorBgSpotlight", t.ColorBgSpotlight)
	putC("colorBgMask", t.ColorBgMask)
	putC("colorBgSolid", t.ColorBgSolid)
	putC("colorBgSolidHover", t.ColorBgSolidHover)
	putC("colorBgSolidActive", t.ColorBgSolidActive)
	putC("colorBgContainerDisabled", t.ColorBgContainerDisabled)
	putC("colorBorder", t.ColorBorder)
	putC("colorBorderSecondary", t.ColorBorderSecondary)
	putC("colorBorderDisabled", t.ColorBorderDisabled)
	putC("colorShadow", t.ColorShadow)
	putC("colorSplit", t.ColorSplit)
	putC("colorFill", t.ColorFill)
	putC("colorFillSecondary", t.ColorFillSecondary)
	putC("colorFillTertiary", t.ColorFillTertiary)
	putC("colorFillQuaternary", t.ColorFillQuaternary)
	putC("colorFillAlter", t.ColorFillAlter)
	putC("controlItemBgActiveDisabled", t.ControlItemBgActiveDisabled)

	putN("fontSize", t.FontSize)
	putN("fontSizeSM", t.FontSizeSM)
	putN("fontSizeLG", t.FontSizeLG)
	putN("fontSizeXL", t.FontSizeXL)
	putN("fontSizeHeading1", t.FontSizeHeading1)
	putN("fontSizeHeading2", t.FontSizeHeading2)
	putN("fontSizeHeading3", t.FontSizeHeading3)
	putN("fontSizeHeading4", t.FontSizeHeading4)
	putN("fontSizeHeading5", t.FontSizeHeading5)
	putN("lineHeight", t.LineHeight)
	putN("lineHeightSM", t.LineHeightSM)
	putN("lineHeightLG", t.LineHeightLG)
	putN("fontHeight", t.FontHeight)
	putN("fontHeightSM", t.FontHeightSM)
	putN("fontHeightLG", t.FontHeightLG)
	putN("sizeXXL", t.SizeXXL)
	putN("sizeXL", t.SizeXL)
	putN("sizeLG", t.SizeLG)
	putN("sizeMD", t.SizeMD)
	putN("sizeMS", t.SizeMS)
	putN("size", t.Size)
	putN("sizeSM", t.SizeSM)
	putN("sizeXS", t.SizeXS)
	putN("sizeXXS", t.SizeXXS)
	putN("controlHeight", t.ControlHeight)
	putN("controlHeightSM", t.ControlHeightSM)
	putN("controlHeightXS", t.ControlHeightXS)
	putN("controlHeightLG", t.ControlHeightLG)
	putN("controlInteractiveSize", t.ControlInteractiveSize)
	putN("borderRadius", t.Radius)
	putN("borderRadiusXS", t.RadiusXS)
	putN("borderRadiusSM", t.RadiusSM)
	putN("borderRadiusLG", t.RadiusLG)
	putN("borderRadiusOuter", t.RadiusOuter)
	putN("paddingXXS", t.PaddingXXS)
	putN("paddingXS", t.PaddingXS)
	putN("paddingSM", t.PaddingSM)
	putN("padding", t.Padding)
	putN("paddingMD", t.PaddingMD)
	putN("paddingLG", t.PaddingLG)
	putN("paddingContentHorizontal", t.PaddingContentHorizontal)
	putN("paddingContentHorizontalLG", t.PaddingContentHorizontalLG)
	putN("paddingXL", t.PaddingXL)
	putN("marginXXS", t.MarginXXS)
	putN("marginXS", t.MarginXS)
	putN("marginSM", t.MarginSM)
	putN("margin", t.Margin)
	putN("marginMD", t.MarginMD)
	putN("marginLG", t.MarginLG)
	putN("marginXL", t.MarginXL)
	putN("marginXXL", t.MarginXXL)
	putN("lineWidth", t.LineWidth)
	putN("lineWidthBold", t.LineWidthBold)
	putN("lineWidthFocus", t.LineWidthFocus)
	putN("controlOutlineWidth", t.ControlOutlineWidth)
	putN("fontWeightStrong", t.FontWeightStrong)
	putN("fontSizeIcon", t.FontSizeIcon)
	putN("opacityLoading", t.OpacityLoading)
	putN("zIndexBase", t.ZIndexBase)
	putN("zIndexPopupBase", t.ZIndexPopupBase)
	putN("sizePopupArrow", t.SizePopupArrow)

	putS("motionDurationFast", t.MotionDurationFast)
	putS("motionDurationMid", t.MotionDurationMid)
	putS("motionDurationSlow", t.MotionDurationSlow)
	putS("motionEaseOutCirc", t.MotionEaseOutCirc)
	putS("motionEaseInOutCirc", t.MotionEaseInOutCirc)
	putS("motionEaseOut", t.MotionEaseOut)
	putS("motionEaseInOut", t.MotionEaseInOut)
	putS("motionEaseOutBack", t.MotionEaseOutBack)
	putS("motionEaseInBack", t.MotionEaseInBack)
	putS("motionEaseInQuint", t.MotionEaseInQuint)
	putS("motionEaseOutQuint", t.MotionEaseOutQuint)
	putS("boxShadow", normShadow(t.BoxShadow))
	putS("boxShadowSecondary", normShadow(t.BoxShadowSecondary))
	putS("boxShadowTertiary", normShadow(t.BoxShadowTertiary))
	putS("boxShadowCard", normShadow(t.BoxShadowCard))
	putN("opacityImage", t.OpacityImage)
	putN("lineHeightHeading5", t.LineHeightHeading5)
	putN("lineHeightHeading4", t.LineHeightHeading4)
	putN("lineHeightHeading3", t.LineHeightHeading3)
	putC("colorTextLightSolid", t.ColorTextLightSolid)
	putC("colorFillContent", t.ColorFillContent)
	putN("lineHeightHeading2", t.LineHeightHeading2)
	putN("lineHeightHeading1", t.LineHeightHeading1)
	return m
}

func compareOfficial(t *testing.T, label string, got Tokens, official map[string]any) {
	t.Helper()
	m := officialMap(got)
	fails := 0
	for name, want := range m {
		w, ok := official[name]
		if !ok {
			t.Errorf("[%s] official token %q missing from golden dump", label, name)
			fails++
			continue
		}
		switch wv := w.(type) {
		case string:
			gs, _ := want.(string)
			ws := wv
			if strings.HasPrefix(name, "boxShadow") {
				ws = normShadow(wv)
				if gs != ws {
					t.Errorf("[%s] %s = %q want %q", label, name, gs, ws)
					fails++
				}
				continue
			}
			if strings.HasPrefix(name, "color") {
				// Color tokens compare as parsed colors: official output
				// mixes raw seed strings (#fff), rgb() and hex forms.
				gc, wc := parseColor(gs), parseColor(ws)
				if gc.r != wc.r || gc.g != wc.g || gc.b != wc.b || math.Abs(gc.a-wc.a) > 1e-9 {
					t.Errorf("[%s] %s = %q want %q", label, name, gs, ws)
					fails++
				}
				continue
			}
			if gs != ws {
				t.Errorf("[%s] %s = %q want %q", label, name, gs, ws)
				fails++
			}
		case float64:
			gn, _ := want.(float64)
			if math.Abs(gn-wv) > 1e-9 {
				t.Errorf("[%s] %s = %v want %v", label, name, gn, wv)
				fails++
			}
		default:
			t.Errorf("[%s] %s: unexpected golden type %T", label, name, w)
			fails++
		}
	}
	if fails == 0 {
		t.Logf("[%s] %d/%d official tokens match", label, len(m), len(m))
	}
}

func TestAlgorithm_DefaultGolden(t *testing.T) {
	compareOfficial(t, "default", DefaultAlgorithm(DefaultSeed()), loadOfficialTokens(t, "default"))
}

func TestAlgorithm_DarkGolden(t *testing.T) {
	seed := DefaultSeed()
	compareOfficial(t, "dark", DarkAlgorithm(seed, DefaultAlgorithm(seed)), loadOfficialTokens(t, "dark"))
}

func TestAlgorithm_CompactGolden(t *testing.T) {
	seed := DefaultSeed()
	compareOfficial(t, "compact", CompactAlgorithm(seed, DefaultAlgorithm(seed)), loadOfficialTokens(t, "compact"))
}

func TestAlgorithm_DarkCompactGolden(t *testing.T) {
	seed := DefaultSeed()
	base := DefaultAlgorithm(seed)
	compareOfficial(t, "dark_compact", CompactAlgorithm(seed, DarkAlgorithm(seed, base)), loadOfficialTokens(t, "dark_compact"))
}

// TestAlgorithm_DefaultTokensEquivalence pins DefaultTokens() to the
// derivation pipeline (single implementation, zero drift).
func TestAlgorithm_DefaultTokensEquivalence(t *testing.T) {
	got := DefaultTokens()
	want := DefaultAlgorithm(DefaultSeed())
	gm, wm := officialMap(got), officialMap(want)
	for name, wv := range wm {
		gv := gm[name]
		switch w := wv.(type) {
		case string:
			if strings.HasPrefix(name, "color") {
				gc, wc := parseColor(gv.(string)), parseColor(w)
				if gc.r != wc.r || gc.g != wc.g || gc.b != wc.b || math.Abs(gc.a-wc.a) > 1e-9 {
					t.Errorf("DefaultTokens().%s = %q want %q", name, gv, w)
				}
				continue
			}
			if gv.(string) != w {
				t.Errorf("DefaultTokens().%s = %q want %q", name, gv, w)
			}
		case float64:
			if math.Abs(gv.(float64)-w) > 1e-9 {
				t.Errorf("DefaultTokens().%s = %v want %v", name, gv, w)
			}
		}
	}
}

// TestPalette_GoldenAllPresets checks GeneratePalette against the official
// preset palettes (blue1..lime10 keys in the golden dumps), light and dark.
func TestPalette_GoldenAllPresets(t *testing.T) {
	for _, themeName := range []string{"default", "dark"} {
		official := loadOfficialTokens(t, themeName)
		dark := themeName == "dark"
		for name, hex := range PresetBaseColors {
			pal := GeneratePalette(Hex(hex), dark)
			for i := 0; i < 10; i++ {
				key := name + strconv.Itoa(i+1)
				want, ok := official[key].(string)
				if !ok {
					t.Errorf("[%s] official palette key %q missing", themeName, key)
					continue
				}
				if got := colorString(pal[i]); got != want {
					t.Errorf("[%s] %s = %s want %s", themeName, key, got, want)
				}
			}
		}
	}
}

// TestDarkCompact_Surface pins the headline dark/compact values consumed
// by components (readable regression anchors beyond the full golden diff).
func TestDarkCompact_Surface(t *testing.T) {
	d := DarkTokens()
	if colorString(d.ColorBgContainer) != "#141414" ||
		colorString(d.ColorBgElevated) != "#1f1f1f" ||
		colorString(d.ColorBorder) != "#424242" ||
		colorString(d.ColorBorderSecondary) != "#303030" {
		t.Fatalf("dark neutrals: %+v", d)
	}
	if d.ColorText.A != 0.85 || d.ColorText.R != 1 {
		t.Fatalf("dark text = %+v", d.ColorText)
	}
	if colorString(d.ColorPrimary) != "#1668dc" {
		t.Fatalf("dark primary = %s", colorString(d.ColorPrimary))
	}
	c := CompactTokens()
	if c.FontSize != 12 || c.FontSizeSM != 10 || c.ControlHeight != 28 ||
		c.ControlHeightSM != 21 || c.Size != 8 || c.Padding != 8 {
		t.Fatalf("compact scale: font=%v/%v height=%v/%v size=%v padding=%v",
			c.FontSize, c.FontSizeSM, c.ControlHeight, c.ControlHeightSM, c.Size, c.Padding)
	}
	dc := DarkCompactTokens()
	if colorString(dc.ColorBgContainer) != "#141414" || dc.FontSize != 12 || dc.ControlHeight != 28 {
		t.Fatalf("dark+compact compose: %+v", dc)
	}
}

// CSS 色语法解析（官方 colorful demo hsl/hwb 真值）。
func TestParseCSSColor(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"#f50", "#ff5500"},
		{"rgb(45, 183, 245)", "#2db7f5"},
		{"hsl(102, 53%, 61%)", "#86d067"},
		{"hwb(205 6% 9%)", "#0f8ee8"},
	}
	for _, tc := range cases {
		got := colorString(ParseCSSColor(tc.in))
		if got != tc.want {
			t.Errorf("ParseCSSColor(%q) = %s want %s", tc.in, got, tc.want)
		}
	}
}
