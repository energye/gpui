//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Ingest extracts the COMPLETE official form of one antd component into
// examples/kit/<name>/official.json (COMPONENT_MASTER_PLAN §2 six sources,
// machine-extracted so spec authorship and coverage reconciliation both
// reconcile against the same generated inventory).
//
//	spectools ingest --component divider
//	spectools ingest --all
//
// Six source surfaces captured:
//  1. api      every markdown table row of index.zh-CN.md (main + sub-object
//              tables, deprecated strikethrough rows, since/version column)
//  2. demos    every demo/*.tsx (debug + _semantic flagged)
//  3. style    componentCls-expanded selector tree with per-selector CSS
//              (verbatim), component tokens + defaults + unitless, style-fn
//              composition order, motion references
//  4. semantic demo/_semantic.tsx semantics[] {name, desc}
//  5. tests    __tests__/*.test.* describe/it/it.each titles + expect counts
//  6. locale   whether the component consumes locale strings

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// OfficialForm is the machine-extracted complete official form of a component.
type OfficialForm struct {
	Component string         `json:"component"`
	Version   string         `json:"version"`
	Generated string         `json:"generated"`
	SourceDir string         `json:"source_dir"`
	API       []APIRow       `json:"api"`
	Semantic  []SemanticNode `json:"semantic"`
	Demos     []DemoRef      `json:"demos"`
	Style     StyleForm      `json:"style"`
	Tests     []TestFile     `json:"tests"`
	Locale    LocaleForm     `json:"locale"`
	Counts    OfficialCounts `json:"counts"`
	Warnings  []string       `json:"warnings"`
}

// APIRow is one row of ANY official API table (main table + sub-object tables
// like Typography's copyable/editable/ellipsis).
type APIRow struct {
	Name       string `json:"name"`
	Type       string `json:"type,omitempty"`
	Default    string `json:"default,omitempty"`
	Since      string `json:"since,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
	Table      string `json:"table"`  // heading the table sits under ("API" / "copyable" / ...)
	Parent     string `json:"parent"` // sub-object owner derived from the heading ("" = top-level)
	Desc       string `json:"desc"`   // 说明 column (official semantic, verbatim)
}

// SemanticNode is one Semantic DOM node declared by demo/_semantic.tsx.
type SemanticNode struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
}

// DemoRef is one official demo file.
type DemoRef struct {
	ID       string `json:"id"`
	File     string `json:"file"`
	Debug    bool   `json:"debug,omitempty"`    // -debug suffix
	Semantic bool   `json:"semantic,omitempty"` // _semantic.tsx
	HasMd    bool   `json:"has_md"`             // companion .md (API doc for the demo)
}

// StyleForm is the full style surface of the component.
type StyleForm struct {
	ComponentCls  string       `json:"component_cls"`
	Tokens        []TokenField `json:"tokens"`         // ComponentToken + <X>Token interface fields
	TokenDefaults []KV         `json:"token_defaults"` // prepareComponentToken defaults (verbatim exprs)
	MergedTokens  []KV         `json:"merged_tokens"`  // mergeToken derivations in genStyleHooks
	Unitless      []string     `json:"unitless"`
	StyleFns      []string     `json:"style_fns"` // genStyleHooks composition order
	Selectors     []SelRule    `json:"selectors"`
	Motion        []MotionRef  `json:"motion"`
	Files         []string     `json:"files"`
}

// TokenField is one component-token interface field with its @desc.
type TokenField struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Desc string `json:"desc,omitempty"`
	Src  string `json:"src"` // owning interface (ComponentToken / <X>Token)
}

// KV is a verbatim key→expression pair.
type KV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// SelRule is one expanded selector with its verbatim CSS surface.
type SelRule struct {
	Selector string   `json:"selector"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	CSS      []KV     `json:"css"`
	Includes []string `json:"includes,omitempty"` // ...resetComponent(token) style spreads
}

