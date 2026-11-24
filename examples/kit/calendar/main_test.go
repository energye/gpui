package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest"
)

func TestCalendarDemos_DriftGuard(t *testing.T) {
	if len(calDemos()) != 8 {
		t.Fatalf("demos = %d want 8", len(calDemos()))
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
	if json.Unmarshal(raw, &spec) != nil || len(spec.Case.Structure.Sections) != 10 || spec.Case.Structure.APIRows < 17 {
		t.Fatalf("spec drift: %+v", spec.Case.Structure)
	}
	_, release := kit.HeadlessTreeWithTheme(calPage{}, uitest.ThemeTokens("default"), windowW, 12000)
	release()
	facts := namespacedFacts()
	if facts["cal.basic.selday"] != 20191104 {
		t.Fatalf("basic selday = %v", facts["cal.basic.selday"])
	}
}