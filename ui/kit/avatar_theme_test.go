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

func TestResolveAvatar_Sizes(t *testing.T) {
	seed := theme.DefaultTokens()
	m := ResolveAvatar(seed, AvatarProps{})
	if !tagNear(m.Size, 32) || !tagNear(m.IconSize, 18) || !tagNear(m.Radius, 16) || m.Shape != "circle" {
		t.Fatalf("medium = %+v", m)
	}
	if m.Bg != seed.ColorTextPlaceholder || colorString(m.TextColor) != "#ffffff" {
		t.Fatalf("colors = %s/%s", colorString(m.Bg), colorString(m.TextColor))
	}
	l := ResolveAvatar(seed, AvatarProps{Size: "large"})
	if !tagNear(l.Size, 40) || !tagNear(l.IconSize, 24) {
		t.Fatalf("large = %+v", l)
	}
	s := ResolveAvatar(seed, AvatarProps{Size: "small"})
	if !tagNear(s.Size, 24) || !tagNear(s.IconSize, 14) {
		t.Fatalf("small = %+v", s)
	}
	sq := ResolveAvatar(seed, AvatarProps{Shape: "square"})
	if !tagNear(sq.Radius, 6) {
		t.Fatalf("square radius = %v", sq.Radius)
	}
	c := ResolveAvatar(seed, AvatarProps{SizeNum: 64})
	if !tagNear(c.Size, 64) || !tagNear(c.Radius, 32) {
		t.Fatalf("custom = %+v", c)
	}
}

func TestResolveAvatar_Modes(t *testing.T) {
	seed := theme.DefaultTokens()
	if r := ResolveAvatar(seed, AvatarProps{Icon: "user"}); r.Mode != "icon" {
		t.Fatalf("icon mode = %v", r.Mode)
	}
	if r := ResolveAvatar(seed, AvatarProps{Children: "U"}); r.Mode != "text" {
		t.Fatalf("text mode = %v", r.Mode)
	}
	if r := ResolveAvatar(seed, AvatarProps{SrcSet: true}); r.Mode != "image" || r.Bg.A != 0 {
		t.Fatalf("image mode = %+v", r)
	}
	if r := ResolveAvatar(seed, AvatarProps{}); r.Mode != "empty" {
		t.Fatalf("empty = %v", r.Mode)
	}
}

func TestAvatarTextScale(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveAvatar(seed, AvatarProps{Children: "USER"})
	if s := AvatarTextScale(r, 20); s != 1 {
		t.Fatalf("fit scale = %v", s)
	}
	if s := AvatarTextScale(r, 48); !tagNear(s, 24.0/48.0) {
		t.Fatalf("overflow scale = %v (avail 32-8=24)", s)
	}
}

func TestResolveAvatarGroup(t *testing.T) {
	seed := theme.DefaultTokens()
	g := ResolveAvatarGroup(seed, AvatarGroupProps{Avatars: make([]AvatarProps, 5), MaxCount: 3})
	if !tagNear(g.Overlapping, -8) || !tagNear(g.Space, 4) || g.Overflow != 2 {
		t.Fatalf("group = %+v", g)
	}
	if g.BorderColor != seed.ColorBgContainer {
		t.Fatalf("border = %+v", g.BorderColor)
	}
}
