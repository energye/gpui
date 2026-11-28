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

func menuTestItems() []MenuItem {
	return []MenuItem{
		{Kind: MenuItemKindSubMenu, Key: "sub1", Label: "Navigation One", Icon: "MailOutlined", Children: []MenuItem{
			{Kind: MenuItemKindGroup, Key: "g1", Label: "Item 1", Children: []MenuItem{
				{Key: "1", Label: "Option 1"},
				{Key: "2", Label: "Option 2"},
			}},
		}},
		{Key: "mail", Label: "Navigation Two"},
	}
}

func TestMenuGeometryModes(t *testing.T) {
	seed := theme.DefaultTokens()
	h := BuildMenu(DefaultScopeCtx().WithTheme(seed), MenuProps{Items: menuTestItems(), Mode: MenuModeHorizontal, Width: 1000})
	if h.RowHeight() != 46 || h.h != 46 {
		t.Fatalf("horizontal h=%v row=%v want 46", h.h, h.RowHeight())
	}
	v := BuildMenu(DefaultScopeCtx().WithTheme(seed), MenuProps{Items: menuTestItems(), Mode: MenuModeVertical, Width: 200})
	if v.RowHeight() != 40 {
		t.Fatalf("vertical row=%v want 40", v.RowHeight())
	}
	// 2 行：4 + 44 + 44 = 92
	if v.h != 92 {
		t.Fatalf("vertical h=%v want 92", v.h)
	}
	in := BuildMenu(DefaultScopeCtx().WithTheme(seed), MenuProps{Items: menuTestItems(), Mode: MenuModeInline, Width: 256, DefaultOpenKeys: []string{"sub1"}})
	if in.r.GroupH != 38 || in.r.InlineStep != 24 {
		t.Fatalf("inline groupH=%v step=%v", in.r.GroupH, in.r.InlineStep)
	}
	if got := in.r.MenuItemPadHAt(1); got != 48 {
		t.Fatalf("inline child pad=%v want 48", got)
	}
}

func TestMenuPopupGeometry(t *testing.T) {
	seed := theme.DefaultTokens()
	items := []MenuItem{{Kind: MenuItemKindGroup, Key: "g1", Label: "Item 1", Children: []MenuItem{{Key: "1", Label: "Option 1"}}}}
	p := BuildMenu(DefaultScopeCtx().WithTheme(seed), MenuProps{Items: items, Mode: MenuModeVertical, Popup: true})
	if p.r.ItemRadius != 4 || p.r.GroupPadH != 16 || p.r.PopupPadL != 28 {
		t.Fatalf("popup geometry radius=%v groupPad=%v itemPad=%v", p.r.ItemRadius, p.r.GroupPadH, p.r.PopupPadL)
	}
	// 组标题 38 + 条目 (40+4) + 块内距 8 = 90
	if p.h != 90 {
		t.Fatalf("popup h=%v want 90", p.h)
	}
}

func TestMenuDarkTheme(t *testing.T) {
	seed := theme.DefaultTokens()
	m := BuildMenu(DefaultScopeCtx().WithTheme(seed), MenuProps{Items: menuTestItems(), Mode: MenuModeVertical, Width: 200, Theme: "dark"})
	if !m.r.Dark {
		t.Fatal("dark theme flag not set")
	}
	if m.r.Bg.R > 0.1 { // #001529
		t.Fatalf("dark bg r=%v want ~0", m.r.Bg.R)
	}
}
