//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// G-series generator tests: the divider skeleton must validate against the
// audit case model, carry 12 G cases on the first section and mirror the
// official demo set as sections (同源铁律).

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/energye/gpui/uitest/audit"
)

func TestGseriesSkeletonDivider(t *testing.T) {
	raw, err := os.ReadFile("testdata/gcase_divider.json")
	if err != nil {
		t.Skipf("gcase_divider.json missing (generate via gcase): %v", err)
	}
	var file audit.CaseFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if errs := file.Validate(); len(errs) > 0 {
		t.Fatalf("skeleton must validate: %v", errs)
	}
	if file.Structure.APIRows != 12 {
		t.Fatalf("apiRows = %d, want 12 (official divider API)", file.Structure.APIRows)
	}
	if len(file.Sections) == 0 || len(file.Sections[0].Cases) < 12 {
		t.Fatalf("first section must carry 12 G cases, got %d", len(file.Sections[0].Cases))
	}
	// 每条 G 用例带 note(⟦源码落定⟧/⟦组件特例⟧/⟦待⟧ 三类占位)。
	for _, c := range file.Sections[0].Cases {
		if !strings.HasPrefix(c.Name, "G-") {
			t.Fatalf("first section must be G-series, got %q", c.Name)
		}
		hasNote := false
		for _, th := range c.Then {
			if th.Note != "" || th.Template != "" {
				hasNote = true
			}
		}
		if !hasNote {
			t.Fatalf("G case %q missing backfill note", c.Name)
		}
	}
}
