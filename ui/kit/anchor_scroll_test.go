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

func TestAnchorTargetID(t *testing.T) {
	if got := AnchorTargetID(AnchorItem{Href: "#part-1"}); got != "part-1" {
		t.Fatalf("href target = %q", got)
	}
	if got := AnchorTargetID(AnchorItem{Key: "k", Href: "#x", TargetID: "custom"}); got != "custom" {
		t.Fatalf("custom target = %q", got)
	}
}

func TestAnchorScrollActive(t *testing.T) {
	targets := []AnchorScrollTarget{{Href: "#a", Y: 100}, {Href: "#b", Y: 300}, {Href: "#c", Y: 500}}
	if got := AnchorScrollActive(0, 0, 5, targets); got != "" {
		t.Fatalf("top active = %q", got)
	}
	if got := AnchorScrollActive(100, 0, 5, targets); got != "#a" {
		t.Fatalf("a active = %q", got)
	}
	if got := AnchorScrollActive(420, 16, 5, targets); got != "#b" {
		t.Fatalf("b active = %q", got)
	}
	if got := AnchorScrollActive(700, 0, 5, targets); got != "#c" {
		t.Fatalf("c active = %q", got)
	}
}

func TestAnchorAffixDefaults(t *testing.T) {
	if !AnchorAffix(DefaultAnchorProps()) {
		t.Fatalf("affix should default true")
	}
	if AnchorAffix(AnchorProps{AffixSet: true, Affix: false}) {
		t.Fatalf("explicit affix=false")
	}
	// Affix 组件本身的吸顶判定沿用既有 owner。
	ap := AffixProps{OffsetTop: 10, OffsetTopSet: true, Top: 100, ScrollY: 80, ChildHeight: 40, ViewportH: 800}
	if AffixAffixed(ap) {
		t.Fatalf("must not affix before threshold")
	}
	ap.ScrollY = 95
	if !AffixAffixed(ap) {
		t.Fatalf("must affix after threshold")
	}
}

func TestAnchorNavigationTargetReplace(t *testing.T) {
	var href, target string
	var replace bool
	p := AnchorProps{TrackID: "a", Items: []AnchorItem{{Key: "1", Href: "#p1", Title: "P1", Target: "_blank", Replace: true}},
		OnNavigate: func(h, tg string, rp bool) { href, target, replace = h, tg, rp }}
	in := BuildAnchor(DefaultScopeCtx(), p)
	in.onTapAt(1, in.rows[0].y+1)
	if href != "#p1" || target != "_blank" || !replace {
		t.Fatalf("navigate = %q/%q/%v", href, target, replace)
	}
}
