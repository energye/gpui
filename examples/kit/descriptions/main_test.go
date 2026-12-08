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

// TestDescriptionsFixtures_DriftGuard 守卫窗/spec/facts 三方同源.
func TestDescriptionsFixtures_DriftGuard(t *testing.T) {
	fx := descFixtures()
	if len(fx) != 12 {
		t.Fatalf("fixtures = %d want 12", len(fx))
	}
	for i, f := range fx {
		if f.ID != "desc#"+itoa(i) {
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
	if len(spec.Case.Structure.Sections) != 11 {
		t.Fatalf("spec sections = %d want 12", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows != 16 {
		t.Fatalf("apiRows = %d want 16", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	n := 0
	for k := range facts {
		if len(k) > 5 && k[:5] == "desc#" {
			n++
		}
	}
	if n != len(fx)*13 {
		t.Fatalf("facts total = %d want %d", n, len(fx)*13)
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
