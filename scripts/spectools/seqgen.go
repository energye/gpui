//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

// seqgen — 官方测试 fireEvent 序列 → when[] 步骤半自动转译（COMPONENT_DEV_MODE
// §6.8 第 5 工具）。
//
// 官方 __tests__/*.test.* 里的 `fireEvent.<action>(target)` / `userEvent.*` 调用
// 是官方交互真值序列。本命令把每个 `it(...)` 用例里的交互调用按序抽成 specprobe
// Step 形状（pointer/key/waitFor），输出 when[] 骨架 JSON；选择器→锚点映射由组件
// 轮人工回填（⟦源码落定⟧ 口径，同 ingest/gcase）。骨架只锁「官方测了这几步交互」，
// 不臆造断言。
//
//	go run ./scripts/spectools seqgen --component alert
//	go run ./scripts/spectools seqgen --component alert --out /tmp/seqgen_alert.json

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// SeqgenCase is one official test's interaction sequence skeleton.
type SeqgenCase struct {
	File  string         `json:"file"`
	Title string         `json:"title"`
	When  []SeqgenStep   `json:"when"`
	Extra map[string]any `json:"extra,omitempty"`
}

// SeqgenStep mirrors the specprobe.Step JSON shape (pointer/key/waitFor).
type SeqgenStep struct {
	Pointer string `json:"pointer,omitempty"`
	Target  string `json:"target,omitempty"`
	Key     string `json:"key,omitempty"`
	WaitFor string `json:"waitFor,omitempty"`
}

// SeqgenReport aggregates one component's interaction skeletons.
type SeqgenReport struct {
	Component string       `json:"component"`
	SourceDir string       `json:"source_dir"`
	Cases     []SeqgenCase `json:"cases"`
	Counts    struct {
		Files int `json:"files"`
		Cases int `json:"cases"`
		Steps int `json:"steps"`
	} `json:"counts"`
}

var (
	seqgenItRe       = regexp.MustCompile(`\b(?:it|test)(?:\.each\([^)]*\))?\(\s*['"\x60]([^'"\x60]+)['"\x60]`)
	seqgenFireEvent  = regexp.MustCompile(`fireEvent\.(\w+)\(`)
	seqgenUserEvent  = regexp.MustCompile(`userEvent\.(\w+)\(`)
	seqgenSelectorRe = regexp.MustCompile(`querySelector(?:All)?\(\s*['"\x60]([^'"\x60]+)['"\x60]\s*\)`)
	seqgenGetByRe    = regexp.MustCompile(`(?:getBy|findBy|queryBy)(\w+)\(\s*['"\x60]([^'"\x60]+)['"\x60]`)
)

// seqgenPointerAction maps a fireEvent/userEvent action to a specprobe pointer verb.
func seqgenPointerAction(action string) string {
	switch strings.ToLower(action) {
	case "click":
		return "click"
	case "mouseenter", "mouseover":
		return "hover"
	case "mousedown", "pointerdown":
		return "down"
	case "mouseup", "pointerup":
		return "up"
	case "keydown", "keyup", "keypress":
		return "key"
	default:
		return ""
	}
}

// seqgenExtractCaseSteps scans one test body for interaction calls in order.
func seqgenExtractCaseSteps(body string) []SeqgenStep {
	type hit struct {
		pos  int
		step SeqgenStep
	}
	var hits []hit
	for _, m := range seqgenFireEvent.FindAllStringSubmatchIndex(body, -1) {
		action := body[m[2]:m[3]]
		verb := seqgenPointerAction(action)
		if verb == "" {
			continue
		}
		step := SeqgenStep{}
		if verb == "key" {
			step.Key = "Enter"
		} else {
			step.Pointer = verb
		}
		// Best-effort target: the selector inside the same call expression.
		callEnd := seqgenCallEnd(body, m[1]-1)
		call := body[m[0]:callEnd]
		if sm := seqgenSelectorRe.FindStringSubmatch(call); sm != nil {
			step.Target = sm[1]
		} else if gm := seqgenGetByRe.FindStringSubmatch(call); gm != nil {
			step.Target = strings.ToLower(gm[1]) + ":" + gm[2]
		}
		hits = append(hits, hit{m[0], step})
	}
	for _, m := range seqgenUserEvent.FindAllStringSubmatchIndex(body, -1) {
		action := body[m[2]:m[3]]
		verb := seqgenPointerAction(action)
		if verb == "" || verb == "key" {
			continue
		}
		step := SeqgenStep{Pointer: verb}
		callEnd := seqgenCallEnd(body, m[1]-1)
		call := body[m[0]:callEnd]
		if sm := seqgenSelectorRe.FindStringSubmatch(call); sm != nil {
			step.Target = sm[1]
		}
		hits = append(hits, hit{m[0], step})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].pos < hits[j].pos })
	steps := make([]SeqgenStep, 0, len(hits))
	for _, h := range hits {
		steps = append(steps, h.step)
	}
	return steps
}