// MotionRef is one motion/effect reference (fade/zoom/slide/wave/...).
type MotionRef struct {
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// TestFile is one official test file with its cases.
type TestFile struct {
	Name      string     `json:"name"`
	A11y      bool       `json:"a11y,omitempty"`
	Describes []string   `json:"describes,omitempty"`
	Helpers   []string   `json:"helpers,omitempty"` // shared harnesses (demoTest/mountTest/...)
	Cases     []TestCase `json:"cases"`
	Expects   int        `json:"expects"`
}

// TestCase is one it/test case.
type TestCase struct {
	Title   string `json:"title"`
	Each    bool   `json:"each,omitempty"` // it.each parameterized case
	Expects int    `json:"expects"`        // expect( occurrences in the case body
}

// LocaleForm records locale consumption.
type LocaleForm struct {
	Uses  bool     `json:"uses"`
	Files []string `json:"files"`
}

// OfficialCounts is the one-line summary for coverage reconciliation.
type OfficialCounts struct {
	API       int `json:"api"`
	Demos     int `json:"demos"`
	Selectors int `json:"selectors"`
	Tokens    int `json:"tokens"`
	TestFiles int `json:"test_files"`
	TestCases int `json:"test_cases"`
	Semantic  int `json:"semantic"`
}

const officialVersion = "6.5.1"

// nonComponentDirs are entries under components/ that are infrastructure, not
// user-facing components (excluded from --all).
var nonComponentDirs = map[string]bool{
	"locale": true, "style": true, "theme": true, "overview": true,
	"__tests__": true, "_util": true,
	"version": true, // changelog page, not a component
	"qrcode":  true, // shim re-exporting qr-code (real dir ingested separately)
}

// officialComponentDirs lists the user-facing component directories (the
// master-plan 74-row universe; col/row are Grid internals).
func officialComponentDirs(home string) []string {
	entries, err := os.ReadDir(filepath.Join(home, "components"))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || nonComponentDirs[e.Name()] {
			continue
		}
		if e.Name() == "col" || e.Name() == "row" {
			continue // Grid internals (master plan maps Grid as one row)
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

// ingestComponent extracts one component's complete official form.
func ingestComponent(home, comp string, out io.Writer) int {
	form, err := extractOfficialForm(home, comp)
	if err != nil {
		fmt.Fprintln(out, err)
		return 2
	}

	dest := filepath.Join("examples", "kit", comp, "official.json")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		fmt.Fprintf(out, "mkdir: %v\n", err)
		return 2
	}
	data, err := json.MarshalIndent(form, "", "  ")
	if err != nil {
		fmt.Fprintf(out, "marshal: %v\n", err)
		return 2
	}
	if err := os.WriteFile(dest, append(data, '\n'), 0o644); err != nil {
		fmt.Fprintf(out, "write: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "ingested %-14s api=%d demos=%d semantic=%d selectors=%d tokens=%d tests=%d/%d motion=%d -> %s\n",
		comp, form.Counts.API, form.Counts.Demos, form.Counts.Semantic,
		form.Counts.Selectors, form.Counts.Tokens, form.Counts.TestFiles, form.Counts.TestCases,
		len(form.Style.Motion), dest)
	return 0
}

// extractOfficialForm builds the complete official form in memory (tools like
// gcase/specgen consume it directly — official.json 不落示例目录, 2026-11-21 收敛).
func extractOfficialForm(home, comp string) (*OfficialForm, error) {
	dir := filepath.Join(home, "components", comp)
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("official dir missing: %s", dir)
	}
	form := &OfficialForm{
		Component: comp,
		Version:   officialVersion,
		Generated: time.Now().Format("2006-01-02T15:04:05"),
		SourceDir: "components/" + comp,
	}

	ingestAPI(home, comp, form)
	ingestDemos(dir, form)
	ingestSemantic(dir, form)
	ingestStyle(dir, comp, form)
	ingestTests(dir, form)
	ingestLocale(dir, form)

	form.Counts = OfficialCounts{
		API:       len(form.API),
		Demos:     len(form.Demos),
		Selectors: len(form.Style.Selectors),
		Tokens:    len(form.Style.Tokens),
		TestFiles: len(form.Tests),
		Semantic:  len(form.Semantic),
	}
	for _, f := range form.Tests {
		form.Counts.TestCases += len(f.Cases)
	}
	return form, nil
}

// ---------------------------------------------------------------- md (API tables)

var mdHeadingRe = regexp.MustCompile(`^#{2,4}\s+(.+?)\s*(?:\{#[\w-]+\})?\s*$`)
var mdCodeSrcRe = regexp.MustCompile(`<code\s+src="([^"]+)"`)
var mdDeprecatedRe = regexp.MustCompile(`~~(.+?)~~`)

// ingestAPI parses EVERY markdown table of index.zh-CN.md; each row is tagged
// with its nearest heading, so main API tables and sub-object tables
// (copyable/ellipsis/...) all land in form.API.
func ingestAPI(home, comp string, form *OfficialForm) {
	dir := filepath.Join(home, "components", comp)
	raw, err := os.ReadFile(filepath.Join(dir, "index.zh-CN.md"))
	if err != nil {
		form.Warnings = append(form.Warnings, "api: index.zh-CN.md unreadable")
		return
	}
	md := string(raw)
	lines := strings.Split(md, "\n")
	heading := ""
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if m := mdHeadingRe.FindStringSubmatch(line); m != nil {
			heading = strings.TrimSpace(m[1])
			continue
		}
		// <embed src="./shared/xxx.zh-CN.md"> pulls in a shared table block.
		if m := mdEmbedRe.FindStringSubmatch(line); m != nil {
			sharedPath := filepath.Join(dir, m[1])
			if shared, err := os.ReadFile(sharedPath); err == nil {
				for _, sblock := range tableBlocks(string(shared)) {
					parseMDTable(sblock, heading, form)
				}
			}
			continue
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		// Collect the contiguous table block.
		var block []string
		for j := i; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if !strings.HasPrefix(t, "|") {
				break
			}
			block = append(block, t)
		}
		i += len(block) - 1
		parseMDTable(block, heading, form)
	}
}

// mdEmbedRe matches <embed src="path"> shared-block includes.
var mdEmbedRe = regexp.MustCompile(`<embed\s+src="([^"]+)"`)

// tableBlocks splits markdown into contiguous table blocks.
func tableBlocks(md string) [][]string {
	lines := strings.Split(md, "\n")
	var out [][]string
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
			continue
		}
		var block []string
		for j := i; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if !strings.HasPrefix(t, "|") {
				break
			}
			block = append(block, t)
		}
		out = append(out, block)
		i += len(block) - 1
	}
	return out
}

