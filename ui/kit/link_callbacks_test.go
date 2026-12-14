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

import "testing"

func TestButtonHrefCallback(t *testing.T) {
	var tapped, href string
	p := DefaultButtonProps()
	p.Title = "Link"
	p.Href = "https://example.com"
	p.OnTap = func() { tapped = "tap" }
	p.OnLinkClick = func(u, target string) { href = u }
	in := BuildButton(DefaultScopeCtx(), p)
	if in.region == nil {
		t.Fatal("button region missing")
	}
	in.region.OnTap()
	if tapped != "tap" || href != p.Href {
		t.Fatalf("tap=%q href=%q", tapped, href)
	}
}

func TestFloatButtonHrefCallback(t *testing.T) {
	var clicked bool
	var href string
	p := DefaultFloatButtonProps()
	p.Icon = "link"
	p.Href = "https://example.com/f"
	p.OnClick = func() { clicked = true }
	p.OnLinkClick = func(u, target string) { href = u }
	in := BuildFloatButton(DefaultScopeCtx(), p)
	if in.region == nil {
		t.Fatal("float button region missing")
	}
	in.region.OnTap()
	if !clicked || href != p.Href {
		t.Fatalf("clicked=%v href=%q", clicked, href)
	}
}

func TestMenuHrefCallback(t *testing.T) {
	var href string
	p := DefaultMenuProps()
	p.Items = []MenuItem{{Kind: MenuItemKindItem, Key: "1", Label: "Link", Href: "https://example.com/m"}}
	p.OnLinkClick = func(u string) { href = u }
	in := BuildMenu(DefaultScopeCtx(), p)
	if len(in.rows) == 0 {
		t.Fatal("menu rows missing")
	}
	row := in.rows[0]
	in.onTapAt(row.x+2, row.y+2)
	if href != p.Items[0].Href {
		t.Fatalf("href = %q", href)
	}
}
