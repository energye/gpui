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
	if len(fx) != 28 {
		t.Fatalf("fixtures = %d want 28", len(fx))
	}
	for i, f := range fx {
		want := "inm#" + itoa(i)
		if i == 25 {
			want = "inm#str"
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
	if len(spec.Case.Structure.Sections) != 18 {
		t.Fatalf("spec sections = %d want 18", len(spec.Case.Structure.Sections))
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