// splitMDCells splits a table row into cells, honoring escaped `\|`.
func splitMDCells(line string) []string {
	var cells []string
	var cur strings.Builder
	inTick := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '`':
			inTick = !inTick
			cur.WriteByte(c)
		case c == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case c == '|' && !inTick:
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

// parseMDTable maps one table block onto API rows using the header columns.
// Non-API tables (token tables etc.) are skipped; the Semantic DOM heading is
// recorded as a warning-free note via its <code src> reference.
func parseMDTable(block []string, heading string, form *OfficialForm) {
	if len(block) < 3 {
		return
	}
	header := splitMDCells(strings.Trim(block[0], "|"))
	if len(header) == 0 || (header[0] != "参数" && header[0] != "属性") {
		return // not an API table (token/design-token tables carry other headers)
	}
	rows := block[1:]
	if isSepRow(strings.TrimSpace(rows[0])) {
		rows = rows[1:]
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	if _, ok := col["参数"]; !ok {
		col["参数"] = 0
	}
	for _, row := range rows {
		cells := splitMDCells(strings.Trim(row, "|"))
		if len(cells) <= col["参数"] || isSepRow(row) {
			continue
		}
		nameCell := cells[col["参数"]]
		dep := mdDeprecatedRe.MatchString(nameCell)
		name := strings.Trim(mdDeprecatedRe.ReplaceAllString(nameCell, "$1"), "` ")
		if name == "" || name == "参数" {
			continue
		}
		get := func(h string) string {
			if i, ok := col[h]; ok && i < len(cells) {
				return strings.TrimSpace(cells[i])
			}
			return ""
		}
		parent := ""
		table := heading
		if h := strings.TrimPrefix(heading, "Typography."); heading != "API" && h != heading {
			parent = strings.ToLower(h)
		} else if heading != "API" && heading != "" {
			// Sub-object headings ("copyable", "editable", "ellipsis", ...)
			// own their tables; the heading itself is the parent object.
			parent = strings.ToLower(heading)
			table = heading
		}
		form.API = append(form.API, APIRow{
			Name:       name,
			Type:       get("类型"),
			Default:    get("默认值"),
			Since:      get("版本"),
			Deprecated: dep,
			Table:      table,
			Parent:     parent,
			Desc:       get("说明"),
		})
	}
}

// ---------------------------------------------------------------- demos + semantic

// ingestDemos lists demo files; _semantic.tsx also feeds the semantic source.
func ingestDemos(dir string, form *OfficialForm) {
	entries, err := os.ReadDir(filepath.Join(dir, "demo"))
	if err != nil {
		form.Warnings = append(form.Warnings, "demos: demo/ unreadable")
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".tsx") {
			continue
		}
		base := strings.TrimSuffix(name, ".tsx")
		ref := DemoRef{ID: base, File: "demo/" + name}
		if strings.HasPrefix(base, "_") {
			ref.Semantic = true
		}
		if strings.Contains(base, "-debug") {
			ref.Debug = true
		}
		if _, err := os.Stat(filepath.Join(dir, "demo", base+".md")); err == nil {
			ref.HasMd = true
		}
		form.Demos = append(form.Demos, ref)
	}
	sort.Slice(form.Demos, func(i, j int) bool { return form.Demos[i].ID < form.Demos[j].ID })
}

var semanticNameRe = regexp.MustCompile(`name:\s*'([\w-]+)'`)
var semanticLocaleRe = regexp.MustCompile(`(?s)cn:\s*\{(.*?)\}`)

// ingestSemantic parses demo/_semantic.tsx semantics[] {name, desc}.
func ingestSemantic(dir string, form *OfficialForm) {
	raw, err := os.ReadFile(filepath.Join(dir, "demo", "_semantic.tsx"))
	if err != nil {
		form.Warnings = append(form.Warnings, "semantic: no demo/_semantic.tsx")
		return
	}
	src := string(raw)
	// cn locale block gives the desc strings keyed by locale field names.
	descs := map[string]string{}
	if m := semanticLocaleRe.FindStringSubmatch(src); m != nil {
		for _, kv := range regexp.MustCompile(`(\w+):\s*'((?:[^'\\]|\\.)*)'`).FindAllStringSubmatch(m[1], -1) {
			descs[kv[1]] = kv[2]
		}
	}
	// semantics={[{ name: 'root', desc: locale.root }, ...]} (JSX attr form)
	blk := regexp.MustCompile(`(?s)semantics\s*=\s*\{\s*\[(.*?)\]\s*\}?`).FindStringSubmatch(src)
	if blk == nil {
		form.Warnings = append(form.Warnings, "semantic: semantics[] block not found")
		return
	}
	for _, nm := range semanticNameRe.FindAllStringSubmatch(blk[1], -1) {
		node := SemanticNode{Name: nm[1]}
		if d, ok := descs[nm[1]]; ok {
			node.Desc = d
		}
		form.Semantic = append(form.Semantic, node)
	}
}

// ---------------------------------------------------------------- style

var interfaceFieldRe = regexp.MustCompile(`(?m)^\s{2}(\w+)\??:\s*([^;]+);`)
var descRe = regexp.MustCompile(`@desc(?:EN)?\s+([^*\n]+)`)
var tokenDefaultRe = regexp.MustCompile(`prepareComponentToken[^=]*=\s*\(token\)\s*=>\s*\(\{`)
var mergeTokenRe = regexp.MustCompile(`(?s)mergeToken<[^>]*>\(token,\s*\{(.*?)\}\)`)
var styleHooksRe = regexp.MustCompile(`(?s)genStyleHooks\(\s*'(\w+)'`)
var styleFnRe = regexp.MustCompile(`\b(gen\w+Style|gen\w+Motion|init\w+Motion)\b`)
var varDefRe = regexp.MustCompile(`const\s+(\w+)\s*=\s*` + "`" + `([^` + "`" + `]*)` + "`" + ``)
var tokenDestructureRe = regexp.MustCompile(`(?m)const\s*\{([^}]*)\}\s*=\s*\w*[Tt]oken\s*;`)
var motionImportRe = regexp.MustCompile(`from\s+'[^']*style/motion([^']*)'`)

var motionNames = []string{
	"genFadeStyle", "initFadeMotion", "genZoomStyle", "initZoomMotion",
	"genSlideStyle", "initSlideMotion", "genCollapseMotion", "genMoveStyle",
	"Wave", "genFocusStyle", "initMoveMotion",
}

// ingestStyle walks style/*.ts: component tokens, defaults, unitless flags,
// style-fn composition order, the expanded selector tree and motion refs.
func ingestStyle(dir, comp string, form *OfficialForm) {
	styleDir := filepath.Join(dir, "style")
	entries, err := os.ReadDir(styleDir)
	if err != nil {
		form.Warnings = append(form.Warnings, "style: style/ unreadable")
		return
	}
	form.Style.ComponentCls = ".ant-" + kebab(comp)
	var files []string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".ts") {
			continue
		}
		files = append(files, e.Name())
	}
	sort.Strings(files)
	form.Style.Files = files

	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(styleDir, f))
		if err != nil {
			continue
		}
		src := string(raw)
		ingestStyleTokens(src, f, form)
		ingestStyleHooks(src, f, form)
		ingestSelectors(src, f, form)
		ingestMotion(src, f, form)
	}
	sort.Slice(form.Style.Selectors, func(i, j int) bool {
		if form.Style.Selectors[i].File != form.Style.Selectors[j].File {
			return form.Style.Selectors[i].File < form.Style.Selectors[j].File
		}
		if form.Style.Selectors[i].Line != form.Style.Selectors[j].Line {
			return form.Style.Selectors[i].Line < form.Style.Selectors[j].Line
		}
		return form.Style.Selectors[i].Selector < form.Style.Selectors[j].Selector
	})
}

