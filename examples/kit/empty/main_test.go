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

// TestEmptyFixtures_DriftGuard 守卫窗/spec/facts 三方同源（锚漂移即红）.
func TestEmptyFixtures_DriftGuard(t *testing.T) {
	fx := emptyFixtures()
	if len(fx) != 6 {
		t.Fatalf("fixtures = %d want 6", len(fx))
	}
	for i, f := range fx {
		want := "empty#" + itoa(i)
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
	if spec.Case.Structure.APIRows != 8 {
		t.Fatalf("apiRows = %d want 8", spec.Case.Structure.APIRows)
	}
	if spec.Case.Structure.MinElements < len(fx) {
		t.Fatalf("minElements %d < fixtures %d", spec.Case.Structure.MinElements, len(fx))
	}
	// facts 面与 fixtures 同源（数量一致）
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	if got := countPrefix(facts, "empty#"); got < len(fx)*12 || got > len(fx)*14 {
		t.Fatalf("facts total = %d, want %d..%d (12 base + ≤2 optional)", got, len(fx)*12, len(fx)*14)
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

func countPrefix(m map[string]any, prefix string) int {
	n := 0
	for k := range m {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			n++
		}
	}
	return n
}
