package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest"
)

func TestMasonryDemos_DriftGuard(t *testing.T) {
	_, release := kit.HeadlessTreeWithTheme(msPage{}, uitest.ThemeTokens("default"), windowW, 9000)
	release()
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	if facts["ms.basic.count"] != 12 {
		t.Fatalf("basic count = %v", facts["ms.basic.count"])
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
	if json.Unmarshal(raw, &spec) != nil || len(spec.Case.Structure.Sections) != 7 || spec.Case.Structure.APIRows < 13 {
		t.Fatalf("spec drift: %+v", spec.Case.Structure)
	}
}