// ingestStyleTokens captures interface token fields, prepareComponentToken
// defaults and mergeToken derivations.
func ingestStyleTokens(src, file string, form *OfficialForm) {
	// Interfaces: "interface ComponentToken {" and "interface XxxToken extends ..."
	for _, m := range regexp.MustCompile(`(?s)interface\s+(\w+)(?:\s+extends\s+[\w<>',\s]+)?\s*\{(.*?)\n\}`).FindAllStringSubmatch(src, -1) {
		name, body := m[1], m[2]
		if name == "DividerToken" || strings.HasSuffix(name, "Token") && name != "ComponentToken" {
			// both ComponentToken and component-specific token interfaces count
		}
		var lastDesc string
		for _, line := range strings.Split(body, "\n") {
			if dm := descRe.FindStringSubmatch(line); dm != nil {
				lastDesc = strings.TrimSpace(dm[1])
				continue
			}
			fm := interfaceFieldRe.FindStringSubmatch(line)
			if fm == nil {
				continue
			}
			form.Style.Tokens = append(form.Style.Tokens, TokenField{
				Name: fm[1], Type: strings.TrimSpace(fm[2]), Desc: lastDesc, Src: name,
			})
			lastDesc = ""
		}
	}
	// prepareComponentToken defaults.
	if ti := tokenDefaultRe.FindStringIndex(src); ti != nil {
		start := ti[1] - 1 // at '{'
		if end := matchBrace(src, start); end > 0 {
			for _, kv := range parseFlatObject(src[start:end]) {
				form.Style.TokenDefaults = append(form.Style.TokenDefaults, kv)
			}
		}
	}
	// mergeToken derivations.
	if mm := mergeTokenRe.FindStringSubmatch(src); mm != nil {
		for _, kv := range parseFlatObject("{" + mm[1] + "}") {
			form.Style.MergedTokens = append(form.Style.MergedTokens, kv)
		}
	}
}

