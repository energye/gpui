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

import "testing"

func TestComponentTokensMergeAndLookup(t *testing.T) {
	base := DefaultTokens().WithComponentTokens(map[string]map[string]string{
		"Button": {"contentFontSize": "20"},
	})
	next := base.WithComponentTokens(map[string]map[string]string{
		"Button": {"paddingInline": "30", "defaultBg": "#ff0000"},
		"Badge":  {"textFontSize": "16"},
	})
	if got := ComponentTokenNumber(next, "Button", "contentFontSize", 14); got != 20 {
		t.Fatalf("contentFontSize=%v want 20", got)
	}
	if got := ComponentTokenNumber(next, "Button", "paddingInline", 15); got != 30 {
		t.Fatalf("paddingInline=%v want 30", got)
	}
	if got := ComponentTokenNumber(next, "Button", "missing", 12); got != 12 {
		t.Fatalf("missing fallback=%v want 12", got)
	}
	if got := ComponentTokenColor(next, "Button", "defaultBg", Color{}); got.R != 1 || got.G != 0 || got.B != 0 {
		t.Fatalf("defaultBg=%v want red", got)
	}
	if got := ComponentTokenString(next, "Badge", "textFontSize", ""); got != "16" {
		t.Fatalf("badge token=%q", got)
	}
	// base must not be mutated by the second merge.
	if got := ComponentTokenNumber(base, "Button", "paddingInline", 15); got != 15 {
		t.Fatalf("base mutated: paddingInline=%v", got)
	}
}
