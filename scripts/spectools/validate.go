//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// Spec schema validator: a focused subset of JSON Schema draft-07 driven by
// scripts/spectools/schema.json (type / enum / const / pattern / required /
// additionalProperties:false / properties / items / minItems / maxItems /
// oneOf / $ref→#/definitions). Zero third-party deps; errors carry JSON
// paths so a failure points straight at the offending spec entry.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// schemaJSON embeds scripts/spectools/schema.json so the validator runs
// from any working directory (and the binary is self-contained).
//
//go:embed schema.json
var schemaJSON []byte

//go:embed schema_legacy.json
var schemaLegacyJSON []byte

// ValidateSpecFile loads one spec.json and returns schema + consistency
// errors (empty slice = valid).
func ValidateSpecFile(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return []string{fmt.Sprintf("read: %v", err)}
	}
	var inst any
	if err := json.Unmarshal(raw, &inst); err != nil {
		return []string{fmt.Sprintf("parse: %v", err)}
	}
	// 双车道: specVersion==2 用 v2 schema;其余(未迁移存量)用 legacy schema。
	var schema any
	schemaSrc := schemaJSON
	if !strings.Contains(string(raw), `"specVersion": 2`) {
		schemaSrc = schemaLegacyJSON
	}
	if err := json.Unmarshal(schemaSrc, &schema); err != nil {
		return []string{fmt.Sprintf("parse embedded schema: %v", err)}
	}

	v := &specValidator{schema: schema.(map[string]any)}
	errs := v.validate(inst, schema.(map[string]any), "$")
	// Cross-field consistency beyond the schema.
	errs = append(errs, v.checkConsistency(inst, path)...)
	return errs
}

type specValidator struct {
	schema map[string]any
}

func (v *specValidator) resolve(ref string) map[string]any {
	if !strings.HasPrefix(ref, "#/definitions/") {
		return nil
	}
	cur := v.schema
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		m, ok := cur[part].(map[string]any)
		if !ok {
			return nil
		}
		cur = m
	}
	return cur
}

func (v *specValidator) validate(inst any, schema map[string]any, path string) []string {
	var errs []string
	add := func(format string, a ...any) {
		errs = append(errs, path+": "+fmt.Sprintf(format, a...))
	}

	// $ref (local definitions only).
	if ref, ok := schema["$ref"].(string); ok {
		if target := v.resolve(ref); target != nil {
			return v.validate(inst, target, path)
		}
		add("unresolvable $ref %s", ref)
		return errs
	}

	// oneOf: exactly one branch must hold.
	if branches, ok := schema["oneOf"].([]any); ok {
		hit := 0
		for _, b := range branches {
			bm, ok := b.(map[string]any)
			if !ok {
				continue
			}
			if len(v.validate(inst, bm, path)) == 0 {
				hit++
			}
		}
		if hit != 1 {
			add("oneOf matched %d branches, want 1", hit)
		}
		// Fall through: scalar constraints (type etc.) of the parent still apply.
	}

	// type.
	if t, ok := schema["type"].(string); ok {
		if !typeMatches(inst, t) {
			add("type: got %s want %s", jsonKind(inst), t)
			return errs // structural mismatch: stop deep checks on this node
		}
	}

	// const / enum.
	if c, ok := schema["const"]; ok {
		if fmt.Sprint(c) != fmt.Sprint(inst) {
			add("const: got %v want %v", inst, c)
		}
	}
	if enums, ok := schema["enum"].([]any); ok {
		found := false
		for _, e := range enums {
			if fmt.Sprint(e) == fmt.Sprint(inst) {
				found = true
				break
			}
		}
		if !found {
			add("enum: %v not in %v", inst, enums)
		}
	}

	// pattern (strings only).
	if pat, ok := schema["pattern"].(string); ok {
		if sv, isStr := inst.(string); isStr {
			re, err := regexp.Compile(pat)
			if err == nil && !re.MatchString(sv) {
				add("pattern %q: %q does not match", pat, sv)
			}
		}
	}

	// object shape: required + properties + additionalProperties:false.
	if m, isObj := inst.(map[string]any); isObj {
		for _, r := range stringList(schema["required"]) {
			if _, has := m[r]; !has {
				add("missing required %q", r)
			}
		}
		props, _ := schema["properties"].(map[string]any)
		additional, forbidUnknown := schema["additionalProperties"].(bool)
		for k, val := range m {
			if p, has := props[k].(map[string]any); has {
				errs = append(errs, v.validate(val, p, path+"."+k)...)
			} else if forbidUnknown && additional == false {
				add("unknown field %q", k)
			}
		}
	}

	// array shape: items + minItems/maxItems.
	if arr, isArr := inst.([]any); isArr {
		if min, ok := toInt(schema["minItems"]); ok && len(arr) < min {
			add("minItems %d: got %d", min, len(arr))
		}
		if max, ok := toInt(schema["maxItems"]); ok && len(arr) > max {
			add("maxItems %d: got %d", max, len(arr))
		}
		if items, ok := schema["items"].(map[string]any); ok {
			for i, el := range arr {
				errs = append(errs, v.validate(el, items, fmt.Sprintf("%s[%d]", path, i))...)
			}
		}
	}
	return errs
}

// checkConsistency applies rules the pure schema cannot express: the spec
// file must live in the component's own example directory, and behavior ids
// must carry the component's uppercase prefix.
func (v *specValidator) checkConsistency(inst any, path string) []string {
	var errs []string
	m, ok := inst.(map[string]any)
	if !ok {
		return errs
	}
	comp, _ := m["component"].(string)

	// Directory agreement: examples/kit/<comp>/spec.json.
	dir := filepath.Base(filepath.Dir(path))
	if dir != comp && filepath.Base(path) == "spec.json" {
		errs = append(errs, fmt.Sprintf("$: component %q must live in examples/kit/%s/ (file: %s)", comp, comp, path))
	}

	// behavior id prefix: explicit spec.behaviorPrefix (e.g. divider→"DIV");
	// every behavior.id must be <prefix>-S<n>.
	prefix, _ := m["behaviorPrefix"].(string)
	if behavior, ok := m["behavior"].([]any); ok && prefix != "" {
		for _, b := range behavior {
			bm, ok := b.(map[string]any)
			if !ok {
				continue
			}
			id, _ := bm["id"].(string)
			if id != "" && !strings.HasPrefix(id, prefix+"-S") {
				errs = append(errs, fmt.Sprintf("$.behavior: id %q must start with %q", id, prefix+"-S"))
			}
		}
	}
	return errs
}

func typeMatches(inst any, want string) bool {
	switch want {
	case "object":
		_, ok := inst.(map[string]any)
		return ok
	case "array":
		_, ok := inst.([]any)
		return ok
	case "string":
		_, ok := inst.(string)
		return ok
	case "number":
		_, ok := inst.(float64)
		return ok
	case "boolean":
		_, ok := inst.(bool)
		return ok
	case "integer":
		f, ok := inst.(float64)
		return ok && f == float64(int64(f))
	}
	return false
}

func jsonKind(inst any) string {
	switch inst.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64, int:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	}
	return "unknown"
}

func stringList(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func toInt(v any) (int, bool) {
	f, ok := v.(float64)
	if !ok {
		return 0, false
	}
	return int(f), true
}