// ingestStyleHooks captures the genStyleHooks composition order and unitless flags.
func ingestStyleHooks(src, file string, form *OfficialForm) {
	if m := styleHooksRe.FindStringSubmatch(src); m != nil {
		_ = m[1] // component name already derived from the directory
	}
	// style_fns: [genSharedDividerStyle(dividerToken), genSizeDividerStyle(...)]
	if ai := strings.Index(src, "return ["); ai >= 0 {
		end := strings.Index(src[ai:], "]")
		if end > 0 {
			for _, fn := range styleFnRe.FindAllString(src[ai:ai+end], -1) {
				form.Style.StyleFns = append(form.Style.StyleFns, fn)
			}
		}
	}
	// unitless flags.
	if ui := strings.Index(src, "unitless: {"); ui >= 0 {
		end := strings.Index(src[ui:], "}")
		if end > 0 {
			for _, k := range regexp.MustCompile(`(\w+):\s*true`).FindAllStringSubmatch(src[ui:ui+end], -1) {
				form.Style.Unitless = append(form.Style.Unitless, k[1])
			}
		}
	}
}

// ingestMotion records motion/effect references in a style file.
func ingestMotion(src, file string, form *OfficialForm) {
	mi := motionImportRe.FindStringIndex(src)
	_ = mi
	for _, name := range motionNames {
		for _, m := range regexp.MustCompile(`\b`+name+`\b`).FindAllStringIndex(src, -1) {
			line := 1 + strings.Count(src[:m[0]], "\n")
			form.Style.Motion = append(form.Style.Motion, MotionRef{Name: name, File: "style/" + file, Line: line})
		}
	}
}

// ingestSelectors extracts the componentCls-expanded selector tree from the
// gen*Style return objects: a balanced-brace object walk where object-valued
// keys are nested selectors and scalar keys are CSS properties (verbatim).
func ingestSelectors(src, file string, form *OfficialForm) {
	vars := map[string]string{
		"componentCls": form.Style.ComponentCls,
	}
	// Token destructures: every `xxx` ending in Cls (checkboxCls, tooltipCls,
	// ...) aliases the component class.
	for _, dm := range tokenDestructureRe.FindAllStringSubmatch(src, -1) {
		for _, name := range strings.Split(dm[1], ",") {
			name = strings.TrimSpace(name)
			if strings.HasSuffix(name, "Cls") {
				vars[name] = form.Style.ComponentCls
			}
		}
	}
	for _, vm := range varDefRe.FindAllStringSubmatch(src, -1) {
		vars[vm[1]] = vm[2]
	}
	// Walk every `return {` object and every object element of `return [...]`
	// arrays inside gen*Style functions.
	for _, ri := range regexp.MustCompile(`return\s*\{`).FindAllStringIndex(src, -1) {
		start := ri[1] - 1
		end := matchBrace(src, start)
		if end <= 0 {
			continue
		}
		line := 1 + strings.Count(src[:ri[0]], "\n")
		walkCSSObject(src[start:end], file, line, "", vars, form)
	}
	arrayRe := regexp.MustCompile(`return\s*\[`)
	for _, ri := range arrayRe.FindAllStringIndex(src, -1) {
		start := ri[1] - 1
		end := matchDelim(src, start, '[', ']')
		if end <= 0 {
			continue
		}
		content := src[start+1 : end]
		// Each top-level object element of the style array.
		depth := 0
		for i := 0; i < len(content); i++ {
			switch content[i] {
			case '\'', '"', '`':
				if nj := readQuoted(content, i); nj > i {
					i = nj - 1
				}
			case '{':
				if depth == 0 {
					if be := matchBrace(content, i); be > 0 {
						line := 1 + strings.Count(src[:ri[0]], "\n")
						walkCSSObject(content[i:be+1], file, line, "", vars, form)
						i = be
					}
				} else {
					depth++
				}
			case '}':
				depth--
			}
		}
	}
}

// walkCSSObject recursively classifies object-valued keys as nested selectors
// and scalar keys as verbatim CSS properties.
func walkCSSObject(obj, file string, line int, parent string, vars map[string]string, form *OfficialForm) {
	for _, it := range objectItems(obj) {
		val := strings.TrimSpace(it.value)
		if it.key == "" && strings.HasPrefix(val, "...") {
			// Spread include (resetComponent(token) etc.) on the current selector.
			rule := findOrAddSelector(form, parent, file, it.line)
			rule.Includes = append(rule.Includes, strings.TrimPrefix(val, "..."))
			continue
		}
		if strings.HasPrefix(val, "{") {
			if isAtRule(it.key) {
				// @media/@keyframes containers keep the same selector beneath.
				walkCSSObject(val, file, it.line, parent, vars, form)
				continue
			}
			// Comma-group keys (".a, .b") expand to one selector per part.
			for _, part := range splitTopCommas(it.key) {
				child := joinSelector(parent, part, vars)
				walkCSSObject(val, file, it.line, child, vars, form)
			}
			continue
		}
		// Scalar → CSS property of the current selector.
		rule := findOrAddSelector(form, parent, file, it.line)
		rule.CSS = append(rule.CSS, KV{Key: it.key, Value: cleanCSSValue(val)})
	}
}

