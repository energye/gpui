//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// 手动绘制纪律（源码级绝对门禁，2026-11-24 根修轮）：
//
//	① 禁止生产代码里直接调 *.Paint(pc)——游离节点一律走 pc.PaintChildAt
//	   （修前 38 处 SetOffset+Paint 把字全堆在盒原点）；
//	② 任何 prim.LabelProps 字面量必须带 Face——无 face 的标签不出墨
//	   （修前 button/tag/list/select… 的文字全不可见）。
//
// 两条都是"门禁绿画面错"的根因，靠像素自比基线测不出，故在源码层钉死。

func kitSourceFiles(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		out = append(out, n)
	}
	return out
}

func parseKitSources(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range kitSourceFiles(t) {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		files[name] = f
	}
	return fset, files
}

func TestKitPaintDiscipline_NoDirectPaint(t *testing.T) {
	fset, files := parseKitSources(t)
	var bad []string
	for name, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Paint" {
				return true
			}
			bad = append(bad, fmt.Sprintf("%s:%d", name, fset.Position(call.Pos()).Line))
			return true
		})
	}
	if len(bad) > 0 {
		t.Fatalf("direct Paint calls found in ui/kit (use pc.PaintChildAt for detached nodes, tree children only via containers): %v", bad)
	}
}

func TestKitPaintDiscipline_LabelsCarryFace(t *testing.T) {
	fset, files := parseKitSources(t)
	var bad []string
	for name, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			sel, ok := lit.Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "LabelProps" {
				return true
			}
			if ident, ok := sel.X.(*ast.Ident); !ok || ident.Name != "prim" {
				return true
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Face" {
					return true
				}
			}
			bad = append(bad, fmt.Sprintf("%s:%d", name, fset.Position(lit.Pos()).Line))
			return true
		})
	}
	if len(bad) > 0 {
		t.Fatalf("prim.LabelProps literals without Face (face-less labels paint no ink): %v", bad)
	}
}