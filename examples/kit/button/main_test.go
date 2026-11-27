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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

// TestButtonFixtures_DriftGuard 守卫窗/spec/facts 三方同源.
func TestButtonFixtures_DriftGuard(t *testing.T) {
	fx := btnFixtures()
	for i, f := range fx {
		if f.ID != "btn#"+itoa(i) {
			t.Fatalf("fixture[%d].ID = %q", i, f.ID)
		}
	}
	// sections 同源:说明 + 每个 demo 一段 + 功能 API 表,改 demo 数不漂.
	wantSections := len(buttonPageMeta().Demos) + 2
	raw, err := os.ReadFile(filepath.Join("spec.json"))
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var spec struct {
		Case struct {
			Structure struct {
				Sections    []string `json:"sections"`
				APIRows     int      `json:"apiRows"`
				MinElements int      `json:"minElements"`
			} `json:"structure"`
		} `json:"case"`
	}
	if json.Unmarshal(raw, &spec) != nil {
		t.Fatalf("parse spec: %v", err)
	}
	if len(spec.Case.Structure.Sections) != wantSections {
		t.Fatalf("spec sections = %d want %d", len(spec.Case.Structure.Sections), wantSections)
	}
	if spec.Case.Structure.APIRows != 26 {
		t.Fatalf("apiRows = %d want 26", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	for i := range fx {
		for _, k := range []string{"height", "pad_h", "font_size", "radius", "bg", "text", "border", "disabled", "loading"} {
			if _, ok := facts["btn#"+itoa(i)+"."+k]; !ok {
				t.Fatalf("fixture %d missing fact %q", i, k)
			}
		}
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	digits := ""
	for i > 0 {
		digits = string(rune('0'+i%10)) + digits
		i /= 10
	}
	return digits
}
