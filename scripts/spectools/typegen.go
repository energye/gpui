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

// typegen — antd .d.ts → Props 字段核对清单（COMPONENT_DEV_MODE §6.8 第 4 工具）。
//
// antd 发布包的 *.d.ts 是官方 Props 类型的机器可读真值。本命令解析组件 Props
// interface 的字段名/可选性/类型文本，输出核对清单 JSON；再与 spec.api 行名对账
// （missing_in_spec / extra_in_spec），用于「API 面 1:1 由类型系统保证」的核对。
//
// .d.ts 来源按序探测：<ANTD_HOME>/components 无 .d.ts（源码仓不发布），落
// scripts/browserbase/node_modules/antd（发布包，版本与基准一致）。
//
//	go run ./scripts/spectools typegen --component alert
//	go run ./scripts/spectools typegen --component alert --check  # 与 spec.api 对账

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TypegenField is one Props interface field from the official .d.ts.
type TypegenField struct {
	Name     string `json:"name"`
	Optional bool   `json:"optional"`
	Type     string `json:"type"`
}

// TypegenReport is the per-component Props field inventory.
type TypegenReport struct {
	Component string         `json:"component"`
	Source    string         `json:"source"`
	Interface string         `json:"interface"`
	Fields    []TypegenField `json:"fields"`
	// Check mode only: name reconciliation against spec.api[].
	MissingInSpec []string `json:"missing_in_spec,omitempty"`
	ExtraInSpec   []string `json:"extra_in_spec,omitempty"`
	Checked       bool     `json:"checked,omitempty"`
}

// typegenSourceRoot resolves the antd published .d.ts root.
func typegenSourceRoot() string {
	if v := os.Getenv("ANTD_DTS_HOME"); v != "" {
		return v
	}
	return filepath.Join("scripts", "browserbase", "node_modules", "antd", "lib")
}

var typegenInterfaceRe = regexp.MustCompile(`^export interface (\w*Props\w*)\b[^{]*\{`)

// typegenParsePropsInterface extracts fields from a .d.ts Props interface.
// It handles multi-line JSDoc/block comments, single-line `;` fields, multi-line
// union/object type continuations and nested `{ ... }` type literals.
func typegenParsePropsInterface(src string) (iface string, fields []TypegenField) {
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		m := typegenInterfaceRe.FindStringSubmatch(strings.TrimSpace(lines[i]))
		if m == nil {
			continue
		}
		// Prefer the main `<Comp>Props`; keep the first `<X>Props` that matches.
		iface = m[1]
		if iface == "Props" || strings.HasSuffix(iface, "Props") {
			// Parse until the matching closing brace at depth 0.
			depth := 1
			var fieldLines []string
			for j := i; j < len(lines); j++ {
				ln := lines[j]
				if j == i {
					// Content after the opening brace on the same line.
					if idx := strings.Index(ln, "{"); idx >= 0 {
						rest := ln[idx+1:]
						depth += strings.Count(rest, "{") - strings.Count(rest, "}")
						if strings.TrimSpace(rest) != "" {
							fieldLines = append(fieldLines, rest)
						}
					}
					continue
				}
				for _, r := range ln {
					switch r {
					case '{':
						depth++
					case '}':
						depth--
					}
				}
				if depth <= 0 {
					break
				}
				fieldLines = append(fieldLines, ln)
			}
			fields = typegenExtractFields(strings.Join(fieldLines, "\n"))
			if len(fields) > 0 {
				return iface, fields
			}
		}
	}
	return iface, fields
}

var typegenFieldRe = regexp.MustCompile(`^(\w+)(\?)?:\s*(.*)$`)

// typegenExtractFields reads top-level `name?: type;` members from an interface
// body, skipping comments and nested object members.
func typegenExtractFields(body string) []TypegenField {
	// Strip block comments and line comments.
	reBlock := regexp.MustCompile(`(?s)/\*.*?\*/`)
	body = reBlock.ReplaceAllString(body, "")
	var out []TypegenField
	lines := strings.Split(body, "\n")
	depth := 0
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		if trim == "" {
			continue
		}
		if strings.HasPrefix(trim, "//") {
			continue
		}
		// Track nested braces so object-literal members are not mistaken for
		// top-level props.
		atTop := depth == 0
		// Strip trailing comment.
		if idx := strings.Index(trim, "//"); idx >= 0 {
			trim = strings.TrimSpace(trim[:idx])
		}
		if trim == "" {
			continue
		}
		if atTop {
			if m := typegenFieldRe.FindStringSubmatch(trim); m != nil {
				typ := strings.TrimSuffix(strings.TrimSpace(m[3]), ";")
				out = append(out, TypegenField{Name: m[1], Optional: m[2] == "?", Type: typ})
			}
		}
		depth += strings.Count(trim, "{") - strings.Count(trim, "}")
		if depth < 0 {
			depth = 0
		}
	}
	return out
}

// typegenFindPropsDTS locates the .d.ts carrying the component Props interface.
func typegenFindPropsDTS(component string) (string, error) {
	root := typegenSourceRoot()
	// Try the component dir first, then fall back to a scan (some packages nest
	// props in a subdir like date-picker/generatePicker).
	candidates := []string{
		filepath.Join(root, component),
	}
	dirs, err := os.ReadDir(root)
	if err == nil {
		for _, d := range dirs {
			if d.IsDir() {
				candidates = append(candidates, filepath.Join(root, d.Name()))
			}
		}
	}
	for _, dir := range candidates {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var files []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".d.ts") {
				files = append(files, filepath.Join(dir, e.Name()))
			}
		}
		sort.Strings(files)
		for _, f := range files {
			raw, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			if iface, fields := typegenParsePropsInterface(string(raw)); iface != "" && len(fields) > 0 {
				return f, nil
			}
		}
	}
	return "", fmt.Errorf("no Props interface .d.ts found under %s for %q", root, component)
}

// runTypegen builds the Props field inventory for one component.
func runTypegen(component string) (*TypegenReport, error) {
	path, err := typegenFindPropsDTS(component)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	iface, fields := typegenParsePropsInterface(string(raw))
	return &TypegenReport{Component: component, Source: path, Interface: iface, Fields: fields}, nil
}

func cmdTypegen(args []string) int {
	var comp, out string
	check := false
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
		case "--check":
			check = true
			i++
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if comp == "" {
		fmt.Fprintln(os.Stderr, "typegen: want --component <name>")
		return 2
	}
	rep, err := runTypegen(comp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "typegen: %v\n", err)
		return 1
	}
	if check {
		specPath := filepath.Join("examples", "kit", comp, "spec.json")
		s, _, err := loadSpec(specPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "typegen: load spec %s: %v\n", specPath, err)
			return 1
		}
		have := map[string]bool{}
		for _, row := range s.API {
			have[row.Name] = true
		}
		dts := map[string]bool{}
		for _, f := range rep.Fields {
			dts[f.Name] = true
			if !have[f.Name] {
				rep.MissingInSpec = append(rep.MissingInSpec, f.Name)
			}
		}
		for _, row := range s.API {
			if !dts[row.Name] {
				rep.ExtraInSpec = append(rep.ExtraInSpec, row.Name)
			}
		}
		sort.Strings(rep.MissingInSpec)
		sort.Strings(rep.ExtraInSpec)
		rep.Checked = true
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "typegen: marshal: %v\n", err)
		return 1
	}
	if out != "" {
		if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "typegen: write %s: %v\n", out, err)
			return 1
		}
		fmt.Printf("typegen: %s fields=%d -> %s\n", comp, len(rep.Fields), out)
		return 0
	}
	fmt.Println(string(data))
	return 0
}
