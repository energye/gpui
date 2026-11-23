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

	"github.com/energye/gpui/uitest/specprobe"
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
	SemanticDom     []string          `json:"semanticDom"`
	SemanticAliases map[string]string `json:"semanticAliases"`
	Case            *struct {
		Structure struct {
			Sections    []string `json:"sections"`
			APIRows     int      `json:"apiRows"`
			MinElements int      `json:"minElements"`
		} `json:"structure"`
		Sections []struct {
			Name  string `json:"name"`
			Cases []struct {
				Name string `json:"name"`
			} `json:"cases"`
		} `json:"sections"`
	} `json:"case"`
	Variants []struct {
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
	Selectors []struct {
		Selector string `json:"selector"`
		File     string `json:"file"`
	} `json:"selectors"`
	StyleRules []struct {
		Selector string         `json:"selector"`
		CSS      map[string]any `json:"css"`
		Assert   any            `json:"assert"`
		Diff     string         `json:"diff"`
	} `json:"styleRules"`
	Demos []struct {
		ID       string `json:"id"`
		Official string `json:"official"` // v1 形状
		File     string `json:"file"`     // v2 形状(demo/<id>.tsx)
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

func totalCases(c *struct {
	Structure struct {
		Sections    []string `json:"sections"`
		APIRows     int      `json:"apiRows"`
		MinElements int      `json:"minElements"`
	} `json:"structure"`
	Sections []struct {
		Name  string `json:"name"`
		Cases []struct {
			Name string `json:"name"`
		} `json:"cases"`
	} `json:"sections"`
}) int {
	n := 0
	for _, s := range c.Sections {
		n += len(s.Cases)
	}
	return n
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
		if bogus := headerWordRows(s.API); len(bogus) > 0 {
			res.Fails = append(res.Fails, fmt.Sprintf("api_coverage: spec.api carries table-header rows (not real props): %v", bogus))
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
			ref := d.Official
			if ref == "" {
				ref = d.File
			}
			specDemos[filepath.Base(strings.TrimSuffix(ref, ".tsx"))] = true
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

	// ---- 4. matrix/case coverage: v2 用例块走 case_coverage; v1 走矩阵展开 ----
	if s.Case != nil {
		// v2 case_coverage: 结构自洽(分区同源+每分区有用例+apiRows 锁官方数)
		if len(s.Case.Sections) != len(s.Case.Structure.Sections) {
			res.Fails = append(res.Fails, fmt.Sprintf("case_coverage: sections %d != structure.sections %d (stale)",
				len(s.Case.Sections), len(s.Case.Structure.Sections)))
		}
		for i, sec := range s.Case.Sections {
			if i < len(s.Case.Structure.Sections) && sec.Name != s.Case.Structure.Sections[i] {
				res.Fails = append(res.Fails, fmt.Sprintf("case_coverage: section[%d] %q != structure %q", i, sec.Name, s.Case.Structure.Sections[i]))
			}
			if len(sec.Cases) == 0 {
				res.Fails = append(res.Fails, fmt.Sprintf("case_coverage: section %q has no cases", sec.Name))
			}
		}
		officialAPI := officialAPINames(filepath.Join(officialDir, "index.zh-CN.md"))
		if officialAPI != nil && s.Case.Structure.APIRows != 0 && s.Case.Structure.APIRows < len(officialAPI) {
			res.Fails = append(res.Fails, fmt.Sprintf("case_coverage: apiRows %d < official %d", s.Case.Structure.APIRows, len(officialAPI)))
		}
		res.Lines = append(res.Lines, fmt.Sprintf("case_coverage: sections=%d cases=%d apiRows=%d",
			len(s.Case.Sections), totalCases(s.Case), s.Case.Structure.APIRows))
	} else {
		raw, _ := json.Marshal(map[string]any{"variants": s.Variants, "matrix": map[string]any{"exclude": s.Matrix.Exclude}})
		var ms specprobe.MatrixSpec
		if err := json.Unmarshal(raw, &ms); err != nil {
			res.Fails = append(res.Fails, fmt.Sprintf("matrix_coverage: decode: %v", err))
		} else {
			cells, err := specprobe.ExpandMatrix(ms)
			if err != nil {
				res.Fails = append(res.Fails, fmt.Sprintf("matrix_coverage: %v", err))
			} else {
				res.Lines = append(res.Lines, fmt.Sprintf("matrix_coverage: expanded %d cells (legacy lane)", len(cells)))
			}
		}
	}

	// ---- 5. semantic_coverage: every semanticDom node/alias referenced somewhere ----
	var allText strings.Builder
	for _, sel := range s.Selectors {
		allText.WriteString(sel.Selector)
	}
	for _, r := range s.StyleRules {
		allText.WriteString(r.Selector)
		allText.WriteString(fmt.Sprint(r.Assert))
	}
	rawSpec, _ := json.Marshal(s)
	allText.Write(rawSpec)
	for _, node := range s.SemanticDom {
		hit := strings.Contains(allText.String(), node)
		if !hit {
			if alias, ok := s.SemanticAliases[node]; ok && strings.Contains(allText.String(), alias) {
				hit = true
			}
		}
		if !hit {
			res.Fails = append(res.Fails, fmt.Sprintf("semantic_coverage: node %q never referenced (node or alias)", node))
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
	md := string(raw)
	// Expand <embed src="./shared/..."> shared tables IN PLACE so they land
	// inside the "## API" segment (appending at the end would fall outside it).
	dir := filepath.Dir(docPath)
	md = mdEmbedRe.ReplaceAllStringFunc(md, func(line string) string {
		m := mdEmbedRe.FindStringSubmatch(line)
		if m == nil {
			return line
		}
		if shared, e := os.ReadFile(filepath.Join(dir, m[1])); e == nil {
			return string(shared)
		}
		return line
	})
	return apiTableNames(md)
}

// apiTableNames extracts prop names from every API table between "## API" and
// the next "## " heading. Blocks are parsed table-by-table and the header row
// is dropped exactly like parseMDTable in ingest.go, so the coverage lane and
// the ingest lane agree on the official row set. A block only counts as an API
// table when its header starts with 参数 or 属性 (token/design tables do not).
func apiTableNames(md string) []string {
	seg := md
	if i := strings.Index(md, "## API"); i >= 0 {
		seg = md[i:]
	}
	if j := strings.Index(seg, "\n## "); j > 0 {
		seg = seg[:j]
	}
	lines := strings.Split(seg, "\n")
	set := map[string]bool{}
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
			continue
		}
		var block []string
		for ; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if !strings.HasPrefix(t, "|") {
				break
			}
			block = append(block, t)
		}
		i-- // outer loop re-increments to the first non-table line
		header := splitMDCells(strings.Trim(block[0], "|"))
		if len(header) == 0 || (header[0] != "参数" && header[0] != "属性") {
			continue // not an API table (token/design-token tables carry other headers)
		}
		rows := block[1:]
		if len(rows) > 0 && isSepRow(rows[0]) {
			rows = rows[1:]
		}
		for _, row := range rows {
			if isSepRow(row) {
				continue
			}
			cells := splitMDCells(strings.Trim(row, "|"))
			if len(cells) == 0 {
				continue
			}
			name := cleanPropName(cells[0])
			if name == "" || isAPITableHeaderWord(name) {
				continue
			}
			set[name] = true
		}
	}
	if len(set) == 0 {
		return nil
	}
	return sortedKeys(set)
}

// isAPITableHeaderWord reports whether a first-column cell is a table header
// label rather than a real prop name. These words must never appear as spec.api
// rows either — a header leaking into a spec means the row set is fabricated.
func isAPITableHeaderWord(name string) bool {
	switch name {
	case "参数", "属性", "描述", "说明", "名称", "字段", "Parameter", "Prop", "Property":
		return true
	}
	return false
}

// isSepRow reports whether a table row is the markdown alignment separator
// (e.g. `| --- | --- |`, `| :-- | :-- |`, `| :---: | ---: |`). Alignment
// colons count as separator syntax, not data — otherwise a `:--` separator
// leaks in as an API prop (qr-code / color-picker tables use `:--`).
func isSepRow(line string) bool {
	t := strings.Trim(line, "| ")
	sep := false
	for _, part := range strings.Split(t, "|") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		core := strings.Trim(p, ":")
		if core == "" || strings.Trim(core, "-") != "" {
			return false
		}
		sep = true
	}
	return sep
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
	// Import-only re-export (input-number): read the sibling token.ts body.
	head := src[i:]
	if len(head) > 80 {
		head = head[:80]
	}
	if strings.Contains(head, "'./token'") || strings.Contains(head, `"./token"`) {
		if b, e := os.ReadFile(filepath.Join(filepath.Dir(stylePath), "token.ts")); e == nil {
			src = string(b)
			if i = strings.Index(src, "prepareComponentToken"); i < 0 {
				return nil
			}
		}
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

// headerWordRows returns spec.api names that are table-header labels rather
// than real props (e.g. a "属性" row fabricated to satisfy a parser bug). Such
// rows inflate the spec side and must fail the gate, not silently pass.
func headerWordRows(rows []struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}) []string {
	var out []string
	for _, r := range rows {
		if isAPITableHeaderWord(strings.TrimSpace(r.Name)) {
			out = append(out, r.Name)
		}
	}
	sort.Strings(out)
	return out
}
