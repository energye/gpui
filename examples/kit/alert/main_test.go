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

// TestAlertFixtures_DriftGuard 守卫窗/spec/facts 三方同源.
func TestAlertFixtures_DriftGuard(t *testing.T) {
	fx := allFixtures()
	if len(fx) != 19 {
		t.Fatalf("fixtures = %d want 19", len(fx))
	}
	for i, f := range fx {
		want := "alert#" + itoa(i)
		if i >= 16 {
			want = "alert-custom#" + itoa(i-16)
		} else if i >= 14 {
			want = "alert-close#" + itoa(i-14)
		}
		if f.ID != want {
			t.Fatalf("fixture[%d].ID = %q want %q", i, f.ID, want)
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
	if spec.Case.Structure.APIRows != 20 {
		t.Fatalf("apiRows = %d want 20", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	n := 0
	for k := range facts {
		if len(k) > 6 && k[:6] == "alert#" {
			n++
		}
	}
	if n != len(fx)*12 {
		t.Fatalf("facts total = %d want %d", n, len(fx)*12)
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
