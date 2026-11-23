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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

// TestSliderFixtures_DriftGuard 守卫窗/spec/facts 三方同源.
func TestSliderFixtures_DriftGuard(t *testing.T) {
	fx := slFixtures()
	if len(fx) != 4 {
		t.Fatalf("fixtures = %d want 4", len(fx))
	}
	for i, f := range fx {
		if f.ID != fmt.Sprintf("sl#%d", i) {
			t.Fatalf("fixture[%d].ID = %q", i, f.ID)
		}
	}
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
	if len(spec.Case.Structure.Sections) != 6 {
		t.Fatalf("spec sections = %d want 6", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows != 32 {
		t.Fatalf("apiRows = %d want 32", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	n := 0
	for k := range facts {
		if len(k) > 3 && k[:3] == "sl#" {
			n++
		}
	}
	// 16 每 fixture × 4 + sl#0.value + sl#2.value = 66.
	if n != 66 {
		t.Fatalf("facts total = %d want 66", n)
	}
}
