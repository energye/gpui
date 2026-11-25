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

func TestConfigProviderDemos_DriftGuard(t *testing.T) {
	if len(cpDemos()) != 10 {
		t.Fatalf("demos = %d want 10", len(cpDemos()))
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
	if json.Unmarshal(raw, &spec) != nil || len(spec.Case.Structure.Sections) != 12 || spec.Case.Structure.APIRows < 21 {
		t.Fatalf("spec drift: %+v", spec.Case.Structure)
	}
	_, release := kit.HeadlessTreeWithTheme(cpPage{}, uitest.ThemeTokens("default"), windowW, 4000)
	facts := namespacedFacts()
	release()
	if fmt.Sprint(facts["cp.locale.locale"]) != "en-US" {
		t.Fatalf("locale fact = %v", facts["cp.locale.locale"])
	}
	if fmt.Sprint(facts["cp.direction.dir"]) != "rtl" {
		t.Fatalf("dir fact = %v", facts["cp.direction.dir"])
	}
	if fmt.Sprint(facts["cp.size.size"]) != "large" {
		t.Fatalf("size fact = %v", facts["cp.size.size"])
	}
}