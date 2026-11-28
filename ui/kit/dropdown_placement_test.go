//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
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

func TestDropdownGeometryThemes(t *testing.T) {
	cases := []struct {
		name    string
		tokens  theme.Tokens
		itemH   float64
		itemPad float64
		iconW   float64
		iconGap float64
		menuH   float64
	}{
		{"default", theme.DefaultTokens(), 32, 5, 14, 8, 136},
		{"dark", theme.DarkTokens(), 32, 5, 14, 8, 136},
		{"compact", theme.CompactTokens(), 28, 4, 12, 4, 120},
		{"dark-compact", theme.DarkCompactTokens(), 28, 4, 12, 4, 120},
	}
	for _, c := range cases {
		p := DefaultDropdownProps()
		p.Items = []DropdownMenuItem{
			{Key: "1", Label: "1st menu item"},
			{Key: "2", Label: "2nd menu item", Icon: "SmileOutlined", Disabled: true},
			{Key: "3", Label: "3rd menu item"},
			{Key: "4", Label: "a danger item", Danger: true},
		}
		in := BuildDropdown(DefaultScopeCtx().WithTheme(c.tokens), p)
		if in.r.ItemH != c.itemH || in.r.ItemPadV != c.itemPad || in.r.IconW != c.iconW || in.r.IconGap != c.iconGap || in.r.Gap != 4 {
			t.Fatalf("%s geometry itemH=%v padV=%v iconW=%v gap=%v gapOffset=%v", c.name, in.r.ItemH, in.r.ItemPadV, in.r.IconW, in.r.IconGap, in.r.Gap)
		}
		w, h := in.MenuSize()
		if h != c.menuH {
			t.Fatalf("%s menu = %vx%v want h=%v", c.name, w, h, c.menuH)
		}
	}
}

func TestDropdownArrowSwitch(t *testing.T) {
	p := DefaultDropdownProps()
	if DropdownArrowVisible(p) {
		t.Fatal("dropdown arrow default should be hidden")
	}
	p.Arrow = true
	p.ArrowSet = true
	if !DropdownArrowVisible(p) {
		t.Fatal("arrow=true should show")
	}
}
