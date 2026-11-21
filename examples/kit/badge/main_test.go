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

func TestBadgeFixtures_DriftGuard(t *testing.T) {
	fx := badgeFixtures()
	// 3+4+4+2+2+10+17+1+2+2+2+2+1+3 = 55
	if len(fx) != 55 {
		t.Fatalf("badge fixtures = %d, want 55", len(fx))
	}
	for i, f := range fx {
		if want := fmt.Sprintf("badge#%d", i); f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
		}
	}
	rf := ribbonFixtures()
	if len(rf) != 4 {
		t.Fatalf("ribbon fixtures = %d, want 4", len(rf))
	}
	sections := doc.Sections(badgeMeta())
	if len(sections) != 17 { // 说明 + 15 demo + API 表
		t.Fatalf("sections = %d (%v)", len(sections), sections)
	}
	if rows := badgeAPITable(); len(rows) < 17 {
		t.Fatalf("api rows = %d, want ≥17", len(rows))
	}
}
