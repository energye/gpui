//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Coverage primitives (SPEC_PRIMITIVES §12): reconcile each spec against the
// official antd sources it mirrors. Six checks per component:
//
//	api       official API table rows        ↔ spec.api[]
//	demo      official demo .tsx files       ↔ spec.demos[]
//	token     official prepareComponentToken ↔ spec.tokens[]
//	matrix    spec matrix expansion          ↔ window report covered_cells (when present)
//	semantic  spec.semanticDom nodes         ↔ styleRules/assertions references
//	docsync   requirement doc §6.3 table     ↔ spec.api[]

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/energye/gpui/ui/kit/specprobe"
)

// DefaultAntdHome is the local ant-design checkout the specs mirror.
const DefaultAntdHome = "/home/yanghy/app/projects/ant-design"

func antdHome() string {
	if v := os.Getenv("ANTD_HOME"); v != "" {
		return v
	}
	return DefaultAntdHome
}

// CoverageResult aggregates one spec's six checks.
type CoverageResult struct {
	Component string
	OK        bool
	Lines     []string // human-readable audit lines
	Fails     []string
	Skips     []string
}

type specFile struct {
	Component string `json:"component"`
	Antd      struct {
		Version string `json:"version"`
		Sources struct {
			Api      string   `json:"api"`
			Style    string   `json:"style"`
			Demos    []string `json:"demos"`
			Semantic string   `json:"semantic"`
			Tests    string   `json:"tests"`
		} `json:"sources"`
	} `json:"antd"`
	API []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"api"`
	SemanticDom []string `json:"semanticDom"`
	Variants    []struct {
		Key    string `json:"key"`
		Values []any  `json:"values"`
	} `json:"variants"`
	Matrix struct {
		Exclude []struct {
			When map[string]any `json:"when"`
			Drop []string       `json:"drop"`
			Why  string         `json:"why"`
		} `json:"exclude"`
	} `json:"matrix"`
	StyleRules []struct {
		Selector string         `json:"selector"`
		CSS      map[string]any `json:"css"`
		Assert   any            `json:"assert"`
		Diff     string         `json:"diff"`
	} `json:"styleRules"`
	Demos []struct {
		ID       string `json:"id"`
		Official string `json:"official"`
		Assert   any    `json:"assert"`
	} `json:"demos"`
	Tokens []struct {
		Name string `json:"name"`
		Src  string `json:"src"`
	} `json:"tokens"`
	Implementation struct {
		Depends []string `json:"depends"`
		State   string   `json:"state"`
	} `json:"implementation"`
}

func loadSpec(path string) (*specFile, []string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var s specFile
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, nil, err
	}
	return &s, nil, nil
}

// runCoverage audits one spec; specPath resolves the official sources.
func runCoverage(specPath string) *CoverageResult {
	res := &CoverageResult{}
	s, _, err := loadSpec(specPath)
	if err != nil {
		res.Fails = append(res.Fails, fmt.Sprintf("load spec: %v", err))
		res.OK = false
		return res
	}
	res.Component = s.Component
	home := antdHome()
	officialDir := filepath.Join(home, "components", s.Component)

	res.Lines = append(res.Lines,
		fmt.Sprintf("api_coverage %s: official %s", s.Component, officialDir))

	// ---- 1. api_coverage: official API table rows ↔ spec.api[] ----
	officialAPI := officialAPINames(filepath.Join(officialDir, "index.zh-CN.md"))
	if officialAPI == nil {
		res.Skips = append(res.Skips, "api: official API table not parseable")
	} else {
		specAPI := map[string]bool{}
		for _, a := range s.API {
			specAPI[a.Name] = true
		}
		missing := diffSets(officialAPI, specAPI)
		if len(missing) > 0 {
			sort.Strings(missing)
			res.Fails = append(res.Fails, fmt.Sprintf("api_coverage: official props missing from spec: %v", missing))
		}
		res.Lines = append(res.Lines, fmt.Sprintf("api_coverage: official %d / spec %d / missing %d",
			len(officialAPI), len(specAPI), len(missing)))
	}

	// ---- 2. demo_coverage: official demo .tsx files ↔ spec.demos[] ----
	officialDemos := officialDemoIDs(officialDir)
	if officialDemos == nil {
		res.Skips = append(res.Skips, "demo: official demo dir not readable")
	} else {
		specDemos := map[string]bool{}
		for _, d := range s.Demos {
			specDemos[filepath.Base(strings.TrimSuffix(d.Official, ".tsx"))] = true
		}
		missing := diffSets(officialDemos, specDemos)
		if len(missing) > 0 {
			sort.Strings(missing)
			res.Fails = append(res.Fails, fmt.Sprintf("demo_coverage: official demos missing from spec: %v", missing))
		}
		res.Lines = append(res.Lines, fmt.Sprintf("demo_coverage: official %d / spec %d / missing %d",
			len(officialDemos), len(specDemos), len(missing)))
	}

	// ---- 3. token_coverage: official prepareComponentToken keys ↔ spec.tokens[] ----
	officialTokens := prepareComponentTokenKeys(filepath.Join(officialDir, "style", "index.ts"))
	if officialTokens == nil {
		res.Skips = append(res.Skips, "token: prepareComponentToken not parseable")
	} else {
		specTokens := map[string]bool{}
		for _, t := range s.Tokens {
			specTokens[t.Name] = true
		}
		missing := diffSets(officialTokens, specTokens)
		if len(missing) > 0 {
			sort.Strings(missing)
			res.Fails = append(res.Fails, fmt.Sprintf("token_coverage: official component tokens missing from spec: %v", missing))
		}
		res.Lines = append(res.Lines, fmt.Sprintf("token_coverage: official %d / spec %d / missing %d",
			len(officialTokens), len(specTokens), len(missing)))
	}

	// ---- 4. matrix_coverage: expansion > 0; unique ids; (report optional) ----
	raw, _ := json.Marshal(map[string]any{"variants": s.Variants, "matrix": map[string]any{"exclude": s.Matrix.Exclude}})
	var ms specprobe.MatrixSpec
	if err := json.Unmarshal(raw, &ms); err != nil {
		res.Fails = append(res.Fails, fmt.Sprintf("matrix_coverage: decode: %v", err))
	} else {
		cells, err := specprobe.ExpandMatrix(ms)
		if err != nil {
			res.Fails = append(res.Fails, fmt.Sprintf("matrix_coverage: %v", err))
		} else {
			reportPath := filepath.Join(filepath.Dir(specPath), "spec_report.json")
			if rep, err := os.ReadFile(reportPath); err == nil {
				var wr struct {
					CoveredCells int `json:"covered_cells"`
				}
				if json.Unmarshal(rep, &wr) == nil && wr.CoveredCells != len(cells) {
					res.Fails = append(res.Fails, fmt.Sprintf(
						"matrix_coverage: window rendered %d cells, spec expands %d", wr.CoveredCells, len(cells)))
				}
				res.Lines = append(res.Lines, fmt.Sprintf("matrix_coverage: expanded %d / rendered %d (report)",
					len(cells), wr.CoveredCells))
			} else {
				res.Lines = append(res.Lines, fmt.Sprintf("matrix_coverage: expanded %d cells (no window report yet)", len(cells)))
			}
		}
	}

	// ---- 5. semantic_coverage: every semanticDom node referenced somewhere ----
	var allText strings.Builder
	for _, r := range s.StyleRules {
		allText.WriteString(r.Selector)
		allText.WriteString(fmt.Sprint(r.Assert))
	}
	for _, d := range s.Demos {
		allText.WriteString(fmt.Sprint(d.Assert))
	}
	for _, node := range s.SemanticDom {
		if !strings.Contains(allText.String(), node) {
			res.Fails = append(res.Fails, fmt.Sprintf("semantic_coverage: node %q never referenced by styleRules/demos", node))
		}
	}
	res.Lines = append(res.Lines, fmt.Sprintf("semantic_coverage: %d nodes checked", len(s.SemanticDom)))

	// ---- 6. docsync: requirement doc §6.3 table ↔ spec.api[] ----
	docPath := filepath.Join("docs", "antd", s.Component+".md")
	docProps := docTableProps(docPath)
	if docProps == nil {
		res.Skips = append(res.Skips, "docsync: requirement doc table not parseable")
	} else {
		specAPI := map[string]bool{}
		for _, a := range s.API {
			specAPI[a.Name] = true
		}
		missing := diffStems(docProps, specAPI)
		if len(missing) > 0 {
			sort.Strings(missing)
			res.Fails = append(res.Fails, fmt.Sprintf("docsync: doc config props missing from spec: %v", missing))
		}
		res.Lines = append(res.Lines, fmt.Sprintf("docsync: doc %d / spec %d / missing %d",
			len(docProps), len(specAPI), len(missing)))
	}

	res.OK = len(res.Fails) == 0
	return res
}

// ---- source parsers ----

var apiRowNameRe = regexp.MustCompile(`^\|\s*(.+?)\s*\|`)

// officialAPINames parses the first API table of the official doc.
func officialAPINames(docPath string) []string {
	raw, err := os.ReadFile(docPath)
	if err != nil {
		return nil
	}
	return apiTableNames(string(raw))
}

// apiTableNames extracts prop names from the first table after "## API".
func apiTableNames(md string) []string {
	seg := md
	if i := strings.Index(md, "## API"); i >= 0 {
		seg = md[i:]
	}
	if j := strings.Index(seg, "\n## "); j > 0 {
		seg = seg[:j]
	}
	set := map[string]bool{}
	for _, line := range strings.Split(seg, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|--") ||
			strings.HasPrefix(line, "| ---") || isSepRow(line) {
			continue
		}
		m := apiRowNameRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := cleanPropName(m[1])
		if name == "" || name == "参数" || name == "Parameter" || name == "字段" || name == "说明" {
			continue
		}
		set[name] = true
	}
	if len(set) == 0 {
		return nil
	}
	return sortedKeys(set)
}

func isSepRow(line string) bool {
	t := strings.Trim(line, "| ")
	for _, part := range strings.Split(t, "|") {
		if p := strings.TrimSpace(part); p != "" && !strings.HasPrefix(p, "-") {
			return false
		}
	}
	return true
}

func cleanPropName(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.ReplaceAll(raw, "~~", "")    // strikethrough (deprecated)
	raw = strings.Trim(raw, "`")               // code ticks
	if i := strings.Index(raw, "\\"); i >= 0 { // "a \| b"
		raw = raw[:i]
	}
	if i := strings.Index(raw, "("); i >= 0 { // "type (alias)"
		raw = raw[:i]
	}
	return strings.TrimSpace(raw)
}

