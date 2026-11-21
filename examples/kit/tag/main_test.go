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
)

// 漂移守卫：fixtures 单源 ↔窗分区 ↔ spec 契约同源（stale 即红）。
func TestTagFixtures_DriftGuard(t *testing.T) {
	fx := tagFixtures()
	// 6+45+15+6+3+6+2+3+4+4 = 94
	if len(fx) != 94 {
		t.Fatalf("tag fixtures = %d, want 94", len(fx))
	}
	for i, f := range fx {
		if want := fmt.Sprintf("tag#%d", i); f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
		}
	}
	chk := chkFixtures()
	if len(chk) != 7 {
		t.Fatalf("chk fixtures = %d, want 7", len(chk))
	}
	sections := doc.Sections(tagMeta())
	want := []string{"说明", cardBasic, cardColorful, cardStatus, cardIcon, cardCheckable,
		cardControl, cardDisabled, cardCustomize, cardAnimation, cardCompToken, cardStyleClass, "功能 API 表"}
	if len(sections) != len(want) {
		t.Fatalf("sections = %v", sections)
	}
	for i := range want {
		if sections[i] != want[i] {
			t.Fatalf("section[%d] = %q want %q", i, sections[i], want[i])
		}
	}
	if rows := tagAPITable(); len(rows) < 22 {
		t.Fatalf("api rows = %d, want ≥22 (official)", len(rows))
	}
}
