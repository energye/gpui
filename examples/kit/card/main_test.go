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

func TestCardFixtures_DriftGuard(t *testing.T) {
	fx := cardFixtures()
	if len(fx) != 12 {
		t.Fatalf("card fixtures = %d, want 12", len(fx))
	}
	for i, f := range fx {
		if want := fmt.Sprintf("card#%d", i); f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
		}
	}
	if g := gridFixtures(); len(g) != 3 {
		t.Fatalf("grid fixtures = %d", len(g))
	}
	if s := doc.Sections(cardPageMeta()); len(s) != 12 {
		t.Fatalf("sections = %d", len(s))
	}
	if rows := cardAPITable(); len(rows) < 24 {
		t.Fatalf("api rows = %d", len(rows))
	}
}
