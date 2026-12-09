package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest"
)

func TestTransferDemos_DriftGuard(t *testing.T) {
	if len(trDemos()) != 11 {
		t.Fatalf("demos = %d want 11", len(trDemos()))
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
	if json.Unmarshal(raw, &spec) != nil || len(spec.Case.Structure.Sections) != 13 || spec.Case.Structure.APIRows < 32 {
		t.Fatalf("spec drift: %+v", spec.Case.Structure)
	}
	_, release := kit.HeadlessTreeWithTheme(trPage{}, uitest.ThemeTokens("default"), windowW, 9000)
	release()
	facts := namespacedFacts(uitest.ThemeTokens("default"))
	if facts["tr.basic.right"] != 10 {
		t.Fatalf("basic right = %v", facts["tr.basic.right"])
	}
}
