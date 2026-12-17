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

// domtruth — 官方 __snapshots__ 解析 → 结构断言骨架自动生成（COMPONENT_DEV_MODE §6.8 第 2 工具）。
//
// 官方 Jest 快照（<antd>/components/<comp>/__tests__/__snapshots__/*.snap）是官方
// 渲染 DOM 的机器可读序列。本命令把快照里的元素序列归一成结构节点（tag/class 集/
// 直接文本），输出结构断言骨架 JSON：每节点一条 {tag, classes, text}，供组件 spec
// 的 structure/case 对账与人工回填。骨架只锁「必须断言此结构」，具体断言值由开发轮
// 从锚定版本源码提取（⟦源码落定⟧ 口径，同 ingest/specgen）。
//
//	go run ./scripts/spectools domtruth --component alert
//	go run ./scripts/spectools domtruth --component alert --out /tmp/domtruth_alert.json

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DomTruthNode is one normalized element from an official Jest snapshot.
type DomTruthNode struct {
	Tag     string   `json:"tag"`
	Classes []string `json:"classes,omitempty"`
	Text    string   `json:"text,omitempty"`
	Depth   int      `json:"depth"`
}

// DomTruthSnapshot is one snapshot block's structure skeleton.
type DomTruthSnapshot struct {
	File  string         `json:"file"`
	Name  string         `json:"name"`
	Nodes []DomTruthNode `json:"nodes"`
}

// DomTruthReport aggregates one component's snapshot skeletons.
type DomTruthReport struct {
	Component string             `json:"component"`
	Version   string             `json:"version,omitempty"`
	SourceDir string             `json:"source_dir"`
	Snapshots []DomTruthSnapshot `json:"snapshots"`
	Counts    struct {
		Files  int `json:"files"`
		Blocks int `json:"blocks"`
		Nodes  int `json:"nodes"`
	} `json:"counts"`
}

// domTruthParseSnapshot extracts the element skeleton from one Jest snapshot
// block body (the serialized React tree between the backtick fences).
//
// The serializer prints one attribute per line as `key="value"` (or a bare
// boolean key), text nodes as bare lines, and tag names as `<tag` / `</tag>` /
// `<tag />`. The parser is line-based on purpose: it stays tolerant of the
// exact pretty-printer width and of extra props, and it never evaluates code.
func domTruthParseSnapshot(body string) []DomTruthNode {
	var nodes []DomTruthNode
	depth := 0
	lines := strings.Split(body, "\n")
	for i := 0; i < len(lines); i++ {
		ln := strings.TrimSpace(lines[i])
		if ln == "" || ln == "Array [" || ln == "]" || ln == "Fragment" || ln == ">" {
			continue
		}
		if strings.HasPrefix(ln, "</") {
			if depth > 0 {
				depth--
			}
			continue
		}
		if strings.HasPrefix(ln, "<") {
			rest := strings.TrimPrefix(ln, "<")
			selfClose := strings.HasSuffix(rest, "/>")
			rest = strings.TrimSuffix(strings.TrimSuffix(rest, "/>"), ">")
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			tag := fields[0]
			if tag == "" || strings.HasPrefix(tag, "{") {
				continue
			}
			node := DomTruthNode{Tag: tag, Depth: depth}
			// Walk following attribute lines until the tag's closing '>'.
			j := i + 1
			for j < len(lines) {
				al := strings.TrimSpace(lines[j])
				if al == "" {
					j++
					continue
				}
				if al == ">" || al == "/>" || strings.HasSuffix(al, "/>") || strings.HasSuffix(al, ">") {
					break
				}
				if k, v, ok := domTruthAttr(al); ok {
					if k == "class" || k == "className" {
						node.Classes = strings.Fields(v)
					}
					j++
					continue
				}
				// Not an attribute line: tag header ended without an explicit '>'.
				break
			}
			// Direct text child: the next non-attribute line after the header.
			for j < len(lines) {
				al := strings.TrimSpace(lines[j])
				if al == "" {
					j++
					continue
				}
				if strings.HasPrefix(al, "<") || al == ">" || strings.HasSuffix(al, ">") {
					break
				}
				if _, _, ok := domTruthAttr(al); ok {
					j++
					continue
				}
				node.Text = al
				break
			}
			nodes = append(nodes, node)
			i = j - 1
			if !selfClose {
				depth++
			}
			continue
		}
	}
	return nodes
}

// domTruthAttr parses one snapshot attribute line `key="value"` or bare `key`.
func domTruthAttr(line string) (key, value string, ok bool) {
	if eq := strings.IndexByte(line, '='); eq > 0 {
		k := strings.TrimSpace(line[:eq])
		v := strings.TrimSpace(line[eq+1:])
		v = strings.Trim(v, `"`)
		if k == "" || strings.ContainsAny(k, "<>{}") {
			return "", "", false
		}
		return k, v, true
	}
	// bare boolean attribute
	if strings.ContainsAny(line, `<>{}="`) {
		return "", "", false
	}
	return line, "", true
}

// domTruthSplitBlocks splits a .snap file into (name, body) blocks keyed by
// `exports[`...`] = \`...\`;`.
func domTruthSplitBlocks(raw string) []struct{ Name, Body string } {
	var out []struct{ Name, Body string }
	lines := strings.Split(raw, "\n")
	for i := 0; i < len(lines); i++ {
		ln := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(ln, "exports[`") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(ln, "exports[`"), "`] = `")
		// Collect until the closing backtick line.
		var body []string
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "`;" {
				i = j
				break
			}
			body = append(body, lines[j])
		}
		out = append(out, struct{ Name, Body string }{name, strings.Join(body, "\n")})
	}
	return out
}

// runDomTruth builds the skeleton for one component's official snapshots.
func runDomTruth(component string) (*DomTruthReport, error) {
	home := antdHome()
	srcDir := filepath.Join(home, "components", component, "__tests__", "__snapshots__")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return nil, fmt.Errorf("read snapshots %s: %w", srcDir, err)
	}
	rep := &DomTruthReport{Component: component, SourceDir: srcDir}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".snap") {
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
		for _, blk := range domTruthSplitBlocks(string(raw)) {
			nodes := domTruthParseSnapshot(blk.Body)
			if len(nodes) == 0 {
				continue
			}
			rep.Snapshots = append(rep.Snapshots, DomTruthSnapshot{File: fn, Name: blk.Name, Nodes: nodes})
			rep.Counts.Blocks++
			rep.Counts.Nodes += len(nodes)
		}
	}
	return rep, nil
}

func cmdDomTruth(args []string) int {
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
		fmt.Fprintln(os.Stderr, "domtruth: want --component <name>")
		return 2
	}
	rep, err := runDomTruth(comp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "domtruth: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "domtruth: marshal: %v\n", err)
		return 1
	}
	if out != "" {
		if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "domtruth: write %s: %v\n", out, err)
			return 1
		}
		fmt.Printf("domtruth: %s files=%d blocks=%d nodes=%d -> %s\n", comp, rep.Counts.Files, rep.Counts.Blocks, rep.Counts.Nodes, out)
		return 0
	}
	fmt.Println(string(data))
	return 0
}
