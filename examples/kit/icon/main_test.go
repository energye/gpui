//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import (
	"fmt"
	"testing"

	"github.com/energye/gpui/examples/internal/doc"
	"github.com/energye/gpui/ui/kit"
)

// 漂移守卫：fixtures 单源 ↔窗分区 ↔ spec 契约同源（stale 即红）。

func TestIconFixtures_DriftGuard(t *testing.T) {
	fx := iconFixtures()
	if len(fx) != 20 {
		t.Fatalf("demo fixtures = %d, want 20 (官方 5 demo: 6+3+4+3+4)", len(fx))
	}
	for i, f := range fx {
		if want := fmt.Sprintf("icon#%d", i); f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
		}
	}
	cat := catalogFixtures()
	// 842 = 注册表 848 − CopyrightCircle/DollarCircle 6 变体（官方总览页口径）
	if len(cat) != 842 {
		t.Fatalf("catalog fixtures = %d, want 842 (registry %d)", len(cat), kit.PrimAntdIconCount())
	}
	if cat[0].Name != "step-backward" {
		t.Fatalf("catalog first = %+v, want step-backward (spec G-09 锚)", cat[0])
	}
	for i, c := range cat {
		if want := fmt.Sprintf("card#%d", i); c.ID != want {
			t.Fatalf("catalog[%d].ID = %q want %q", i, c.ID, want)
		}
	}
	// 分区同源：doc.Sections == spec.case.structure.sections
	sections := doc.Sections(iconMeta(false))
	want := []string{"说明", cardBasic, cardTwoTone, cardCustom, cardIconfont, cardScriptURL, cardCatalog, "功能 API 表"}
	if len(sections) != len(want) {
		t.Fatalf("sections = %v", sections)
	}
	for i := range want {
		if sections[i] != want[i] {
			t.Fatalf("section[%d] = %q want %q", i, sections[i], want[i])
		}
	}
	// API 表行数 ≥ official api 数（11）
	if rows := iconAPITable(); len(rows) < 11 {
		t.Fatalf("api rows = %d, want ≥11", len(rows))
	}
}