// officialDemoIDs lists demo base names (non-underscore .tsx files).
func officialDemoIDs(dir string) []string {
	entries, err := os.ReadDir(filepath.Join(dir, "demo"))
	if err != nil {
		return nil
	}
	set := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		// Official debug demos are exempt from acceptance (master plan §2
		// source mirror follows the non-debug acceptance set).
		if strings.HasSuffix(name, ".tsx") && !strings.HasPrefix(name, "_") && !strings.Contains(name, "-debug") {
			set[strings.TrimSuffix(name, ".tsx")] = true
		}
	}
	if len(set) == 0 {
		return nil
	}
	return sortedKeys(set)
}

// prepareComponentTokenKeys extracts component-token keys from the style src.
var tokenKeyRe = regexp.MustCompile(`(?m)^\s{2,}(\w+)\??:`)

func prepareComponentTokenKeys(stylePath string) []string {
	raw, err := os.ReadFile(stylePath)
	if err != nil {
		return nil
	}
	src := string(raw)
	i := strings.Index(src, "prepareComponentToken")
	if i < 0 {
		return nil
	}
	seg := src[i:]
	if j := strings.Index(seg, "\n}"); j >= 0 {
		seg = seg[:j]
	}
	set := map[string]bool{}
	for _, m := range tokenKeyRe.FindAllStringSubmatch(seg, -1) {
		set[m[1]] = true
	}
	if len(set) == 0 {
		return nil
	}
	return sortedKeys(set)
}

