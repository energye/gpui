package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

func TestDatePickerFixtures_DriftGuard(t *testing.T) {
	fx := dpFixtures()
	if len(fx) != 16 {
		t.Fatalf("fixtures = %d want 16", len(fx))
	}
	for i, f := range fx {
		if f.ID != "dp#"+itoa(i) {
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
				Sections []string `json:"sections"`
				APIRows  int      `json:"apiRows"`
			} `json:"structure"`
		} `json:"case"`
	}
	if json.Unmarshal(raw, &spec) != nil {
		t.Fatalf("parse spec: %v", err)
	}
	if len(spec.Case.Structure.Sections) != 10 {
		t.Fatalf("sections = %d want 10", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows != 112 {
		t.Fatalf("apiRows = %d want 112", spec.Case.Structure.APIRows)
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"), nil)
	n := 0
	for k := range facts {
		if len(k) > 3 && k[:3] == "dp#" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("facts must expose dp# keys")
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	d := ""
	for i > 0 {
		d = string(rune('0'+i%10)) + d
		i /= 10
	}
	return d
}