// findOrAddSelector appends a SelRule when unseen (selectors repeat across
// gen fns; the CSS lists merge in encounter order).
func findOrAddSelector(form *OfficialForm, selector, file string, line int) *SelRule {
	for i := range form.Style.Selectors {
		if form.Style.Selectors[i].Selector == selector && form.Style.Selectors[i].File == file {
			return &form.Style.Selectors[i]
		}
	}
	form.Style.Selectors = append(form.Style.Selectors, SelRule{Selector: selector, File: file, Line: line})
	return &form.Style.Selectors[len(form.Style.Selectors)-1]
}

// cssObjectItem is one key of a CSS object literal with classification data.
type cssObjectItem struct {
	key   string // key text (quotes stripped; "" for spreads)
	value string // raw value text
	line  int
}

// stripKeyQuotes removes surrounding quotes/backticks from a key token.
func stripKeyQuotes(k string) string {
	if len(k) >= 2 {
		if (k[0] == '\'' && k[len(k)-1] == '\'') ||
			(k[0] == '"' && k[len(k)-1] == '"') ||
			(k[0] == '`' && k[len(k)-1] == '`') {
			return k[1 : len(k)-1]
		}
	}
	return k
}

// objectItems splits an object literal body into key/value items, honoring
// strings, template literals, comments and nesting.
func objectItems(obj string) []cssObjectItem {
	body := strings.TrimSpace(obj)
	body = strings.TrimPrefix(body, "{")
	body = strings.TrimSuffix(body, "}")
	var items []cssObjectItem
	i := 0
	line := 1
	for i < len(body) {
		// Skip whitespace/comments.
		for i < len(body) && (body[i] == ' ' || body[i] == '\n' || body[i] == '\t' || body[i] == '\r' || body[i] == ',') {
			if body[i] == '\n' {
				line++
			}
			i++
		}
		if i < len(body) && body[i] == '/' && i+1 < len(body) && body[i+1] == '/' {
			end := strings.IndexByte(body[i:], '\n')
			if end < 0 {
				break
			}
			line++
			i += end + 1
			continue
		}
		if i < len(body) && body[i] == '/' && i+1 < len(body) && body[i+1] == '*' {
			end := strings.Index(body[i:], "*/")
			if end < 0 {
				break
			}
			line += strings.Count(body[i:i+end], "\n")
			i += end + 2
			continue
		}
		if i >= len(body) {
			break
		}
		// Spread item: `...expr` with no key.
		if strings.HasPrefix(body[i:], "...") {
			valStart := i
			valEnd := readValue(body, i)
			if valEnd < 0 {
				break
			}
			rawVal := strings.TrimSpace(body[valStart:valEnd])
			i = valEnd
			items = append(items, cssObjectItem{key: "", value: rawVal, line: line})
			line += strings.Count(rawVal, "\n")
			continue
		}
		// Read the key.
		keyStart := i
		keyEnd := readKey(body, i)
		if keyEnd < 0 {
			break
		}
		rawKey := stripKeyQuotes(strings.TrimSpace(body[keyStart:keyEnd]))
		i = keyEnd
		for i < len(body) && (body[i] == ' ' || body[i] == ':' || body[i] == '\n' || body[i] == '\t') {
			if body[i] == '\n' {
				line++
			}
			i++
		}
		if i >= len(body) {
			break
		}
		valStart := i
		valEnd := readValue(body, i)
		if valEnd < 0 {
			break
		}
		rawVal := strings.TrimSpace(body[valStart:valEnd])
		i = valEnd
		items = append(items, cssObjectItem{key: rawKey, value: rawVal, line: line})
		line += strings.Count(rawVal, "\n")
	}
	return items
}

// readKey consumes a key token (quoted string, template literal, [computed]
// or bare word) starting at i; returns the index just past it.
func readKey(s string, i int) int {
	switch {
	case s[i] == '\'' || s[i] == '"' || s[i] == '`':
		return readQuoted(s, i)
	case s[i] == '[':
		depth := 0
		for j := i; j < len(s); j++ {
			switch s[j] {
			case '[':
				depth++
			case ']':
				depth--
				if depth == 0 {
					return j + 1
				}
			}
		}
		return -1
	}
	j := i
	for j < len(s) && (isIdentByte(s[j]) || s[j] == '-' || s[j] == '&') {
		j++
	}
	if j == i {
		return -1
	}
	return j
}

