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

import "testing"

// Iconfont offline source resolution: family-scoped Sources consumption
// (scriptUrl[] order semantics, later source overrides same type).
func TestIconfontScopedResolution(t *testing.T) {
	resetIconSources()
	defer resetIconSources()

	fam := CreateFromIconfont(IconfontOptions{Sources: []string{"s1", "s2"}})
	fam.Register("s1", "icon-a", "painter-a1")
	fam.Register("s1", "icon-shared", "painter-shared1")
	fam.Register("s2", "icon-b", "painter-b2")
	fam.Register("s2", "icon-shared", "painter-shared2")

	// 声明源内解析 + 后源覆盖同名
	if p := fam.NewIcon("icon-a"); p.CustomPainter != "painter-a1" {
		t.Fatalf("icon-a = %q", p.CustomPainter)
	}
	if p := fam.NewIcon("icon-b"); p.CustomPainter != "painter-b2" {
		t.Fatalf("icon-b = %q", p.CustomPainter)
	}
	if p := fam.NewIcon("icon-shared"); p.CustomPainter != "painter-shared2" {
		t.Fatalf("icon-shared override = %q, want painter-shared2 (last source wins)", p.CustomPainter)
	}

	// 单源家族不解析他源字形（作用域隔离）
	single := CreateFromIconfont(IconfontOptions{Sources: []string{"s1"}})
	if p := single.NewIcon("icon-b"); p.CustomPainter != "" {
		t.Fatalf("scoped leak: icon-b resolved to %q outside declared sources", p.CustomPainter)
	}
	if p := single.NewIcon("icon-shared"); p.CustomPainter != "painter-shared1" {
		t.Fatalf("scoped override = %q, want painter-shared1", p.CustomPainter)
	}

	// 未注册类型：known=false 面（props 无 painter）
	if p := fam.NewIcon("icon-nope"); p.CustomPainter != "" || p.Name != "icon-nope" {
		t.Fatalf("unknown type = %+v", p)
	}
}

// 全局双色主色链：set/get 往返 + 清空（官方 setTwoToneColor/getTwoToneColor）。
func TestTwoToneGlobalChain(t *testing.T) {
	resetIconTwoToneGlobals()
	defer resetIconTwoToneGlobals()

	if got := GetTwoToneColorGlobal(); got != "" {
		t.Fatalf("initial global = %q, want empty", got)
	}
	SetTwoToneColorGlobal("#eb2f96")
	if got := GetTwoToneColorGlobal(); got != "#eb2f96" {
		t.Fatalf("global roundtrip = %q", got)
	}
	SetTwoToneColorsGlobal("#52c41a", "#f6ffed")
	if got := GetTwoToneColorGlobal(); got != "#52c41a" {
		t.Fatalf("pair primary = %q", got)
	}
	SetTwoToneColorGlobal("")
	if got := GetTwoToneColorGlobal(); got != "" {
		t.Fatalf("clear global = %q", got)
	}
}