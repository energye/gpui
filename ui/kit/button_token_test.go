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
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func TestButtonComponentTokens(t *testing.T) {
	seed := theme.DefaultTokens().WithComponentTokens(map[string]map[string]string{
		"Button": {
			"contentFontSize": "20",
			"paddingInline":   "30",
			"fontWeight":      "600",
			"iconGap":         "10",
			"defaultBg":       "#ff0000",
			"defaultColor":    "#00ff00",
			"defaultBorderColor": "#0000ff",
		},
	})
	r := ResolveButton(seed, ButtonProps{Color: ButtonColorDefault, Variant: ButtonVariantOutlined})
	if r.FontSize != 20 || r.PadH != 30 || r.FontWeight != 600 || r.IconGap != 10 {
		t.Fatalf("resolved token geometry = %+v", r)
	}
	if r.Face.Bg.R != 1 || r.Face.Bg.G != 0 || r.Face.Bg.B != 0 {
		t.Fatalf("defaultBg=%v want red", r.Face.Bg)
	}
	if r.Face.Text.G != 1 || r.Face.Text.R != 0 {
		t.Fatalf("defaultColor=%v want green", r.Face.Text)
	}
	if r.Face.Border.B != 1 || r.Face.Border.R != 0 {
		t.Fatalf("defaultBorderColor=%v want blue", r.Face.Border)
	}
}

func TestConfigProviderComponentTokensScope(t *testing.T) {
	parent := DefaultScopeCtx()
	child := configProviderWidget{props: ConfigProviderProps{
		Components: map[string]map[string]string{"Button": {"contentFontSize": "18"}},
	}}.ProvideScope(parent)
	if got := theme.ComponentTokenNumber(child.Theme, "Button", "contentFontSize", 14); got != 18 {
		t.Fatalf("provider component token=%v want 18", got)
	}
}