// readValue consumes a value token (object literal, quoted/template string,
// call chain, number or spread) starting at i; returns index just past it.
func readValue(s string, i int) int {
	switch {
	case s[i] == '{':
		if end := matchBrace(s, i); end > 0 {
			return end + 1
		}
		return -1
	case s[i] == '\'' || s[i] == '"' || s[i] == '`':
		return readQuoted(s, i)
	case s[i] == '(':
		if end := matchParen(s, i); end > 0 {
			return end + 1
		}
		return -1
	}
	// Bare value: read until a top-level comma or newline that ends the item.
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\'', '"', '`':
			nj := readQuoted(s, j)
			if nj < 0 {
				return -1
			}
			j = nj - 1
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',', '\n':
			if depth == 0 {
				return j
			}
		}
	}
	return len(s)
}

// readQuoted consumes a quoted/template string starting at i (handles \escapes
// and ${...} interpolations inside backticks).
func readQuoted(s string, i int) int {
	q := s[i]
	j := i + 1
	for j < len(s) {
		if s[j] == '\\' {
			j += 2
			continue
		}
		if q == '`' && s[j] == '$' && j+1 < len(s) && s[j+1] == '{' {
			// Skip the interpolation (may itself contain strings).
			if end := matchBrace(s, j+1); end > 0 {
				j = end + 1
				continue
			}
		}
		if s[j] == q {
			return j + 1
		}
		j++
	}
	return -1
}

func matchBrace(s string, i int) int { return matchDelim(s, i, '{', '}') }
func matchParen(s string, i int) int { return matchDelim(s, i, '(', ')') }

func matchDelim(s string, i int, open, close byte) int {
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\'', '"', '`':
			nj := readQuoted(s, j)
			if nj < 0 {
				return -1
			}
			j = nj - 1
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

func isIdentByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// joinSelector resolves one object key against the parent selector:
// '&-xxx' appends, '&.xxx'/'&:xxx' compounds, '[expr]' resolves a variable
// name or template, plain keys nest as descendants.
func joinSelector(parent, key string, vars map[string]string) string {
	key = resolveTemplate(key, vars)
	if strings.HasPrefix(key, "[") && strings.HasSuffix(key, "]") {
		inner := stripKeyQuotes(strings.TrimSpace(key[1 : len(key)-1]))
		sel := resolveTemplate(inner, vars)
		if v, ok := vars[sel]; ok {
			sel = resolveTemplate(v, vars)
		}
		// Resolved computed keys may themselves be &-relative (`&-horizontal${componentCls}-x`).
		if strings.HasPrefix(sel, "&") {
			return joinSelector(parent, sel, vars)
		}
		if parent == "" {
			return sel
		}
		return parent + " " + sel
	}
	if strings.HasPrefix(key, "&") {
		rest := resolveTemplate(key[1:], vars)
		if strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, ".") ||
			strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "[") {
			return parent + rest
		}
		return parent + rest
	}
	if parent == "" {
		return key
	}
	return parent + " " + key
}

// resolveTemplate substitutes ${var} occurrences using the var map; the
// componentCls variable resolves to the canonical class.
func resolveTemplate(tpl string, vars map[string]string) string {
	return regexp.MustCompile(`\$\{(\w+)\}`).ReplaceAllStringFunc(tpl, func(m string) string {
		name := m[2 : len(m)-1]
		if v, ok := vars[name]; ok {
			return v
		}
		return m
	})
}

// parseFlatObject extracts key→value pairs from a flat (non-nested) object
// literal such as prepareComponentToken(...) => ({...}) or mergeToken(..., {...}).
func parseFlatObject(obj string) []KV {
	var out []KV
	for _, it := range objectItems(obj) {
		v := strings.TrimSpace(it.value)
		if strings.HasPrefix(v, "{") || strings.HasPrefix(v, "...") {
			continue
		}
		out = append(out, KV{Key: it.key, Value: cleanCSSValue(v)})
	}
	return out
}

// isAtRule reports whether a key opens an at-rule container.
func isAtRule(key string) bool {
	return strings.HasPrefix(key, "@media") || strings.HasPrefix(key, "@keyframes") ||
		strings.HasPrefix(key, "@supports")
}

