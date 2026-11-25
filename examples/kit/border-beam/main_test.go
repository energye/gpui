package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/uitest"
)

func TestBorderBeamDemos_DriftGuard(t *testing.T) {
	if len(bbDemos()) != 6 {
		t.Fatalf("demos = %d want 6", len(bbDemos()))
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
	if json.Unmarshal(raw, &spec) != nil || len(spec.Case.Structure.Sections) != 8 || spec.Case.Structure.APIRows < 6 {
		t.Fatalf("spec drift: %+v", spec.Case.Structure)
	}
	_, release := kit.HeadlessTreeWithTheme(bbPage{}, uitest.ThemeTokens("default"), windowW, 7000)
	facts := namespacedFacts()
	release()
	if fmt.Sprint(facts["bb.basic.linew"]) != "1" {
		t.Fatalf("basic linew = %v", facts["bb.basic.linew"])
	}
	if fmt.Sprint(facts["bb.basic.visible"]) != "1" {
		t.Fatalf("basic visible = %v", facts["bb.basic.visible"])
	}
}
