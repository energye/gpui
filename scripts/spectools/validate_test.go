//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeSpec writes a spec into a temp dir laid out as examples/kit/<comp>/.
func writeSpec(t *testing.T, comp, body string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), comp)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "spec.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Real divider spec must pass end to end.
func TestValidateDividerSpec(t *testing.T) {
	if errs := ValidateSpecFile("../../examples/kit/divider/spec.json"); len(errs) != 0 {
		t.Fatalf("divider spec must be valid: %v", errs)
	}
}

// Minimal valid skeleton: only required fields, still schema-clean.
func TestValidateMinimalSkeleton(t *testing.T) {
	body := `{
		"component": "divider", "behaviorPrefix": "DIV",
		"antd": {"version": "6.5.1", "sources": {
			"api": "a", "style": "s", "demos": ["basic"], "semantic": "sem", "tests": "t"
		}},
		"api": [{"name": "variant", "status": "active"}],
		"semanticDom": ["root"],
		"variants": [{"key": "variant", "values": ["solid"]}],
		"matrix": {"exclude": []},
		"assertions": [{"probe": "color(line)", "expect": "token:colorSplit"}],
		"styleRules": [{"selector": "horizontal", "css": {"margin": "24px 0"}, "assert": "probe geometry(root).margin.block=24"}],
		"demos": [{"id": "basic", "official": "basic.tsx", "scenario": "s", "assert": "probe x"}],
		"behavior": [{"id": "DIV-S1", "when": [{"setProps": {"variant": "dashed"}}], "then": ["probe pattern=dashed"]}],
		"golden": {"backend": ["native"], "tolerance": 0, "baseline": "testdata/"},
		"differences": []
	}`
	if errs := ValidateSpecFile(writeSpec(t, "divider", body)); len(errs) != 0 {
		t.Fatalf("minimal skeleton must validate: %v", errs)
	}
}

func TestValidateRejections(t *testing.T) {
	cases := map[string]string{
		"missing required": `{"component": "divider"}`,
		"unknown field": `{
			"component": "divider", "behaviorPrefix": "DIV",
			"antd": {"version": "6.5.1", "sources": {"api": "a", "style": "s", "demos": ["b"], "semantic": "sem", "tests": "t"}},
			"api": [{"name": "x", "status": "active"}],
			"semanticDom": ["root"], "variants": [{"key": "k", "values": [1]}],
			"matrix": {"exclude": []},
			"assertions": [{"probe": "p", "expect": 1}],
			"styleRules": [{"selector": "s", "css": {}, "assert": "a"}],
			"demos": [{"id": "b", "official": "b.tsx", "scenario": "s", "assert": "a"}],
			"behavior": [{"id": "DIV-S1", "when": [], "then": ["p"]}],
			"golden": {"backend": ["native"], "tolerance": 0, "baseline": "x"},
			"differences": [], "bogusField": 1
		}`,
		"wrong version": `{
			"component": "divider",
			"antd": {"version": "6.0.0", "sources": {"api": "a", "style": "s", "demos": ["b"], "semantic": "sem", "tests": "t"}},
			"api": [{"name": "x", "status": "active"}],
			"semanticDom": ["root"], "variants": [{"key": "k", "values": [1]}],
			"matrix": {"exclude": []},
			"assertions": [{"probe": "p", "expect": 1}],
			"styleRules": [{"selector": "s", "css": {}, "assert": "a"}],
			"demos": [{"id": "b", "official": "b.tsx", "scenario": "s", "assert": "a"}],
			"behavior": [{"id": "DIV-S1", "when": [], "then": ["p"]}],
			"golden": {"backend": ["native"], "tolerance": 0, "baseline": "x"},
			"differences": []
		}`,
		"bad behavior prefix": `{
			"component": "divider", "behaviorPrefix": "DIV",
			"antd": {"version": "6.5.1", "sources": {"api": "a", "style": "s", "demos": ["b"], "semantic": "sem", "tests": "t"}},
			"api": [{"name": "x", "status": "active"}],
			"semanticDom": ["root"], "variants": [{"key": "k", "values": [1]}],
			"matrix": {"exclude": []},
			"assertions": [{"probe": "p", "expect": 1}],
			"styleRules": [{"selector": "s", "css": {}, "assert": "a"}],
			"demos": [{"id": "b", "official": "b.tsx", "scenario": "s", "assert": "a"}],
			"behavior": [{"id": "BTN-S1", "when": [], "then": ["p"]}],
			"golden": {"backend": ["native"], "tolerance": 0, "baseline": "x"},
			"differences": []
		}`,
		"exclude without why": `{
			"component": "divider",
			"antd": {"version": "6.5.1", "sources": {"api": "a", "style": "s", "demos": ["b"], "semantic": "sem", "tests": "t"}},
			"api": [{"name": "x", "status": "active"}],
			"semanticDom": ["root"], "variants": [{"key": "k", "values": [1]}],
			"matrix": {"exclude": [{"when": {"a": 1}, "drop": ["k"]}]},
			"assertions": [{"probe": "p", "expect": 1}],
			"styleRules": [{"selector": "s", "css": {}, "assert": "a"}],
			"demos": [{"id": "b", "official": "b.tsx", "scenario": "s", "assert": "a"}],
			"behavior": [{"id": "DIV-S1", "when": [], "then": ["p"]}],
			"golden": {"backend": ["native"], "tolerance": 0, "baseline": "x"},
			"differences": []
		}`,
	}
	for name, body := range cases {
		p := writeSpec(t, "divider", body)
		errs := ValidateSpecFile(p)
		if len(errs) == 0 {
			t.Errorf("%s: must be rejected", name)
			continue
		}
		if !strings.Contains(strings.Join(errs, "\n"), "$") {
			t.Errorf("%s: errors must carry JSON paths, got %v", name, errs)
		}
	}
}

// Directory disagreement must be caught (spec of comp X placed in dir Y).
func TestValidateDirectoryMismatch(t *testing.T) {
	body := `{
		"component": "icon",
		"antd": {"version": "6.5.1", "sources": {"api": "a", "style": "s", "demos": ["b"], "semantic": "sem", "tests": "t"}},
		"api": [{"name": "x", "status": "active"}],
		"semanticDom": ["root"], "variants": [{"key": "k", "values": [1]}],
		"matrix": {"exclude": []},
		"assertions": [{"probe": "p", "expect": 1}],
		"styleRules": [{"selector": "s", "css": {}, "assert": "a"}],
		"demos": [{"id": "b", "official": "b.tsx", "scenario": "s", "assert": "a"}],
		"behavior": [{"id": "ICON-S1", "when": [], "then": ["p"]}],
		"golden": {"backend": ["native"], "tolerance": 0, "baseline": "x"},
		"differences": []
	}`
	errs := ValidateSpecFile(writeSpec(t, "divider", body))
	if len(errs) == 0 {
		t.Fatal("icon spec in divider dir must fail the directory check")
	}
	if !strings.Contains(strings.Join(errs, "\n"), `component "icon"`) {
		t.Fatalf("mismatch error must name the component: %v", errs)
	}
}