// splitTopCommas splits a selector key on top-level commas (those outside
// brackets, parens and strings).
func splitTopCommas(key string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(key); i++ {
		switch c := key[i]; c {
		case '\'', '"', '`':
			if nj := readQuoted(key, i); nj > i {
				i = nj - 1
			}
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(key[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(key[start:]))
	return parts
}

// cleanCSSValue strips trailing commas and normalizes template literals.
func cleanCSSValue(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimSuffix(v, ",")
	v = strings.TrimSpace(v)
	return v
}

// kebab converts a PascalCase component name to kebab-case.
func kebab(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- tests

var (
	describeRe = regexp.MustCompile(`\bdescribe\(\s*['"` + "`" + `]([^'"` + "`" + `]+)`)
	itCaseRe   = regexp.MustCompile(`\bit(\.each)?\(`)
	testCaseRe = regexp.MustCompile(`\btest(\.each)?\(`)
	helperRe   = regexp.MustCompile(`\b(accessibilityDemoTest|demoTest|extendTest|semanticDemoTest|imageDemoTest|mountTest)\(\s*['"` + "`" + `]?([\w-]*)`)
	expectRe   = regexp.MustCompile(`\bexpect\(`)
)

// ingestTests parses __tests__/*.test.* files: describe/it titles, per-case
// expect counts (a11y file flagged separately).
func ingestTests(dir string, form *OfficialForm) {
	tDir := filepath.Join(dir, "__tests__")
	entries, err := os.ReadDir(tDir)
	if err != nil {
		form.Warnings = append(form.Warnings, "tests: __tests__/ unreadable")
		return
	}
	var names []string
	for _, e := range entries {
		if strings.Contains(e.Name(), ".test.") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(tDir, name))
		if err != nil {
			continue
		}
		src := stripComments(string(raw))
		tf := TestFile{Name: "__tests__/" + name, A11y: strings.HasPrefix(name, "a11y")}
		for _, dm := range describeRe.FindAllStringSubmatch(src, -1) {
			tf.Describes = append(tf.Describes, dm[1])
		}
		for _, hm := range helperRe.FindAllStringSubmatch(src, -1) {
			tf.Helpers = append(tf.Helpers, hm[1])
		}
		// Case boundaries: each it(/test( starts a case; expects counted
		// until the next case start (or EOF). Titles resolved with the
		// deterministic scanner (handles bare it.each(table) forms).
		bounds := scanTestCases(src)
		for bi, b := range bounds {
			end := len(src)
			if bi+1 < len(bounds) {
				end = bounds[bi+1].pos
			}
			n := len(expectRe.FindAllStringIndex(src[b.pos:end], -1))
			tf.Cases = append(tf.Cases, TestCase{Title: b.title, Each: b.each, Expects: n})
			tf.Expects += n
		}
		form.Tests = append(form.Tests, tf)
	}
}

func describeTitles(ms [][]string) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m[1])
	}
	return out
}

// testBound is one it(/test( case boundary.
type testBound struct {
	title string
	each  bool
	pos   int
}

// scanTestCases walks it(/test(/each forms deterministically: the title is
// the first quoted string after the call's argument list (and, for .each,
// after the returned table function's open paren).
func scanTestCases(src string) []testBound {
	var out []testBound
	for _, re := range []*regexp.Regexp{itCaseRe, testCaseRe} {
		for _, m := range re.FindAllStringIndex(src, -1) {
			each := strings.Contains(src[m[0]:m[1]], ".each")
			title, ok := scanCaseTitle(src, m[1], each)
			if !ok {
				continue
			}
			out = append(out, testBound{title: title, each: each, pos: m[0]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	return out
}

// scanCaseTitle reads the quoted title for an it(/test( call whose open paren
// sits at i-1.
func scanCaseTitle(src string, afterParen int, each bool) (string, bool) {
	i := afterParen
	if each {
		// Walk the table argument to its closing paren.
		depth := 1
		for i < len(src) && depth > 0 {
			switch c := src[i]; {
			case c == '\'' || c == '"' || c == '`':
				nj := readQuoted(src, i)
				if nj < 0 {
					return "", false
				}
				i = nj
				continue
			case c == '(' || c == '[':
				depth++
			case c == ')' || c == ']':
				depth--
			}
			i++
		}
		// Table function call: )('title'...
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\t') {
			i++
		}
		if i >= len(src) || src[i] != '(' {
			return "", false
		}
		i++
	}
	for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\t') {
		i++
	}
	if i >= len(src) || (src[i] != '\'' && src[i] != '"' && src[i] != '`') {
		return "", false // function-form case (rare); skipped
	}
	nj := readQuoted(src, i)
	if nj < 0 {
		return "", false
	}
	return stripKeyQuotes(src[i:nj]), true
}

// stripComments removes /* */ and // comments so regexes don't match text in
// comments (string literals are preserved; the parsers above tolerate them).
func stripComments(src string) string {
	var b strings.Builder
	i := 0
	for i < len(src) {
		switch {
		case i+1 < len(src) && src[i] == '/' && src[i+1] == '*':
			end := strings.Index(src[i:], "*/")
			if end < 0 {
				i = len(src)
				continue
			}
			b.WriteString(strings.Repeat("\n", strings.Count(src[i:i+end+2], "\n")))
			i += end + 2
		case i+1 < len(src) && src[i] == '/' && src[i+1] == '/':
			end := strings.IndexByte(src[i:], '\n')
			if end < 0 {
				i = len(src)
				continue
			}
			i += end
		case src[i] == '\'' || src[i] == '"' || src[i] == '`':
			nj := readQuoted(src, i)
			if nj < 0 {
				b.WriteByte(src[i])
				i++
				continue
			}
			b.WriteString(src[i:nj])
			i = nj
		default:
			b.WriteByte(src[i])
			i++
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- locale

var localeUseRe = regexp.MustCompile(`useLocale|useComponentToken|getComponentLocale|LocaleReceiver`)

// ingestLocale records whether the component consumes locale strings.
func ingestLocale(dir string, form *OfficialForm) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".tsx") && !strings.HasSuffix(name, ".ts") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if localeUseRe.Match(raw) {
			form.Locale.Uses = true
			form.Locale.Files = append(form.Locale.Files, name)
		}
	}
}
