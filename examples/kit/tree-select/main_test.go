package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

func TestTreeSelectFixtures_DriftGuard(t *testing.T) {
	fx := tsFixtures()
	if len(fx) != 8 {
		t.Fatalf("fixtures = %d want 8", len(fx))
	}
	seen := map[string]bool{}
	for i, f := range fx {
		if len(f.ID) < 3 || f.ID[:3] != "ts#" || seen[f.ID] {
			t.Fatalf("fixture[%d].ID = %q (must be unique ts#*)", i, f.ID)
		}
		seen[f.ID] = true
		if len(f.Props.TreeData) != 1 {
			t.Fatalf("fixture[%d].TreeData roots = %d want 1", i, len(f.Props.TreeData))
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
	if len(spec.Case.Structure.Sections) != 9 {
		t.Fatalf("sections = %d want 9", len(spec.Case.Structure.Sections))
	}
	if spec.Case.Structure.APIRows < 71 {
		t.Fatalf("apiRows = %d want >= 71", spec.Case.Structure.APIRows)
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"), nil)
	n := 0
	for k := range facts {
		if len(k) > 3 && k[:3] == "ts#" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("facts must expose ts# keys")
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
