//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/energye/gpui/ui/kit"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// parseAssertion grammar.
func TestParseAssertion(t *testing.T) {
	cases := []struct {
		expr string
		path string
		op   string
		want any
	}{
		{"fact:root.margin_block == 24", "fact:root.margin_block", "==", 24.0},
		{"a11y:role == separator", "a11y:role", "==", "separator"},
		{"state:hover != true", "state:hover", "!=", true},
		{"token:lineWidth >= 1", "token:lineWidth", ">=", 1.0},
		{"fact:root.margin_block <= 24.5", "fact:root.margin_block", "<=", 24.5},
		{"geometry:rail.width > 0", "geometry:rail.width", ">", 0.0},
		{"text:.fontSize < 20", "text:.fontSize", "<", 20.0},
		{"fact:pattern == solid|dashed|dotted", "fact:pattern", "==", "solid|dashed|dotted"},
		{`a11y:label == "my icon"`, "a11y:label", "==", "my icon"},
		{"fact:root.margin_block", "fact:root.margin_block", "", nil}, // bare read
	}
	for _, c := range cases {
		path, op, want, err := parseAssertion(c.expr)
		if err != "" {
			t.Fatalf("%q: parse error %q", c.expr, err)
		}
		if path != c.path || op != c.op {
			t.Fatalf("%q: got (%q,%q) want (%q,%q)", c.expr, path, op, c.path, c.op)
		}
		if fmt.Sprint(want) != fmt.Sprint(c.want) {
			t.Fatalf("%q: expect %v want %v", c.expr, want, c.want)
		}
	}
}

func TestParseAssertionErrors(t *testing.T) {
	if _, _, _, err := parseAssertion("fact:x == "); err == "" {
		t.Fatal("empty expect must be a parse error")
	}
	if _, _, _, err := parseAssertion(`fact:x == "unterminated`); err == "" {
		t.Fatal("unterminated quote must be a parse error")
	}
}

// CompareOp semantics.
func TestCompareOp(t *testing.T) {
	if !CompareOp(24.0, "==", 24) {
		t.Fatal("int/float equality must hold")
	}
	if !CompareOp(true, "==", true) {
		t.Fatal("bool equality")
	}
	if CompareOp("a", "==", "b") {
		t.Fatal("string inequality")
	}
	if !CompareOp("dotted", "==", "solid|dashed|dotted") {
		t.Fatal("alternative set membership")
	}
	if !CompareOp(5, ">=", 5) {
		t.Fatal(">= inclusive")
	}
	if CompareOp("x", ">=", "1") {
		t.Fatal("non-numeric ordering is undefined")
	}
}

// dividerBuilder is the component-side adapter: merged props map →
// DividerProps → laid-out tree + Subject (the §4 template).
func dividerBuilder(props map[string]any, tokens theme.Tokens) (*Subject, error) {
	props = normalizeDividerSetProps(props)
	var p kit.DividerProps
	if err := DecodeProps(props, &p); err != nil {
		return nil, err
	}
	ctx := kit.ScopeCtxWithTheme(kit.DefaultScopeCtx(), tokens)
	ro := kit.BuildDividerNode(ctx, p)
	ro.Layout(headConstraint())
	res := kit.ResolveDivider(ctx.Theme, p)

	sem := map[string]rendering.RenderObject{"root": ro}
	facts := map[string]any{
		"root.margin_block":      res.MarginBlock,
		"line.color":             res.LineColor,
		"line.thickness":         res.LineWidth,
		"line.pattern":           patternName(res.Variant),
		"rail_start.width_ratio": railRatio(res, true),
		"rail_end.width_ratio":   railRatio(res, false),
		"vertical.height":        res.VerticalHeight,
		"vertical.offset_y":      res.VerticalOffset,
		"vertical.margin_inline": res.VerticalMarginInline,
		"text.padding_inline":    res.TitlePadLeft,
		"text.lines":             1.0,
	}
	role := ""
	if p.AriaLabel != "" {
		role = "separator"
	}
	return &Subject{
		Node:      ro,
		Bounds:    imageRectFor(res, props),
		Tokens:    ctx.Theme,
		Role:      role,
		AriaLabel: p.AriaLabel,
		TabStop:   false,
		HitDefer:  true,
		Facts:     facts,
		Semantics: sem,
		Text:      TextFacts{FontSize: res.TitleFontSize, Weight: float64(res.TitleWeight), Color: res.TitleColor, Lines: 1},
	}, nil
}

// The headless layout constraint: fixed 400x800 canvas.
func headConstraint() renderingConstraints {
	return renderingConstraints{MaxWidth: 400, MaxHeight: 800}
}

type renderingConstraints = rendering.Constraints

