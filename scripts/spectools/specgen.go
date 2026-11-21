//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Spec v2 generator (COMPONENT_DEV_MODE §5/§6.7): assembles the spec.json
// 六源镜像块 straight from official.json — the machine half of the case file.
// The 对标卡块 and 用例块 are authored in the component round (⟦源码落定⟧
// backfill), on top of this skeleton.
//
//	spectools specgen --component divider [--out path]
//
// Output skeleton: api(逐行)/semanticDom/demos/selectors(全量)/tokens/tests 映射/
// a11y + 空 benchmark/case 块骨架。Existing spec.json is NEVER overwritten
// unless --force; the pilot merges by hand.

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type specV2Skeleton struct {
	SpecVersion    int              `json:"specVersion"`
	Component      string           `json:"component"`
	BehaviorPrefix string           `json:"behaviorPrefix"`
	Antd           json.RawMessage  `json:"antd"`
	API            []APIRow         `json:"api"`
	SemanticDom    []SemanticNode   `json:"semanticDom"`
	Demos          []DemoRef        `json:"demos"`
	Selectors      []SelectorMirror `json:"selectors"`
	Tokens         []TokenField     `json:"tokens"`
	TokenDefaults  []KV             `json:"token_defaults"`
	Unitless       []string         `json:"unitless"`
	StyleFns       []string         `json:"style_fns"`
	Tests          []TestMapRow     `json:"tests"`
	A11y           []A11yStub       `json:"a11y"`
	Differences    []struct{}       `json:"differences"`
	Benchmark      struct{}         `json:"benchmark"`
	Case           struct{}         `json:"case"`
	Notes          map[string]any   `json:"notes"`
}

// SelectorMirror mirrors one official selector verbatim; assert refs are
// backfilled by the component round (⟦源码落定⟧), 桌面不可映射写 diff.
type SelectorMirror struct {
	Selector string   `json:"selector"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	CSS      []KV     `json:"css"`
	Includes []string `json:"includes,omitempty"`
	Assert   []string `json:"assert,omitempty"` // 断言引用（回填）
	Diff     string   `json:"diff,omitempty"`   // 不可映射的 differences 引用
}

// TestMapRow maps one official test case to its kit case (traceability).
type TestMapRow struct {
	File    string `json:"file"`
	Title   string `json:"title"`
	Expects int    `json:"expects"`
	Mapped  string `json:"mapped"` // kit 用例名 / "differences:DIFF-x" / "not-applicable+理由"
}

// A11yStub is one a11y assertion slot (回填).
type A11yStub struct {
	Item   string `json:"item"`
	Assert string `json:"assert,omitempty"`
}

func cmdSpecGen(args []string) int {
	var comp, out string
	force := false
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--component":
			comp = args[i+1]
			i += 2
		case "--out":
			out = args[i+1]
			i += 2
		case "--force":
			force = true
			i++
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if comp == "" {
		fmt.Fprintln(os.Stderr, "--component required")
		return 2
	}
	off, err := extractOfficialForm(antdHome(), comp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "official form extract: %v\n", err)
		return 2
	}

	// behaviorPrefix: kebab → UPPER (float-button → FLOATBUTTON)。
	prefix := strings.ToUpper(strings.ReplaceAll(comp, "-", ""))

	skel := specV2Skeleton{
		SpecVersion:    2,
		Component:      comp,
		BehaviorPrefix: prefix,
		API:            off.API,
		SemanticDom:    off.Semantic,
		Demos:          off.Demos,
		Selectors:      selectorMirrors(off),
		Tokens:         off.Style.Tokens,
		TokenDefaults:  off.Style.TokenDefaults,
		Unitless:       off.Style.Unitless,
		StyleFns:       off.Style.StyleFns,
		Tests:          testMapRows(off),
	}

	data, err := json.MarshalIndent(skel, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		return 2
	}
	dest := out
	if dest == "" {
		dest = fmt.Sprintf("examples/kit/%s/spec_v2_skeleton.json", comp)
	}
	if !force {
		if _, err := os.Stat(dest); err == nil {
			fmt.Fprintf(os.Stderr, "%s exists (use --force to overwrite)\n", dest)
			return 2
		}
	}
	if err := os.WriteFile(dest, append(data, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		return 2
	}
	fmt.Printf("spec v2 skeleton -> %s (api=%d selectors=%d tokens=%d tests=%d demos=%d)\n",
		dest, len(skel.API), len(skel.Selectors), len(skel.Tokens), len(skel.Tests), len(skel.Demos))
	return 0
}

// selectorMirrors flattens the official selector tree into the verbatim mirror
// (selector order: file+line+selector for stable diffs).
func selectorMirrors(off *OfficialForm) []SelectorMirror {
	out := make([]SelectorMirror, 0, len(off.Style.Selectors))
	for _, s := range off.Style.Selectors {
		out = append(out, SelectorMirror{
			Selector: s.Selector,
			File:     s.File,
			Line:     s.Line,
			CSS:      s.CSS,
			Includes: s.Includes,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Selector < out[j].Selector
	})
	return out
}

// testMapRows flattens official test cases (helpers flagged).
func testMapRows(off *OfficialForm) []TestMapRow {
	var out []TestMapRow
	for _, tf := range off.Tests {
		for _, c := range tf.Cases {
			out = append(out, TestMapRow{File: tf.Name, Title: c.Title, Expects: c.Expects, Mapped: "⟦回填⟧"})
		}
		if len(tf.Cases) == 0 && len(tf.Helpers) > 0 {
			out = append(out, TestMapRow{File: tf.Name, Title: "(helper 套件: " + strings.Join(tf.Helpers, ",") + ")", Mapped: "⟦回填⟧"})
		}
	}
	return out
}
