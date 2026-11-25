package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

func TestInputNumberFixtures_DriftGuard(t *testing.T) {
	fx := inmFixtures()
	if len(fx) != 24 {
		t.Fatalf("fixtures = %d want 24", len(fx))
	}
	for i, f := range fx {
		if f.ID != "inm#"+itoa(i) {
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
	if len(spec.Case.Structure.Sections) != 15 {
		t.Fatalf("spec sections = %d want 15", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows != 31 {
		t.Fatalf("apiRows = %d want 31", spec.Case.Structure.APIRows)
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	n := 0
	for k := range facts {
		if len(k) > 4 && k[:4] == "inm#" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("facts must expose inm# keys")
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