func imageRectFor(res kit.DividerResolved, props map[string]any) image.Rectangle {
	return image.Rect(0, 0, 400, int(res.MarginBlock*2+res.LineWidth+1))
}

func patternName(v kit.DividerVariant) string {
	switch v {
	case kit.DividerDashed:
		return "dashed"
	case kit.DividerDotted:
		return "dotted"
	}
	return "solid"
}

// normalizeDividerSetProps maps spec string enums onto the kit types before
// JSON decoding (DividerSize is an int enum; spec writes "small").
func normalizeDividerSetProps(props map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range props {
		if k == "Size" {
			if s, isStr := v.(string); isStr {
				switch s {
				case "small":
					out[k] = int(kit.DividerSizeSmall)
				case "medium":
					out[k] = int(kit.DividerSizeMedium)
				case "large":
					out[k] = int(kit.DividerSizeLarge)
				default:
					out[k] = int(kit.DividerSizeUnset)
				}
				continue
			}
		}
		out[k] = v
	}
	return out
}

// dividerEngine wires the real component into the executor.
func dividerEngine(t *testing.T) *ScriptEngine {
	t.Helper()
	return &ScriptEngine{
		Build:  dividerBuilder,
		Themes: map[string]func(theme.Tokens) theme.Tokens{}, // dark/compact derivations pending
		Base:   theme.DefaultTokens(),
	}
}

// BehaviorScript machinery self-test: synthetic rules + synthetic Build —
// pass / fail / skip semantics pinned without any component dependency.
func TestDividerBehaviorScript(t *testing.T) {
	e := &ScriptEngine{
		Build: func(props map[string]any, tokens theme.Tokens) (*Subject, error) {
			pattern, _ := props["pattern"].(string)
			return &Subject{Facts: map[string]any{"line.pattern": pattern}}, nil
		},
		Base: theme.DefaultTokens(),
	}
	rules := []BehaviorRule{
		{ID: "X-S1", When: []Step{{SetProps: map[string]any{"pattern": "dashed"}}},
			Then: []string{"fact:line.pattern == dashed"}},
		{ID: "X-S2", When: []Step{{SetProps: map[string]any{"pattern": "dotted"}}},
			Then: []string{"fact:line.pattern == dashed"}}, // 故意错: fail 路径
		{ID: "X-S3", When: []Step{{SetProps: map[string]any{"pattern": "solid"}}},
			Then: []string{"fact:missing.key == 1"}}, // skip 路径
	}
	totalPass, totalFail, totalSkip := 0, 0, 0
	for _, b := range rules {
		res := e.RunRule(b)
		switch b.ID {
		case "X-S1":
			if !res.OK || res.Passed != 1 {
				t.Fatalf("X-S1 must pass: %+v", res)
			}
		case "X-S2":
			if res.Failed != 1 {
				t.Fatalf("X-S2 must fail: %+v", res)
			}
		case "X-S3":
			if res.Skipped != 1 || res.Failed != 0 {
				t.Fatalf("X-S3 must skip cleanly (skip 不判红): %+v", res)
			}
		}
		totalPass += res.Passed
		totalFail += res.Failed
		totalSkip += res.Skipped
	}
	if totalFail != 1 || totalSkip != 1 {
		t.Fatalf("totals: pass=%d fail=%d skip=%d", totalPass, totalFail, totalSkip)
	}
}

// Driver-less pointer steps skip with an explicit reason.
func TestScriptPointerHeadlessSkip(t *testing.T) {
	e := dividerEngine(t)
	res := e.RunRule(BehaviorRule{
		ID:   "DIV-SX",
		When: []Step{{Pointer: "enter", Target: "root"}},
		Then: []string{"fact:line.thickness == 1"},
	})
	if res.Skipped == 0 {
		t.Fatal("pointer without driver must skip")
	}
	if res.OK {
		if res.Failed != 0 {
			t.Fatalf("skipped run must not fail: %v", res.Failures)
		}
	}
}

// A failing assertion surfaces got/want with the JSON path.
func TestScriptFailureSurfacesGotWant(t *testing.T) {
	e := dividerEngine(t)
	res := e.RunRule(BehaviorRule{
		ID:   "DIV-SY",
		When: []Step{{SetProps: map[string]any{"Size": "small"}}},
		Then: []string{"fact:root.margin_block == 16"},
	})
	if res.OK {
		t.Fatalf("small=8 must fail a 16 assertion: %v", res.Failures)
	}
	found := false
	for _, f := range res.Failures {
		if strings.Contains(f, "got 8") && strings.Contains(f, "want 16") {
			found = true
		}
	}
	if !found {
		t.Fatalf("failure must carry got/want: %v", res.Failures)
	}
}
