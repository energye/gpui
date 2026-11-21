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

func TestAvatarFixtures_DriftGuard(t *testing.T) {
	fx := avatarFixtures()
	if len(fx) != 19 { // 10+5+1+1+2
		t.Fatalf("avatar fixtures = %d, want 19", len(fx))
	}
	for i, f := range fx {
		if want := fmt.Sprintf("avatar#%d", i); f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
		}
	}
	if g := groupFixtures(); len(g) != 2 {
		t.Fatalf("group fixtures = %d", len(g))
	}
	if s := doc.Sections(avatarMeta()); len(s) != 8 {
		t.Fatalf("sections = %d", len(s))
	}
	if rows := avatarAPITable(); len(rows) < 17 {
		t.Fatalf("api rows = %d", len(rows))
	}
}
