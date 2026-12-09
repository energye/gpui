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

// TestSwitchFixtures_DriftGuard 守卫窗/spec/facts 三方同源.
func TestSwitchFixtures_DriftGuard(t *testing.T) {
	fx := swFixtures()
	if len(fx) != 11 {
		t.Fatalf("fixtures = %d want 11", len(fx))
	}
	for i, f := range fx {
		if f.ID != "sw#"+itoa(i) {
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
	if len(spec.Case.Structure.Sections) != 7 {
		t.Fatalf("spec sections = %d want 7", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows != 14 {
		t.Fatalf("apiRows = %d want 14", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	n := 0
	for k := range facts {
		if len(k) > 3 && k[:3] == "sw#" {
			n++
		}
	}
	if n != len(fx)*22+2 {
		t.Fatalf("facts total = %d want %d", n, len(fx)*22+2)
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
