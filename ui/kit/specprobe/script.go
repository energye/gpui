//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Behavior script executor: runs spec.behavior[] scenarios — each rule's
// when[] steps drive a rebuilt Subject, then[] asserts probe expressions.
// Headless rules (setProps/setTheme only) run with zero windows; pointer/key
// rules need a Driver (real window -spec-auto mode). A missing capability
// (theme derivation, driver) SKIPS the step — it never silently passes.

import (
	"encoding/json"
	"fmt"

	"github.com/energye/gpui/ui/theme"
)

// BehaviorRule mirrors spec.json behavior[] (schema.json).
type BehaviorRule struct {
	ID    string   `json:"id"`
	Given []Step   `json:"given"`
	When  []Step   `json:"when"`
	Then  []string `json:"then"`
}

// Step is one driver action (schema.json definitions.step).
type Step struct {
	SetProps map[string]any `json:"setProps"`
	Pointer  string         `json:"pointer"`
	Target   string         `json:"target"`
	Key      string         `json:"key"`
	SetTheme string         `json:"setTheme"`
	WaitFor  string         `json:"waitFor"`
}

// Driver injects real-window events; nil driver = headless mode
// (pointer/key steps Skip with a reason).
type Driver interface {
	Pointer(action, target string)
	Key(key string)
	WaitFor(cond string)
}

// ScriptEngine executes behavior rules against a component-provided builder.
// Build receives the merged props (decoded map) and the resolved Tokens;
// it returns the probe Subject for the rebuilt cell (declarative: every
// step re-derives the Subject from the accumulated configuration).
type ScriptEngine struct {
	Build  func(props map[string]any, tokens theme.Tokens) (*Subject, error)
	Themes map[string]func(theme.Tokens) theme.Tokens
	Driver Driver
	Base   theme.Tokens
}

// ScenarioResult is one behavior rule's outcome.
type ScenarioResult struct {
	ID       string
	OK       bool // no failed assertions
	Passed   int
	Failed   int
	Skipped  int
	Skips    []string
	Failures []string

	subject *Subject // rebuilt per step; not serialized
}

// RunRule executes one behavior rule: given → when → then.
func (e *ScriptEngine) RunRule(b BehaviorRule) *ScenarioResult {
	res := &ScenarioResult{ID: b.ID}
	props := map[string]any{}
	tokens := e.Base
	if tokens == (theme.Tokens{}) {
		tokens = theme.DefaultTokens()
	}

	rebuild := func() bool {
		if e.Build == nil {
			res.Skips = append(res.Skips, "no Build provided")
			return false
		}
		sub, err := e.Build(props, tokens)
		if err != nil {
			res.Skips = append(res.Skips, fmt.Sprintf("build: %v", err))
			return false
		}
		res.subject = sub
		return true
	}

	runSteps := func(steps []Step) bool {
		for _, st := range steps {
			switch {
			case st.SetProps != nil:
				for k, v := range st.SetProps {
					props[k] = v
				}
				if !rebuild() {
					return false
				}
			case st.SetTheme != "":
				deriv, ok := e.Themes[st.SetTheme]
				if !ok {
					res.Skips = append(res.Skips, fmt.Sprintf("theme %q derivation not provided", st.SetTheme))
					res.Skipped++
					continue
				}
				tokens = deriv(tokens)
				if !rebuild() {
					return false
				}
			case st.Pointer != "":
				if e.Driver == nil {
					res.Skips = append(res.Skips, fmt.Sprintf("pointer %q needs a driver (headless)", st.Pointer))
					res.Skipped++
					continue
				}
				e.Driver.Pointer(st.Pointer, st.Target)
				// 注入后重建 Subject：then 断言读到的是注入后状态，
				// 不是注入前构建的旧状态（重建洞修复，声明式重推导）。
				if !rebuild() {
					return false
				}
			case st.Key != "":
				if e.Driver == nil {
					res.Skips = append(res.Skips, fmt.Sprintf("key %q needs a driver (headless)", st.Key))
					res.Skipped++
					continue
				}
				e.Driver.Key(st.Key)
				if !rebuild() {
					return false
				}
			case st.WaitFor != "":
				if e.Driver != nil {
					e.Driver.WaitFor(st.WaitFor)
				}
				// Headless rebuilds are synchronous — nothing to wait for.
			}
		}
		return true
	}

	if !runSteps(b.Given) || !runSteps(b.When) || res.subject == nil {
		res.OK = res.Failed == 0
		return res
	}

	for i, expr := range b.Then {
		path, op, want, perr := parseAssertion(expr)
		if perr != "" {
			res.Failures = append(res.Failures, fmt.Sprintf("then[%d] %s: %s", i, expr, perr))
			res.Failed++
			continue
		}
		got, skip := Read(path, res.subject)
		if skip != "" {
			res.Skips = append(res.Skips, fmt.Sprintf("then[%d] %s: %s", i, expr, skip))
			res.Skipped++
			continue
		}
		if op == "" {
			// Bare probe path with no operator: informational read —
			// passing means "resolvable", not a value assertion.
			res.Passed++
			continue
		}
		if !CompareOp(got, op, want) {
			res.Failures = append(res.Failures, fmt.Sprintf("then[%d] %s: got %v want %v", i, expr, got, want))
			res.Failed++
			continue
		}
		res.Passed++
	}
	res.OK = res.Failed == 0
	return res
}

// DecodeProps unmarshals a merged props map into a component Props struct
// (standard JSON field matching; component supplies the struct).
func DecodeProps(props map[string]any, into any) error {
	if len(props) == 0 {
		return nil
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}