// sectionPropHeading matches requirement-doc prop sections ("#### `children`").
var sectionPropHeading = regexp.MustCompile("(?m)^####\\s+`([a-zA-Z][a-zA-Z0-9]*)`\\s*$")

// docTableProps extracts the requirement doc's declared props: both the
// "#### `name`" section headings (divider.md style) and the first columns of
// "antd 配置" header tables (icon.md §6.3 style). Whole-document table
// sweeps are NOT taken — they pull in token/state tables as noise.
func docTableProps(docPath string) []string {
	raw, err := os.ReadFile(docPath)
	if err != nil {
		return nil
	}
	set := map[string]bool{}
	for _, m := range sectionPropHeading.FindAllStringSubmatch(string(raw), -1) {
		set[m[1]] = true
	}
	lines := strings.Split(string(raw), "\n")
	inConfigTable := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "antd 配置") {
			inConfigTable = true
			continue
		}
		if !inConfigTable {
			continue
		}
		if !strings.HasPrefix(line, "|") {
			if line == "" {
				inConfigTable = false
			}
			continue
		}
		if isSepRow(line) {
			continue
		}
		mm := apiRowNameRe.FindStringSubmatch(line)
		if mm == nil {
			continue
		}
		name := cleanPropName(mm[1])
		if name == "" {
			continue
		}
		set[name] = true
	}
	if len(set) == 0 {
		return nil
	}
	return sortedKeys(set)
}

// propStem normalizes a doc prop name for stem-level reconciliation:
// "createFromIconfontCN` + `scriptUrl" → createFromIconfontcn,
// "style.fontSize" → style, "type / 图标名" → type.
func propStem(name string) string {
	n := strings.ReplaceAll(name, "`", "")
	n = strings.TrimSpace(strings.Split(n, "+")[0])
	n = strings.TrimSpace(strings.Split(n, "/")[0])
	n = strings.TrimSpace(strings.Split(n, ".")[0])
	return strings.ToLower(n)
}

// diffStems reconciles doc names against spec names at stem level: a doc
// name is covered when any spec name shares its stem (style.fontSize ↔
// style; createFromIconfontCN ↔ createFromIconfontCN).
func diffStems(docNames []string, specNames map[string]bool) []string {
	specStems := map[string]bool{}
	for n := range specNames {
		specStems[propStem(n)] = true
	}
	var missing []string
	for _, n := range docNames {
		if !specStems[propStem(n)] {
			missing = append(missing, n)
		}
	}
	return missing
}

// sortedKeys returns the map keys in stable order.
func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// diffSets returns names in `official` that are absent from `spec`.
func diffSets(official []string, spec map[string]bool) []string {
	var missing []string
	for _, name := range official {
		if !spec[name] {
			missing = append(missing, name)
		}
	}
	return missing
}
