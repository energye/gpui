package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest"
)

func TestTableDemos_DriftGuard(t *testing.T) {
	demos := tbDemos()
	if len(demos) != 50 {
		t.Fatalf("demos = %d want 50", len(demos))
	}
	seen := map[string]bool{}
	for _, d := range demos {
		if seen[d.ID] {
			t.Fatalf("duplicate demo id %q", d.ID)
		}
		seen[d.ID] = true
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
		t.Fatalf("parse spec")
	}
	if len(spec.Case.Structure.Sections) != len(demos)+2 {
		t.Fatalf("sections = %d want %d", len(spec.Case.Structure.Sections), len(demos)+2)
	}
	if spec.Case.Structure.APIRows < 112 {
		t.Fatalf("apiRows = %d want >= 112", spec.Case.Structure.APIRows)
	}
	_, release := kit.HeadlessTreeWithTheme(tbPage{}, uitest.ThemeTokens("default"), windowW, 60000)
	release()
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	if len(facts) == 0 {
		t.Fatal("facts empty")
	}
}
