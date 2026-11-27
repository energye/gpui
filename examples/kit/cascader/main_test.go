package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/energye/gpui/uitest"
)

func TestCascaderFixtures_DriftGuard(t *testing.T) {
	fx := caFixtures()
	seen := map[string]bool{}
	for i, f := range fx {
		if len(f.ID) < 3 || f.ID[:3] != "ca#" || seen[f.ID] {
			t.Fatalf("fixture[%d].ID = %q (must be unique ca#*)", i, f.ID)
		}
		seen[f.ID] = true
		if len(f.Props.Options) == 0 {
			t.Fatalf("fixture[%d].Options empty", i)
		}
	}
	// 单源：除交互式 lazy 卡外，每个 demo 段都要有 fixture（改 demo 数不漂）。
	demos := caPageMeta().Demos
	for _, d := range demos {
		if d.Title == caLazy {
			continue
		}
		found := false
		for _, f := range fx {
			if f.Demo == d.Title {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("demo %q has no fixture", d.Title)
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
	wantSections := len(demos) + 2 // 说明 + 每 demo 一段 + 功能 API 表
	if len(spec.Case.Structure.Sections) != wantSections {
		t.Fatalf("sections = %d want %d", len(spec.Case.Structure.Sections), wantSections)
	}
	if spec.Case.Structure.APIRows < 57 {
		t.Fatalf("apiRows = %d want >= 57", spec.Case.Structure.APIRows)
	}
	facts := namespacedFacts(uitest.ThemeTokens("default"), nil)
	n := 0
	for k := range facts {
		if len(k) > 3 && k[:3] == "ca#" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("facts must expose ca# keys")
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