// seqgenCallEnd returns the index of the ')' that closes the call whose '(' is
// at openIdx (balanced parentheses; tolerates nested calls).
func seqgenCallEnd(src string, openIdx int) int {
	if openIdx < 0 || openIdx >= len(src) || src[openIdx] != '(' {
		return len(src)
	}
	depth := 0
	for i := openIdx; i < len(src); i++ {
		switch src[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(src)
}

// seqgenHelperDefs collects file-local helper functions that wrap fireEvent
// (e.g. `function toggleOpen(c) { fireEvent.mouseDown(...) }`) so a case that
// calls the helper still yields its interaction steps.
func seqgenHelperDefs(src string) map[string][]SeqgenStep {
	re := regexp.MustCompile(`(?m)^\s*(?:function\s+(\w+)\s*\([^)]*\)\s*(?::[^={]+)?|(?:const|let|var)\s+(\w+)\s*=\s*\([^)]*\)\s*(?::[^={]+)?=>)\s*\{`)
	defs := map[string][]SeqgenStep{}
	for _, m := range re.FindAllStringSubmatchIndex(src, -1) {
		name := ""
		if m[2] >= 0 {
			name = src[m[2]:m[3]]
		} else if m[4] >= 0 {
			name = src[m[4]:m[5]]
		}
		if name == "" {
			continue
		}
		// Body starts at the '{' right after the signature match end.
		brace := strings.IndexByte(src[m[1]-1:], '{')
		if brace < 0 {
			continue
		}
		start := m[1] - 1 + brace
		depth := 0
		end := start
		for i := start; i < len(src); i++ {
			switch src[i] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					end = i + 1
				}
			}
			if depth == 0 && end > start {
				break
			}
		}
		if end <= start {
			continue
		}
		if steps := seqgenExtractCaseSteps(src[start:end]); len(steps) > 0 {
			defs[name] = steps
		}
	}
	return defs
}

// seqgenParseTestFile extracts (title, body) pairs from one official test file.
func seqgenParseTestFile(src string) []SeqgenCase {
	var out []SeqgenCase
	helpers := seqgenHelperDefs(src)
	all := seqgenItRe.FindAllStringSubmatchIndex(src, -1)
	for idx, m := range all {
		title := src[m[2]:m[3]]
		start := m[1]
		end := len(src)
		if idx+1 < len(all) {
			end = all[idx+1][0]
		}
		body := src[start:end]
		steps := seqgenExtractCaseSteps(body)
		if len(steps) == 0 {
			// Follow helper calls in source order.
			for name, hsteps := range helpers {
				callRe := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\s*\(`)
				if loc := callRe.FindStringIndex(body); loc != nil {
					steps = append(steps, hsteps...)
				}
			}
		}
		if len(steps) == 0 {
			continue
		}
		out = append(out, SeqgenCase{Title: title, When: steps})
	}
	return out
}

// runSeqgen builds interaction skeletons for one component's official tests.
func runSeqgen(component string) (*SeqgenReport, error) {
	home := antdHome()
	srcDir := filepath.Join(home, "components", component, "__tests__")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return nil, fmt.Errorf("read tests %s: %w", srcDir, err)
	}
	rep := &SeqgenReport{Component: component, SourceDir: srcDir}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.Contains(e.Name(), ".test.") && (strings.HasSuffix(e.Name(), ".tsx") || strings.HasSuffix(e.Name(), ".ts")) {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, fn := range files {
		raw, err := os.ReadFile(filepath.Join(srcDir, fn))
		if err != nil {
			return nil, err
		}
		rep.Counts.Files++
		for _, c := range seqgenParseTestFile(string(raw)) {
			c.File = "__tests__/" + fn
			rep.Cases = append(rep.Cases, c)
			rep.Counts.Cases++
			rep.Counts.Steps += len(c.When)
		}
	}
	return rep, nil
}

func cmdSeqgen(args []string) int {
	var comp, out string
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--component":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--component needs a name")
				return 2
			}
			comp = args[i+1]
			i += 2
		case "--out":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--out needs a path")
				return 2
			}
			out = args[i+1]
			i += 2
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if comp == "" {
		fmt.Fprintln(os.Stderr, "seqgen: want --component <name>")
		return 2
	}
	rep, err := runSeqgen(comp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "seqgen: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "seqgen: marshal: %v\n", err)
		return 1
	}
	if out != "" {
		if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "seqgen: write %s: %v\n", out, err)
			return 1
		}
		fmt.Printf("seqgen: %s files=%d cases=%d steps=%d -> %s\n", comp, rep.Counts.Files, rep.Counts.Cases, rep.Counts.Steps, out)
		return 0
	}
	fmt.Println(string(data))
	return 0
}
